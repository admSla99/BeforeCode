package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// Plan bfc-1qqj AC-3, AC-4: writeDone writes the merged pull requests on
// the done Event, and the plan read back carries them; without them the
// done is an ordinary one.
func TestWriteDoneNamesTheMergedPullRequests(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	after, err := writeDone(context.Background(), s, short, "", false, []int{12, 14})
	if err != nil {
		t.Fatal(err)
	}
	if after.Status.State != core.StateDone || !slices.Equal(after.Status.MergedPRs, []int{12, 14}) {
		t.Errorf("plan after = %+v", after.Status)
	}
	if e := last(t, dir, id); e.Type != core.Done || e.SkipCheck || e.Message != "" || !slices.Equal(e.MergedPRs, []int{12, 14}) {
		t.Errorf("event = %+v", e)
	}

	dir, short, id = claimedPlan(t)
	mustBfc(t, dir, "done", short, "--yes")
	if e := last(t, dir, id); e.Type != core.Done || e.MergedPRs != nil {
		t.Errorf("bfc done wrote %+v", e)
	}
}

// configDone appends a done section with on_merge to the config file in
// dir.
func configDone(t *testing.T, dir, onMerge string) {
	t.Helper()
	cfg := filepath.Join(dir, ".beforecode", "config.yaml")
	writeFile(t, cfg, readFile(t, cfg)+"\ndone:\n  on_merge: "+onMerge+"\n")
}

// Plan bfc-1qqj AC-9: bfc doctor warns when done.on_merge is auto and gh is
// missing or logged out; under offer it skips gh as before.
func TestDoctorChecksGhForAutomaticDone(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	configDone(t, dir, "offer")
	out, _ := bfcIn(t, dir, "doctor")
	wantDoctor(t, out, "skip", "gh", "done.on_merge is not auto")

	dir = newLocalRepo(t)
	configDone(t, dir, "auto")
	setEnv(t, ghEnv, filepath.Join(t.TempDir(), "no-gh-here"))
	out, _ = bfcIn(t, dir, "doctor")
	wantDoctor(t, out, "warn", "gh", "gh not found", "done section")

	useFakeGh(t)
	setEnv(t, "FAKEGH_AUTH", "fail")
	out, _ = bfcIn(t, dir, "doctor")
	wantDoctor(t, out, "warn", "gh", "gh auth login")

	setEnv(t, "FAKEGH_AUTH", "")
	out, _ = bfcIn(t, dir, "doctor")
	wantDoctor(t, out, "ok", "gh", "logged in")
}

// mergedPR is pull request n of the plan short in state ("MERGED", "OPEN"
// or "CLOSED"), on its own branch.
func mergedPR(short string, n int, state string) fakePR {
	return fakePR{Number: n, State: state, HeadRefName: fmt.Sprintf("%s-part-%d", short, n), HeadRefOid: prHead}
}

// prListCalls counts the gh pr list calls in the log.
func prListCalls(t *testing.T, log string) int {
	t.Helper()
	return strings.Count(ghCalls(t, log), "pr list")
}

// rowOf is the plan list row of the plan short.
func rowOf(t *testing.T, rows []tui.PlanRow, short string) tui.PlanRow {
	t.Helper()
	for _, r := range rows {
		if r.ShortID == short {
			return r
		}
	}
	t.Fatalf("no row of %s in %+v", short, rows)
	return tui.PlanRow{}
}

// Plan bfc-1qqj AC-1, AC-2: the plan list reads the merges of every plan
// with one gh pr list, and starts no new one while the Plans ref tip is the
// same; a new tip reads again.
func TestThePlanListReadsMergesWithOneGhPrList(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	log := useFakeGh(t, mergedPR(short, 12, "MERGED"), mergedPR(short, 14, "OPEN"), mergedPR("bfc-none", 15, "MERGED"))
	p := tuiPlansIn(t, dir)
	ctx := context.Background()

	rows, err := p.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r := rowOf(t, rows, short); r.MergedPRs != 1 || r.CountedPRs != 2 {
		t.Errorf("row = %+v, want 1 of 2 merged", r)
	}
	if _, err := p.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if n := prListCalls(t, log); n != 1 {
		t.Errorf("two loads at one tip ran gh pr list %d times:\n%s", n, ghCalls(t, log))
	}
	if strings.Contains(ghCalls(t, log), "--search") || strings.Contains(ghCalls(t, log), "--head") {
		t.Errorf("the list ran a per-plan gh pr list:\n%s", ghCalls(t, log))
	}

	mustBfc(t, dir, "ask", short, "--to", "ai", "-m", "A new tip.")
	if _, err := p.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if n := prListCalls(t, log); n != 2 {
		t.Errorf("a new tip ran gh pr list %d times in all, want 2", n)
	}
}

// Plan bfc-1qqj AC-1: every counted pull request merged is shown as such;
// a pull request closed without merging does not count.
func TestThePlanListCountsOnlyOpenAndMergedPullRequests(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	useFakeGh(t, mergedPR(short, 12, "MERGED"), mergedPR(short, 13, "CLOSED"))
	rows, err := tuiPlansIn(t, dir).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := rowOf(t, rows, short); r.MergedPRs != 1 || r.CountedPRs != 1 {
		t.Errorf("row = %+v, want 1 of 1 merged", r)
	}
}

// Plan bfc-1qqj AC-9: without gh, or with gh logged out, the plan list, the
// detail and bfc show show no merge and no error.
func TestWithoutGhNoMergeIsShown(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"missing", "logged out"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, short, _ := claimedPlan(t)
			if name == "missing" {
				setEnv(t, ghEnv, filepath.Join(t.TempDir(), "no-gh-here"))
			} else {
				useFakeGh(t, mergedPR(short, 12, "MERGED"))
				setEnv(t, "FAKEGH_AUTH", "fail")
			}
			p := tuiPlansIn(t, dir)
			rows, err := p.Load(context.Background())
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if r := rowOf(t, rows, short); r.MergedPRs != 0 || r.CountedPRs != 0 {
				t.Errorf("%s: row = %+v", name, r)
			}
			d, err := p.Detail(context.Background(), short)
			if err != nil || d.MergedPRs != nil {
				t.Errorf("%s: detail merged %v, %v", name, d.MergedPRs, err)
			}
			if out := mustBfc(t, dir, "show", short); strings.Contains(out, "Merged:") {
				t.Errorf("%s: bfc show:\n%s", name, out)
			}
		})
	}
}

// Plan bfc-1qqj AC-1: the detail and bfc show name the merged pull request
// of an in-progress plan, and bfc show --json carries it.
func TestTheDetailAndShowNameTheMergedPullRequests(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	useFakeGh(t, mergedPR(short, 12, "MERGED"))

	d, err := tuiPlansIn(t, dir).Detail(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.MergedPRs, []int{12}) || !slices.Equal(d.CountedPRs, []int{12}) {
		t.Errorf("detail merged %v of %v, want [12] of [12]", d.MergedPRs, d.CountedPRs)
	}
	if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "Merged:     #12\n") {
		t.Errorf("bfc show has no Merged line:\n%s", out)
	}
	var got struct {
		MergedPRs  []int `json:"merged_prs"`
		CountedPRs []int `json:"counted_prs"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.MergedPRs, []int{12}) || !slices.Equal(got.CountedPRs, []int{12}) {
		t.Errorf("bfc show --json: %+v", got)
	}
}

// Plan bfc-1qqj AC-5: bfc show of a plan finished because its pull requests
// were merged says so, without gh, and --json carries the numbers.
func TestShowSaysAPlanWasFinishedByItsMerge(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeDone(context.Background(), s, short, "", false, []int{12, 14}); err != nil {
		t.Fatal(err)
	}
	log := useFakeGh(t)
	if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "Done:       finished because pull requests #12, #14 were merged\n") {
		t.Errorf("bfc show:\n%s", out)
	}
	var got struct {
		MergedPRs []int `json:"merged_prs"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil || !slices.Equal(got.MergedPRs, []int{12, 14}) {
		t.Errorf("bfc show --json: %+v, %v", got, err)
	}
	if calls := ghCalls(t, log); calls != "" {
		t.Errorf("bfc show of a done plan ran gh:\n%s", calls)
	}
}

// Plan bfc-1qqj AC-3: the detail offers done for the merged pull requests,
// and the TUI's done writes them on the done Event, read again from gh.
func TestTheTUIDoneForMergedPullRequestsNamesThem(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	useFakeGh(t, mergedPR(short, 12, "MERGED"), mergedPR(short, 13, "CLOSED"))
	p := tuiPlansIn(t, dir)
	ctx := context.Background()
	d, err := p.Detail(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if !d.AllMerged() || !slices.Contains(d.Actions, tui.ActionDone) {
		t.Fatalf("detail: merged %v of %v, actions %v", d.MergedPRs, d.CountedPRs, d.Actions)
	}
	if err := p.Review(ctx, short, tui.ActionDoneMerged, ""); err != nil {
		t.Fatal(err)
	}
	if e := last(t, dir, id); e.Type != core.Done || !slices.Equal(e.MergedPRs, []int{12}) || e.Message != "" {
		t.Errorf("event = %+v", e)
	}
}

// Plan bfc-1qqj AC-6: with a pull request still open, or none merged, the
// TUI's done for merges refuses and the plan stays in-progress.
func TestTheTUIDoneForMergesRefusesUnmergedPlans(t *testing.T) {
	t.Parallel()
	for name, prs := range map[string][]fakePR{
		"open":   {{Number: 12, State: "MERGED"}, {Number: 14, State: "OPEN"}},
		"closed": {{Number: 13, State: "CLOSED"}},
		"none":   nil,
	} {
		dir, short, _ := claimedPlan(t)
		for i := range prs {
			prs[i].HeadRefName, prs[i].HeadRefOid = fmt.Sprintf("%s-part-%d", short, prs[i].Number), prHead
		}
		useFakeGh(t, prs...)
		p := tuiPlansIn(t, dir)
		d, err := p.Detail(context.Background(), short)
		if err != nil || d.AllMerged() {
			t.Errorf("%s: detail offers done for merges: %v of %v, %v", name, d.MergedPRs, d.CountedPRs, err)
		}
		if err := p.Review(context.Background(), short, tui.ActionDoneMerged, ""); err == nil {
			t.Errorf("%s: done for merges succeeded", name)
		}
		if got := state(t, dir, short); got != "in-progress" {
			t.Errorf("%s: state = %s", name, got)
		}
	}
}

// Plan bfc-1qqj AC-8: an agent is offered no done, merged or not.
func TestAnAgentIsOfferedNoDoneForMerges(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	useFakeGh(t, mergedPR(short, 12, "MERGED"))
	setEnv(t, agentEnv, "1")
	p := tuiPlansIn(t, dir)
	d, err := p.Detail(context.Background(), short)
	if err != nil || slices.Contains(d.Actions, tui.ActionDone) {
		t.Errorf("agent detail actions %v, %v", d.Actions, err)
	}
	if err := p.Review(context.Background(), short, tui.ActionDoneMerged, ""); err == nil {
		t.Error("an agent took done for merges")
	}
	if e := last(t, dir, id); e.Type == core.Done {
		t.Errorf("event = %+v", e)
	}
}

// Plan bfc-pn5b AC-8: bfc show --no-prs of an in-progress plan starts no gh
// and leaves the pull requests out; a done plan still names those of its
// done Event.
func TestShowNoPRsStartsNoGh(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	log := useFakeGh(t, mergedPR(short, 12, "MERGED"))

	out := mustBfc(t, dir, "show", short, "--json", "--no-prs")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"merged_prs", "counted_prs"} {
		if v, ok := got[key]; ok {
			t.Errorf("bfc show --json --no-prs prints %s: %v", key, v)
		}
	}
	if got["state"] != "in-progress" || got["short_id"] != short {
		t.Errorf("bfc show --json --no-prs = %s", out)
	}
	if text := mustBfc(t, dir, "show", short, "--no-prs"); strings.Contains(text, "Merged:") {
		t.Errorf("bfc show --no-prs:\n%s", text)
	}
	if calls := ghCalls(t, log); calls != "" {
		t.Errorf("bfc show --no-prs ran gh:\n%s", calls)
	}

	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeDone(context.Background(), s, short, "", false, []int{12}); err != nil {
		t.Fatal(err)
	}
	if out := mustBfc(t, dir, "show", short, "--no-prs"); !strings.Contains(out, "Done:       finished because pull requests #12 were merged\n") {
		t.Errorf("bfc show --no-prs of a done plan:\n%s", out)
	}
}
