package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// usageRepo has two plans and a usage log with a session of each kind.
func usageRepo(t *testing.T) (dir, one, two string) {
	t.Helper()
	dir = newLocalRepo(t)
	one, _ = newPlan(t, dir, "Payments")
	two, _ = newPlan(t, dir, "Invoices")
	writeFile(t, usageFile(dir), strings.Join([]string{
		`{"at":"2026-12-23T08:00:00Z","role":"task","plan":"` + one + `","task":"T-1","duration_ms":60000,"reported":true,"models":[{"model":"haiku","input":1,"cache_read":0,"cache_write":0,"output":2,"cost_usd":0.001},{"model":"sonnet","input":10,"cache_read":200,"cache_write":30,"output":40,"cost_usd":0.25}]}`,
		`{"at":"2026-12-23T08:01:00Z","role":"task","plan":"` + one + `","task":"T-2","duration_ms":500,"reported":false}`,
		`{"at":"2026-12-23T08:02:00Z","role":"review","plan":"` + one + `","duration_ms":30000,"reported":true,"models":[{"model":"opus","input":5,"cache_read":100,"cache_write":20,"output":7,"cost_usd":0.5}]}`,
		`not a line`,
		`{"at":"2026-12-23T08:03:00Z","role":"grill","plan":"` + two + `","duration_ms":10,"reported":true,"models":[{"model":"sonnet","input":1,"cache_read":1,"cache_write":1,"output":1,"cost_usd":0.01}]}`,
		`{"at":"2026-12-23T08:04:00Z","role":"firstmate","duration_ms":10,"reported":true,"models":[{"model":"sonnet","input":2,"cache_read":2,"cache_write":2,"output":2,"cost_usd":0.02}]}`,
		`{"at":"2026-12-23T08:05:00Z","role":"tas`, // cut by a crash
	}, "\n"))
	return dir, one, two
}

// row returns the cells of the line of out that starts with name.
func row(t *testing.T, out, name string) []string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		if l == name || strings.HasPrefix(l, name+" ") {
			return strings.Fields(strings.TrimPrefix(l, name))
		}
	}
	t.Fatalf("no row %q in:\n%s", name, out)
	return nil
}

func wantRow(t *testing.T, out, name string, want ...string) {
	t.Helper()
	if got := row(t, out, name); !slices.Equal(got, want) {
		t.Errorf("row %s = %q, want %q in:\n%s", name, got, want, out)
	}
}

// bfc-h5m2 AC-8: bfc usage sums the sessions per plan and per role, with a
// row for those of no plan, and says what the sums leave out.
func TestUsageSumsPerPlanAndPerRole(t *testing.T) {
	t.Parallel()
	dir, one, two := usageRepo(t)

	out := mustBfc(t, dir, "usage")

	wantRow(t, out, one, "3", "16", "300", "50", "49", "$0.7510")
	wantRow(t, out, two, "1", "1", "1", "1", "1", "$0.0100")
	wantRow(t, out, "no plan", "1", "2", "2", "2", "2", "$0.0200")
	wantRow(t, out, "task", "2", "11", "200", "30", "42", "$0.2510")
	wantRow(t, out, "review", "1", "5", "100", "20", "7", "$0.5000")
	wantRow(t, out, "total", "5", "19", "303", "53", "52", "$0.7810")
	if strings.Index(out, one) > strings.Index(out, "no plan") || strings.Index(out, "no plan") > strings.Index(out, two) {
		t.Errorf("the plans are not in the order of their cost:\n%s", out)
	}
	for _, want := range []string{"1 session reported nothing", "2 lines of the log could not be read", "API list prices"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
}

// bfc-h5m2 AC-8: for one plan there is a row per role, and what it leaves
// out counts only that plan.
func TestUsageOfOnePlan(t *testing.T) {
	t.Parallel()
	dir, one, two := usageRepo(t)

	out := mustBfc(t, dir, "usage", one)
	wantRow(t, out, "task", "2", "11", "200", "30", "42", "$0.2510")
	wantRow(t, out, "review", "1", "5", "100", "20", "7", "$0.5000")
	wantRow(t, out, "total", "3", "16", "300", "50", "49", "$0.7510")
	if strings.Contains(out, two) || strings.Contains(out, "grill") || !strings.Contains(out, "1 session reported nothing") {
		t.Errorf("the usage of %s:\n%s", one, out)
	}

	if out := mustBfc(t, dir, "usage", two); strings.Contains(out, "reported nothing") {
		t.Errorf("the usage of %s speaks of a session of another plan:\n%s", two, out)
	}
	if out, err := bfcIn(t, dir, "usage", "bfc-none"); err == nil {
		t.Errorf("a plan that does not exist:\n%s", out)
	}
}

// bfc-h5m2 AC-8: --json has the same sums, and for one plan each session.
func TestUsageJSON(t *testing.T) {
	t.Parallel()
	dir, one, _ := usageRepo(t)
	type sum struct {
		Name        string  `json:"name"`
		Sessions    int     `json:"sessions"`
		NotReported int     `json:"not_reported"`
		Input       int64   `json:"input"`
		CacheRead   int64   `json:"cache_read"`
		CacheWrite  int64   `json:"cache_write"`
		Output      int64   `json:"output"`
		CostUSD     float64 `json:"cost_usd"`
	}
	var got struct {
		Plans, Roles []sum
		Total        sum
		Log          []usageLine
		Unreadable   int `json:"unreadable_lines"`
	}
	read := func(args ...string) {
		got.Plans, got.Roles, got.Log = nil, nil, nil
		if err := json.Unmarshal([]byte(mustBfc(t, dir, append(args, "--json")...)), &got); err != nil {
			t.Fatal(err)
		}
	}

	read("usage")
	if len(got.Plans) != 3 || got.Plans[1].Name != "" || len(got.Roles) != 4 || got.Unreadable != 2 || len(got.Log) != 0 {
		t.Errorf("usage --json = %+v", got)
	}
	p := got.Plans[0]
	if math.Abs(p.CostUSD-0.751) > 1e-9 {
		t.Errorf("cost of %s = %v, want 0.751", one, p.CostUSD)
	}
	if p.CostUSD = 0; p != (sum{Name: one, Sessions: 3, NotReported: 1, Input: 16, CacheRead: 300, CacheWrite: 50, Output: 49}) {
		t.Errorf("sums of %s = %+v", one, p)
	}

	read("usage", one)
	if len(got.Plans) != 0 || len(got.Log) != 3 || got.Log[0].Task != "T-1" || len(got.Log[0].Models) != 2 || got.Log[1].Reported || got.Total.Sessions != 3 {
		t.Errorf("usage %s --json = %+v", one, got)
	}
}

// bfc-h5m2 AC-7: without a log there is nothing to sum; a log that cannot be
// read is an error of bfc usage only.
func TestUsageWithoutAReadableLog(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := newPlan(t, dir, "Payments")
	for _, args := range [][]string{{"usage"}, {"usage", short}} {
		if out := mustBfc(t, dir, args...); !strings.Contains(out, "No session is logged") {
			t.Errorf("%q without a log:\n%s", args, out)
		}
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "usage", "--json")), &got); err != nil || got["plans"] == nil || got["roles"] == nil {
		t.Errorf("usage --json without a log = %v, %v; want empty lists", got, err)
	}

	if err := os.MkdirAll(usageFile(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := bfcIn(t, dir, "usage"); err == nil || !strings.Contains(out+err.Error(), filepath.Base(usageFile(dir))) {
		t.Errorf("a log that cannot be read: err = %v\n%s", err, out)
	}
	mustBfc(t, dir, "show", short)
}
