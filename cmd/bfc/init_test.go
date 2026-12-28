package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/room"
	"github.com/admSla99/BeforeCode/internal/store"
)

const plansRef = "refs/beforecode/plans"

// TestMain isolates every git subprocess from the developer's own git
// configuration.
func TestMain(m *testing.M) {
	// A bfc in a test that starts a runner of its own without binaryIn starts
	// this binary as "run <id>", which would run every test once more.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		println("the test binary is not bfc: use binaryIn")
		os.Exit(2)
	}
	dir, err := os.MkdirTemp("", "bfc-cmd-test")
	if err != nil {
		panic(err)
	}
	fixtureRoot = filepath.Join(dir, "fixtures")
	if err := os.Mkdir(fixtureRoot, 0o755); err != nil {
		panic(err)
	}
	gitConfig := filepath.Join(dir, "gitconfig")
	// Maintenance outlives the git command that starts it, and changes a
	// repository while a test copies or removes it (issue #338).
	if err := os.WriteFile(gitConfig, []byte("[maintenance]\n\tauto = false\n"), 0o600); err != nil {
		panic(err)
	}
	// No test runs the real gh, which would go to the network: bfc shows
	// merged pull requests of every in-progress plan (plan bfc-1qqj), so a
	// test that wants gh sets the fake with useFakeGh.
	noGh := filepath.Join(dir, "no-gh-here")
	// The worktrees of Tasks go beneath the test's directory, not the
	// developer's home; each clone gets its own directory there.
	worktrees := filepath.Join(dir, "worktrees")
	for k, v := range map[string]string{"GIT_CONFIG_GLOBAL": gitConfig, "GIT_CONFIG_NOSYSTEM": "1", ghEnv: noGh, store.WorktreesEnv: worktrees} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	// Tests that want bfc inside an agent say so with setEnv; the tests
	// themselves may run inside Claude Code, which sets CLAUDECODE.
	if err := os.Unsetenv(agentEnv); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// bfcIn runs bfc with args in dir and returns its combined output. bfc
// gets the test's environment (setEnv), not the process's working directory,
// so tests can run in parallel.
func bfcIn(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd("dev")
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(inPlace(t, dir))
	return out.String(), err
}

// noConfigDir is a user config directory that does not exist.
var noConfigDir = filepath.Join(os.TempDir(), "bfc-test-no-config-dir")

// inPlace returns a context in which bfc commands run in dir with the
// test's environment.
func inPlace(t *testing.T, dir string) context.Context {
	// No user config directory: bfc doctor does not read the user's real one.
	return withPlace(context.Background(), place{dir: dir, env: envOf(t), configDir: noConfigDir, room: roomIn(t)})
}

// testRooms holds, per test, what a reading of the computer finds.
var testRooms sync.Map // *testing.T → func() (room.Reading, error)

// setRoom says for the commands of the test what a reading finds.
func setRoom(t *testing.T, read func() (room.Reading, error)) {
	t.Helper()
	if _, loaded := testRooms.Swap(t, read); !loaded {
		t.Cleanup(func() { testRooms.Delete(t) })
	}
}

// roomFor makes a reading of a computer with room for n Crewmates of the clone.
// It is older than all of them, so each at work counts and no test waits until
// one settled.
func roomFor(n int) (room.Reading, error) {
	return room.Reading{Began: time.Unix(0, 0), Idle: float64(n) * room.Processors / 0.8, Processors: 1000, Available: 1 << 50, Installed: 1 << 50}, nil
}

// roomIn reads what the test said last, by default room for many: how loaded
// the computer of the tests is must not matter.
func roomIn(t *testing.T) func(context.Context) (room.Reading, error) {
	return func(context.Context) (room.Reading, error) {
		if read, ok := testRooms.Load(t); ok {
			return read.(func() (room.Reading, error))()
		}
		return roomFor(100)
	}
}

// testEnvs holds, per test, the environment variables that bfc and git get
// on top of the process environment. It replaces t.Setenv, which forbids
// t.Parallel.
var testEnvs sync.Map // *testing.T → *testEnv

type testEnv struct {
	mu   sync.Mutex
	vars map[string]string
}

// setEnv sets an environment variable for the bfc and git commands the test
// runs from now on.
func setEnv(t *testing.T, name, value string) {
	t.Helper()
	v, loaded := testEnvs.LoadOrStore(t, &testEnv{vars: map[string]string{}})
	if !loaded {
		t.Cleanup(func() { testEnvs.Delete(t) })
	}
	e := v.(*testEnv)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.vars[name] = value
}

// envOf returns the variables set with setEnv as NAME=value.
func envOf(t *testing.T) []string {
	v, ok := testEnvs.Load(t)
	if !ok {
		return nil
	}
	e := v.(*testEnv)
	e.mu.Lock()
	defer e.mu.Unlock()
	env := make([]string, 0, len(e.vars))
	for k, val := range e.vars {
		env = append(env, k+"="+val)
	}
	return env
}

// gitIn runs git in dir and returns its trimmed output.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitTryEnv(dir, envOf(t), args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

// gitInStdin runs git in dir with stdin and returns its trimmed output.
func gitInStdin(t *testing.T, dir, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), envOf(t)...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func gitTry(dir string, args ...string) (string, error) {
	return gitTryEnv(dir, nil, args...)
}

func gitTryEnv(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		err = errors.New(err.Error() + ": " + string(exitErr.Stderr))
	}
	return strings.TrimSpace(string(out)), err
}

// newClone creates a bare repository standing in for GitHub and a clone of
// it with one commit, and returns the clone and the bare repository.
func newClone(t *testing.T) (clone, bare string) {
	t.Helper()
	dir := copyFixture(t, "clone", buildClone)
	return filepath.Join(dir, "work"), filepath.Join(dir, "remote.git")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInitCreatesConfigTemplatesAndPlansRefWithoutCommitting(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	head := gitIn(t, clone, "rev-parse", "HEAD")
	defaults, err := filepath.Abs(filepath.Join("..", "..", ".beforecode", "templates"))
	if err != nil {
		t.Fatal(err)
	}

	out, err := bfcIn(t, clone, "init")
	if err != nil {
		t.Fatalf("bfc init: %v\n%s", err, out)
	}

	cfg, err := config.Parse([]byte(readFile(t, filepath.Join(clone, ".beforecode", "config.yaml"))))
	if err != nil {
		t.Fatalf("config.yaml: %v", err)
	}
	if want := (config.Config{RequiredApprovals: 1, SyncEnabled: true, Remote: "origin", SyncInterval: config.DefaultSyncInterval, ClaudeCommand: "claude"}); !reflect.DeepEqual(cfg, want) {
		t.Errorf("config = %+v, want %+v", cfg, want)
	}
	// Issue #223: init writes the current config version without optional exempt paths.
	if data := readFile(t, filepath.Join(clone, ".beforecode", "config.yaml")); !strings.Contains(data, "version: 13\n") || strings.Contains(data, "exempt") {
		t.Errorf("config.yaml is not version 13 without exempt paths:\n%s", data)
	}
	for _, name := range []string{"intent.md", "plan.md"} {
		want := readFile(t, filepath.Join(defaults, name))
		if got := readFile(t, filepath.Join(clone, ".beforecode", "templates", name)); got != want {
			t.Errorf("template %s differs from the default:\n%s", name, got)
		}
	}
	if got := gitIn(t, clone, "show", plansRef+":format-version"); got != "2" {
		t.Errorf("format-version = %q, want %q", got, "2")
	}
	if got := gitIn(t, clone, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved from %s to %s: init must not commit", head, got)
	}
	if st := gitIn(t, clone, "status", "--porcelain"); st != "?? .beforecode/" {
		t.Errorf("git status = %q, want only the untracked .beforecode/", st)
	}
	for _, want := range []string{"git add .beforecode", "bfc push"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not tell the user %q:\n%s", want, out)
		}
	}
}

func fetchRefspecs(t *testing.T, clone string) []string {
	t.Helper()
	out, err := gitTry(clone, "config", "--get-all", "remote.origin.fetch")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(out, "\n")
}

func TestInitAddsTheFetchRefspecOnce(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)

	for range 2 {
		if out, err := bfcIn(t, clone, "init"); err != nil {
			t.Fatalf("bfc init: %v\n%s", err, out)
		}
	}

	n := 0
	for _, r := range fetchRefspecs(t, clone) {
		if r == "+refs/beforecode/*:refs/beforecode-remote/*" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("plans refspec appears %d times in %q, want once", n, fetchRefspecs(t, clone))
	}
}

func TestInitTwiceKeepsEverythingAndSaysSo(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	if out, err := bfcIn(t, clone, "init"); err != nil {
		t.Fatalf("first bfc init: %v\n%s", err, out)
	}
	// The user has edited their config and a template since.
	cfgPath := filepath.Join(clone, ".beforecode", "config.yaml")
	edited := strings.Replace(readFile(t, cfgPath), "required_approvals: 1", "required_approvals: 2", 1)
	writeFile(t, cfgPath, edited)
	tplPath := filepath.Join(clone, ".beforecode", "templates", "plan.md")
	writeFile(t, tplPath, "my template\n")
	tip := gitIn(t, clone, "rev-parse", plansRef)

	out, err := bfcIn(t, clone, "init")
	if err != nil {
		t.Fatalf("second bfc init: %v\n%s", err, out)
	}

	if got := readFile(t, cfgPath); got != edited {
		t.Errorf("config.yaml was overwritten:\n%s", got)
	}
	if got := readFile(t, tplPath); got != "my template\n" {
		t.Errorf("plan.md template was overwritten:\n%s", got)
	}
	if got := gitIn(t, clone, "rev-parse", plansRef); got != tip {
		t.Errorf("plans ref moved from %s to %s", tip, got)
	}
	for _, want := range []string{".beforecode/config.yaml", ".beforecode/templates/plan.md", plansRef, "refspec"} {
		if !lineHas(out, "kept", want) {
			t.Errorf("output does not report %s as kept:\n%s", want, out)
		}
	}
}

// lineHas reports whether one line of out contains both words.
func lineHas(out, a, b string) bool {
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, a) && strings.Contains(line, b) {
			return true
		}
	}
	return false
}

func TestInitRefusesWhenTheRemoteAlreadyHasPlans(t *testing.T) {
	t.Parallel()
	first, bare := newClone(t)
	if out, err := bfcIn(t, first, "init"); err != nil {
		t.Fatalf("bfc init: %v\n%s", err, out)
	}
	gitIn(t, first, "push", "-q", "origin", plansRef)
	second := filepath.Join(t.TempDir(), "second")
	gitIn(t, ".", "clone", "-q", bare, second)

	out, err := bfcIn(t, second, "init")

	if err == nil {
		t.Fatalf("bfc init succeeded although origin has plans:\n%s", out)
	}
	if !strings.Contains(out, "bfc bootstrap") {
		t.Errorf("output does not point to bfc bootstrap:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(second, ".beforecode")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("refused init left .beforecode behind (stat: %v)", err)
	}
	if _, err := gitTry(second, "rev-parse", "--verify", "--quiet", plansRef); err == nil {
		t.Error("refused init created the plans ref")
	}
}

func TestInitFailsWhenTheRemoteCannotBeReached(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	gitIn(t, clone, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))

	out, err := bfcIn(t, clone, "init")

	if err == nil {
		t.Fatalf("bfc init succeeded with an unreachable remote:\n%s", out)
	}
	if !strings.Contains(out, "--local") {
		t.Errorf("output does not suggest --local:\n%s", out)
	}
}

func TestInitFailsWhenTheRemoteDoesNotExist(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)

	out, err := bfcIn(t, clone, "init", "--remote", "upstream")

	if err == nil {
		t.Fatalf("bfc init succeeded with a missing remote:\n%s", out)
	}
	for _, want := range []string{`remote "upstream" does not exist`, "--remote", "--local"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not mention %q:\n%s", want, out)
		}
	}
}

func TestInitWithAnotherRemote(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	gitIn(t, clone, "remote", "rename", "origin", "upstream")

	if out, err := bfcIn(t, clone, "init", "--remote", "upstream"); err != nil {
		t.Fatalf("bfc init --remote upstream: %v\n%s", err, out)
	}

	cfg, err := config.Parse([]byte(readFile(t, filepath.Join(clone, ".beforecode", "config.yaml"))))
	if err != nil || cfg.Remote != "upstream" {
		t.Errorf("config = %+v, %v; want remote upstream", cfg, err)
	}
	if got := gitIn(t, clone, "config", "--get-all", "remote.upstream.fetch"); !strings.Contains(got, "refs/beforecode/*") {
		t.Errorf("upstream fetch refspecs = %q", got)
	}
}

func TestInitLocalSkipsRemoteAndRecordsSyncOff(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "user.name", "Ada Lovelace")
	gitIn(t, dir, "config", "user.email", "ada@example.com")

	out, err := bfcIn(t, dir, "init", "--local")
	if err != nil {
		t.Fatalf("bfc init --local: %v\n%s", err, out)
	}

	cfg, err := config.Parse([]byte(readFile(t, filepath.Join(dir, ".beforecode", "config.yaml"))))
	if err != nil {
		t.Fatal(err)
	}
	if want := (config.Config{RequiredApprovals: 1, ClaudeCommand: "claude"}); !reflect.DeepEqual(cfg, want) {
		t.Errorf("config = %+v, want %+v", cfg, want)
	}
	if got := gitIn(t, dir, "show", plansRef+":format-version"); got != "2" {
		t.Errorf("format-version = %q", got)
	}
	if got, _ := gitTry(dir, "config", "--get-regexp", `^remote\.`); got != "" {
		t.Errorf("init --local touched remote config: %q", got)
	}
	if strings.Contains(out, "bfc push") {
		t.Errorf("init --local tells the user to push:\n%s", out)
	}
}

func TestInitOutsideAGitRepositoryFailsClearly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	out, err := bfcIn(t, dir, "init")

	if err == nil {
		t.Fatalf("bfc init succeeded outside a repository:\n%s", out)
	}
	if !strings.Contains(out, "not inside a git working tree") {
		t.Errorf("output does not say why:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".beforecode")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("init left .beforecode behind outside a repository")
	}
}

func TestInitFromASubdirectoryWritesAtTheRepositoryRoot(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	sub := filepath.Join(clone, "src", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	if out, err := bfcIn(t, sub, "init"); err != nil {
		t.Fatalf("bfc init: %v\n%s", err, out)
	}

	if _, err := os.Stat(filepath.Join(clone, ".beforecode", "config.yaml")); err != nil {
		t.Errorf("config.yaml not at the repository root: %v", err)
	}
}

func TestInitWithAConfigInPlaceSaysFlagsAreIgnored(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	if out, err := bfcIn(t, clone, "init"); err != nil {
		t.Fatalf("bfc init: %v\n%s", err, out)
	}

	out, err := bfcIn(t, clone, "init", "--local")
	if err != nil {
		t.Fatalf("bfc init --local: %v\n%s", err, out)
	}

	if !strings.Contains(out, "--local is ignored") {
		t.Errorf("output does not say --local had no effect:\n%s", out)
	}
}

func TestInitWithAConfigNamingAMissingRemoteSaysHowToFixIt(t *testing.T) {
	t.Parallel()
	clone, _ := newClone(t)
	writeFile(t, filepath.Join(clone, ".beforecode", "config.yaml"), string(config.Render(
		config.Config{RequiredApprovals: 1, SyncEnabled: true, Remote: "upstream"})))

	out, err := bfcIn(t, clone, "init")

	if err == nil {
		t.Fatalf("bfc init succeeded with a missing remote:\n%s", out)
	}
	for _, want := range []string{"git remote add upstream", ".beforecode/config.yaml"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not mention %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "--local") {
		t.Errorf("output suggests a flag that has no effect here:\n%s", out)
	}
}
