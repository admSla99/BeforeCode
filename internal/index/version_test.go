package index_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

const versionBlob = "3b18e512dba79e4c8300dd08aeb37f8e728b8dad"

// doneInWords writes a plan whose Approval and done an agent took on the
// developer's words (ADR 0049), and returns its ID.
func doneInWords(t *testing.T, s *store.Store) ulid.ULID {
	t.Helper()
	id := newPlan(t, s, "In words", "body\n")
	files := map[string]string{core.PlanDir(id) + "/plan.md": "## Context\n"}
	for i, e := range []core.Event{
		{Type: core.Submitted, Author: ada, PlanBlob: versionBlob, SelfApproval: true},
		{Type: core.Approved, Author: ada, PlanBlob: versionBlob, Agent: "claude-code", Words: "I approve it"},
		{Type: core.Claimed, Author: ada, Agent: "claude-code", Task: "T-1"},
		{Type: core.Done, Author: ada, PlanBlob: versionBlob, Agent: "claude-code", Words: "Mark it done"},
	} {
		at := time.Now().Add(time.Duration(i+1) * time.Minute)
		e.Plan, e.At, e.ID = id, at, ulid.MustNew(ulid.Timestamp(at), ulid.DefaultEntropy())
		files[core.PlanDir(id)+"/events/"+e.ID.String()+".yaml"] = string(core.EncodeEvent(e))
	}
	write(t, s, files)
	return id
}

// Plan bfc-98tq AC-1 and AC-2 (issue #352): bfc v0.5.0 to v0.9.0 skipped a
// Gate an agent took on the developer's words and stored the plan as
// in-review. Their index has the tables of this one and the current plans ref
// commit, so only its schema version tells that it must be built again.
func TestAnIndexFromBeforeGatesInWordsIsRebuilt(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	id := doneInWords(t, s)
	damage(t, s, func(path string) {
		if err := index.WriteVersion7State(path); err != nil {
			t.Fatal(err)
		}
	})

	if h := check(t, s); h.Problem != "written by another version of bfc" {
		t.Errorf("Check = %+v, want an index of another version", h)
	}
	got := plans(t, openIndex(t, s))
	if len(got) != 1 || got[0].ID != id || got[0].Status.State != core.StateDone {
		t.Errorf("plans = %+v, want the plan done", got)
	}
	if h := check(t, s); !h.Built || h.Problem != "" {
		t.Errorf("Check after the read = %+v, want a healthy index", h)
	}
}

// Plan bfc-98tq AC-3: the index keeps what core.Derive made of the Events and
// does not read an unchanged plan again, so another result for the same
// Events needs another schema version (ADR 0005).
// testdata/derived-<version>.txt holds the results under that version.
func TestAnotherDerivedStateNeedsAnotherSchemaVersion(t *testing.T) {
	t.Parallel()
	got := derivedStates(t)
	path := filepath.Join("testdata", fmt.Sprintf("derived-%d.txt", index.SchemaVersion))
	want, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s is missing: after a bump of schemaVersion, rename the file of the version before to it and give it this content:\n%s", path, got)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the same Events give another Status than under schema version %d.\n"+
			"Bump schemaVersion in internal/index/index.go, or an index written by an older bfc keeps the old state; editing %s alone is not enough.\n"+
			"Only when you changed nothing but the cases of this test, edit that file instead.\ngot:\n%s\nwant:\n%s", index.SchemaVersion, path, got, want)
	}
}

// derivedStates is one line for each case: its name and the Status that its
// Events give, read from their files as the index reads them.
func derivedStates(t *testing.T) string {
	t.Helper()
	jana := core.Person{Name: "Jana", Email: "jana@example.com"}
	const (
		agent   = "claude-code"
		handoff = "01MAM2D1NM4ANX1GSFTES76M7S"
		message = "01MAM4K8CPW25NRGPC4QZREKVE"
	)
	submitted := core.Event{Type: core.Submitted, Author: ada, PlanBlob: versionBlob, RequiredApprovals: 1}
	self := core.Event{Type: core.Submitted, Author: ada, PlanBlob: versionBlob, SelfApproval: true}
	approved := core.Event{Type: core.Approved, Author: jana, PlanBlob: versionBlob}
	claimed := core.Event{Type: core.Claimed, Author: jana, Agent: agent, Task: "T-1"}
	released := core.Event{Type: core.Released, Author: jana, Agent: agent, Task: "T-1", Handoff: handoff}
	completed := core.Event{Type: core.Completed, Author: jana, Agent: agent, Task: "T-1", Handoff: handoff}
	done := core.Event{Type: core.Done, Author: jana, PlanBlob: versionBlob}
	with := func(e core.Event, change func(*core.Event)) core.Event {
		change(&e)
		return e
	}
	byAgent := func(e *core.Event) { e.Agent = agent }
	inWords := func(e *core.Event) { e.Agent, e.Words = agent, "Yes, do it" }
	byAuthor := func(e *core.Event) { e.Author = ada }

	var b strings.Builder
	for _, c := range []struct {
		name   string
		events []core.Event
	}{
		{"created", nil},
		{"submitted", []core.Event{submitted}},
		{"two approvals required", []core.Event{with(submitted, func(e *core.Event) { e.RequiredApprovals = 2 }), approved}},
		{"withdrawn", []core.Event{submitted, {Type: core.Withdrawn, Author: ada}}},
		{"changes requested", []core.Event{submitted, {Type: core.ChangesRequested, Author: jana, PlanBlob: versionBlob, Message: message}}},
		{"approved", []core.Event{submitted, approved}},
		{"approved by the author", []core.Event{submitted, with(approved, byAuthor)}},
		{"approved by the author under self-approval", []core.Event{self, with(approved, byAuthor)}},
		{"approved by an agent", []core.Event{submitted, with(approved, byAgent)}},
		{"approved by an agent in words", []core.Event{submitted, with(approved, inWords)}},
		{"approved for another plan.md", []core.Event{submitted, with(approved, func(e *core.Event) { e.PlanBlob = strings.Repeat("a", 40) })}},
		{"claimed", []core.Event{submitted, approved, claimed}},
		{"claimed twice", []core.Event{submitted, approved, claimed, with(claimed, byAuthor)}},
		{"paused", []core.Event{submitted, approved, claimed, released}},
		{"completed", []core.Event{submitted, approved, claimed, completed}},
		{"done", []core.Event{submitted, approved, claimed, completed, done}},
		{"done without a claim", []core.Event{submitted, approved, done}},
		{"done by an agent", []core.Event{submitted, approved, claimed, completed, with(done, byAgent)}},
		{"done by an agent in words", []core.Event{submitted, approved, claimed, completed, with(done, inWords)}},
		{"done without a plan check", []core.Event{submitted, approved, claimed, with(done, func(e *core.Event) { e.SkipCheck, e.Message = true, message })}},
		{"done for merged pull requests", []core.Event{submitted, approved, claimed, with(done, func(e *core.Event) { e.MergedPRs = []int{12, 14} })}},
		{"closed", []core.Event{submitted, {Type: core.Closed, Author: ada, Message: message}}},
	} {
		plan := fixedID(0)
		var events []core.Event
		for i, e := range slices.Concat([]core.Event{{Type: core.Created, Author: ada, ShortID: "bfc-test"}}, c.events) {
			e.ID, e.Plan = fixedID(i+1), plan
			e.At = ulid.Time(e.ID.Time())
			parsed, err := core.ParseEvent(e.ID, core.EncodeEvent(e))
			if err != nil {
				t.Fatal(err)
			}
			events = append(events, parsed)
		}
		status, err := json.Marshal(core.Derive(plan, events, versionBlob))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s: %s\n", c.name, status)
	}
	return b.String()
}

// fixedID is the same ULID on every run, later for a higher n.
func fixedID(n int) ulid.ULID {
	at := time.Date(2026, 11, 16, 9, n, 0, 0, time.UTC)
	return ulid.MustNew(ulid.Timestamp(at), strings.NewReader(strings.Repeat("b", 10)))
}
