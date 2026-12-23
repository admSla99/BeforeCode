package core

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// The Desktop app gives each rendered heading an anchor of its own
// (desktop/src/renderer/src/lib/slug.ts). Its test and this one check the same
// fixture, so the two rules cannot drift (plan bfc-9gfj AC-5).
func TestHeadingsMatchTheDesktopFixture(t *testing.T) {
	data, err := os.ReadFile("../../desktop/src/renderer/src/lib/anchors.fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Markdown string   `json:"markdown"`
		Anchors  []string `json:"anchors"`
	}
	if err := json.Unmarshal(data, &fx); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range Headings([]byte(fx.Markdown)) {
		got = append(got, h.Anchor)
	}
	if !slices.Equal(got, fx.Anchors) {
		t.Errorf("anchors %q\nfixture %q", got, fx.Anchors)
	}
}
