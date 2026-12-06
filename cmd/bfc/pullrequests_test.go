package main

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

var (
	fakeGhOnce sync.Once
	fakeGhBin  string
	fakeGhErr  error
)

// fakeGh builds testdata/fakegh once and returns its path.
func fakeGh(t *testing.T) string {
	t.Helper()
	fakeGhOnce.Do(func() {
		fakeGhBin = filepath.Join(fixtureRoot, "fakegh")
		if runtime.GOOS == "windows" {
			fakeGhBin += ".exe"
		}
		out, err := exec.Command("go", "build", "-o", fakeGhBin, "./testdata/fakegh").CombinedOutput()
		if err != nil {
			fakeGhErr = err
			fakeGhBin = string(out)
		}
	})
	if fakeGhErr != nil {
		t.Fatalf("building fakegh: %v\n%s", fakeGhErr, fakeGhBin)
	}
	return fakeGhBin
}

// fakePR is a pull request the fake gh knows.
type fakePR struct {
	Number      int    `json:"number"`
	State       string `json:"state"`
	HeadRefName string `json:"headRefName"`
	HeadRefOid  string `json:"headRefOid"`
	Body        string `json:"body"`
}

// useFakeGh makes bfc run the fake gh in this test, knowing prs, and
// returns the file its calls are logged to.
func useFakeGh(t *testing.T, prs ...fakePR) (log string) {
	t.Helper()
	dir := t.TempDir()
	if prs == nil {
		prs = []fakePR{}
	}
	data, err := json.Marshal(prs)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "prs.json"), string(data))
	log = filepath.Join(dir, "gh.log")
	setEnv(t, ghEnv, fakeGh(t))
	setEnv(t, "FAKEGH_PRS", filepath.Join(dir, "prs.json"))
	setEnv(t, "FAKEGH_LOG", log)
	return log
}

// pullRequestsOf runs planPullRequests for the plan short in dir.
func pullRequestsOf(t *testing.T, dir, short string) ([]core.PullRequest, error) {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	_, refs := planHandles(views)
	var v index.Plan
	for _, p := range views {
		if p.ShortID == short {
			v = p
		}
	}
	g, err := ghFromEnv(envOf(t), s)
	if err != nil {
		return nil, err
	}
	return planPullRequests(ctx, g, s, v, refs)
}

// Plan bfc-6ds2 AC-3, AC-6: bfc finds a plan's pull requests through gh, by
// its branch or a Plan: line, with their state and head, and only those
// that belong to the plan by the rule of bfc check find.
func TestPlanPullRequestsFollowTheRuleOfCheckFind(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := approvedTwoTasks(t, dir, "Payments")
	other, _ := approvedTwoTasks(t, dir, "Billing")
	branch := short + "-payments"
	gitIn(t, dir, "commit", "--allow-empty", "-q", "-m", "start")
	gitIn(t, dir, "branch", branch)
	log := useFakeGh(t,
		fakePR{Number: 41, State: "OPEN", HeadRefName: branch, HeadRefOid: "aaaaaaa1", Body: "No plan line."},
		fakePR{Number: 42, State: "MERGED", HeadRefName: "fix-retries", HeadRefOid: "bbbbbbb2", Body: "Fixes it.\n\nPlan: " + short},
		fakePR{Number: 43, State: "CLOSED", HeadRefName: "try-again", HeadRefOid: "ccccccc3", Body: "Plan: " + short},
		fakePR{Number: 44, State: "OPEN", HeadRefName: "notes", HeadRefOid: "ddddddd4", Body: "Mentions " + short + " in passing."},
		fakePR{Number: 45, State: "OPEN", HeadRefName: other + "-billing", HeadRefOid: "eeeeeee5", Body: "Plan: " + short},
	)

	got, err := pullRequestsOf(t, dir, short)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.PullRequest{
		{Number: 41, Head: "aaaaaaa1", State: core.PullRequestOpen},
		{Number: 42, Head: "bbbbbbb2", State: core.PullRequestMerged},
		{Number: 43, Head: "ccccccc3", State: core.PullRequestClosed},
	}
	if len(got) != len(want) {
		t.Fatalf("pull requests = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("pull request %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	calls := readFile(t, log)
	for _, wantCall := range []string{"auth status", "pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body --search " + short, "--head " + branch} {
		if !strings.Contains(calls, wantCall) {
			t.Errorf("gh calls lack %q:\n%s", wantCall, calls)
		}
	}
	// AC-14: bfc only reads.
	for _, line := range strings.Split(strings.TrimSpace(calls), "\n") {
		if !strings.HasPrefix(line, "auth status") && !strings.HasPrefix(line, "pr list ") && !strings.HasPrefix(line, "pr view ") {
			t.Errorf("bfc ran gh %s", line)
		}
	}
}

// Plan bfc-6ds2 AC-7: without gh, or with gh logged out, the lookup says
// why.
func TestPlanPullRequestsWithoutGh(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := approvedTwoTasks(t, dir, "Payments")

	setEnv(t, ghEnv, filepath.Join(t.TempDir(), "no-gh-here"))
	if _, err := pullRequestsOf(t, dir, short); !errors.Is(err, errGhMissing) {
		t.Errorf("missing gh: err = %v", err)
	}

	useFakeGh(t)
	setEnv(t, "FAKEGH_AUTH", "fail")
	if _, err := pullRequestsOf(t, dir, short); err == nil || !strings.Contains(err.Error(), "gh auth login") {
		t.Errorf("logged out: err = %v", err)
	}
}
