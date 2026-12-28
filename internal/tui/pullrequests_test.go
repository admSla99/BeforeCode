package tui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charmbracelet/x/exp/teatest/v2"
)

// readingTeam is a team whose pull requests are read after the detail
// shows: ReadPullRequests waits for release and then fails with err, or
// makes after the detail of the plan.
type readingTeam struct {
	*fakeTeam
	after   PlanDetail
	err     error
	release chan struct{}
	free    func() // closes release, once
	reads   atomic.Int32
}

func (r *readingTeam) ReadPullRequests(_ context.Context, shortID string) error {
	r.reads.Add(1)
	<-r.release
	if r.err != nil {
		return r.err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.details[shortID] = r.after
	return nil
}

// openReading opens bfc-5v7x, whose detail is before until its pull
// requests are read, and after from then on.
func openReading(t *testing.T, before, after PlanDetail) (*readingTeam, *teatest.TestModel) {
	t.Helper()
	f := inProgressTeam()
	f.details["bfc-5v7x"] = before
	r := &readingTeam{fakeTeam: f, after: after, release: make(chan struct{})}
	r.free = sync.OnceFunc(func() { close(r.release) })
	t.Cleanup(r.free)
	app := NewApp(r, r, AppOptions{Interval: time.Hour, Local: true})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	toPlanList(t, tm)
	send(tm, "enter")
	waitFor(t, tm, "Affected areas")
	return r, tm
}

// unreadAndRead are the detail of an in-progress plan before and after its
// pull requests are first read.
func unreadAndRead() (unread, read PlanDetail) {
	read = mergedTeam([]int{12}, []int{12}).details["bfc-5v7x"]
	unread = read
	unread.Actions = []ReviewAction{ActionClose}
	unread.MergedPRs, unread.CountedPRs = nil, nil
	unread.PullRequestsStale, unread.PullRequestsUnread = true, true
	return unread, read
}

// Plan bfc-pn5b AC-9: while the pull requests are read for the first time,
// the plan shows, the screen says it is reading them and d does not offer
// done; after the read, d behaves as before.
func TestTheDetailShowsBeforeThePullRequestsAreRead(t *testing.T) {
	unread, read := unreadAndRead()
	r, tm := openReading(t, unread, read)
	waitFor(t, tm, "Reading pull requests")
	send(tm, "d")
	send(tm, "tab")
	waitFor(t, tm, "Cards fail at checkout")
	r.free()
	waitFor(t, tm, "#12 merged")
	waitFor(t, tm, "d done")
	send(tm, "d")
	waitFor(t, tm, "pull requests #12 merged? (enter: done, esc: cancel)")
	send(tm, "esc")
	out := screen(t, tm)
	if strings.Contains(out, "Reading pull requests") {
		t.Errorf("still says it reads:\n%s", out)
	}
	if got := r.count(&r.reviews); len(got) != 0 {
		t.Errorf("reviews = %q", got)
	}
	if n := r.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
}

// Plan bfc-pn5b AC-9: what the first read looks like.
func TestTheDetailWhileItReadsPullRequests(t *testing.T) {
	unread, read := unreadAndRead()
	_, tm := openReading(t, unread, read)
	waitFor(t, tm, "Reading pull requests")
	// The read still goes; the cleanup ends it.
	out := screen(t, tm)
	if strings.Contains(out, "d done") || strings.Contains(out, "merged") {
		t.Errorf("offers what it has not read:\n%s", out)
	}
	golden(t, out)
}

// Plan bfc-pn5b AC-10: while they are read again, the last known state
// stays on screen and d stays available.
func TestTheDetailKeepsThePullRequestsWhileItReadsThemAgain(t *testing.T) {
	_, read := unreadAndRead()
	old := read
	old.PullRequestsStale = true
	r, tm := openReading(t, old, read)
	waitFor(t, tm, "#12 merged")
	waitFor(t, tm, "d done")
	send(tm, "d")
	waitFor(t, tm, "pull requests #12 merged? (enter: done, esc: cancel)")
	if n := r.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
	if out := screen(t, tm); strings.Contains(out, "Reading pull requests") {
		t.Errorf("says it reads again:\n%s", out)
	}
}

// A read that fails is named and not repeated at once.
func TestTheDetailNamesAFailedReadOfThePullRequests(t *testing.T) {
	unread, read := unreadAndRead()
	r, tm := openReading(t, unread, read)
	r.err = errors.New("no plan bfc-5v7x")
	r.free()
	waitFor(t, tm, "pull requests: no plan bfc-5v7x")
	out := screen(t, tm)
	if strings.Contains(out, "Reading pull requests") {
		t.Errorf("still says it reads:\n%s", out)
	}
	if n := r.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
}
