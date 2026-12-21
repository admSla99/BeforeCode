package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Issue #276 AC-1, AC-3 and AC-6: Inbox reads the CLI shape, in the chosen clone.
func TestInboxReadsCLI(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	data := `{"identity":{"name":"Ada","email":"ada@example.com"},"findings":[],"reviews":[{"plan":"01","short_id":"bfc-pn69","title":"Desktop Inbox"}],"questions":[],"merges":[],"work":{"yours":[],"ready":[{"plan":"01","short_id":"bfc-pn69","title":"Desktop Inbox","task":{"id":"T-1","text":"Add Inbox","state":"open"}}],"paused":[{"plan":"02","short_id":"bfc-2bbb","title":"Retries","task":{"id":"T-2","text":"Retry","state":"paused","holder":{"name":"Ben","email":"ben@example.com"},"agent":"claude-code"},"note":"Client ready."}],"alone":false}}`
	if err := os.WriteFile(filepath.Join(dir, "inbox_--json.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	got, err := s.Inbox(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Identity.Name != "Ada" || len(got.Reviews) != 1 || got.Reviews[0].ShortID != "bfc-pn69" || got.Findings == nil || len(got.Work.Ready) != 1 || got.Work.Ready[0].Task.ID != "T-1" || got.Work.Paused[0].Note != "Client ready." || got.Work.Paused[0].Task.Holder.Name != "Ben" || got.Work.Alone {
		t.Fatalf("Inbox: %+v", got)
	}
	calls, err := os.ReadFile(filepath.Join(dir, "calls.log"))
	if err != nil || string(calls) != "inbox|--json\n" {
		t.Fatalf("calls %q: %v", calls, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inbox_--json.err"), []byte("Error: no plans ref\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Inbox(dir); err == nil || err.Error() != "no plans ref" {
		t.Fatalf("error: %v", err)
	}
}

// Issue #276 AC-5 and AC-6: real CLI reads reflect another clone's write after sync.
func TestInboxInTwoClones(t *testing.T) {
	t.Parallel()
	ana, ben, short := twoClones(t)
	read := func(c *clone) InboxData {
		t.Helper()
		data, err := c.s.Inbox(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if got := read(ana); len(got.Questions) != 0 || got.Work.Yours == nil || got.Work.Ready == nil || got.Work.Paused == nil {
		t.Fatalf("initial Inbox: %+v", got)
	}
	q, err := ben.s.Ask(ben.dir, short, []string{"ana@example.com"}, "plan.md#AC-1", "Which cards fail?")
	if err != nil {
		t.Fatal(err)
	}
	if got := read(ana); len(got.Questions) != 0 {
		t.Fatalf("before sync: %+v", got)
	}
	// Ask starts a background sync; wait for this clone's push before pulling in the other.
	ben.sync()
	ana.sync()
	got := read(ana)
	if len(got.Questions) != 1 || got.Questions[0].ID != q.ID || got.Questions[0].ShortID != short || got.Questions[0].Body != "Which cards fail?" {
		t.Fatalf("after sync: %+v", got)
	}
	if _, err := ana.s.Reply(ana.dir, q.ID, nil, "Visa."); err != nil {
		t.Fatal(err)
	}
	if got := read(ana); len(got.Questions) != 0 {
		t.Fatalf("after reply: %+v", got)
	}
}
