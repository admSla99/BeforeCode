package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// fixtureRoot is the directory that holds the fixtures of this package run;
// TestMain sets it and removes it at the end.
var fixtureRoot string

// A fixture is a set of repositories made once per package run, the first
// time a test needs it. Each test gets its own copy, so tests share the cost
// of the setup but not the repositories.
type fixture struct {
	once sync.Once
	dir  string
	err  error
}

var fixtures sync.Map // name → *fixture

// copyFixture makes the fixture name with build if it does not exist yet,
// and copies it into a new temporary directory of the test, which it
// returns. build gets an empty directory and must not use a *testing.T,
// whose cleanup would remove the fixture after that test. Remote URLs
// must be written with forward slashes: copyFixture rewrites the fixture's
// path to the copy's in every git config file.
func copyFixture(t *testing.T, name string, build func(dir string) error) string {
	t.Helper()
	src, err := fixtureDir(name, build)
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	dst := t.TempDir()
	if err := copyTree(src, dst); err != nil {
		t.Fatalf("copy fixture %s: %v", name, err)
	}
	return dst
}

// fixtureDir makes the fixture name with build if it does not exist yet and
// returns its directory, which nobody may change: copy it first.
func fixtureDir(name string, build func(dir string) error) (string, error) {
	v, _ := fixtures.LoadOrStore(name, &fixture{})
	f := v.(*fixture)
	f.once.Do(func() {
		f.dir = filepath.Join(fixtureRoot, name)
		if f.err = os.Mkdir(f.dir, 0o755); f.err == nil {
			f.err = build(f.dir)
		}
	})
	return f.dir, f.err
}

// copyTree copies the files under src to dst, replacing the path src with
// dst (both with forward slashes) in files named config.
func copyTree(src, dst string) error {
	from, to := []byte(filepath.ToSlash(src)), []byte(filepath.ToSlash(dst))
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if d.Name() == "config" {
			data = bytes.ReplaceAll(data, from, to)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}

// gitSteps runs git commands in order and stops at the first failure.
func gitSteps(steps ...[]string) error {
	for _, s := range steps {
		if _, err := gitTry(s[0], s[1:]...); err != nil {
			return err
		}
	}
	return nil
}

// bfcRun runs bfc with args in dir, with the environment of the process,
// and returns its combined output.
func bfcRun(dir string, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(withPlace(context.Background(), place{dir: dir, configDir: noConfigDir}))
	return out.String(), err
}

// bfcSteps runs bfc commands in order, each in the directory given first,
// and stops at the first failure.
func bfcSteps(steps ...[]string) error {
	for _, s := range steps {
		if out, err := bfcRun(s[0], s[1:]...); err != nil {
			return fmt.Errorf("bfc %s: %w\n%s", strings.Join(s[1:], " "), err, out)
		}
	}
	return nil
}

// buildLocalRepo makes repo, a repository set up with bfc init --local.
func buildLocalRepo(dir string) error {
	repo := filepath.Join(dir, "repo")
	if err := gitSteps(
		[]string{dir, "init", "-q", "-b", "main", repo},
		[]string{repo, "config", "user.name", "Ada Lovelace"},
		[]string{repo, "config", "user.email", "ada@example.com"},
	); err != nil {
		return err
	}
	return bfcSteps([]string{repo, "init", "--local"})
}

// buildClone makes remote.git, a bare repository standing in for GitHub,
// and work, a clone of it with one commit.
func buildClone(dir string) error {
	bare := filepath.ToSlash(filepath.Join(dir, "remote.git"))
	clone := filepath.Join(dir, "work")
	if err := gitSteps(
		[]string{dir, "init", "-q", "--bare", "-b", "main", bare},
		[]string{dir, "init", "-q", "-b", "main", clone},
		[]string{clone, "config", "user.name", "Ada Lovelace"},
		[]string{clone, "config", "user.email", "ada@example.com"},
		[]string{clone, "remote", "add", "origin", bare},
	); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(clone, "README.md"), []byte("hello\n"), 0o600); err != nil {
		return err
	}
	return gitSteps(
		[]string{clone, "add", "README.md"},
		[]string{clone, "commit", "-q", "-m", "initial"},
		[]string{clone, "push", "-q", "origin", "main"},
	)
}

// buildTwoClones makes the clone of buildClone set up with bfc init and
// pushed, and ben, a second clone that pulled it.
func buildTwoClones(dir string) error {
	if err := buildClone(dir); err != nil {
		return err
	}
	ana, ben := filepath.Join(dir, "work"), filepath.Join(dir, "ben")
	if err := bfcSteps([]string{ana, "init"}, []string{ana, "push"}); err != nil {
		return err
	}
	if err := buildBenClone(dir); err != nil {
		return err
	}
	out, err := bfcRun(ben, "pull")
	if err == nil && !strings.Contains(out, "took the plans of origin") {
		err = fmt.Errorf("bfc pull: %s", out)
	}
	return err
}

// buildBenClone makes ben, a plain clone of remote.git with Ben's identity.
func buildBenClone(dir string) error {
	ben := filepath.Join(dir, "ben")
	return gitSteps(
		[]string{dir, "clone", "-q", filepath.ToSlash(filepath.Join(dir, "remote.git")), ben},
		[]string{ben, "config", "user.name", "Ben Bitdiddle"},
		[]string{ben, "config", "user.email", "ben@example.com"},
	)
}

// The plan-state fixtures are the repository of buildLocalRepo with the
// plan "Payments" by Ada in one state, and the file plan next to repo with
// its Short ID and ULID. The plan-state helpers (draftWithPlan,
// approvedTwoTasks, claimedPlan, approvedPlan) start from them instead of
// running the bfc commands in each test.

// buildDraft is the local repository with the draft "Payments" and
// validPlan as its plan.md.
func buildDraft(dir string) error {
	return buildPlan(dir, validPlan)
}

// buildApprovedTwoTasks is the draft with twoTasksPlan, submitted by Ada and
// approved by Jana; Ada is the git author again.
func buildApprovedTwoTasks(dir string) error {
	if err := buildPlan(dir, twoTasksPlan); err != nil {
		return err
	}
	return approveAsJana(dir)
}

// buildClaimed is buildApprovedTwoTasks with T-1 claimed by Ada.
func buildClaimed(dir string) error {
	if err := fromFixture(dir, "approved-two-tasks", buildApprovedTwoTasks); err != nil {
		return err
	}
	short, _, err := readPlanFile(dir)
	if err != nil {
		return err
	}
	return bfcSteps([]string{filepath.Join(dir, "repo"), "claim", short, "T-1"})
}

// buildApproved is the draft of buildDraft, approved by Jana and the
// Current plan (bfc use); Ada is the git author again.
func buildApproved(dir string) error {
	if err := fromFixture(dir, "draft", buildDraft); err != nil {
		return err
	}
	if err := approveAsJana(dir); err != nil {
		return err
	}
	short, _, err := readPlanFile(dir)
	if err != nil {
		return err
	}
	return bfcSteps([]string{filepath.Join(dir, "repo"), "use", short})
}

// buildPlan copies the local fixture into dir, creates the draft
// "Payments" with plan.md planMd, and writes the file plan.
func buildPlan(dir, planMd string) error {
	if err := fromFixture(dir, "local", buildLocalRepo); err != nil {
		return err
	}
	repo := filepath.Join(dir, "repo")
	out, err := bfcRun(repo, "new", "--no-edit", "Payments")
	if err != nil {
		return fmt.Errorf("bfc new: %w\n%s", err, out)
	}
	short := strings.Fields(out)[0]
	plans, err := gitTry(repo, "ls-tree", "--name-only", plansRef+":"+core.PlansDir)
	if err != nil {
		return err
	}
	id, err := ulid.ParseStrict(plans)
	if err != nil {
		return fmt.Errorf("the fixture has more than one plan: %w", err)
	}
	s, err := store.Open(repo)
	if err != nil {
		return err
	}
	if _, err := s.Write(context.Background(), "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(planMd)}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "plan"), []byte(short+" "+id.String()+"\n"), 0o600)
}

// approveAsJana submits the plan of the fixture in dir as Ada and approves
// it as Jana; Ada is the git author again.
func approveAsJana(dir string) error {
	short, _, err := readPlanFile(dir)
	if err != nil {
		return err
	}
	repo := filepath.Join(dir, "repo")
	if err := bfcSteps([]string{repo, "submit", short}); err != nil {
		return err
	}
	if err := gitAs(repo, janaP); err != nil {
		return err
	}
	if err := bfcSteps([]string{repo, "approve", short}); err != nil {
		return err
	}
	return gitAs(repo, adaP)
}

// gitAs makes repo's git act as p, like as.
func gitAs(repo string, p core.Person) error {
	return gitSteps(
		[]string{repo, "config", "user.name", p.Name},
		[]string{repo, "config", "user.email", p.Email},
	)
}

// fromFixture copies the fixture name into dir, to build another on it.
func fromFixture(dir, name string, build func(dir string) error) error {
	src, err := fixtureDir(name, build)
	if err != nil {
		return err
	}
	return copyTree(src, dir)
}

// readPlanFile reads the Short ID and ULID a plan-state fixture in dir (or
// its copy) wrote into the file plan.
func readPlanFile(dir string) (short string, id ulid.ULID, err error) {
	data, err := os.ReadFile(filepath.Join(dir, "plan"))
	if err != nil {
		return "", ulid.ULID{}, err
	}
	f := strings.Fields(string(data))
	if len(f) != 2 {
		return "", ulid.ULID{}, fmt.Errorf("plan file %q", data)
	}
	id, err = ulid.ParseStrict(f[1])
	return f[0], id, err
}

// copyPlanFixture copies the plan-state fixture name and returns the
// copy's repository with the plan's Short ID and ULID.
func copyPlanFixture(t *testing.T, name string, build func(dir string) error) (dir, short string, id ulid.ULID) {
	t.Helper()
	root := copyFixture(t, name, build)
	short, id, err := readPlanFile(root)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "repo"), short, id
}

// fetchPlanFixture brings the plans ref of the plan-state fixture name into
// dir and returns the plan's Short ID and ULID. It does so only when dir is
// still the fresh repository of newLocalRepo: the fixture grew from it, so
// the fetch is a fast-forward then and is refused when dir has plans of
// its own. ok says whether it did.
func fetchPlanFixture(t *testing.T, dir, name string, build func(dir string) error) (short string, id ulid.ULID, ok bool) {
	t.Helper()
	root, err := fixtureDir(name, build)
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	src := filepath.ToSlash(filepath.Join(root, "repo"))
	if _, err := gitTryEnv(dir, envOf(t), "fetch", "-q", src, plansRef+":"+plansRef); err != nil {
		return "", ulid.ULID{}, false
	}
	short, id, err = readPlanFile(root)
	if err != nil {
		t.Fatal(err)
	}
	return short, id, true
}

// writeManyFiles writes files into the plans ref of repo in one commit
// with six git commands, for test setups with hundreds of plans:
// store.Write starts git once per file, which takes minutes on Windows.
// It passes no path on a command line, so the number of files has no
// limit. It does not check what store.Write checks.
func writeManyFiles(repo string, env []string, message string, files map[string][]byte) error {
	tmp, err := os.MkdirTemp("", "bfc-many-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	paths := slices.Sorted(maps.Keys(files))
	var list strings.Builder
	for i, p := range paths {
		f := filepath.Join(tmp, strconv.Itoa(i))
		if err := os.WriteFile(f, files[p], 0o600); err != nil {
			return err
		}
		list.WriteString(f + "\n")
	}
	out, err := gitTryStdin(repo, env, list.String(), "hash-object", "-w", "--stdin-paths")
	if err != nil {
		return err
	}
	blobs := strings.Fields(out)
	if len(blobs) != len(paths) {
		return fmt.Errorf("hash-object: %d blobs for %d files", len(blobs), len(paths))
	}
	parent, err := gitTryEnv(repo, env, "rev-parse", "--verify", plansRef)
	if err != nil {
		return err
	}
	idx := append(slices.Clone(env), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))
	if _, err := gitTryEnv(repo, idx, "read-tree", parent); err != nil {
		return err
	}
	var info strings.Builder
	for i, p := range paths {
		fmt.Fprintf(&info, "100644 %s\t%s\x00", blobs[i], p)
	}
	if _, err := gitTryStdin(repo, idx, info.String(), "update-index", "-z", "--index-info"); err != nil {
		return err
	}
	tree, err := gitTryEnv(repo, idx, "write-tree")
	if err != nil {
		return err
	}
	commit, err := gitTryEnv(repo, env, "commit-tree", tree, "-p", parent, "-m", message)
	if err != nil {
		return err
	}
	_, err = gitTryEnv(repo, env, "update-ref", "-m", "bfc: "+message, plansRef, commit, parent)
	return err
}

// gitTryStdin runs git in dir with env and stdin and returns its trimmed
// output.
func gitTryStdin(dir string, env []string, stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %v: %w: %s", args, err, stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

// Git maintenance runs detached and outlives the command that starts it, so
// it would change a fixture while copyTree reads it (issue #338). Git's trace
// shows its start on both sides of a push: in the clone, and in the bare
// remote, where receive-pack starts it.
func TestNoGitMaintenanceRunsInAFixture(t *testing.T) {
	t.Parallel()
	dir, _ := newClone(t)
	trace := filepath.Join(t.TempDir(), "trace")
	setEnv(t, "GIT_TRACE", trace)
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "second")
	gitIn(t, dir, "push", "-q", "origin", "main")
	mustBfc(t, dir, "init")
	mustBfc(t, dir, "push")
	data, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "built-in: git receive-pack") {
		t.Fatalf("the trace does not show the receiving side of a push:\n%s", data)
	}
	for line := range strings.Lines(string(data)) {
		if strings.Contains(line, "git maintenance run") || strings.Contains(line, "git gc") {
			t.Errorf("git started maintenance: %s", line)
		}
	}
}
