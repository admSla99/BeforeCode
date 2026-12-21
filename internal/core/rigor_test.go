package core_test

import (
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #232 AC-1: a plan's Intent may set its own rigor; one that is none of
// the three levels is refused with the three names.
func TestIntentRigor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, front string
		want        core.Rigor
		err         string
	}{
		{"none", "title: Payments\n", "", ""},
		{"quick", "title: Payments\nrigor: quick\n", core.RigorQuick, ""},
		{"default", "title: Payments\nrigor: default\n", core.RigorDefault, ""},
		{"careful", "title: Payments\nrigor: careful\n", core.RigorCareful, ""},
		{"unknown", "title: Payments\nrigor: thorough\n", "", `rigor "thorough" must be quick, default or careful`},
		{"capitalised", "title: Payments\nrigor: Careful\n", "", `rigor "Careful" must be quick, default or careful`},
	} {
		in, err := core.ParseIntent([]byte("---\n" + c.front + "---\n\nBody.\n"))
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: error = %v, want %q", c.name, err, c.err)
			}
			continue
		}
		if err != nil || in.Rigor != c.want {
			t.Errorf("%s: rigor = %q, %v; want %q", c.name, in.Rigor, err, c.want)
		}
	}
}

// Issue #232 AC-1: the Intent's level wins over the repository's, which wins
// over default.
func TestRigorInForce(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		intent, config core.Rigor
		want           core.Rigor
		source         core.RigorSource
	}{
		{"", "", core.RigorDefault, core.RigorFromDefault},
		{"", core.RigorQuick, core.RigorQuick, core.RigorFromConfig},
		{core.RigorCareful, core.RigorQuick, core.RigorCareful, core.RigorFromIntent},
		{core.RigorDefault, core.RigorCareful, core.RigorDefault, core.RigorFromIntent},
	} {
		got, source := core.RigorInForce(c.intent, c.config)
		if got != c.want || source != c.source {
			t.Errorf("RigorInForce(%q, %q) = %q from %s, want %q from %s", c.intent, c.config, got, source, c.want, c.source)
		}
	}
}

// Issue #232 AC-3: only quick skips the Change review.
func TestOnlyQuickSkipsTheChangeReview(t *testing.T) {
	t.Parallel()
	for r, want := range map[core.Rigor]bool{core.RigorQuick: false, core.RigorDefault: true, core.RigorCareful: true} {
		if got := r.ReviewsChange(); got != want {
			t.Errorf("%s.ReviewsChange() = %v, want %v", r, got, want)
		}
	}
}
