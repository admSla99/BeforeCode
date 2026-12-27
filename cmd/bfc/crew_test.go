package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #322, plan bfc-hpc6: bfc crew.

func crewOf(t *testing.T, dir string) []crewmateJSON {
	t.Helper()
	var got crewJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "crew", "status", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	return append(got.Crewmates, got.Queued.Crewmates...)
}

func oneCrewmate(t *testing.T, dir string) crewmateJSON {
	t.Helper()
	got := crewOf(t, dir)
	if len(got) != 1 {
		t.Fatalf("crewmates = %+v, want one", got)
	}
	return got[0]
}

func crewLogOf(t *testing.T, dir, id string, args ...string) crewLogJSON {
	t.Helper()
	var got crewLogJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, append([]string{"crew", "log", id, "--json"}, args...)...)), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func textsOf(l crewLogJSON) []string {
	out := []string{}
	for _, e := range l.Entries {
		out = append(out, e.Text)
	}
	return out
}

// crewLog appends events to the log of a Task as the runner does.
func crewLog(t *testing.T, dir, short, task string, events ...agent.Event) string {
	t.Helper()
	d := runDirIn(t, dir)
	if err := os.MkdirAll(d.plan(short), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(d.taskLog(short, task), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		writeLogLine(f, e)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

func appendRaw(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, werr := f.WriteString(text)
	if err := errors.Join(werr, f.Close()); err != nil {
		t.Fatal(err)
	}
}

// workingCrewmate is Ada's plan with T-1 held by a live runner of the clone,
// with a session that said one line.
func workingCrewmate(t *testing.T) (dir, short string, id ulid.ULID, log string) {
	t.Helper()
	dir, short, id = claimedPlan(t)
	d := runDirIn(t, dir)
	if err := d.writeRecord(short, "T-1", taskRecord{Event: claimEvents(t, dir, id)[0].ID.String(), Model: "opus"}); err != nil {
		t.Fatal(err)
	}
	liveRunner(t, dir)
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	return dir, short, id, crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Reading."})
}

// AC-1: a runner at work on two Tasks has two crewmates; a Claim made in
// another clone is none.
func TestCrewStatusListsTheTasksOfTheRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none", 1)
	writeRef(t, dir, "independent Tasks", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	commit(t, dir)
	elsewhere, _ := approvedTwoTasks(t, dir, "Refunds")
	mustBfc(t, dir, "claim", elsewhere, "T-1")
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [opus]\n")
	setEnv(t, "FAKECLAUDE_HANG", "1")
	ctx, cancel := parallelRunContext(t)
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Errorf("runner cleanup: %v", err)
			}
		case <-time.After(20 * time.Second):
			t.Error("runner cleanup timed out")
		}
	})
	waitSession(t, dir, short, "T-1")
	waitSession(t, dir, short, "T-2")

	got := crewOf(t, dir)

	if len(got) != 2 {
		t.Fatalf("crewmates = %+v, want T-1 and T-2 of %s", got, short)
	}
	for i, task := range []string{"T-1", "T-2"} {
		c := got[i]
		if c.ID != short+"/"+task || c.Plan != id.String() || c.ShortID != short || c.Title != "Payments" || c.Task != task || c.State != crewWorking {
			t.Errorf("crewmate %d = %+v", i, c)
		}
		if c.Text == "" || c.Model == nil || *c.Model != "opus" || c.Start == nil || c.LastActivity == nil || c.LastEntry == nil {
			t.Errorf("%s lacks its text, model, start, last activity or last entry: %+v", c.ID, c)
		}
		if c.End != nil || c.LastReport != nil || c.Quiet {
			t.Errorf("%s has an end, a report or the quiet mark: %+v", c.ID, c)
		}
	}
	text := mustBfc(t, dir, "crew", "status")
	if !strings.Contains(text, short+"/T-1") || !strings.Contains(text, "working") || strings.Contains(text, elsewhere) {
		t.Errorf("text:\n%s", text)
	}
}

// AC-2: the Claim of a runner that died is interrupted, also while another
// runner works a different plan.
func TestCrewStatusOfADeadRunner(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	d := runDirIn(t, dir)
	if err := d.writeRecord(short, "T-1", taskRecord{Event: claimEvents(t, dir, id)[0].ID.String()}); err != nil {
		t.Fatal(err)
	}
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now().Add(-time.Minute)})

	if c := oneCrewmate(t, dir); c.State != crewInterrupted || c.LastActivity != nil || c.LastEntry != nil || c.Model != nil || c.Start == nil || c.End != nil {
		t.Errorf("without a runner: %+v", c)
	}
	liveRunner(t, dir)
	if c := oneCrewmate(t, dir); c.State != crewInterrupted {
		t.Errorf("with a runner that did not take the plan up: %+v", c)
	}
}

// AC-2: Paused, Blocked and completed, each with the first line of the
// latest Handoff; a new Claim made elsewhere ends the crewmate.
func TestCrewStatusAfterTheSession(t *testing.T) {
	t.Parallel()
	t.Run("paused, completed", func(t *testing.T) {
		t.Parallel()
		dir, short, _ := claimedPlan(t)
		crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Reading."})
		mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped halfway.\n\n## Left\nmuch")
		c := oneCrewmate(t, dir)
		if c.State != crewPaused || c.LastReport == nil || *c.LastReport != "Stopped halfway." || c.Start == nil || c.End == nil {
			t.Errorf("paused: %+v", c)
		}
		mustBfc(t, dir, "claim", short, "T-1")
		if got := crewOf(t, dir); len(got) != 0 {
			t.Errorf("claimed by hand: %+v", got)
		}
		mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Added the client.")
		if c = oneCrewmate(t, dir); c.State != crewCompleted || *c.LastReport != "Added the client." || c.End == nil {
			t.Errorf("completed: %+v", c)
		}
	})
	t.Run("blocked", func(t *testing.T) {
		t.Parallel()
		dir, short, _, _ := pausedOnQuestion(t)
		crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Which format?"})
		if c := oneCrewmate(t, dir); c.State != crewBlocked || c.LastReport == nil || *c.LastReport != "Stopped." {
			t.Errorf("blocked: %+v", c)
		}
	})
}

// AC-3: 20 minutes without a line is quiet, 19 are not, and a new line ends
// the mark. The log stays open as the runner keeps it, with a change time that
// Windows did not bring up to date.
func TestCrewStatusMarksAQuietCrewmate(t *testing.T) {
	t.Parallel()
	dir, short, _, log := workingCrewmate(t)
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(log, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	began := time.Now()
	say := func(at time.Time, text string) {
		t.Helper()
		data, _ := json.Marshal(logLine{At: &at, Kind: agent.Text, Text: text})
		if _, err := f.Write(append(data, '\n')); err != nil {
			t.Fatal(err)
		}
		old := began.Add(-time.Hour)
		if err := os.Chtimes(log, old, old); err != nil {
			t.Fatal(err)
		}
	}
	look := func(at time.Time) crewmateJSON {
		t.Helper()
		crew, err := gatherCrew(inPlace(t, dir), s, at)
		if err != nil || len(crew) != 1 || crew[0].State != crewWorking {
			t.Fatalf("crew = %+v, %v", crew, err)
		}
		return crew[0]
	}
	said := began.Add(5 * time.Minute)
	say(said, "Reading.")
	if c := look(said.Add(19 * time.Minute)); c.Quiet || !c.LastActivity.Equal(said.UTC().Truncate(time.Second)) {
		t.Errorf("after 19 minutes: %+v, want no mark and the time of the line", c)
	}
	if c := look(said.Add(20 * time.Minute)); !c.Quiet {
		t.Errorf("after 20 minutes: %+v", c)
	}
	say(said.Add(21*time.Minute), "Back.")
	if c := look(said.Add(22 * time.Minute)); c.Quiet {
		t.Errorf("after a new line: %+v", c)
	}

	// A log of an earlier session does not mark one that just began, nor one
	// that a new run of the plan continues.
	if err := os.Truncate(log, 0); err != nil {
		t.Fatal(err)
	}
	say(began.Add(-time.Hour), "Before.")
	d := runDirIn(t, dir)
	rec, _, err := d.readLock(staleAfter)
	if err != nil {
		t.Fatal(err)
	}
	rec.Started = began.Add(-2 * time.Hour) // the run is older than the Claim
	lock, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, d.lock(), string(lock))
	runState(t, dir, planState{ShortID: short, State: runRunning, At: began.Add(-time.Hour)})
	if c := look(began.Add(time.Minute)); c.Quiet {
		t.Errorf("just claimed: %+v", c)
	}
	runState(t, dir, planState{ShortID: short, State: runRunning, At: began.Add(time.Hour)})
	if c := look(began.Add(time.Hour + time.Minute)); c.Quiet {
		t.Errorf("just continued: %+v", c)
	}
	if c := look(began.Add(time.Hour + 21*time.Minute)); !c.Quiet {
		t.Errorf("continued and said nothing: %+v", c)
	}
}

// The last entry is what the agent did last, not a note of bfc, with a long
// input cut: bfc crew status runs every few seconds.
func TestCrewStatusShowsTheLastEntry(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := workingCrewmate(t)
	input, _ := json.Marshal(map[string]any{"file_path": "a.go", "content": strings.Repeat("é", 5000)})
	crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.ToolUse, Tool: "Write", Input: input}, agent.Event{Kind: "bfc", Text: "a note"})

	e := oneCrewmate(t, dir).LastEntry

	if e == nil || e.Tool != "Write" || e.At == nil || !strings.Contains(string(e.Input), `"a.go"`) || len(e.Input) > 1000 {
		t.Errorf("last entry = %+v", e)
	}
}

// AC-4: each call goes on where the last one stopped, and a line that is
// half written is left for the next one.
func TestCrewLogFollowsTheSession(t *testing.T) {
	t.Parallel()
	dir, short, _, log := workingCrewmate(t)
	appendRaw(t, log, "no JSON\n"+`{"kind":"text","text":"Old line"}`+"\n"+`{"kind":"text","text":"half`)

	first := crewLogOf(t, dir, short+"/T-1")
	if got := textsOf(first); !slices.Equal(got, []string{"Reading.", "Old line"}) {
		t.Fatalf("first = %q", got)
	}
	if first.ID != short+"/T-1" || first.Entries[0].At == nil || first.Entries[1].At != nil {
		t.Errorf("first = %+v, want a time only for the new line", first)
	}
	next := func(l crewLogJSON) crewLogJSON {
		return crewLogOf(t, dir, short+"/T-1", "--after", jsonNumber(t, l.Next))
	}
	again := next(first)
	if len(again.Entries) != 0 || again.Next != first.Next {
		t.Errorf("nothing new: %+v", again)
	}
	appendRaw(t, log, ` done"}`+"\n")
	crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Last"})
	second := next(again)
	if got := textsOf(second); !slices.Equal(got, []string{"half done", "Last"}) {
		t.Errorf("second = %q", got)
	}
	if third := next(second); len(third.Entries) != 0 {
		t.Errorf("third = %+v", third)
	}
	beyond := crewLogOf(t, dir, short+"/T-1", "--after", "99999999")
	if len(beyond.Entries) != 4 || beyond.Next != second.Next {
		t.Errorf("beyond the end: %+v", beyond)
	}
	if text := mustBfc(t, dir, "crew", "log", short+"/T-1"); !strings.Contains(text, "half done") {
		t.Errorf("text:\n%s", text)
	}
}

func jsonNumber(t *testing.T, n int64) string {
	t.Helper()
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// AC-4: a long session starts at its last 256 KiB, at a whole line.
func TestCrewLogStartsAtTheTail(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "T-1.log")
	row := `{"kind":"text","text":"` + strings.Repeat("x", 1000) + `"}` + "\n"
	last := `{"kind":"text","text":"end"}` + "\n"
	writeFile(t, path, strings.Repeat(row, 400)+last)

	entries, next, err := readRunLog(path, -1)

	size := int64(len(row)*400 + len(last))
	if err != nil || next != size || len(entries) != (runTailBytes-len(last))/len(row)+1 || entries[len(entries)-1].Text != "end" {
		t.Fatalf("%d entries, next %d of %d, %v", len(entries), next, size, err)
	}
	// A tail that starts exactly at a line keeps that line.
	whole := `{"kind":"text","text":"` + strings.Repeat("y", runTailBytes-len(last)-len(`{"kind":"text","text":""}`)-1) + `"}` + "\n"
	writeFile(t, path, row+whole+last)
	if entries, _, err = readRunLog(path, -1); err != nil || len(entries) != 2 {
		t.Fatalf("%d entries, %v", len(entries), err)
	}
	if entries, _, err = readRunLog(path, 0); err != nil || len(entries) != 3 {
		t.Fatalf("from the start: %d entries, %v", len(entries), err)
	}
}

// AC-4, AC-9: an unknown crewmate, one whose log is gone and an ID that is
// no crewmate's are errors that name bfc crew status.
func TestCrewLogOfAnUnknownCrewmate(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	for _, id := range []string{short + "/T-1", short + "/T-9", "bfc-zzzz/T-1", short, "../../config"} {
		if out, err := bfcIn(t, dir, "crew", "log", id, "--json"); err == nil || !strings.Contains(err.Error(), "bfc crew status") {
			t.Errorf("bfc crew log %s: %v\n%s", id, err, out)
		}
	}
}

// AC-5: both commands leave every file of the clone and the Plans ref as
// they are, and start no gh, also when every Task is completed.
func TestCrewWritesNothing(t *testing.T) {
	t.Parallel()
	dir, short, _ := completedPlan(t)
	crewLog(t, dir, short, "T-1", agent.Event{Kind: agent.Text, Text: "Reading."})
	gh := useFakeGh(t)
	mustBfc(t, dir, "list") // the disposable cache of the plans exists
	state := func() map[string]string {
		out := map[string]string{}
		err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			info, err := e.Info()
			out[p] = info.ModTime().String() + jsonNumber(t, info.Size())
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := state()

	mustBfc(t, dir, "crew", "status", "--json")
	mustBfc(t, dir, "crew", "log", short+"/T-1", "--json")

	after := state()
	for p, s := range after {
		if before[p] != s {
			t.Errorf("%s changed", p)
		}
	}
	if len(after) != len(before) {
		t.Errorf("%d files, before %d", len(after), len(before))
	}
	if got := ghCalls(t, gh); got != "" {
		t.Errorf("gh ran:\n%s", got)
	}
}

// Without a runner there is no crewmate, and the list is not null.
func TestCrewStatusWithoutCrewmates(t *testing.T) {
	t.Parallel()
	dir, _, _ := claimedPlan(t)
	if got := crewOf(t, dir); got == nil || len(got) != 0 {
		t.Errorf("crewmates = %#v", got)
	}
	if out := mustBfc(t, dir, "crew", "status"); !strings.Contains(out, "No crewmates") {
		t.Errorf("text: %s", out)
	}
}
