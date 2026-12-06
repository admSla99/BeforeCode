package main

import (
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// bfc-zccm AC-5, AC-8: the TUI claims a Task with the code of bfc claim:
// the same claimed Event, and the same refusal when the Task is held.
func TestTUIAdapterClaimsLikeBfcClaim(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := approvedTwoTasks(t, dir, "Payments")

	if err := adapterIn(t, dir).Claim(t.Context(), short, "T-2"); err != nil {
		t.Fatal(err)
	}
	cl := claimEvents(t, dir, id)
	if len(cl) != 1 || cl[0].Task != "T-2" || cl[0].Author.Email != adaP.Email || cl[0].Agent != "" {
		t.Fatalf("claimed events = %+v", cl)
	}

	as(t, dir, benP)
	out, cliErr := bfcIn(t, dir, "claim", short, "T-2")
	err := adapterIn(t, dir).Claim(t.Context(), short, "T-2")
	if cliErr == nil || err == nil || !strings.Contains(out, err.Error()) || !strings.Contains(err.Error(), "held by ada@example.com") {
		t.Errorf("adapter: %v\nbfc claim: %v\n%s", err, cliErr, out)
	}
}

// bfc-zccm T-2, AC-3, AC-4: the Inbox gets the work of the current user
// with what waits on them: the plan where they hold a Claim, the open
// Tasks and the Paused ones with the first line of the latest Handoff.
func TestTUIAdapterInboxGivesTheWork(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Half done.\nMore detail.")
	mustBfc(t, dir, "claim", short, "T-2")
	as(t, dir, benP) // approvedTwoTasks approves as Jana and returns to Ada
	other, _ := approvedTwoTasks(t, dir, "Refunds")

	in, err := adapterIn(t, dir).Inbox(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	w := in.Work
	if len(w.Yours) != 1 || w.Yours[0].ShortID != short || w.Yours[0].Title != "Payments" || w.Yours[0].State != core.StateInProgress ||
		len(w.Yours[0].Now) != 1 || w.Yours[0].Now[0].ID != "T-2" || len(w.Yours[0].Next) != 0 {
		t.Errorf("yours = %+v", w.Yours)
	}
	if len(w.Ready) != 2 || w.Ready[0].ShortID != other || w.Ready[0].Task.ID != "T-1" || w.Ready[1].Task.ID != "T-2" {
		t.Errorf("ready = %+v", w.Ready)
	}
	if len(w.Paused) != 1 || w.Paused[0].ShortID != short || w.Paused[0].Task.ID != "T-1" || w.Paused[0].Note != "Half done." {
		t.Errorf("paused = %+v", w.Paused)
	}
	if w.Alone {
		t.Errorf("alone with Ben's plan")
	}
}
