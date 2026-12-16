package config_test

import (
	"testing"

	"github.com/admSla99/BeforeCode/internal/config"
)

// The globs of claude.exempt (plan bfc-94vc AC-3, AC-4): *, ? and [...]
// within a segment, ** across segments, a trailing / for everything under
// a directory, and a pattern without it also covers a directory.
func TestExemptedMatchesTheGlobsOfClaudeExempt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern, path string
		fold, want    bool
	}{
		{"docs/", "docs/a/b.md", false, true},
		{"docs", "docs/a/b.md", false, true},
		{"docs/", "docs", false, false},
		{"docs", "docs", false, true},
		{"docs/", "documents/a.md", false, false},
		{"docs/", "cmd/docs/a.md", false, false},
		{"**/*.md", "README.md", false, true},
		{"**/*.md", "docs/adr/x.md", false, true},
		{"**/*.md", "cmd/bfc/main.go", false, false},
		{"*.md", "README.md", false, true},
		{"*.md", "docs/x.md", false, false},
		{"docs/**/*.png", "docs/a.png", false, true},
		{"docs/**/*.png", "docs/a/b.png", false, true},
		{"docs/**/*.png", "docs/a/b.md", false, false},
		{"docs/**/*.png", "img/a.png", false, false},
		{"[ab].md", "a.md", false, true},
		{"[ab].md", "c.md", false, false},
		{"?.md", "a.md", false, true},
		{"?.md", "ab.md", false, false},
		{"README.md", "README.md", false, true},
		{"README.md", "docs/README.md", false, false},
		{"**", "cmd/bfc/main.go", false, true},
		{"docs/**", "docs/a/b.md", false, true},
		{"docs/**", "cmd/a.md", false, false},
		{"Docs/", "docs/guide.md", true, true},
		{"Docs/", "docs/guide.md", false, false},
		{"**/*.MD", "docs/x.md", true, true},
	}
	for _, c := range cases {
		cfg := config.Config{Exempt: []string{c.pattern}}
		if got := cfg.Exempted(c.path, c.fold); got != c.want {
			t.Errorf("%q matching %q (fold case %t) = %t, want %t", c.pattern, c.path, c.fold, got, c.want)
		}
	}
}

func TestExemptedTriesEveryEntry(t *testing.T) {
	t.Parallel()
	cfg := config.Config{Exempt: []string{"docs/", "README.md"}}
	for path, want := range map[string]bool{"docs/guide.md": true, "README.md": true, "cmd/bfc/main.go": false} {
		if got := cfg.Exempted(path, false); got != want {
			t.Errorf("Exempted(%q) = %t, want %t", path, got, want)
		}
	}
}
