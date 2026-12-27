package config_test

import (
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/config"
)

// bfc-8dfc AC-3: run.parallel limits nothing any more, but a config with it stays
// valid; it is positive and needs config version 11.
func TestRunParallel(t *testing.T) {
	t.Parallel()
	tail := "\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\n"
	for _, c := range []struct {
		data    string
		want    int
		problem string
	}{
		{"version: 9" + tail, 0, ""},
		{"version: 11" + tail + "run:\n  parallel: 1\n", 1, ""},
		{"version: 11" + tail + "run:\n  parallel: 3\n", 3, ""},
		{"version: 9" + tail + "run:\n  parallel: 2\n", 0, "needs version 11"},
		{"version: 11" + tail + "run:\n  parallel: 0\n", 0, "run.parallel"},
		{"version: 11" + tail + "run:\n  parallel: -1\n", 0, "run.parallel"},
	} {
		got, err := config.Parse([]byte(c.data))
		if c.problem != "" {
			if err == nil || !strings.Contains(err.Error(), c.problem) {
				t.Fatalf("Parse: %v, want %s", err, c.problem)
			}
			continue
		}
		if err != nil || got.RunParallel != c.want {
			t.Fatalf("Parse: %+v, %v, want %d", got, err, c.want)
		}
		round, err := config.Parse(config.Render(got))
		if err != nil || round.RunParallel != c.want {
			t.Fatalf("round trip: %+v, %v", round, err)
		}
	}
}
