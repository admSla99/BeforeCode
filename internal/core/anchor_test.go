package core_test

import (
	"reflect"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

const anchorPlan = "# Title\n\n" +
	"## Context\n\nText.\n\n" +
	"## Affected areas\n\n" +
	"```\n## Not a heading\n```\n\n" +
	"<!--\n## Hidden\n-->\n\n" +
	"### What's left: `bfc` & the TUI!\n\n" +
	"## Notes\n\n## Notes\n\n## notes\n\n" +
	"## Přehled 2\n\n" +
	"## Acceptance criteria\n\n- AC-1: One.\n- AC-2: Two.\n"

func TestHeadingsGivesGitHubStyleAnchors(t *testing.T) {
	var got []string
	for _, h := range core.Headings([]byte(anchorPlan)) {
		got = append(got, h.Anchor)
	}
	want := []string{
		"title", "context", "affected-areas", "whats-left-bfc--the-tui",
		"notes", "notes-1", "notes-2", "přehled-2", "acceptance-criteria",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("anchors:\n got %q\nwant %q", got, want)
	}
}

func TestHeadingsKeepTheirText(t *testing.T) {
	hs := core.Headings([]byte("## Affected areas  \n### Out of scope ##\n"))
	want := []core.Heading{{Level: 2, Text: "Affected areas", Anchor: "affected-areas"}, {Level: 3, Text: "Out of scope", Anchor: "out-of-scope"}}
	if !reflect.DeepEqual(hs, want) {
		t.Errorf("Headings = %+v, want %+v", hs, want)
	}
}

// AC-1
func TestStaleRef(t *testing.T) {
	plan := []byte(anchorPlan)
	cases := []struct {
		ref   string
		stale bool
	}{
		{"plan.md#affected-areas", false},
		{"plan.md#notes-2", false},
		{"plan.md#notes-3", true},
		{"plan.md#whats-left-bfc--the-tui", false},
		{"plan.md#approach", true},
		{"plan.md#not-a-heading", true},
		{"plan.md#hidden", true},
		{"plan.md#AC-2", false},
		{"plan.md#AC-3", true},
		{"plan.md", false},
		{"intent.md", false},
		{"checks/01M8CPE67XMMST620AS9SY577H", false},
		{"", false},
	}
	for _, c := range cases {
		if got := core.StaleRef(c.ref, plan); got != c.stale {
			t.Errorf("StaleRef(%q) = %v, want %v", c.ref, got, c.stale)
		}
	}
}

func TestStaleRefWithoutTheHeading(t *testing.T) {
	plan := []byte("## Context\n\n## Acceptance criteria\n\n- AC-1: One.\n")
	if !core.StaleRef("plan.md#affected-areas", plan) {
		t.Error("plan.md#affected-areas is not stale in a plan without that heading")
	}
	if !core.StaleRef("plan.md#AC-3", plan) {
		t.Error("plan.md#AC-3 is not stale in a plan without AC-3")
	}
}
