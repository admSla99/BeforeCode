package service

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

func writeFile(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// calls returns the bfc calls the fake recorded in dir, without sync.
func calls(t *testing.T, dir string) []string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, "calls.log"))
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" && l != "sync" {
			out = append(out, l)
		}
	}
	return out
}

// syncCounter counts the syncs a Service finished, through SetSyncEmitter.
type syncCounter struct {
	mu sync.Mutex
	n  int
}

func countSyncs(s *Service) *syncCounter {
	c := &syncCounter{}
	SetSyncEmitter(s, func(SyncResult) { c.mu.Lock(); c.n++; c.mu.Unlock() })
	return c
}

// wait waits until n syncs have finished. A write and an Approval start a
// sync in the background; a test waits for it before it returns, so that
// bfc no longer writes into a directory that t.TempDir is removing.
func (c *syncCounter) wait(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		c.mu.Lock()
		got := c.n
		c.mu.Unlock()
		if got >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d syncs finished, want %d", got, n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

const written = `{"id":"01NEW","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:00:00Z","ref":"plan.md#approach","options":[],"recommended":null,"body":"Looks right."}`

// AC-4: a comment on a heading runs bfc comment with that ref and no --to.
func TestCommentRunsBfcComment(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "comment.json", written)
	writeFile(t, repo, "sync.json", "pull     up to date with origin\n")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	syncs := countSyncs(s)
	m, err := s.Comment(repo, "bfc-1aaa", "plan.md#approach", "Looks right.")
	if err != nil || m.ID != "01NEW" || m.Ref != "plan.md#approach" {
		t.Fatalf("comment: %+v, %v", m, err)
	}
	if _, err := s.Comment(repo, "bfc-1aaa", "", "Whole plan."); err != nil {
		t.Fatal(err)
	}
	syncs.wait(t, 2)
	want := []string{"comment|bfc-1aaa|--ref|plan.md#approach|-m|Looks right.|--json", "comment|bfc-1aaa|-m|Whole plan.|--json"}
	if got := calls(t, repo); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls %q", got)
	}
}

// AC-5: a reply runs bfc reply, with --to when it also asks.
func TestReplyAndAskRunBfc(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "reply.json", written)
	writeFile(t, repo, "ask.json", written)
	writeFile(t, repo, "sync.json", "")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	syncs := countSyncs(s)
	for _, f := range []func() error{
		func() error { _, err := s.Reply(repo, "01Q", nil, "Yes."); return err },
		func() error {
			_, err := s.Reply(repo, "01Q", []string{"ben@example.com", "cy@example.com"}, "Ben?")
			return err
		},
		func() error {
			_, err := s.Ask(repo, "bfc-1aaa", []string{"ben@example.com"}, "plan.md#AC-1", "Enough?")
			return err
		},
		func() error { _, err := s.Ask(repo, "bfc-1aaa", []string{"ben@example.com"}, "", "Whole?"); return err },
	} {
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	syncs.wait(t, 4)
	want := []string{
		"reply|01Q|-m|Yes.|--json",
		"reply|01Q|--to|ben@example.com,cy@example.com|-m|Ben?|--json",
		"ask|bfc-1aaa|--to|ben@example.com|--ref|plan.md#AC-1|-m|Enough?|--json",
		"ask|bfc-1aaa|--to|ben@example.com|-m|Whole?|--json",
	}
	if got := calls(t, repo); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls %q", got)
	}
}

// AC-9: bfc's error on a write comes back as the error.
func TestWriteErrorsCarryBfcsText(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "ask.err", "Error: --to \"bob\" is neither an email address nor ai\n")
	_, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Ask(repo, "bfc-1aaa", []string{"bob"}, "", "?")
	if err == nil || err.Error() != `--to "bob" is neither an email address nor ai` {
		t.Errorf("error %v", err)
	}
}

// AC-6, AC-8: sync reports changes, errors and conflicts; the loop syncs
// at once, on the timer while focused, and not while unfocused.
func TestSync(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")

	writeFile(t, repo, "sync.json", "pull     fast-forwarded to origin (abc1234)\npush     origin is up to date\n")
	if r := s.SyncNow(repo); !r.OK || !r.Changed || r.Error != "" || r.Repository != repo {
		t.Errorf("changed: %+v", r)
	}
	writeFile(t, repo, "sync.json", "pull     up to date with origin\npush     pushed to origin (abc1234)\n")
	if r := s.SyncNow(repo); !r.OK || r.Changed {
		t.Errorf("unchanged: %+v", r)
	}
	writeFile(t, repo, "sync.err", "Error: cannot fetch from origin: could not resolve host\nmore\n")
	if r := s.SyncNow(repo); r.OK || r.Error != "cannot fetch from origin: could not resolve host" || r.Conflict {
		t.Errorf("offline: %+v", r)
	}
	writeFile(t, repo, "sync.err", "Error: conflict in plans/01/plan.md\n")
	if r := s.SyncNow(repo); r.OK || !r.Conflict || !strings.Contains(r.Error, "bfc sync") {
		t.Errorf("conflict: %+v", r)
	}
}

func TestSyncLoop(t *testing.T) {
	t.Parallel()
	s := newService(t, nil, "")
	var mu sync.Mutex
	runs := 0
	s.sync.interval = 20 * time.Millisecond
	s.sync.run = func(dir string) SyncResult {
		mu.Lock()
		runs++
		mu.Unlock()
		return SyncResult{OK: true, Repository: dir}
	}
	var emitted []SyncResult
	SetSyncEmitter(s, func(r SyncResult) { mu.Lock(); emitted = append(emitted, r); mu.Unlock() })
	count := func() int { mu.Lock(); defer mu.Unlock(); return runs }

	s.OpenRepository("A")
	deadline := time.Now().Add(5 * time.Second)
	for count() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if count() < 3 {
		t.Fatalf("the loop synced %d times", count())
	}
	s.SetFocused(false)
	time.Sleep(50 * time.Millisecond) // a tick that started before may finish
	before := count()
	time.Sleep(120 * time.Millisecond)
	if count() != before {
		t.Errorf("synced while unfocused: %d → %d", before, count())
	}
	s.SetFocused(true)
	s.OpenRepository("B")
	for time.Now().Before(deadline) {
		mu.Lock()
		last := emitted[len(emitted)-1]
		mu.Unlock()
		if last.Repository == "B" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("no sync of B after opening it")
}
