package service

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// fmRecorder collects the First mate events of a service.
type fmRecorder struct {
	mu     sync.Mutex
	events []FirstmateEvent
}

func recordFirstmate(s *Service) *fmRecorder {
	r := &fmRecorder{}
	SetFirstmateEmitter(s, func(e FirstmateEvent) { r.mu.Lock(); r.events = append(r.events, e); r.mu.Unlock() })
	return r
}

func (r *fmRecorder) all() []FirstmateEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]FirstmateEvent(nil), r.events...)
}

// summary is "<kind>:<id>" of every event, in the order they came.
func (r *fmRecorder) summary() string {
	var out []string
	for _, e := range r.all() {
		out = append(out, e.Kind+":"+string(rune('0'+e.ID)))
	}
	return strings.Join(out, " ")
}

func (r *fmRecorder) waitFor(t *testing.T, kind string, id int) FirstmateEvent {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, e := range r.all() {
			if e.Kind == kind && e.ID == id {
				return e
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %s event of %d: %+v", kind, id, r.all())
	return FirstmateEvent{}
}

// waitIdle waits until the queue is empty and no turn runs.
func waitIdle(t *testing.T, s *Service) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		s.firstmate.mu.Lock()
		idle := !s.firstmate.working && len(s.firstmate.queue) == 0 && s.firstmate.running == nil
		s.firstmate.mu.Unlock()
		if idle {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the First mate queue never went idle")
}

func trace(t *testing.T, dir string) []string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, "firstmate.trace"))
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func fmService(t *testing.T) (*Service, string) {
	t.Helper()
	repo := t.TempDir()
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	return s, repo
}

func waitFile(t *testing.T, dir, name string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no file %s", name)
}

// #264 AC-1, AC-2: a message shows at once; one sent during a turn waits
// and goes next, so replies come in the order sent and turns never overlap.
func TestFirstmateMessagesRunOneAtATimeInOrder(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.echo", "")
	writeFile(t, repo, "firstmate.hang", "")
	rec := recordFirstmate(s)

	a, err := s.SendToFirstmate(repo, "first")
	if err != nil {
		t.Fatal(err)
	}
	rec.waitFor(t, "started", a)
	waitFile(t, repo, "firstmate.trace") // "started" is sent before bfc runs
	b, _ := s.SendToFirstmate(repo, "second")
	c, _ := s.SendToFirstmate(repo, "third")
	if got := rec.summary(); got != "queued:1 started:1 queued:2 queued:3" {
		t.Errorf("while the first turn runs: %q", got)
	}
	if got := trace(t, repo); len(got) != 1 {
		t.Errorf("a second turn started during the first: %q", got)
	}
	if e := rec.all()[2]; e.Message != "second" || e.Wake {
		t.Errorf("queued event: %+v", e)
	}

	_ = os.Remove(filepath.Join(repo, "firstmate.hang"))
	rec.waitFor(t, "answered", c)
	want := "queued:1 started:1 queued:2 queued:3 answered:1 started:2 answered:2 started:3 answered:3"
	if got := rec.summary(); got != want {
		t.Errorf("events %q, want %q", got, want)
	}
	for i, id := range []int{a, b, c} {
		if e := rec.waitFor(t, "answered", id); e.Reply != "echo: "+[]string{"first", "second", "third"}[i] {
			t.Errorf("reply %d: %+v", id, e)
		}
	}
	wantTrace := "start|firstmate|-m|first|--json end|firstmate|-m|first|--json start|firstmate|-m|second|--json end|firstmate|-m|second|--json start|firstmate|-m|third|--json end|firstmate|-m|third|--json"
	if got := strings.Join(trace(t, repo), " "); got != wantTrace {
		t.Errorf("trace %q", got)
	}
}

// #264 AC-2: only the final reply event comes back; the text and tool
// events of the turn do not.
func TestFirstmateShowsOnlyTheFinalReply(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.json", `{"kind":"text","text":"Let me look."}
{"kind":"tool_use","tool":"Bash","tool_id":"t1","input":{"command":"bfc list"}}
{"kind":"reply","text":"Two plans wait for you."}
`)
	rec := recordFirstmate(s)
	id, _ := s.SendToFirstmate(repo, "what is up?")
	e := rec.waitFor(t, "answered", id)
	if e.Reply != "Two plans wait for you." || e.Message != "what is up?" {
		t.Errorf("answered: %+v", e)
	}
	for _, e := range rec.all() {
		if strings.Contains(e.Reply+e.Error, "Let me look") || strings.Contains(e.Reply, "Bash") {
			t.Errorf("progress leaked into %+v", e)
		}
	}
	if got := calls(t, repo); strings.Join(got, "\n") != "firstmate|-m|what is up?|--json" {
		t.Errorf("calls %q", got)
	}
}

// #264 AC-2: a failed turn shows the first line of the error, and the
// next message still runs.
func TestFirstmateFailureShowsTheFirstLine(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.err", "Error: a First mate turn is running in this clone\nmore\n")
	rec := recordFirstmate(s)
	id, _ := s.SendToFirstmate(repo, "hi")
	if e := rec.waitFor(t, "failed", id); e.Error != "a First mate turn is running in this clone" {
		t.Errorf("failed: %+v", e)
	}
	_ = os.Remove(filepath.Join(repo, "firstmate.err"))
	writeFile(t, repo, "firstmate.echo", "")
	next, _ := s.SendToFirstmate(repo, "again")
	rec.waitFor(t, "answered", next)

	if _, err := s.SendToFirstmate(repo, " \n"); err == nil {
		t.Error("an empty message was queued")
	}
}

// #264 AC-3: the conversation view is the log of bfc firstmate log --json.
func TestFirstmateLog(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate_log_--json.json", `[{"at":"2026-12-20T10:00:00Z","message":"hi","reply":"Hello.","events":[{"kind":"text","text":"Thinking."},{"kind":"tool_use","tool":"Bash","input":{"command":"bfc inbox"}},{"kind":"result","text":"Hello."}]},
{"at":"2026-12-20T10:05:00Z","message":"again","reply":"","events":[],"error":"rate limited"}]`)
	log, err := s.FirstmateLog(repo)
	if err != nil || len(log) != 2 {
		t.Fatalf("log: %+v, %v", log, err)
	}
	if log[0].Message != "hi" || log[0].Reply != "Hello." || len(log[0].Events) != 3 || log[0].Events[1].Tool != "Bash" || log[1].Error != "rate limited" {
		t.Errorf("log %+v", log)
	}
	writeFile(t, repo, "firstmate_log_--json.json", `[]`)
	if log, err := s.FirstmateLog(repo); err != nil || log == nil || len(log) != 0 {
		t.Errorf("empty log: %#v, %v", log, err)
	}
	if got := calls(t, repo); strings.Join(got, " ") != "firstmate|log|--json firstmate|log|--json" {
		t.Errorf("calls %q", got)
	}
}

// wakes counts the wake calls of the fake bfc in dir.
func wakes(t *testing.T, dir string) int {
	t.Helper()
	n := 0
	for _, c := range calls(t, dir) {
		if c == "firstmate|wake|--json" {
			n++
		}
	}
	return n
}

// #264 AC-4: a wake that starts no turn ({"woke": false}) shows nothing; one
// that does shows the reply with no message of the developer above it.
func TestWakeShowsNothingOrTheReply(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	s.firstmate.auto = true
	rec := recordFirstmate(s)
	writeFile(t, repo, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
	writeFile(t, repo, "sync.json", "pull     up to date with origin\n")
	s.OpenRepository(repo)
	waitFile(t, repo, "calls.log")
	deadline := time.Now().Add(5 * time.Second)
	for wakes(t, repo) < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	waitIdle(t, s)
	if got := rec.all(); len(got) != 0 {
		t.Errorf("a wake that did nothing reported %+v", got)
	}

	writeFile(t, repo, "firstmate_wake_--json.json", `{"kind":"text","text":"Checking."}
{"kind":"reply","text":"Ana answered your Question; the Grill goes on."}
`)
	s.wake(repo)
	e := rec.waitFor(t, "answered", 2)
	if !e.Wake || e.Message != "" || e.Reply != "Ana answered your Question; the Grill goes on." {
		t.Errorf("wake reply: %+v", e)
	}
	for _, e := range rec.all() {
		if e.Kind == "queued" {
			t.Errorf("a wake showed a message: %+v", e)
		}
	}
}

// #264 AC-4: a wake that runs longer than a second shows the working mark;
// one that ends with nothing to do takes it back.
func TestSlowWakeShowsTheWorkingMark(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	s.firstmate.wakeAfter = 10 * time.Millisecond
	writeFile(t, repo, "firstmate.delay", "")
	writeFile(t, repo, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
	rec := recordFirstmate(s)
	s.wake(repo)
	rec.waitFor(t, "idle", 1)
	if got := rec.summary(); got != "started:1 idle:1" {
		t.Errorf("events %q", got)
	}
}

// #264 AC-4: the app wakes the First mate when a repository opens and
// after a sync that brings changes, not after one that brings none.
func TestWakeOnOpenAndChangedSync(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	s.firstmate.auto = true
	writeFile(t, repo, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
	writeFile(t, repo, "sync.json", "pull     up to date with origin\n")

	s.SyncNow(repo)
	waitIdle(t, s)
	if n := wakes(t, repo); n != 0 {
		t.Errorf("woke %d times after a sync with no changes", n)
	}
	writeFile(t, repo, "sync.json", "pull     fast-forwarded to origin (abc1234)\n")
	s.SyncNow(repo)
	waitIdle(t, s)
	if n := wakes(t, repo); n != 1 {
		t.Errorf("woke %d times after a changed sync", n)
	}

	repo2 := t.TempDir()
	writeFile(t, repo2, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
	writeFile(t, repo2, "sync.json", "pull     up to date with origin\n")
	s.OpenRepository(repo2)
	deadline := time.Now().Add(5 * time.Second)
	for wakes(t, repo2) < 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	waitIdle(t, s)
	if n := wakes(t, repo2); n != 1 {
		t.Errorf("woke %d times on opening", n)
	}
	// Keep the sync loop from running in a removed directory.
	s.OpenRepository(t.TempDir())
}

// The app's own writes wake the First mate too: a sync after them brings
// no change, yet an Approval or an answer is what it waits on.
func TestWakeAfterOwnWrites(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]func(s *Service, repo string) error{
		"reply":   func(s *Service, repo string) error { _, err := s.Reply(repo, "01Q", nil, "Yes."); return err },
		"submit":  func(s *Service, repo string) error { _, err := s.Submit(repo, "bfc-1aaa"); return err },
		"approve": func(s *Service, repo string) error { _, err := s.Approve(repo, "bfc-1aaa", ""); return err },
		// #265 AC-3: answering or skipping in the Inbox wakes it, so the
		// next Grill round starts without another message.
		"answer": func(s *Service, repo string) error { _, err := s.AnswerQuestion(repo, "01Q", "Per user"); return err },
		"skip":   func(s *Service, repo string) error { _, err := s.SkipQuestion(repo, "01Q"); return err },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, repo := fmService(t)
			s.firstmate.auto = true
			syncs := countSyncs(s)
			writeFile(t, repo, "reply.json", reply)
			writeFile(t, repo, "submit.json", `{"short_id":"bfc-1aaa","state":"in-review"}`)
			writeFile(t, repo, "approve.json", `{"short_id":"bfc-1aaa","state":"approved"}`)
			writeFile(t, repo, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
			writeFile(t, repo, "sync.json", "pull     up to date with origin\n")
			if err := write(s, repo); err != nil {
				t.Fatal(err)
			}
			syncs.wait(t, 1)
			deadline := time.Now().Add(5 * time.Second)
			for wakes(t, repo) < 1 && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
			waitIdle(t, s)
			if n := wakes(t, repo); n != 1 {
				t.Errorf("woke %d times after the write", n)
			}
		})
	}
}

// A wake waits in the queue behind a turn; wakes that pile up behind it
// are one wake, because it will see all of them.
func TestWakesBehindATurnAreOne(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.hang", "")
	writeFile(t, repo, "firstmate_wake_--json.json", `{"woke":false}`+"\n")
	rec := recordFirstmate(s)
	id, _ := s.SendToFirstmate(repo, "busy")
	rec.waitFor(t, "started", id)
	s.wake(repo)
	s.wake(repo)
	s.wake(repo)
	_ = os.Remove(filepath.Join(repo, "firstmate.hang"))
	waitIdle(t, s)
	if n := wakes(t, repo); n != 1 {
		t.Errorf("%d wakes ran", n)
	}
	if len(trace(t, repo)) != 4 { // the message and one wake, each with start and end
		t.Errorf("trace %q", trace(t, repo))
	}
}

// #264 Stop button: stopping the running turn interrupts bfc, reports it
// and leaves nothing answered; the message behind it goes next.
func TestStopFirstmateTurn(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.hang", "")
	writeFile(t, repo, "firstmate.echo", "")
	rec := recordFirstmate(s)
	a, _ := s.SendToFirstmate(repo, "stuck")
	rec.waitFor(t, "started", a)
	waitFile(t, repo, "firstmate.trace")
	b, _ := s.SendToFirstmate(repo, "next")
	s.StopFirstmate()
	rec.waitFor(t, "stopped", a)
	if runtime.GOOS != "windows" { // Windows has no interrupt to send; bfc is killed there
		waitFile(t, repo, "firstmate.interrupted")
	}
	_ = os.Remove(filepath.Join(repo, "firstmate.hang"))
	rec.waitFor(t, "answered", b)
	for _, e := range rec.all() {
		if e.ID == a && (e.Kind == "answered" || e.Kind == "failed") {
			t.Errorf("a stopped turn reported %+v", e)
		}
	}
}

// #264 AC-5: closing the window stops the running turn, drops the messages
// still waiting and takes no more.
func TestStopAllStopsTheFirstmateTurn(t *testing.T) {
	t.Parallel()
	s, repo := fmService(t)
	writeFile(t, repo, "firstmate.hang", "")
	rec := recordFirstmate(s)
	a, _ := s.SendToFirstmate(repo, "running")
	rec.waitFor(t, "started", a)
	waitFile(t, repo, "firstmate.trace")
	_, _ = s.SendToFirstmate(repo, "waiting")
	s.StopAll()
	if got := rec.summary(); got != "queued:1 started:1 queued:2 stopped:1" {
		t.Errorf("events %q", got)
	}
	if _, err := s.SendToFirstmate(repo, "late"); err != ErrFirstmateClosed {
		t.Errorf("a message after closing: %v", err)
	}
	waitIdle(t, s)
	for _, l := range trace(t, repo) {
		if strings.Contains(l, "waiting") {
			t.Errorf("the waiting message ran: %q", trace(t, repo))
		}
	}
}
