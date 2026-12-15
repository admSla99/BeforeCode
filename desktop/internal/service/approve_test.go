package service

import (
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// AC-1, AC-3: Approve runs bfc approve with -m only for a note.
func TestApproveRunsBfcApprove(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "approve.json", `{"short_id":"bfc-1aaa","state":"approved","approvals":1,"required_approvals":1,"approvers":["ben@example.com"]}`)
	writeFile(t, repo, "sync.json", "")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	syncs := countSyncs(s)
	a, err := s.Approve(repo, "bfc-1aaa", "Looks good.")
	if err != nil || a.State != "approved" || a.Approvals != 1 || a.Approvers[0] != "ben@example.com" {
		t.Fatalf("approve: %+v, %v", a, err)
	}
	if _, err := s.Approve(repo, "bfc-1aaa", ""); err != nil {
		t.Fatal(err)
	}
	syncs.wait(t, 2)
	want := "approve|bfc-1aaa|-m|Looks good.|--json approve|bfc-1aaa|--json"
	if got := strings.Join(calls(t, repo), " "); got != want {
		t.Errorf("calls %q", got)
	}
}

// AC-6: bfc's refusal is the error.
func TestApproveRefusal(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	writeFile(t, repo, "approve.err", "Error: bfc-1aaa has 1 open Question\n")
	if _, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Approve(repo, "bfc-1aaa", "ok"); err == nil || err.Error() != "bfc-1aaa has 1 open Question" {
		t.Errorf("refusal: %v", err)
	}
}
