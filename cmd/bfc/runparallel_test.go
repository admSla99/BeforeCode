package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/room"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #223: two independent sessions overlap; a dependent sees both merged files.
func TestRunParallelTasks(t *testing.T) {
	t.Parallel()
	dir, _, _ := twoClones(t)
	commit(t, dir)
	short, id := approvedTwoTasks(t, dir, "Payments")
	record := filepath.Join(t.TempDir(), "sessions")
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), "version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Wire the flag.\n  after: none\n- T-3: Combine.\n  after: T-1, T-2", 1)
	writeRef(t, dir, "independent Tasks", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	started := make(chan string, 3)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- strings.TrimPrefix(r.URL.Path, "/")
		select {
		case <-release:
			if _, err := fmt.Fprintln(w, "continue"); err != nil {
				t.Errorf("release session: %v", err)
			}
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(server.Close)
	ctx, cancel := parallelRunContext(t)
	defer cancel()
	finished := false
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "You review the change"*) echo "fixture=`+filepath.ToSlash(claudeFixture("review-pass.jsonl"))+`"; exit 0;; esac; n=$(basename "$PWD"); if [ "$n" = T-3 ]; then test -f T-1.txt && test -f T-2.txt || exit 1; fi; `+sessionScript(t, record))
	setEnv(t, "FAKECLAUDE_WAIT_URL", server.URL)
	done := goRunner(ctx, t, dir, short)
	t.Cleanup(func() {
		cancel()
		if !finished {
			select {
			case err := <-done:
				if err != nil && !errors.Is(err, context.Canceled) {
					t.Errorf("runner cleanup: %v", err)
				}
			case <-time.After(20 * time.Second):
			}
		}
	})
	first := map[string]bool{}
	for range 2 {
		select {
		case task := <-started:
			first[task] = true
		case <-ctx.Done():
			close(release)
			t.Fatal("two independent sessions did not overlap")
		}
	}
	if !first["T-1"] || !first["T-2"] {
		close(release)
		t.Fatalf("first sessions = %v", first)
	}
	close(release)
	select {
	case err := <-done:
		finished = true
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("runner did not finish")
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted || got["T-3"] != core.TaskCompleted {
		t.Fatalf("states = %v", got)
	}
	for _, task := range []string{"T-1", "T-2", "T-3"} {
		if got := gitIn(t, dir, "show", short+"-payments:"+task+".txt"); got != "run" {
			t.Errorf("%s = %q", task, got)
		}
		if got := claimsOf(t, dir, id)[task]; got != 1 {
			t.Errorf("%s has %d Claims", task, got)
		}
	}
	t.Log("T-1 and T-2 overlapped; T-3 saw both merged files; all three completed with one Claim each")
}

// Issue #223: a conflicting Task does not stop unrelated work.
func TestRunParallelConflictIsolated(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	plan := short + "-payments"
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,", "- T-2: Wire the flag,\n  after: none", 1)
	writeRef(t, dir, "independent Task", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	var wt worktreeJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "worktree", "add", short, "T-1", "--json")), &wt); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(wt.Path, "shared.txt"), "task\n")
	gitIn(t, wt.Path, "add", "shared.txt")
	gitIn(t, wt.Path, "commit", "-qm", "task")
	// Move the plan before sessions start, so the fixture cannot overwrite a concurrent merge.
	index := filepath.Join(t.TempDir(), "index")
	writeFile(t, filepath.Join(dir, "shared.txt"), "other\n")
	c := exec.Command("sh", "-c", `git read-tree `+plan+`; b=$(git hash-object -w shared.txt); git update-index --add --cacheinfo 100644,$b,shared.txt; tree=$(git write-tree); c=$(git commit-tree $tree -p `+plan+` -m other); git update-ref refs/heads/`+plan+` $c`)
	c.Dir = dir
	c.Env = append(os.Environ(), append(envOf(t), "GIT_INDEX_FILE="+index)...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("conflicting plan commit: %v\n%s", err, out)
	}
	if err := os.Remove(filepath.Join(dir, "shared.txt")); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(t, record))
	out, err := bfcIn(t, dir, "run", short)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	states := taskStates(t, dir, id)
	if states["T-1"] != core.TaskPaused || states["T-2"] != core.TaskCompleted {
		t.Fatalf("states = %v\n%s", states, out)
	}
	hs, err := readHandoffs(inPlace(t, dir), func() *store.Store {
		s, e := store.Open(dir, envOf(t)...)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}(), id)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range hs {
		if h.Task == "T-1" && !h.Done && strings.Contains(h.Note, "shared.txt") {
			found = true
		}
	}
	if !found {
		t.Fatal("no conflicting-file Handoff for T-1")
	}
	if got := gitIn(t, dir, "show", plan+":T-2.txt"); got != "run" {
		t.Fatalf("unrelated work = %q", got)
	}
	t.Log("T-1 Paused with shared.txt Handoff; T-2 completed and merged")
}

// Issue #223 AC-2: an earlier Claim arriving during our Claim starts no session.
func TestRunLostClaimStartsNothing(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	injected := false
	out, err := bfcAfterWrite(t, dir, func() {
		if !injected {
			injected = true
			justBefore(t, dir, id, core.Event{Type: core.Claimed, Author: benP, Task: "T-1"})
		}
	}, "run", short)
	if got := sessionDirs(t, record); len(got) != 0 {
		t.Fatalf("lost Claim started sessions: %v", got)
	}
	if err == nil || !strings.Contains(err.Error(), "whose Claim came first") {
		t.Fatalf("run: %v\n%s", err, out)
	}

}

// bfc-8dfc AC-3: as many independent Tasks run at once as there is room for, also
// with run.parallel: 2, and the others start by themselves.
func TestTasksStartByRoom(t *testing.T) {
	t.Parallel()
	for _, limit := range []int{1, 3, 5} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			t.Parallel()
			dir, short, id, _, record := implementedRepo(t)
			doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,\n  behind the setting.", "- T-2: Separate.\n  after: none\n- T-3: Another.\n  after: none\n- T-4: Fourth.\n  after: none\n- T-5: Fifth.\n  after: none", 1)
			writeRef(t, dir, "independent Tasks", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
			as(t, dir, janaP)
			mustBfc(t, dir, "approve", short)
			as(t, dir, adaP)
			writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), fmt.Sprintf("version: 11\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '%s'\nrun:\n  parallel: 2\n", fakeClaude(t)))
			started := make(chan struct{}, 5)
			setRoom(t, func() (room.Reading, error) { return roomFor(limit) })
			var mu sync.Mutex
			active, peak := 0, 0
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				active++
				peak = max(peak, active)
				mu.Unlock()
				started <- struct{}{}
				select {
				case <-release:
				case <-r.Context().Done():
				}
				mu.Lock()
				active--
				mu.Unlock()
			}))
			defer server.Close()
			ctx, cancel := parallelRunContext(t)
			defer cancel()
			setEnv(t, "FAKECLAUDE_WAIT_URL", server.URL)
			setEnv(t, "FAKECLAUDE_EXEC", sessionScript(t, record))
			done := goRunner(ctx, t, dir, short)
			for range limit {
				select {
				case <-started:
				case <-ctx.Done():
					close(release)
					if err := <-done; err != nil {
						t.Logf("runner after timeout: %v", err)
					}
					t.Fatal("runner did not fill available session slots")
				}
			}
			if limit < 5 {
				// The others get a new reading, and still no room.
				d := runDirIn(t, dir)
				seen := time.Now()
				for l := d.readRoom(); l.Reading == nil || l.Reading.At.Before(seen); l = d.readRoom() {
					time.Sleep(20 * time.Millisecond)
				}
				if l := d.readRoom(); len(l.Working) != limit || len(l.Line) != 5-limit {
					t.Errorf("%d at work and %d in the line, want %d and %d", len(l.Working), len(l.Line), limit, 5-limit)
				}
			}
			close(release)
			select {
			case err := <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				if err := <-done; err != nil {
					t.Logf("runner after timeout: %v", err)
				}
				t.Fatal("runner did not finish")
			}
			if peak != limit {
				t.Fatalf("peak sessions = %d, want %d", peak, limit)
			}
			if len(sessionDirs(t, record)) != 5 {
				t.Fatal("not all independent Tasks ran")
			}
		})
	}
}

// Issue #223: independent child bfc processes may hand off concurrently in one clone.
func TestRunParallelSessionHandoffs(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,", "- T-2: Wire the flag,\n  after: none", 1)
	writeRef(t, dir, "independent Tasks", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	arrived := make(chan struct{}, 2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	ctx, cancel := parallelRunContext(t)
	defer cancel()
	setEnv(t, "FAKECLAUDE_WAIT_URL", server.URL)
	setEnv(t, "FAKECLAUDE_EXEC", `n=$(basename "$PWD"); `+sessionScript(t, record)+`; BFC_RUN= '`+filepath.ToSlash(bfcBinary(t))+`' handoff `+short+` "$n" --done --no-checks 'scripted implementation' -m 'Completed in parallel'`)
	done := goRunner(ctx, t, dir, short)
	for range 2 {
		select {
		case <-arrived:
		case <-ctx.Done():
			close(release)
			if err := <-done; err != nil {
				t.Logf("runner after timeout: %v", err)
			}
			t.Fatal("sessions did not overlap")
		}
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for _, task := range []string{"T-1", "T-2"} {
		if got := taskStates(t, dir, id)[task]; got != core.TaskCompleted {
			t.Fatalf("%s = %s", task, got)
		}
		if got := gitIn(t, dir, "show", short+"-payments:"+task+".txt"); got != "run" {
			t.Fatalf("%s = %q", task, got)
		}
	}
	t.Log("Two child bfc handoffs completed; both branch files merged")
}

// Issue #223 checks ordering rather than execution speed. Leave time to
// cancel sessions and report a failure before the package timeout panics.
func parallelRunContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Minute)
	if packageDeadline, ok := t.Deadline(); ok {
		deadline = packageDeadline.Add(-30 * time.Second)
	}
	return context.WithDeadline(context.Background(), deadline)
}
