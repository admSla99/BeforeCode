package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// Issue #294, plan bfc-2rt2: the Tasks pane.

const workOneTask = `{"viewer":{"name":"Ada","email":"ada@example.com"},"plans":[{"id":"01","short_id":"bfc-1aaa","title":"Pay","state":"in-progress",
"author":{"name":"Ada","email":"ada@example.com"},"last_activity":"2026-12-22T10:00:00Z",
"phase":{"name":"stopped","message":"T-1 failed.","waits_on":[{"name":"Ada","email":"ada@example.com"}],"command":"bfc run bfc-1aaa --background"},
"tasks":[{"id":"T-1","text":"Add the client.","state":"paused","holder":{"name":"Ben","email":"ben@example.com"},"agent":"claude-code","since":"2026-12-22T09:00:00Z","waits_for":[]},
{"id":"T-2","text":"Wire it.","state":"open","since":null,"waits_for":["T-1"]}],
"steps":[{"step":"change-review","state":"blocked","round":4,"verdict":"blocking"},{"step":"pull-request","state":"open","number":7}]},
{"id":"02","short_id":"bfc-2bbb","title":"Idea","state":"draft","author":{"name":"Ada","email":"ada@example.com"},"last_activity":"","phase":null,"tasks":[],"steps":[]}]}`

// AC-8: Work decodes bfc work --json, and each answer is numbered after the
// one before it.
func TestWorkDecodesBfcWork(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "work_--json.json"), []byte(workOneTask), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	w, err := s.Work(repo)
	if err != nil {
		t.Fatal(err)
	}
	if w.Repository != repo || w.Viewer.Name != "Ada" || len(w.Plans) != 2 || w.Plans[1].Phase != nil || w.Plans[1].State != "draft" {
		t.Fatalf("work %+v", w)
	}
	p := w.Plans[0]
	if p.ShortID != "bfc-1aaa" || p.Phase.Name != "stopped" || p.Phase.Command != "bfc run bfc-1aaa --background" || p.Phase.WaitsOn[0].Email != "ada@example.com" {
		t.Errorf("plan %+v, phase %+v", p, p.Phase)
	}
	if one, two := p.Tasks[0], p.Tasks[1]; one.Holder.Name != "Ben" || *one.Since != "2026-12-22T09:00:00Z" || two.Holder != nil || two.Since != nil || two.WaitsFor[0] != "T-1" {
		t.Errorf("tasks %+v", p.Tasks)
	}
	if p.Steps[0] != (WorkStep{Step: "change-review", State: "blocked", Round: 4, Verdict: "blocking"}) || p.Steps[1].Number != 7 {
		t.Errorf("steps %+v", p.Steps)
	}
	again, err := s.Work(repo)
	if err != nil || again.Seq <= w.Seq {
		t.Errorf("seq %d after %d, %v", again.Seq, w.Seq, err)
	}
	if _, err := s.Work(t.TempDir()); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("a bfc without the command: %v", err)
	}
}

// AC-8 with the real bfc: a claimed Task and its plan's phase arrive.
func TestWorkOfARealClone(t *testing.T) {
	t.Parallel()
	ana, _, short := twoClones(t)
	w, err := ana.s.Work(ana.dir)
	if err != nil {
		t.Fatal(err)
	}
	if w.Viewer.Email != "ana@example.com" || len(w.Plans) != 1 || w.Plans[0].ShortID != short || w.Plans[0].State != "draft" || w.Plans[0].Phase != nil || len(w.Plans[0].Tasks) != 1 {
		t.Errorf("work %+v", w)
	}
}

// AC-9: the pane is open the first time and keeps the last choice, and the
// repository and the choice do not overwrite each other.
func TestTheTasksPaneChoiceIsKept(t *testing.T) {
	t.Parallel()
	settings := filepath.Join(t.TempDir(), "BeforeCode", "settings.json")
	dir := "C:/work/shop"
	start := func() *Service { return New(nil, settings, func() (string, error) { return dir, nil }) }
	s := start()
	if !s.TasksPaneOpen() {
		t.Error("the pane is hidden the first time")
	}
	if err := s.SetTasksPaneOpen(false); err != nil {
		t.Fatal(err)
	}
	if s = start(); s.TasksPaneOpen() {
		t.Error("open after a restart")
	}
	if _, err := s.ChooseRepository(); err != nil {
		t.Fatal(err)
	}
	if s = start(); s.TasksPaneOpen() || s.LastRepository() != dir {
		t.Errorf("after another repository: open %v, repository %q", s.TasksPaneOpen(), s.LastRepository())
	}
	if err := s.SetTasksPaneOpen(true); err != nil {
		t.Fatal(err)
	}
	if s = start(); !s.TasksPaneOpen() || s.LastRepository() != dir {
		t.Errorf("open again: open %v, repository %q", s.TasksPaneOpen(), s.LastRepository())
	}
}
