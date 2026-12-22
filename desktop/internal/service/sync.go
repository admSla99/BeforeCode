package service

import (
	"context"
	"strings"
	"sync"
	"time"
)

// SyncInterval is how often the app syncs while its window is focused,
// like the TUI (config.DefaultSyncInterval).
const SyncInterval = 15 * time.Second

// SyncResult is the outcome of one bfc sync.
type SyncResult struct {
	Repository string `json:"repository"`
	OK         bool   `json:"ok"`
	// Changed is set when the pull brought something new.
	Changed bool `json:"changed"`
	// Error is the first line of bfc's error; Conflict is set when the
	// local and remote plans differ in the same files.
	Error    string `json:"error"`
	Conflict bool   `json:"conflict"`
	At       string `json:"at"`
}

// syncLoop syncs one repository: when it opens, on a timer while the
// window is focused, and on request.
type syncLoop struct {
	mu       sync.Mutex
	interval time.Duration
	focused  bool
	dir      string
	stop     chan struct{}
	run      func(dir string) SyncResult
	emit     func(SyncResult)
	// running lets one bfc sync run at a time.
	running sync.Mutex
}

// SetSyncEmitter sets where s reports each sync; the app emits it as the
// "sync" event to the window.
func SetSyncEmitter(s *Service, emit func(SyncResult)) {
	s.sync.mu.Lock()
	defer s.sync.mu.Unlock()
	s.sync.emit = emit
}

// SetTurnEmitter sets where s reports the progress of Claude turns; the
// app emits it as the "turn" event to the window.
func SetTurnEmitter(s *Service, emit func(TurnEvent)) {
	s.turns.mu.Lock()
	defer s.turns.mu.Unlock()
	s.turns.emit = emit
}

// OpenRepository starts syncing dir: at once, then every SyncInterval
// while the window is focused. Beside it, it looks for changes of the work
// in the clone (watchWork). It stops both for the repository opened before.
func (s *Service) OpenRepository(dir string) {
	l := &s.sync
	l.mu.Lock()
	if l.stop != nil {
		close(l.stop)
	}
	stop := make(chan struct{})
	l.dir, l.stop = dir, stop
	interval := l.interval
	l.mu.Unlock()
	go s.watchWork(dir, stop)
	go func() {
		s.wakeAuto(dir)
		s.SyncNow(dir)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				l.mu.Lock()
				focused := l.focused && l.dir == dir
				l.mu.Unlock()
				if focused {
					s.SyncNow(dir)
				}
			}
		}
	}()
}

// SetFocused tells whether the window has the focus; the timer syncs only
// then.
func (s *Service) SetFocused(focused bool) {
	s.sync.mu.Lock()
	defer s.sync.mu.Unlock()
	s.sync.focused = focused
}

// SyncNow syncs dir now, reports the result and returns it.
func (s *Service) SyncNow(dir string) SyncResult {
	s.sync.running.Lock()
	r := s.sync.run(dir)
	s.sync.running.Unlock()
	s.sync.mu.Lock()
	emit := s.sync.emit
	s.sync.mu.Unlock()
	if emit != nil {
		emit(r)
	}
	if r.OK && r.Changed {
		s.wakeAuto(dir)
	}
	return r
}

// syncAndWake syncs after one of the app's own writes, so that others see
// it, and wakes the First mate: a sync after an own write reports no
// change, yet an Approval or an answer is what the First mate waits on.
func (s *Service) syncAndWake(dir string) {
	r := s.SyncNow(dir)
	if !r.OK || !r.Changed { // a changed sync has woken it already
		s.wakeAuto(dir)
	}
}

// runSync runs bfc sync in dir.
func (s *Service) runSync(dir string) SyncResult {
	r := SyncResult{Repository: dir, At: time.Now().UTC().Format(time.RFC3339)}
	out, err := s.bfc.Run(context.Background(), dir, "sync")
	if err != nil {
		msg := err.Error()
		r.Conflict = strings.Contains(msg, "changed the same files differently") || strings.Contains(strings.ToLower(msg), "conflict")
		r.Error = strings.SplitN(strings.TrimSpace(msg), "\n", 2)[0]
		if r.Conflict {
			r.Error += " Resolve it with bfc sync in a terminal or in the TUI."
		}
		return r
	}
	r.OK = true
	for _, line := range strings.Split(string(out), "\n") {
		if what, ok := strings.CutPrefix(line, "pull"); ok {
			what = strings.TrimSpace(what)
			r.Changed = what != "" && !strings.Contains(what, "up to date") && !strings.Contains(what, "has no plans yet")
		}
	}
	return r
}
