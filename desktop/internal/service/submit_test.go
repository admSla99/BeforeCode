package service

import (
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// AC-1 of bfc-hctm: Submit runs bfc submit --json, returns the plan in
// review and starts a sync.
func TestSubmitRunsBfcSubmit(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "submit.json", `{"short_id":"bfc-1aaa","state":"in-review","approvals":0,"required_approvals":0,"approvers":[]}`)
	writeFile(t, repo, "sync.json", "")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	syncs := countSyncs(s)
	g, err := s.Submit(repo, "bfc-1aaa")
	if err != nil || g.ShortID != "bfc-1aaa" || g.State != "in-review" || g.RequiredApprovals != 0 {
		t.Fatalf("submit: %+v, %v", g, err)
	}
	syncs.wait(t, 1)
	if got := strings.Join(calls(t, repo), " "); got != "submit|bfc-1aaa|--json" {
		t.Errorf("calls %q", got)
	}
}

// AC-2 of bfc-hctm: bfc's refusal, with the problems it lists, is the
// error.
func TestSubmitRefusal(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "submit.err", "Error: bfc-1aaa cannot be submitted; fix plan.md with bfc edit bfc-1aaa:\n  plan.md missing section \"## Approach\"\n")
	_, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Submit(repo, "bfc-1aaa")
	if err == nil || !strings.Contains(err.Error(), `missing section "## Approach"`) {
		t.Errorf("refusal: %v", err)
	}
}
