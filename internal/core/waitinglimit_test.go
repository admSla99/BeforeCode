package core

import (
	"testing"
	"time"
)

// Plan bfc-8dfc AC-10: however much waits at the limit, it is one item that
// names the reset in local time when it is known.
func TestTheLimitIsOneItemThatWaits(t *testing.T) {
	t.Parallel()
	reset := time.Date(2026, 12, 27, 18, 30, 0, 0, time.Local).UTC()
	l := WaitingLimit{Reset: &reset, Waiting: []string{"bfc-1234/T-1", "crew-abcd"}, Command: "bfc crew resume"}
	if got, want := l.Text(), "The limit of the Claude subscription, which resets at 2026-12-27 18:30, keeps bfc-1234/T-1, crew-abcd waiting; bfc crew resume starts it."; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	l.Reset, l.Waiting = nil, []string{"a", "b", "c", "d", "e"}
	if got, want := l.Text(), "The limit of the Claude subscription keeps a, b, c and 2 more waiting; bfc crew resume starts it."; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if (Waiting{Limit: &l}).Empty() {
		t.Error("nothing waits with work at the limit")
	}
}
