package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// maxOpenGits is how many git processes opening a plan may start (plan
// bfc-pn5b): starting one is slow on Windows.
const maxOpenGits = 12

// tracedGits runs fn and returns the command lines of the git processes the
// test's environment started meanwhile, as git itself traces them, so that
// calls outside internal/store count too. `git version`, which a bfc process
// runs once and the test binary has cached, is added by hand.
func tracedGits(t *testing.T, fn func()) []string {
	t.Helper()
	trace := filepath.Join(t.TempDir(), "trace2")
	setEnv(t, "GIT_TRACE2_EVENT", trace)
	fn()
	setEnv(t, "GIT_TRACE2_EVENT", "0")
	f, err := os.Open(trace)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	starts := []string{"git version"}
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var e struct {
			Event string   `json:"event"`
			Argv  []string `json:"argv"`
		}
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		if e.Event == "start" {
			starts = append(starts, strings.Join(e.Argv, " "))
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return starts
}

// addPlanFiles writes n more Messages, events, Handoffs, checks and reviews
// to the plan.
func addPlanFiles(t *testing.T, dir string, plan ulid.ULID, n int) {
	t.Helper()
	blob := planBlob(t, dir, plan)
	at := time.Now()
	files := map[string][]byte{}
	for i := range n {
		id := func() ulid.ULID { return ulid.MustNew(ulid.Timestamp(at), rand.Reader) }
		m := id()
		files[core.MessagePath(plan, m)] = core.EncodeMessage(core.Message{ID: m, Author: adaP, At: at, Body: fmt.Sprintf("Message %d", i)})
		e := id()
		files[core.PlanDir(plan)+"/events/"+e.String()+".yaml"] = core.EncodeEvent(core.Event{ID: e, Plan: plan, Type: core.Claimed, Author: janaP, At: at, Task: "T-1"})
		h := id()
		files[core.HandoffPath(plan, h)] = core.EncodeHandoff(core.Handoff{ID: h, Author: adaP, At: at, Task: "T-1", Note: "A note"})
		c := id()
		files[core.CheckPath(plan, c)] = core.EncodeCheck(core.Check{ID: c, Plan: plan, Author: adaP, At: at, PR: 7, HeadSHA: prHead, BaseSHA: prHead, PlanBlob: blob, Criteria: []core.CriterionResult{{ID: "AC-1", Status: "met"}}, Summary: "Fine"})
		r := id()
		files[core.ReviewPath(plan, r)] = core.EncodeChangeReview(core.ChangeReview{ID: r, Author: adaP, At: at, Round: 1, Verdict: core.VerdictPass, Head: prHead, Base: prHead, PlanBlob: blob, Summary: "Good"})
	}
	writeRef(t, dir, "more files", files)
}

// countOpenGits opens a plan in-progress that has some files and then more,
// and fails when open starts more than maxOpenGits git processes, or more
// for more files.
func countOpenGits(t *testing.T, open func(t *testing.T, dir, short string)) {
	t.Helper()
	dir, short, id := claimedPlan(t)
	useFakeGh(t, openPR(short))
	var counts []int
	for _, n := range []int{3, 12} {
		addPlanFiles(t, dir, id, n)
		// The index is up to date, as after the plan list; bringing it up
		// to date after a change costs more, however large the plan.
		mustBfc(t, dir, "list")
		starts := tracedGits(t, func() { open(t, dir, short) })
		if len(starts) > maxOpenGits {
			t.Errorf("after %d more files of each kind: %d git processes, want at most %d:\n%s", n, len(starts), maxOpenGits, strings.Join(starts, "\n"))
		}
		counts = append(counts, len(starts))
	}
	if counts[1] > counts[0] {
		t.Errorf("git processes grow with the files of the plan: %d, then %d", counts[0], counts[1])
	}
}

// Plan bfc-pn5b AC-5: bfc show starts at most 12 git processes, however many
// files the plan has.
func TestShowStartsFewGitProcesses(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"show"}, {"show", "--json"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			countOpenGits(t, func(t *testing.T, dir, short string) {
				mustBfc(t, dir, append(args, short)...)
			})
		})
	}
}

// Plan bfc-pn5b AC-6: so does opening the plan in the TUI.
func TestTheTUIDetailStartsFewGitProcesses(t *testing.T) {
	t.Parallel()
	countOpenGits(t, func(t *testing.T, dir, short string) {
		d, err := tuiPlansIn(t, dir).Detail(context.Background(), short)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Messages) == 0 || len(d.Tasks) == 0 {
			t.Fatalf("detail = %+v", d)
		}
	})
}
