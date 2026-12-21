package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/charmbracelet/x/ansi"
)

type retryTeam struct {
	*fakeTeam
	requested []string
}

func (f *retryTeam) RetryTask(_ context.Context, short, task string) error {
	f.requested = append(f.requested, short+"/"+task)
	return nil
}
func retryEvidence(t *testing.T, name, text string) {
	t.Helper()
	if dir := os.Getenv("BFC_RETRY_EVIDENCE"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// Issue #252 AC-1, AC-4: only the selected eligible Blocked Task offers R;
// a press sends exactly that Task to the runner, not its neighbours.
func TestStrongerRetryViews(t *testing.T) {
	t.Parallel()
	f := &retryTeam{fakeTeam: inProgressTeam()}
	data := InboxData{Waiting: core.Waiting{Blocked: []core.WaitingBlocked{
		{PlanRef: core.PlanRef{ShortID: "bfc-5v7x"}, Task: "T-3", Note: "Payment tests cannot finish."},
	}}, Retries: map[string]map[string]string{"bfc-5v7x": {"T-3": "opus"}}}
	m := NewInbox(f, testTheme)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Inbox)
	before := data
	before.Retries = nil
	next, _ = m.Update(inboxLoadedMsg{data: before})
	m = next.(Inbox)
	retryEvidence(t, "inbox-before", ansi.Strip(m.View().Content))
	next, _ = m.Update(inboxLoadedMsg{data: data})
	m = next.(Inbox)
	text := ansi.Strip(m.View().Content)
	if !strings.Contains(text, "R retry on opus") {
		t.Fatalf("retry help missing:\n%s", text)
	}
	retryEvidence(t, "inbox-after", text)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	if cmd == nil {
		t.Fatal("retry key did nothing")
	}
	msg := cmd().(taskRetriedMsg)
	if msg.err != nil || len(f.requested) != 1 || f.requested[0] != "bfc-5v7x/T-3" {
		t.Fatalf("request = %+v, %v", msg, f.requested)
	}
	next, _ = m.Update(inboxLoadedMsg{data: before})
	m = next.(Inbox)
	if strings.Contains(ansi.Strip(m.View().Content), "retry on") {
		t.Fatal("exhausted ladder offered retry")
	}
	d := NewPlanDetail(f, "bfc-5v7x", testTheme)
	next, _ = d.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	d = next.(PlanDetailScreen)
	detail := f.details["bfc-5v7x"]
	next, _ = d.Update(detailLoadedMsg{detail: detail})
	d = next.(PlanDetailScreen)
	d.doc, d.taskAt = DocTasks, 2
	d.refresh()
	retryEvidence(t, "tasks-before", ansi.Strip(d.View().Content))
	detail.Tasks[2].RetryModel = "opus"
	next, _ = d.Update(detailLoadedMsg{detail: detail})
	d = next.(PlanDetailScreen)
	text = ansi.Strip(d.View().Content)
	if !strings.Contains(text, "R retry on opus") {
		t.Fatalf("tasks help missing:\n%s", text)
	}
	retryEvidence(t, "tasks-after", text)
	_, cmd = d.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	if cmd == nil {
		t.Fatal("tasks retry did nothing")
	}
	msg = cmd().(taskRetriedMsg)
	if msg.err != nil || len(f.requested) != 2 || f.requested[1] != "bfc-5v7x/T-3" {
		t.Fatalf("requests = %v", f.requested)
	}
	detail.Tasks[2].RetryModel = ""
	next, _ = d.Update(detailLoadedMsg{detail: detail})
	d = next.(PlanDetailScreen)
	if strings.Contains(ansi.Strip(d.View().Content), "retry on") {
		t.Fatal("exhausted tasks ladder offered retry")
	}
}
