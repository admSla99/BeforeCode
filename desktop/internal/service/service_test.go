package service

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

var fakeBfc, realBfc string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakebfc")
	if err != nil {
		panic(err)
	}
	fakeBfc = filepath.Join(dir, "bfc")
	if runtime.GOOS == "windows" {
		fakeBfc += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", fakeBfc, "../bfccli/testdata/fakebfc").CombinedOutput(); err != nil {
		panic(string(out))
	}
	// The real bfc of this repository, for the tests in two clones.
	realBfc = filepath.Join(dir, "realbfc")
	if runtime.GOOS == "windows" {
		realBfc += ".exe"
	}
	build := exec.Command("go", "build", "-o", realBfc, "./cmd/bfc")
	build.Dir = "../../.."
	if out, err := build.CombinedOutput(); err != nil {
		panic(string(out))
	}
	// Git as in e2e/: no global or system config; the developers are
	// people, not agents.
	empty := filepath.Join(dir, "gitconfig")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		panic(err)
	}
	_ = os.Setenv("GIT_CONFIG_GLOBAL", empty)
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	_ = os.Unsetenv("CLAUDECODE")
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func newService(t *testing.T, r *bfccli.Runner, chosen string) *Service {
	t.Helper()
	s := New(r, filepath.Join(t.TempDir(), "BeforeCode", "settings.json"), func() (string, error) { return chosen, nil })
	// A test with the real bfc must not start a First mate turn, which would
	// run Claude Code; the tests of firstmate.go turn this on with a fake bfc.
	s.firstmate.auto = false
	// Nor does it look for changes of the work, unless it says how often.
	s.work.interval = time.Hour
	return s
}

// AC-2: the version of bfc, or that it was not found and where to get it.
func TestBfcStatus(t *testing.T) {
	t.Parallel()
	if st := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Bfc(); !st.Found || st.Version != "v9.9.9" {
		t.Errorf("found: %+v", st)
	}
	st := newService(t, nil, "").Bfc()
	if st.Found || !strings.Contains(st.Error, "not found") || st.InstallURL == "" {
		t.Errorf("missing: %+v", st)
	}
	// bfc-bmqj AC-2: the window names the places New looked.
	nf := fmt.Errorf("%w: looked in /Applications, PATH", bfccli.ErrNotFound)
	st = newService(t, &bfccli.Runner{NotFound: nf}, "").Bfc()
	if st.Found || st.Error != nf.Error()+"." {
		t.Errorf("missing with places: %+v", st)
	}
}

// AC-3: the plans as bfc list --json prints them, in its order.
func TestPlansInTheOrderOfBfc(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	list := `[{"id":"01","short_id":"bfc-2bbb","state":"in-review","title":"Second","labels":[],"author":{"name":"Ada","email":"ada@example.com"},"last_activity":"2026-12-08T10:00:00Z","approvals":0,"required_approvals":1,"tasks":[]},
{"id":"02","short_id":"bfc-1aaa","state":"draft","title":"First","labels":["x"],"author":{"name":"Ben","email":"ben@example.com"},"last_activity":"2026-12-07T10:00:00Z","approvals":0,"required_approvals":1,"tasks":[]}]`
	if err := os.WriteFile(filepath.Join(repo, "list_--json.json"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	plans, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Plans(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].ShortID != "bfc-2bbb" || plans[0].Title != "Second" || plans[0].State != "in-review" ||
		plans[0].Author.Name != "Ada" || plans[1].ShortID != "bfc-1aaa" || plans[1].Labels[0] != "x" {
		t.Errorf("plans %+v", plans)
	}
	if err := os.WriteFile(filepath.Join(repo, "list_--json.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if plans, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Plans(repo); err != nil || plans == nil || len(plans) != 0 {
		t.Errorf("no plans: %#v, %v", plans, err)
	}
}

// AC-4: bfc's error text comes back as the error.
func TestPlansCarryBfcsError(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "list_--json.err"), []byte("Error: not a git repository (or any of the parent directories)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Plans(repo)
	if err == nil || err.Error() != "not a git repository (or any of the parent directories)" {
		t.Errorf("error %v", err)
	}
	if _, err := newService(t, nil, "").Plans(repo); !errors.Is(err, bfccli.ErrNotFound) {
		t.Errorf("without bfc: %v", err)
	}
}

// AC-5: the chosen repository is the last one on the next start; a
// cancelled choice changes nothing.
func TestTheLastRepositoryIsRemembered(t *testing.T) {
	t.Parallel()
	settings := filepath.Join(t.TempDir(), "BeforeCode", "settings.json")
	chosen := "C:/work/shop"
	s := New(nil, settings, func() (string, error) { return chosen, nil })
	if s.LastRepository() != "" {
		t.Error("a repository before any choice")
	}
	if got, err := s.ChooseRepository(); err != nil || got != chosen {
		t.Fatalf("choose: %q, %v", got, err)
	}
	restarted := New(nil, settings, func() (string, error) { return "", nil })
	if got := restarted.LastRepository(); got != chosen {
		t.Errorf("after a restart: %q", got)
	}
	if got, err := restarted.ChooseRepository(); err != nil || got != "" || restarted.LastRepository() != chosen {
		t.Errorf("cancelled: %q, %v, last %q", got, err, restarted.LastRepository())
	}
}

// bfc-9gfj: Plan decodes bfc show --json.
func TestPlanDecodesShow(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	show := `{"id":"01","short_id":"bfc-1aaa","state":"in-review","title":"Pay","labels":["x"],"author":{"name":"Ada","email":"ada@example.com"},
"created":"2026-12-01T10:00:00Z","intent":"---\ntitle: Pay\n---\n\n## Problem\n","plan":"## Context\n","acceptance_criteria":["AC-1"],
"refs":[{"label":"intent.md","ref":"intent.md"}],"viewer":{"name":"Ben","email":"ben@example.com"}}`
	if err := os.WriteFile(filepath.Join(repo, "show_bfc-1aaa_--json.json"), []byte(show), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := newService(t, &bfccli.Runner{Path: fakeBfc}, "").Plan(repo, "bfc-1aaa")
	if err != nil {
		t.Fatal(err)
	}
	if p.ShortID != "bfc-1aaa" || p.Created == nil || *p.Created != "2026-12-01T10:00:00Z" || p.Plan == nil || *p.Plan != "## Context\n" ||
		p.Viewer.Email != "ben@example.com" || p.Author.Name != "Ada" || len(p.Refs) != 1 || p.AcceptanceCriteria[0] != "AC-1" {
		t.Errorf("plan %+v", p)
	}
}
