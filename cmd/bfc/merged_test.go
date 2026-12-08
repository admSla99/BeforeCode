package main

import (
	"context"
	"slices"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Plan bfc-1qqj AC-3, AC-4: writeDone writes the merged pull requests on
// the done Event, and the plan read back carries them; without them the
// done is an ordinary one.
func TestWriteDoneNamesTheMergedPullRequests(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	after, err := writeDone(context.Background(), s, short, "", false, []int{12, 14})
	if err != nil {
		t.Fatal(err)
	}
	if after.Status.State != core.StateDone || !slices.Equal(after.Status.MergedPRs, []int{12, 14}) {
		t.Errorf("plan after = %+v", after.Status)
	}
	if e := last(t, dir, id); e.Type != core.Done || e.SkipCheck || e.Message != "" || !slices.Equal(e.MergedPRs, []int{12, 14}) {
		t.Errorf("event = %+v", e)
	}

	dir, short, id = claimedPlan(t)
	mustBfc(t, dir, "done", short, "--yes")
	if e := last(t, dir, id); e.Type != core.Done || e.MergedPRs != nil {
		t.Errorf("bfc done wrote %+v", e)
	}
}
