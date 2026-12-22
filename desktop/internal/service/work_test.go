package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// workWatch is a service that watches the work of a repository of the fake
// bfc, with the results it reports.
func workWatch(t *testing.T, answer string) (s *Service, repo string, got chan Work) {
	t.Helper()
	repo = t.TempDir()
	writeFile(t, repo, "work.json", answer)
	writeFile(t, repo, "sync.json", "pull     up to date with origin\n")
	s = newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	s.work.interval = 50 * time.Millisecond
	got = make(chan Work, 100)
	SetWorkEmitter(s, func(w Work) { got <- w })
	t.Cleanup(func() { closeRepository(s) })
	return s, repo, got
}

// closeRepository ends the loops of the open repository and waits for the
// read that runs, so that its directory can be removed.
func closeRepository(s *Service) {
	s.sync.mu.Lock()
	if s.sync.stop != nil {
		close(s.sync.stop)
		s.sync.stop, s.sync.dir = nil, ""
	}
	s.sync.mu.Unlock()
	s.work.mu.Lock()
	defer s.work.mu.Unlock()
	s.sync.running.Lock()
	defer s.sync.running.Unlock()
}

// replaceFile writes a file that the fake bfc of the loop may read at any
// moment, so that no call sees half of it. Windows refuses to replace a file
// that is being read, hence the tries.
func replaceFile(t *testing.T, dir, name, data string) {
	t.Helper()
	writeFile(t, dir, name+".new", data)
	var err error
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if err = os.Rename(filepath.Join(dir, name+".new"), filepath.Join(dir, name)); err == nil {
			return
		}
	}
	t.Fatal(err)
}

// workCalls counts the calls of bfc work in both forms.
func workCalls(t *testing.T, repo string) (local, full int) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, "calls.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(l) {
		case "work|--json|--local":
			local++
		case "work|--json":
			full++
		}
	}
	return local, full
}

// waitLocal waits for n more reads of the clone.
func waitLocal(t *testing.T, repo string, n int) {
	t.Helper()
	from, _ := workCalls(t, repo)
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if now, _ := workCalls(t, repo); now >= from+n {
			return
		}
	}
	t.Fatalf("the loop did not read the clone %d times", n)
}

func waitWork(t *testing.T, got chan Work) Work {
	t.Helper()
	select {
	case w := <-got:
		return w
	case <-time.After(20 * time.Second):
		t.Fatal("no work was reported")
		return Work{}
	}
}

// AC-10, AC-11: the loop reads only the clone while nothing changes, and
// reports the full answer once when it did.
func TestTheLoopReportsTheWorkOnlyWhenItChanged(t *testing.T) {
	t.Parallel()
	s, repo, got := workWatch(t, workOneTask)
	first, err := s.Work(repo)
	if err != nil {
		t.Fatal(err)
	}
	s.OpenRepository(repo)
	waitLocal(t, repo, 4)
	if _, full := workCalls(t, repo); full != 1 || len(got) != 0 {
		t.Errorf("nothing changed, but bfc work ran %d times in full and %d results were reported", full, len(got))
	}

	replaceFile(t, repo, "work.json", strings.ReplaceAll(workOneTask, `"stopped"`, `"working"`))
	w := waitWork(t, got)
	if w.Repository != repo || w.Seq <= first.Seq || w.Plans[0].Phase.Name != "working" {
		t.Errorf("reported %+v", w)
	}
	waitLocal(t, repo, 4)
	if _, full := workCalls(t, repo); full != 2 || len(got) != 0 {
		t.Errorf("after one change bfc work ran %d times in full, and %d more results were reported", full, len(got))
	}
}

// AC-11: without the focus, and after another repository opened, the loop
// runs no bfc.
func TestTheLoopRestsWithoutTheFocusOrTheRepository(t *testing.T) {
	t.Parallel()
	s, repo, _ := workWatch(t, workOneTask)
	s.SetFocused(false)
	s.OpenRepository(repo)
	time.Sleep(500 * time.Millisecond)
	if local, full := workCalls(t, repo); local != 0 || full != 0 {
		t.Errorf("unfocused: bfc work ran %d times with --local and %d in full", local, full)
	}
	s.SetFocused(true)
	waitLocal(t, repo, 2)

	other := t.TempDir()
	writeFile(t, other, "work.json", workOneTask)
	writeFile(t, other, "sync.json", "pull     up to date with origin\n")
	s.OpenRepository(other)
	waitLocal(t, other, 1) // the read of the first repository has ended
	before, _ := workCalls(t, repo)
	waitLocal(t, other, 4)
	if after, _ := workCalls(t, repo); after != before {
		t.Errorf("the loop still reads the repository that was closed: %d, then %d", before, after)
	}
}

// AC-11: while a plan waits for its merge the full form runs too, at most
// once per MergeInterval; without one it does not.
func TestTheLoopAsksForTheMerge(t *testing.T) {
	t.Parallel()
	if MergeInterval != time.Minute || WorkInterval != 5*time.Second {
		t.Errorf("intervals %s and %s", WorkInterval, MergeInterval)
	}
	merging := strings.ReplaceAll(workOneTask, `"stopped"`, `"merge"`)
	s, repo, got := workWatch(t, merging)
	s.work.mergeInterval = time.Hour
	if _, err := s.Work(repo); err != nil {
		t.Fatal(err)
	}
	s.OpenRepository(repo)
	waitLocal(t, repo, 4)
	if _, full := workCalls(t, repo); full != 1 {
		t.Errorf("before the interval bfc work ran %d times in full", full)
	}

	// The merge changes only what GitHub says.
	replaceFile(t, repo, "work_--json.json", strings.ReplaceAll(workOneTask, `"stopped"`, `"merged"`))
	s.work.mu.Lock()
	s.work.full = time.Now().Add(-2 * time.Hour)
	s.work.mu.Unlock()
	if w := waitWork(t, got); w.Plans[0].Phase.Name != "merged" {
		t.Errorf("reported %+v", w.Plans[0].Phase)
	}
	s.work.mu.Lock()
	s.work.full = time.Now().Add(-2 * time.Hour)
	s.work.mu.Unlock()
	waitLocal(t, repo, 4)
	if _, full := workCalls(t, repo); full != 2 {
		t.Errorf("merged, but bfc work ran %d times in full", full)
	}
}

// A failure reports nothing and is tried again.
func TestTheLoopTriesAgainAfterAFailure(t *testing.T) {
	t.Parallel()
	s, repo, got := workWatch(t, workOneTask)
	writeFile(t, repo, "work_--json.err", "Error: boom\n")
	if _, err := s.Work(repo); err == nil {
		t.Fatal("no error")
	}
	s.OpenRepository(repo)
	waitLocal(t, repo, 2)
	if len(got) != 0 {
		t.Errorf("a failure was reported: %+v", <-got)
	}
	if err := os.Remove(filepath.Join(repo, "work_--json.err")); err != nil {
		t.Fatal(err)
	}
	if w := waitWork(t, got); len(w.Plans) != 2 {
		t.Errorf("reported %+v", w)
	}
}

// AC-10 with the real bfc: a write of another process in the clone is
// reported within 10 seconds, at the interval of the app.
func TestTheLoopSeesAnotherProcessWrite(t *testing.T) {
	t.Parallel()
	ana, _, short := twoClones(t)
	ana.s.work.interval = WorkInterval
	ana.s.sync.interval = time.Hour
	got := make(chan Work, 10)
	SetWorkEmitter(ana.s, func(w Work) { got <- w })
	t.Cleanup(func() { closeRepository(ana.s) })
	if _, err := ana.s.Work(ana.dir); err != nil {
		t.Fatal(err)
	}
	ana.s.OpenRepository(ana.dir)
	ana.bfc("", "submit", short)
	written := time.Now()
	w := waitWork(t, got)
	if took := time.Since(written); took > 10*time.Second {
		t.Errorf("reported after %s", took)
	}
	if w.Plans[0].State != "in-review" {
		t.Errorf("reported %+v", w.Plans[0])
	}
}
