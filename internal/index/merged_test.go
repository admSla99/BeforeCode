package index_test

import (
	"context"
	"crypto/rand"
	"slices"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Plan bfc-1qqj AC-5: the index keeps the merged pull requests of a done,
// so that bfc show and the TUI read them without gh.
func TestTheIndexKeepsTheMergedPullRequestsOfADone(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	id := newPlan(t, s, "Merged", "body\n")
	blob := "3b18e512dba79e4c8300dd08aeb37f8e728b8dad"
	jana := core.Person{Name: "Jana", Email: "jana@example.com"}
	entropy := ulid.Monotonic(rand.Reader, 0)
	at := time.Now().Add(time.Minute)
	files := map[string]string{core.PlanDir(id) + "/plan.md": "## Context\n"}
	for _, e := range []core.Event{
		{Type: core.Submitted, Author: ada, PlanBlob: blob, RequiredApprovals: 1},
		{Type: core.Approved, Author: jana, PlanBlob: blob},
		{Type: core.Claimed, Author: jana, Task: "T-1"},
		{Type: core.Done, Author: jana, PlanBlob: blob, MergedPRs: []int{12, 14}},
	} {
		at = at.Add(time.Second)
		e.Plan, e.At, e.ID = id, at, ulid.MustNew(ulid.Timestamp(at), entropy)
		files[core.PlanDir(id)+"/events/"+e.ID.String()+".yaml"] = string(core.EncodeEvent(e))
	}
	write(t, s, files)

	ix := openIndex(t, s)
	got := plans(t, ix)
	if len(got) != 1 || got[0].Status.State != core.StateDone || !slices.Equal(got[0].Status.MergedPRs, []int{12, 14}) {
		t.Fatalf("plans = %+v, want a done plan with merged pull requests 12, 14", got)
	}
	p, err := ix.Plan(context.Background(), id)
	if err != nil || !slices.Equal(p.Status.MergedPRs, []int{12, 14}) {
		t.Errorf("Plan = %+v, %v", p.Status, err)
	}
}
