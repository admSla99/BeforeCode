package main

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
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
