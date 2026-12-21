package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Issue #232: rigor levels. The agent sessions are the fake Claude Code of
// the review tests; the levels differ in the text bfc prime implement serves
// and in whether the runner starts a Change review.

// rigorConfig writes a version 10 config that runs the fake Claude Code with
// the models of reviewedRepo, and the default rigor when level is not "".
func rigorConfig(t *testing.T, dir, level string) {
	t.Helper()
	cfg := "version: 10\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '" + fakeClaude(t) + "'\n  models: [sonnet, opus]\n"
	if level != "" {
		cfg += "rigor: " + level + "\n"
	}
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"), cfg)
}

// setIntentRigor rewrites the intent.md of the plan with rigor: level, as
// bfc edit --intent does for a person; "" leaves the line out.
func setIntentRigor(t *testing.T, dir, short, title, level string) {
	t.Helper()
	front := "title: " + title + "\n"
	if level != "" {
		front += "rigor: " + level + "\n"
	}
	mustStdin(t, dir, "---\n"+front+"---\n\n## Problem\n\nCards fail.\n", "edit", short, "--stdin", "--intent")
}

type shownRigor struct {
	Rigor       string `json:"rigor"`
	RigorSource string `json:"rigor_source"`
}

func rigorShown(t *testing.T, dir, short string) shownRigor {
	t.Helper()
	var got shownRigor
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// AC-1: bfc show prints the rigor in force and where it comes from: the
// Intent's own, else the repository's default, else default.
func TestShowNamesTheRigorInForce(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	for _, c := range []struct {
		config, intent string
		line, level    string
		source         string
	}{
		{"", "", "Rigor:      default (default)", "default", "default"},
		{"careful", "", "Rigor:      careful (config.yaml)", "careful", "config.yaml"},
		{"careful", "quick", "Rigor:      quick (intent.md)", "quick", "intent.md"},
		{"", "careful", "Rigor:      careful (intent.md)", "careful", "intent.md"},
	} {
		rigorConfig(t, dir, c.config)
		setIntentRigor(t, dir, short, "Payments", c.intent)

		if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "\n"+c.line+"\n") {
			t.Errorf("config %q, intent %q: bfc show lacks %q:\n%s", c.config, c.intent, c.line, out)
		}
		if got := rigorShown(t, dir, short); got.Rigor != c.level || got.RigorSource != c.source {
			t.Errorf("config %q, intent %q: show --json = %+v, want %s from %s", c.config, c.intent, got, c.level, c.source)
		}
	}
}

// AC-1: an Intent with a level that is none of the three is refused, and
// nothing is committed.
func TestEditRefusesAnUnknownRigorInTheIntent(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := newPlan(t, dir, "Payments")
	before := planCommits(t, dir)

	out, err := bfcStdin(t, dir, "---\ntitle: Payments\nrigor: strict\n---\n\nBody.\n", "edit", short, "--stdin", "--intent")

	if err == nil || !strings.Contains(out, "quick, default or careful") {
		t.Errorf("bfc edit = %v, want the three levels named:\n%s", err, out)
	}
	if planCommits(t, dir) != before {
		t.Error("a refused intent was committed")
	}
}

// AC-4: the level is changed after approval like any edit of the Intent: the
// plan stays approved, and the new level is the one in force.
func TestChangingTheRigorAfterApprovalKeepsThePlanApproved(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	rigorConfig(t, dir, "")
	if got := mustBfc(t, dir, "list", "--json"); !strings.Contains(got, `"approved"`) {
		t.Fatalf("the plan is not approved:\n%s", got)
	}

	setIntentRigor(t, dir, short, "Payments", "careful")

	if out := mustBfc(t, dir, "show", short); !strings.Contains(out, "State:      approved\n") || !strings.Contains(out, "Rigor:      careful (intent.md)\n") {
		t.Errorf("after the edit:\n%s", out)
	}
	if out := mustBfc(t, dir, "prime", "implement", short); !strings.Contains(out, "- Rigor: careful (intent.md)") {
		t.Errorf("bfc prime implement does not use the new level:\n%s", out)
	}
}

// AC-2: bfc prime implement serves the section of the skill for the level in
// force, and only that one.
func TestPrimeImplementServesTheSectionOfTheLevel(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	heading := map[string]string{
		"quick":   "No Change review: open",
		"default": "The steps as written.",
		"careful": "The whole gate",
	}
	for level, marker := range heading {
		rigorConfig(t, dir, level)

		out := mustBfc(t, dir, "prime", "implement", short)

		if !strings.Contains(out, "## Rigor: "+level+"\n") || !strings.Contains(out, marker) {
			t.Errorf("%s: the section of the level is missing:\n%s", level, out)
		}
		for other, m := range heading {
			if other != level && (strings.Contains(out, m) || strings.Contains(out, "### "+other+"\n")) {
				t.Errorf("%s: the section of %s is served too:\n%s", level, other, out)
			}
		}
		if !strings.Contains(out, "- Rigor: "+level+" (config.yaml)") {
			t.Errorf("%s: the plan heading names no rigor:\n%s", level, out)
		}
	}
}

// AC-2: a repository's own copy of the skill without a Rigor section is
// served whole, and its plan still shows the level.
func TestPrimeImplementServesASkillWithoutRigorSectionsWhole(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := implementRepo(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "skills", "implement-task", "SKILL.md"), "---\nname: implement-task\n---\n\n# Our own way\n")

	out := mustBfc(t, dir, "prime", "implement", short)

	if !strings.Contains(out, "# Our own way") || !strings.Contains(out, "- Rigor: default (default)") {
		t.Errorf("output:\n%s", out)
	}
}

// AC-3: once every Task is completed, bfc prime implement asks for the
// Change review at default, requires a pass at careful and skips it at quick.
func TestPrimeImplementSaysWhetherTheChangeReviewIsDue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		level       string
		has, hasNot string
	}{
		{"quick", "so run no Change review", "bfc review "},
		{"default", "run `bfc review", "required"},
		{"careful", "a passing Change review is required", "so run no Change review"},
	} {
		dir, short, _, _ := reviewedRepo(t, passAnswer)
		rigorConfig(t, dir, c.level)
		mustBfc(t, dir, "run", short) // every Task is completed and merged

		out := mustBfc(t, dir, "prime", "implement", short)
		_, note, ok := strings.Cut(out, "Every Task of "+short+" is completed.")
		if !ok {
			t.Fatalf("%s: no completed note:\n%s", c.level, out)
		}
		if !strings.Contains(note, c.has) || strings.Contains(note, c.hasNot) {
			t.Errorf("%s: the note must have %q and not %q:\n%s", c.level, c.has, c.hasNot, note)
		}
	}
}

// AC-3: at quick the runner starts no Change review and the plan branch is
// still pushed; default and careful review it, as the runner always did.
func TestRunReviewsTheChangeUnlessTheRigorIsQuick(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		level string
		roles []string
	}{
		{"quick", []string{"other", "other"}},
		{"default", []string{"other", "other", "review"}},
		{"careful", []string{"other", "other", "review"}},
	} {
		dir, short, _, log := reviewedRepo(t, passAnswer)
		rigorConfig(t, dir, c.level)

		out, err := bfcIn(t, dir, "run", short)

		if err != nil {
			t.Fatalf("%s: the run failed: %v\n%s", c.level, err, out)
		}
		if got := rolesOf(startsOf(t, log)); !slices.Equal(got, c.roles) {
			t.Errorf("%s: sessions = %q, want %q", c.level, got, c.roles)
		}
		if st, _ := runDirIn(t, dir).readState(short); st.State != runFinished {
			t.Errorf("%s: state = %+v, want finished", c.level, st)
		}
		if n := len(shownReviews(t, dir, short)); (n == 1) != (c.level != "quick") {
			t.Errorf("%s: %d reviews are stored", c.level, n)
		}
	}
}

// AC-3: the Intent's level decides over the repository's for the runner.
func TestRunTakesTheRigorOfTheIntent(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, passAnswer)
	rigorConfig(t, dir, "careful")
	setIntentRigor(t, dir, short, "Payments", "quick")

	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("the run failed: %v\n%s", err, out)
	}

	if got := rolesOf(startsOf(t, log)); slices.Contains(got, "review") {
		t.Errorf("sessions = %q, want no review under quick", got)
	}
}

// AC-3: the pasted prompt sends the agent to bfc prime implement for the
// review, so that a quick plan is not told to run one.
func TestPromptLeavesTheChangeReviewToThePlansRigor(t *testing.T) {
	t.Parallel()
	p := implementPrompt("bfc-k11a")
	for _, w := range []string{"`bfc prime implement bfc-k11a` once more", "rigor", "open no pull request before you have done what it asks"} {
		if !strings.Contains(p, w) {
			t.Errorf("the prompt lacks %q:\n%s", w, p)
		}
	}
	if strings.Contains(p, "open no pull request until it passes") {
		t.Errorf("the prompt still asks for a pass whatever the rigor:\n%s", p)
	}
}
