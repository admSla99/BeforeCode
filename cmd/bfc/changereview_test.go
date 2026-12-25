package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #231, ADR 0040, ADR 0041: the Change review. The reviewer and the
// fix session are the fake Claude Code of the adapter tests, which plays the
// answers each test writes; no model is called, so these tests show what bfc
// does with an answer, not that a model reviews well.

// claudeStart is one start of the fake Claude Code, read from its log.
type claudeStart struct {
	dir    string
	opts   []string
	prompt string
}

// role says what the session is by its prompt: review, fix or other.
func (c claudeStart) role() string {
	switch {
	case strings.HasPrefix(c.prompt, "You review the change"):
		return "review"
	case strings.HasPrefix(c.prompt, "A Change review"):
		return "fix"
	}
	return "other"
}

func (c claudeStart) tools() []string {
	i := slices.Index(c.opts, "--allowedTools")
	if i < 0 {
		return nil
	}
	return c.opts[i+1:]
}

// startsOf reads every session the fake Claude Code started, oldest first.
func startsOf(t *testing.T, log string) []claudeStart {
	t.Helper()
	data, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []claudeStart
	for _, block := range strings.Split("\n"+strings.TrimSpace(string(data)), "\nstart\n")[1:] {
		lines := strings.Split(block, "\n")
		i := slices.Index(lines, "--")
		if i < 1 {
			t.Fatalf("no -- in %q", lines)
		}
		out = append(out, claudeStart{dir: strings.TrimPrefix(lines[0], "dir="), opts: lines[1:i], prompt: strings.Join(lines[i+1:], "\n")})
	}
	return out
}

func rolesOf(starts []claudeStart) []string {
	var out []string
	for _, s := range starts {
		out = append(out, s.role())
	}
	return out
}

// answerFile writes the stream-json result a reviewer ends with: the
// answer, in a json fence, as a turn prints it.
func answerFile(t *testing.T, dir string, name, answer string) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{
		"type": "result", "subtype": "success", "is_error": false, "session_id": "review-" + name,
		"result": "I read the change.\n\n```json\n" + answer + "\n```",
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name+".jsonl")
	writeFile(t, path, string(line)+"\n")
	return path
}

const (
	passAnswer  = `{"verdict":"pass","summary":"The change meets its criteria.","findings":[{"severity":"advice","file":"T-1.txt","line":1,"text":"Name the file after what it holds."}]}`
	blockAnswer = `{"verdict":"blocking","summary":"AC-1 is not met.","findings":[{"severity":"blocking","file":"T-2.txt","line":1,"text":"The invalid card still returns 200."},{"severity":"advice","text":"Add a table test."}]}`
)

// reviewSessions is the script of the fake Claude Code in a review test: the
// n-th reviewer plays answers[n] (the last one repeats), a fix session
// commits fix.txt in its worktree, and any other session works a Task as
// sessionScript does. It returns the log the fake writes its starts to.
func reviewSessions(t *testing.T, answers ...string) (startsLog string) {
	t.Helper()
	tmp := t.TempDir()
	var files []string
	for i, a := range answers {
		files = append(files, filepath.ToSlash(answerFile(t, tmp, fmt.Sprintf("answer-%d", i+1), a)))
	}
	counter := filepath.ToSlash(filepath.Join(tmp, "reviews"))
	script := `case "$FAKECLAUDE_PROMPT" in
"You review the change"*) n=$(cat '` + counter + `' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '` + counter + `'; set -- ` + strings.Join(quoted(files), " ") + `; [ $n -gt $# ] && n=$#; eval "echo fixture=\$$n"; exit 0;;
"A Change review"*) echo fixed >> fix.txt; git add fix.txt; git commit -qm "fix the review findings"; exit 0;;
esac; ` + sessionScript(t, filepath.Join(tmp, "sessions"))
	setEnv(t, "FAKECLAUDE_EXEC", script)
	startsLog = filepath.Join(tmp, "starts")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", startsLog)
	return startsLog
}

func quoted(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = "'" + s + "'"
	}
	return out
}

// shownReviews are the reviews bfc show --json lists.
func shownReviews(t *testing.T, dir, short string) []reviewJSON {
	t.Helper()
	var show struct {
		Reviews []reviewJSON `json:"reviews"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &show); err != nil {
		t.Fatal(err)
	}
	return show.Reviews
}

func verdictsOf(rs []reviewJSON) []string {
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("%d:%s", r.Round, r.Verdict))
	}
	return out
}

// reviewedRepo is a plan of two Tasks with the models of ADR 0041 set, in a
// repository without a remote. The first model runs the Tasks and the fix
// sessions, the last the reviewer.
func reviewedRepo(t *testing.T, answers ...string) (dir, short string, id ulid.ULID, starts string) {
	t.Helper()
	dir, short, id, _ = implementRepo(t)
	modelsConfig(t, dir, "[sonnet, opus]")
	starts = reviewSessions(t, answers...)
	return dir, short, id, starts
}

// AC-1, AC-3, AC-4: after the last Task the runner has a new session on the
// strongest model, with only the read-only tools, in a checkout of the plan
// branch review the change; bfc writes its verdict, which passes with advice,
// to reviews/<ULID>.md, and bfc show lists it with its round.
func TestRunReviewsTheChangeAfterTheLastTask(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, passAnswer)
	plan := short + "-payments"
	before := checkoutOf(t, dir)

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("the run failed: %v\n%s", err, out)
	}
	starts := startsOf(t, log)
	if got := rolesOf(starts); !slices.Equal(got, []string{"other", "other", "review"}) {
		t.Fatalf("sessions = %q, want the two Tasks, then the review", got)
	}
	rev := starts[2]
	if got := modelOf(rev.opts); got != "opus" {
		t.Errorf("the reviewer ran on %q, want the strongest model, opus", got)
	}
	if got := modelOf(starts[0].opts); got != "sonnet" {
		t.Errorf("a Task ran on %q, want the first model, sonnet", got)
	}
	want := []string{"Read", "Grep", "Glob", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git range-diff:*)", "Bash(bfc show:*)",
		"Bash(RTK_DISABLED=1 git diff:*)", "Bash(RTK_DISABLED=1 git log:*)", "Bash(RTK_DISABLED=1 git show:*)", "Bash(RTK_DISABLED=1 git range-diff:*)", "Bash(rtk bfc show:*)"}
	if !slices.Equal(rev.tools(), want) {
		t.Errorf("the reviewer's tools = %q, want %q", rev.tools(), want)
	}
	// bfc-zb1v AC-5: whatever the developer's own mode is, only the list counts.
	if i := slices.Index(rev.opts, "--permission-mode"); i < 0 || rev.opts[i+1] != "dontAsk" {
		t.Errorf("the reviewer's permission mode is not dontAsk: %q", rev.opts)
	}
	if !strings.HasSuffix(filepath.ToSlash(rev.dir), worktreeSuffix(short, "review")) {
		t.Errorf("the reviewer ran in %s, want the review worktree of %s", rev.dir, short)
	}
	for _, w := range []string{"`bfc show " + short + "`", "git diff ", "acceptance criteria"} {
		if !strings.Contains(rev.prompt, w) {
			t.Errorf("the reviewer's prompt lacks %q:\n%s", w, rev.prompt)
		}
	}
	rs := shownReviews(t, dir, short)
	if len(rs) != 1 || rs[0].Round != 1 || rs[0].Verdict != core.VerdictPass || rs[0].Model != "opus" {
		t.Fatalf("reviews = %+v, want round 1 passed on opus", rs)
	}
	if f := rs[0].Findings; len(f) != 1 || f[0].Severity != core.ReviewAdvice || f[0].File != "T-1.txt" || f[0].Line != 1 {
		t.Errorf("findings = %+v, want the advice with its file and line", f)
	}
	if rs[0].Head != gitIn(t, dir, "rev-parse", plan) {
		t.Errorf("the review read %s, want the plan branch's tip", rs[0].Head)
	}
	if shown := mustBfc(t, dir, "show", short); !strings.Contains(shown, "--- Change reviews ---") || !strings.Contains(shown, "Round 1  pass") || !strings.Contains(shown, "advice  T-1.txt:1: Name the file") {
		t.Errorf("bfc show lacks the review:\n%s", shown)
	}
	if got := checkoutOf(t, dir); got != before {
		t.Errorf("the review changed the developer's checkout:\n%s", got)
	}
	if branchExists(t, dir, core.ReviewBranchName(plan)) {
		t.Errorf("the branch of the review worktree is left")
	}
}

// AC-2: blocking Review findings start a fix session on the first model in
// the review worktree; its commits are merged into the plan branch, and the
// next round is told the previous findings and what to read since.
func TestBlockingFindingsStartAFixSessionAndAnotherRound(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, blockAnswer, passAnswer)
	plan := short + "-payments"

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("the run failed: %v\n%s", err, out)
	}
	starts := startsOf(t, log)
	if got := rolesOf(starts); !slices.Equal(got, []string{"other", "other", "review", "fix", "review"}) {
		t.Fatalf("sessions = %q, want review, fix, review", got)
	}
	fix := starts[3]
	if got := modelOf(fix.opts); got != "sonnet" {
		t.Errorf("the fix session ran on %q, want the first model, sonnet", got)
	}
	if !strings.HasSuffix(filepath.ToSlash(fix.dir), worktreeSuffix(short, "review")) {
		t.Errorf("the fix session ran in %s, want the review worktree", fix.dir)
	}
	if !slices.Contains(fix.tools(), "Bash(git commit:*)") || !strings.Contains(fix.prompt, "T-2.txt:1: The invalid card still returns 200.") || strings.Contains(fix.prompt, "table test") {
		t.Errorf("the fix session's tools or prompt are wrong (it must see the blocking finding only):\n%q\n%s", fix.tools(), fix.prompt)
	}
	if !slices.Contains(planFiles(t, dir, plan), "fix.txt") {
		t.Errorf("the fix is not merged into %s: %q", plan, planFiles(t, dir, plan))
	}
	rs := shownReviews(t, dir, short)
	if got := verdictsOf(rs); !slices.Equal(got, []string{"1:blocking", "2:pass"}) {
		t.Fatalf("reviews = %q, want round 1 blocking, round 2 pass", got)
	}
	if rs[0].Head == rs[1].Head {
		t.Errorf("round 2 read the same commit as round 1: %s", rs[1].Head)
	}
	second := starts[4].prompt
	for _, w := range []string{"This is round 2", "The invalid card still returns 200.", "git range-diff " + rs[0].Base + " " + rs[0].Head + " " + rs[1].Head, "git diff " + rs[0].Head + " " + rs[1].Head} {
		if !strings.Contains(second, w) {
			t.Errorf("round 2's prompt lacks %q:\n%s", w, second)
		}
	}
	if strings.Contains(starts[2].prompt, "This is round") {
		t.Errorf("round 1's prompt speaks of an earlier round:\n%s", starts[2].prompt)
	}
}

// AC-2, AC-3: at most 3 fix rounds; when the third still leaves blocking
// findings the plan is Blocked and the pull request is not opened.
func TestRunBlocksThePlanAfterThreeFixRounds(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, blockAnswer)
	state := func() planState {
		d := runDirIn(t, dir)
		st, _ := d.readState(short)
		return st
	}

	_, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("a blocked plan is the plan's end, not a failure of the run: %v", err)
	}
	starts := startsOf(t, log)
	if got := rolesOf(starts); !slices.Equal(got, []string{"other", "other", "review", "fix", "review", "fix", "review", "fix", "review"}) {
		t.Fatalf("sessions = %q, want 4 reviews and 3 fixes", got)
	}
	if st := state(); st.State != runBlocked || !strings.Contains(st.Message, "T-2.txt:1: The invalid card still returns 200.") || !strings.Contains(st.Message, "3 fix rounds") {
		t.Errorf("the plan's state = %+v, want Blocked with the last round's findings", st)
	}
	if got := verdictsOf(shownReviews(t, dir, short)); len(got) != 4 || got[3] != "4:blocking" {
		t.Errorf("reviews = %q, want four, the last blocking", got)
	}
}

// AC-3: with a remote, the plan branch is pushed and the pull request opened
// only after the review passed; a Blocked plan is neither pushed nor opened.
func TestPullRequestWaitsForAPassingReview(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		answers []string
		pushed  bool
		roles   []string
	}{
		{"passes", []string{passAnswer}, true, []string{"other", "other", "review", "other"}},
		{"blocked", []string{blockAnswer}, false, []string{"other", "other", "review", "fix", "review", "fix", "review", "fix", "review"}},
	} {
		ana, _, bare := twoClones(t)
		commit(t, ana)
		gitIn(t, ana, "push", "-q", "origin", "HEAD")
		short, _ := approvedTwoTasks(t, ana, "Payments")
		mustBfc(t, ana, "push")
		writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
			"version: 8\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n  models: [sonnet, opus]\n")
		setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
		log := reviewSessions(t, c.answers...)

		_, err := bfcIn(t, ana, "run", short)

		if err != nil {
			t.Fatalf("%s: the run failed: %v", c.name, err)
		}
		if got := rolesOf(startsOf(t, log)); !slices.Equal(got, c.roles) {
			t.Errorf("%s: sessions = %q, want %q", c.name, got, c.roles)
		}
		if pushed := branchExists(t, bare, short+"-payments"); pushed != c.pushed {
			t.Errorf("%s: plan branch pushed = %v, want %v", c.name, pushed, c.pushed)
		}
		if got := len(shownReviews(t, ana, short)); got == 0 {
			t.Errorf("%s: no review is shown after the push", c.name)
		}
	}
}

// AC-1: an answer bfc cannot read is a failed round: it is written as such,
// starts no fix session, and the pull request is not opened.
func TestAnUnreadableAnswerIsAFailedRound(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]string{
		"a verdict its findings contradict": `{"verdict":"pass","summary":"Fine.","findings":[{"severity":"blocking","text":"x"}]}`,
		"no JSON":                           `Looks fine to me.`,
	} {
		dir, short, _, log := reviewedRepo(t, answer)

		_, err := bfcIn(t, dir, "run", short)

		if err == nil || !strings.Contains(err.Error(), "round 1 of the Change review failed") {
			t.Fatalf("%s: the run's error = %v, want a failed round", name, err)
		}
		if got := rolesOf(startsOf(t, log)); !slices.Equal(got, []string{"other", "other", "review"}) {
			t.Errorf("%s: sessions = %q, want no fix session", name, got)
		}
		rs := shownReviews(t, dir, short)
		if len(rs) != 1 || rs[0].Verdict != core.VerdictFailed || rs[0].Round != 1 || !strings.Contains(rs[0].Summary, "cannot be read") {
			t.Errorf("%s: reviews = %+v, want one failed round with its reason", name, rs)
		}
		if st, _ := runDirIn(t, dir).readState(short); st.State != runFailed {
			t.Errorf("%s: the plan's state = %q, want failed", name, st.State)
		}
	}
}

// AC-1: bfc review runs one review by hand and prints it; with --no-fix a
// blocking finding fails the command and no fix session starts.
func TestReviewCommandReviewsOnceWithNoFix(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, passAnswer)
	if _, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatal(err)
	}
	log2 := reviewSessions(t, blockAnswer)

	out, err := bfcIn(t, dir, "review", short, "--no-fix", "--json")

	if err == nil || !strings.Contains(err.Error(), "1 blocking Review findings in round 1") {
		t.Fatalf("error = %v, want the blocking findings", err)
	}
	var got reviewOutputJSON
	if jerr := json.NewDecoder(strings.NewReader(out[strings.Index(out, "{"):])).Decode(&got); jerr != nil {
		t.Fatalf("output is not JSON: %v\n%s", jerr, out)
	}
	if got.Result != core.VerdictBlocking || len(got.Rounds) != 1 || got.Rounds[0].Round != 1 || len(got.Rounds[0].Findings) != 2 {
		t.Errorf("output = %+v", got)
	}
	if roles := rolesOf(startsOf(t, log2)); !slices.Equal(roles, []string{"review"}) {
		t.Errorf("sessions = %q, want one review", roles)
	}
	if verdicts := verdictsOf(shownReviews(t, dir, short)); !slices.Equal(verdicts, []string{"1:pass", "1:blocking"}) {
		t.Errorf("reviews = %q, want the run's pass, then this blocking one, both round 1", verdicts)
	}
	_ = log
}

// The runner does not review a plan branch that a review passed as it
// stands, as when the run ended in the push.
func TestRunDoesNotReviewAPassedBranchAgain(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, passAnswer)
	if _, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatal(err)
	}

	if _, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatal(err)
	}

	if got := rolesOf(startsOf(t, log)); !slices.Equal(got, []string{"other", "other", "review"}) {
		t.Errorf("sessions = %q, want one review in two runs", got)
	}
}

// ADR 0040: a plan branch that a checkout holds cannot be moved under it, so
// the fixes stay on the review branch and the review stops with how to merge.
func TestReviewStopsWhenTheCheckoutHoldsThePlanBranch(t *testing.T) {
	t.Parallel()
	dir, short, _, log := reviewedRepo(t, passAnswer)
	plan := short + "-payments"
	if _, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "switch", "-q", plan)
	reviewSessions(t, blockAnswer, passAnswer)

	_, err := bfcIn(t, dir, "review", short)

	if err == nil || !strings.Contains(err.Error(), "is checked out in") || !strings.Contains(err.Error(), "git merge "+core.ReviewBranchName(plan)) {
		t.Fatalf("error = %v, want the checkout that holds the plan branch and the merge to run", err)
	}
	if !branchExists(t, dir, core.ReviewBranchName(plan)) {
		t.Errorf("the fixes' branch was removed with the fixes on it")
	}
	_ = log
}

// Issue #231 AC-3, issue #232 AC-3: the skill has the agent run bfc review
// before the pull request, at the levels that review.
func TestSkillAsksForTheChangeReviewBeforeThePullRequest(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	out := mustBfc(t, dir, "prime", "implement", short)
	_, after, ok := strings.Cut(out, "## After the last Task")
	if !ok {
		t.Fatalf("no After the last Task:\n%s", out)
	}
	for _, w := range []string{"`bfc review <id> --no-fix` (long timeout)", "blocking"} {
		if !strings.Contains(after, w) {
			t.Errorf("After the last Task lacks %q", w)
		}
	}
}
