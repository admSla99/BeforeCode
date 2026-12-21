package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// wakeShownAfter is how long a wake runs before the window shows the
// working mark for it: most wakes end at once with {"woke": false}, and
// a mark that flashed after every sync would say the First mate is busy
// when it is not.
const wakeShownAfter = time.Second

// ErrFirstmateClosed is returned when the window is closing.
var ErrFirstmateClosed = errors.New("the app is closing; the First mate takes no more messages")

// FirstmateEvent reports one message or wake of the First mate to the
// window. Kind is "queued" (Message is the developer's text; a wake has
// none), "started" (the turn runs: show the working mark), "answered"
// (Reply is the final reply), "failed" (Error is the first line of bfc's
// error), "stopped", or "idle" (a wake that started no turn: forget it).
// The ID is the same for all events of one message.
type FirstmateEvent struct {
	ID         int    `json:"id"`
	Repository string `json:"repository"`
	Kind       string `json:"kind"`
	Wake       bool   `json:"wake"`
	Message    string `json:"message"`
	Reply      string `json:"reply"`
	Error      string `json:"error"`
}

// FirstmateLogEvent is one text or tool event of a turn in the log. The
// window shows them only in the conversation view.
type FirstmateLogEvent struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
	Tool string `json:"tool"`
}

// FirstmateTurn is one turn of bfc firstmate log --json.
type FirstmateTurn struct {
	At      string              `json:"at"`
	Message string              `json:"message"`
	Reply   string              `json:"reply"`
	Events  []FirstmateLogEvent `json:"events"`
	Error   string              `json:"error"`
}

// firstmate is the one queue every bfc firstmate call of the app goes
// through: bfc refuses a second turn while one runs in the clone, so the
// app runs messages and wakes one at a time, in the order they came.
type firstmate struct {
	mu      sync.Mutex
	emit    func(FirstmateEvent)
	queue   []*fmJob
	running *fmJob
	working bool // a drain goroutine runs
	nextID  int
	closed  bool
	// auto says whether the app starts wakes itself: when a repository
	// opens, after a sync that brings changes and after its own writes.
	// A test whose bfc is the real one turns it off so that no turn can
	// start Claude Code.
	auto      bool
	wakeAfter time.Duration
}

type fmJob struct {
	id      int
	dir     string
	message string
	wake    bool
	cancel  context.CancelFunc
	done    chan struct{}
}

// SetFirstmateEmitter sets where s reports the First mate's messages; the
// app emits it as the "firstmate" event to the window.
func SetFirstmateEmitter(s *Service, emit func(FirstmateEvent)) {
	s.firstmate.mu.Lock()
	defer s.firstmate.mu.Unlock()
	s.firstmate.emit = emit
}

// send reports e to the window. The emitter never calls back into the
// service, so enqueue may call it with f.mu held.
func (f *firstmate) send(e FirstmateEvent) {
	f.mu.Lock()
	emit := f.emit
	f.mu.Unlock()
	if emit != nil {
		emit(e)
	}
}

// SendToFirstmate queues a message of the developer for bfc firstmate in
// dir and returns its ID at once; the window follows it through
// "firstmate" events. Messages run one at a time, in the order sent.
func (s *Service) SendToFirstmate(dir, message string) (int, error) {
	if strings.TrimSpace(message) == "" {
		return 0, errors.New("give the First mate a message")
	}
	return s.enqueue(dir, message, false)
}

// wake queues bfc firstmate wake unless one is already waiting for its
// turn in the queue: that one will see whatever changed.
func (s *Service) wake(dir string) {
	_, _ = s.enqueue(dir, "", true)
}

// wakeAuto is wake for the places the app wakes the First mate on its own.
func (s *Service) wakeAuto(dir string) {
	s.firstmate.mu.Lock()
	auto := s.firstmate.auto
	s.firstmate.mu.Unlock()
	if auto {
		s.wake(dir)
	}
}

func (s *Service) enqueue(dir, message string, wake bool) (int, error) {
	f := &s.firstmate
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, ErrFirstmateClosed
	}
	if wake {
		for _, j := range f.queue {
			if j.wake && j.dir == dir {
				return j.id, nil
			}
		}
	}
	f.nextID++
	j := &fmJob{id: f.nextID, dir: dir, message: message, wake: wake, done: make(chan struct{})}
	f.queue = append(f.queue, j)
	if !wake {
		// The developer's message shows at once; a wake shows nothing
		// until it has something to say.
		f.emitLocked(FirstmateEvent{ID: j.id, Repository: dir, Kind: "queued", Message: message})
	}
	if !f.working {
		f.working = true
		go s.drain()
	}
	return j.id, nil
}

func (f *firstmate) emitLocked(e FirstmateEvent) {
	if f.emit != nil {
		f.emit(e)
	}
}

// drain runs the queue until it is empty.
func (s *Service) drain() {
	f := &s.firstmate
	for {
		f.mu.Lock()
		if f.closed || len(f.queue) == 0 {
			f.working = false
			f.mu.Unlock()
			return
		}
		j := f.queue[0]
		f.queue = f.queue[1:]
		ctx, cancel := context.WithCancel(context.Background())
		j.cancel = cancel
		f.running = j
		f.mu.Unlock()

		s.runFirstmateJob(ctx, j)

		cancel()
		f.mu.Lock()
		f.running = nil
		f.mu.Unlock()
		close(j.done)
	}
}

func (s *Service) runFirstmateJob(ctx context.Context, j *fmJob) {
	f := &s.firstmate
	ev := func(kind string) FirstmateEvent {
		return FirstmateEvent{ID: j.id, Repository: j.dir, Kind: kind, Wake: j.wake, Message: j.message}
	}
	args := []string{"firstmate", "-m", j.message, "--json"}
	// shown says that "started" went out. The timer sends it under mu, so
	// once the job has taken mu below, the event is out or never will be.
	var mu sync.Mutex
	shown, finished := !j.wake, false
	if j.wake {
		args = []string{"firstmate", "wake", "--json"}
		f.mu.Lock()
		after := f.wakeAfter
		f.mu.Unlock()
		t := time.AfterFunc(after, func() {
			mu.Lock()
			defer mu.Unlock()
			if !finished {
				shown = true
				f.send(ev("started"))
			}
		})
		defer t.Stop()
	} else {
		f.send(ev("started"))
	}
	// A turn has no time limit: the developer may Stop it, and closing the
	// window does.
	out, err := s.bfc.Stream(ctx, j.dir, func(string) {}, args...)
	mu.Lock()
	finished = true
	wasShown := shown
	mu.Unlock()
	switch {
	case ctx.Err() != nil:
		if wasShown {
			f.send(ev("stopped"))
		}
	case err != nil:
		e := ev("failed")
		e.Error = firstLine(err.Error())
		f.send(e)
	default:
		reply, ok := firstmateReply(out)
		switch {
		case ok:
			e := ev("answered")
			e.Reply = reply
			f.send(e)
		case j.wake:
			if wasShown {
				f.send(ev("idle"))
			}
		default:
			e := ev("failed")
			e.Error = "bfc firstmate printed no reply"
			f.send(e)
		}
	}
}

func firstLine(s string) string {
	return strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]
}

// firstmateReply is the text of the last event of bfc firstmate --json
// whose kind is reply; a wake that started no turn prints {"woke": false}.
func firstmateReply(out []byte) (string, bool) {
	reply, ok := "", false
	for _, line := range strings.Split(string(out), "\n") {
		var e struct {
			Kind string `json:"kind"`
			Text string `json:"text"`
		}
		if json.Unmarshal([]byte(line), &e) == nil && e.Kind == "reply" {
			reply, ok = e.Text, true
		}
	}
	return reply, ok
}

// StopFirstmate stops the turn that runs, if one does, and waits for it
// to end. A message still waiting in the queue goes next.
func (s *Service) StopFirstmate() {
	f := &s.firstmate
	f.mu.Lock()
	j := f.running
	f.mu.Unlock()
	if j != nil {
		j.cancel()
		<-j.done
	}
}

// stopFirstmate is StopFirstmate for closing the window: it also drops the
// messages that wait and refuses new ones. A runner the First mate started
// is a detached process of bfc and keeps going (ADR 0037).
func (s *Service) stopFirstmate() {
	f := &s.firstmate
	f.mu.Lock()
	f.closed = true
	f.queue = nil
	f.mu.Unlock()
	s.StopFirstmate()
}

// FirstmateLog is the conversation of the clone in dir, from bfc
// firstmate log --json, oldest turn first.
func (s *Service) FirstmateLog(dir string) ([]FirstmateTurn, error) {
	turns, err := bfccli.JSON[[]FirstmateTurn](context.Background(), s.bfc, dir, "firstmate", "log", "--json")
	if turns == nil {
		turns = []FirstmateTurn{}
	}
	return turns, err
}
