package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #223: edit refuses invalid after lines before changing the ref.
func TestCommandsRefuseInvalidAfter(t *testing.T) {
	t.Parallel()
	for _, after := range []string{"T-9", "T-1", "T-2"} {
		t.Run(after, func(t *testing.T) {
			dir := newLocalRepo(t)
			short, _ := newPlan(t, dir, "Payments")
			doc := strings.Replace(validPlan, "- T-1: Add the client.", "- T-1: Add the client.\n  after: "+after+"\n- T-2: Wire the flag.", 1)
			before := planCommits(t, dir)
			cmd := newRootCmd("dev")
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetIn(strings.NewReader(doc))
			cmd.SetArgs([]string{"edit", short, "--stdin"})
			err := cmd.ExecuteContext(inPlace(t, dir))
			if err == nil || !strings.Contains(err.Error(), after) || !strings.Contains(err.Error(), "T-1") {
				t.Fatalf("edit: %v\n%s", err, &out)
			}
			if got := planCommits(t, dir); got != before {
				t.Fatal("invalid edit changed the ref")
			}
		})
	}
}

// Issue #223: submit independently refuses invalid after lines on stored drafts.
func TestSubmitRefusesInvalidAfter(t *testing.T) {
	t.Parallel()
	for _, after := range []string{"T-9", "T-1", "T-2"} {
		t.Run(after, func(t *testing.T) {
			dir := newLocalRepo(t)
			short, id := newPlan(t, dir, "Payments")
			doc := strings.Replace(validPlan, "- T-1: Add the client.", "- T-1: Add the client.\n  after: "+after+"\n- T-2: Wire the flag.", 1)
			writeRef(t, dir, "invalid plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
			before := planCommits(t, dir)
			text, err := bfcIn(t, dir, "submit", short)
			if err == nil || !strings.Contains(text+err.Error(), after) {
				t.Fatalf("submit: %v\n%s", err, text)
			}
			if got := planCommits(t, dir); got != before {
				t.Fatal("invalid submit changed the ref")
			}
		})
	}
}

// Issue #223: an automatic Claim skips a Task waiting for a claimed predecessor.
func TestClaimSelectsDependencyReadyTask(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := approvedTwoTasks(t, dir, "Payments")
	doc := strings.Replace(twoTasksPlan, "## Acceptance criteria", "- T-3: Separate files.\n  after: none\n\n## Acceptance criteria", 1)
	writeRef(t, dir, "independent Task", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	mustBfc(t, dir, "claim", short, "T-1")
	var got claimJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "claim", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Task != "T-3" {
		t.Fatalf("claimed %s, want T-3", got.Task)
	}
	if _, err := bfcIn(t, dir, "claim", short); err == nil {
		t.Fatal("claimed a dependency-blocked Task")
	}
}

// Issue #223 and ADR 0037: the runner uses the configured limit, default two.
func TestRunParallelConfig(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), "version: 10\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nrun:\n  parallel: 3\n")
	su, err := newImplementSetup(inPlace(t, dir), implementIn(t, dir).cmd, short, true)
	if err != nil {
		t.Fatal(err)
	}
	if su.parallel != 3 {
		t.Fatalf("parallel = %d, want 3", su.parallel)
	}
}
