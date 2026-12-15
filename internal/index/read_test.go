package index_test

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// gitStarts counts the git processes recorded in a GIT_TRACE file.
func gitStarts(t *testing.T, trace string) int {
	t.Helper()
	data, err := os.ReadFile(trace)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return strings.Count(string(data), "trace: built-in: git ")
}

// writePlans writes n plans in one commit and returns their IDs in ULID
// order.
func writePlans(t *testing.T, s *store.Store, n int) []ulid.ULID {
	t.Helper()
	entropy := ulid.Monotonic(rand.Reader, 0)
	newID := func() ulid.ULID { return ulid.MustNew(ulid.Now(), entropy) }
	all := map[string][]byte{}
	var ids []ulid.ULID
	for i := range n {
		intent := []byte("---\ntitle: Plan " + string(rune('A'+i%26)) + "\nlabels: [many]\n---\n\nBody.\n")
		p, files, err := core.NewPlan(intent, ada, time.Now(), newID, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range files {
			all[k] = v
		}
		ids = append(ids, p.ID)
	}
	if _, err := s.Write(context.Background(), "plans", all); err != nil {
		t.Fatal(err)
	}
	return ids
}

// Plan bfc-qpjw AC-1, AC-4, AC-5: an update reads new plans with a fixed
// number of git starts, whatever their number, and after a change to one of
// many plans it reads only that one again.
func TestUpdateStartsAsManyGitProcessesForFewAndManyNewPlans(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	starts := map[int]int{}
	for _, n := range []int{3, 60} {
		s := newStore(t)
		ids := writePlans(t, s, n)
		trace := filepath.Join(t.TempDir(), "trace")
		traced, err := store.Open(s.Root(), "GIT_TRACE="+trace)
		if err != nil {
			t.Fatal(err)
		}
		ix := openIndex(t, traced)

		before := gitStarts(t, trace)
		u, err := ix.Update(ctx)
		if err != nil {
			t.Fatal(err)
		}
		starts[n] = gitStarts(t, trace) - before
		if len(u.Reread) != n || len(plans(t, ix)) != n {
			t.Fatalf("%d plans: reread %d, listed %d", n, len(u.Reread), len(plans(t, ix)))
		}

		if n == 60 {
			changed := ids[17]
			write(t, traced, map[string]string{core.PlanDir(changed) + "/plan.md": "## Context\n"})
			u, err := ix.Update(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(u.Reread, []ulid.ULID{changed}) {
				t.Errorf("after a change to one of 60 plans, reread %v, want only %s", u.Reread, changed)
			}
		}
	}
	if starts[3] != starts[60] {
		t.Errorf("an update of 3 new plans started %d git processes, of 60 new plans %d; want the same", starts[3], starts[60])
	}
}

// Plan bfc-qpjw AC-3: entries the index does not read, and files it cannot
// parse, give the rows they gave when each plan was read on its own.
func TestUpdateKeepsTheRowsOfOddPlansAndEntries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newStore(t)
	clock(t, s, 1)
	planMD := "## Context\n"
	blob := "3b18e512dba79e4c8300dd08aeb37f8e728b8dad" // of planMD
	entropy := ulid.Monotonic(rand.Reader, 0)
	at := time.Now().Add(time.Minute)
	submitted := func(id ulid.ULID) (ulid.ULID, string) {
		at = at.Add(time.Second)
		e := core.Event{Type: core.Submitted, Plan: id, Author: ada, At: at, PlanBlob: blob, RequiredApprovals: 1}
		e.ID = ulid.MustNew(ulid.Timestamp(at), entropy)
		return e.ID, string(core.EncodeEvent(e))
	}

	// The control plan: a submitted event in its place makes it in review.
	control := newPlan(t, s, "Control", "c\n")
	cid, cev := submitted(control)
	// Ignored files: a submitted event that is not <ULID>.yaml directly in
	// events/, a broken event file and a non-.yaml file.
	ignored := newPlan(t, s, "Ignored events", "i\n")
	e1, ev1 := submitted(ignored)
	e2, ev2 := submitted(ignored)
	e3, ev3 := submitted(ignored)
	e4, _ := submitted(ignored)
	noIntent := ulid.MustNew(ulid.Now(), entropy)
	dirIntent := ulid.MustNew(ulid.Now(), entropy)
	brokenIntent := newPlan(t, s, "Broken later", "b\n")
	stray := ulid.MustNew(ulid.Now(), entropy)
	dirs := map[ulid.ULID]string{control: core.PlanDir(control), ignored: core.PlanDir(ignored), brokenIntent: core.PlanDir(brokenIntent)}
	write(t, s, map[string]string{
		dirs[control] + "/plan.md":                             planMD,
		dirs[control] + "/events/" + cid.String() + ".yaml":    cev,
		dirs[ignored] + "/plan.md":                             planMD,
		dirs[ignored] + "/events/" + e1.String() + ".yml":      ev1,
		dirs[ignored] + "/events/sub/" + e2.String() + ".yaml": ev2,
		dirs[ignored] + "/events/" + e3.String() + ".yaml/x":   ev3,
		dirs[ignored] + "/events/" + e4.String() + ".yaml":     "type: [broken\n",
		dirs[ignored] + "/events/notes.txt":                    "notes\n",
		dirs[ignored] + "/events/not-a-ulid.yaml":              cev,
		dirs[ignored] + "/messages/" + e1.String() + ".md":     "a message\n",
		core.PlanDir(dirIntent) + "/intent.md/x":               "a directory named intent.md\n",
		core.PlanDir(dirIntent) + "/plan.md":                   planMD,
		core.PlanDir(noIntent) + "/plan.md":                    planMD,
		dirs[brokenIntent] + "/intent.md":                      "no front matter\n",
		core.PlansDir + "/not-a-ulid/intent.md":                "---\ntitle: Not a plan\n---\n",
		core.PlansDir + "/" + stray.String():                   "a file named like a plan\n",
	})

	ix := openIndex(t, s)
	got := map[ulid.ULID]bool{}
	for _, p := range plans(t, ix) {
		got[p.ID] = true
	}
	if want := map[ulid.ULID]bool{control: true, ignored: true, noIntent: true, dirIntent: true, brokenIntent: true}; !reflect.DeepEqual(got, want) {
		t.Errorf("listed plans %v, want only the five plan directories", got)
	}

	read := func(id ulid.ULID) (p struct {
		Title, Intent, Plan string
		HasIntent           bool
		Labels              []string
		State               core.State
	}) {
		t.Helper()
		row, err := ix.Plan(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		p.Title, p.Intent, p.Plan, p.HasIntent, p.Labels, p.State = row.Title, string(row.Intent), string(row.Plan), row.Intent != nil, row.Labels, row.Status.State
		return p
	}
	if p := read(control); p.State != core.StateInReview || p.Title != "Control" || p.Plan != planMD {
		t.Errorf("control plan = %+v, want it in review", p)
	}
	if p := read(ignored); p.State != core.StateDraft || p.Title != "Ignored events" || p.Intent != "---\ntitle: Ignored events\nlabels: [search]\n---\n\ni\n" ||
		!reflect.DeepEqual(p.Labels, []string{"search"}) || p.Plan != planMD {
		t.Errorf("plan with ignored files = %+v, want a draft", p)
	}
	for _, id := range []ulid.ULID{noIntent, dirIntent} {
		if p := read(id); p.State != core.StateInvalid || p.Title != "(unreadable intent.md)" || p.HasIntent ||
			!reflect.DeepEqual(p.Labels, []string{}) || p.Plan != planMD {
			t.Errorf("plan without an intent.md file = %+v", p)
		}
	}
	if p := read(brokenIntent); p.State != core.StateDraft || p.Title != "(unreadable intent.md)" ||
		p.Intent != "no front matter\n" || !reflect.DeepEqual(p.Labels, []string{}) || p.Plan != "" {
		t.Errorf("plan with a broken intent.md = %+v", p)
	}
	if hits, err := ix.Search(ctx, "front matter"); err != nil || len(hits) != 1 || hits[0].Plan.ID != brokenIntent {
		t.Errorf("Search for the broken intent = %+v, %v", hits, err)
	}
}
