package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// clone is one developer's clone with the real bfc.
type clone struct {
	t   *testing.T
	dir string
	s   *Service
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newClone(t *testing.T, bare, name string) *clone {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	git(t, ".", "clone", "-q", bare, dir)
	git(t, dir, "config", "user.name", name)
	git(t, dir, "config", "user.email", strings.ToLower(name)+"@example.com")
	return &clone{t: t, dir: dir, s: newService(t, &bfccli.Runner{Path: realBfc}, "")}
}

func (c *clone) bfc(stdin string, args ...string) string {
	c.t.Helper()
	cmd := exec.Command(realBfc, args...)
	cmd.Dir = c.dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		c.t.Fatalf("bfc %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (c *clone) sync() SyncResult {
	c.t.Helper()
	r := c.s.SyncNow(c.dir)
	if !r.OK {
		c.t.Fatalf("sync in %s: %+v", c.dir, r)
	}
	return r
}

func (c *clone) message(short, body string) Message {
	c.t.Helper()
	p, err := c.s.Plan(c.dir, short)
	if err != nil {
		c.t.Fatal(err)
	}
	for _, m := range p.Messages {
		if m.Body == body {
			return m
		}
	}
	c.t.Fatalf("no Message %q in %s: %+v", body, short, p.Messages)
	return Message{}
}

const planMD = `## Context

Cards fail.

## Approach

Stripe.

## Affected areas

payments/

## Out of scope

Refunds.

## Tasks

- T-1: Add the client.

## Acceptance criteria

- AC-1: A card payment succeeds.
`

// AC-4, AC-5, AC-6, AC-8 with the real bfc in two clones of one bare
// remote: a comment on a heading reaches the other clone after both sync,
// a reply answers a Question, and an unreachable remote fails the sync
// but not the writes.
// twoClones is Ana, who set up BeforeCode with one plan and pushed it,
// and Ben, who joined; it returns them and the plan's Short ID.
func twoClones(t *testing.T) (ana, ben *clone, short string) {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "remote.git")
	git(t, ".", "init", "-q", "--bare", "-b", "main", bare)
	ana = newClone(t, bare, "Ana")
	git(t, ana.dir, "checkout", "-q", "-b", "main")
	git(t, ana.dir, "commit", "-q", "--allow-empty", "-m", "Start")
	ana.bfc("", "init")
	git(t, ana.dir, "add", ".beforecode")
	git(t, ana.dir, "commit", "-q", "-m", "Set up BeforeCode")
	git(t, ana.dir, "push", "-q", "origin", "main")
	short = strings.Fields(ana.bfc("", "new", "--no-edit", "Payments"))[0]
	ana.bfc(planMD, "edit", short, "--stdin")
	ana.sync()

	ben = newClone(t, bare, "Ben")
	ben.bfc("", "bootstrap")

	return ana, ben, short
}

func TestDiscussionInTwoClones(t *testing.T) {
	t.Parallel()
	ana, ben, short := twoClones(t)
	anaSyncs, benSyncs := countSyncs(ana.s), countSyncs(ben.s)

	// AC-4: a comment on a heading, no addressee, seen by the other clone.
	c, err := ana.s.Comment(ana.dir, short, "plan.md#approach", "Why Stripe?")
	if err != nil {
		t.Fatal(err)
	}
	if c.Ref != "plan.md#approach" || len(c.To) != 0 {
		t.Errorf("comment %+v", c)
	}
	ana.sync()
	if r := ben.sync(); !r.Changed {
		t.Errorf("ben's sync brought nothing: %+v", r)
	}
	if m := ben.message(short, "Why Stripe?"); m.Ref != "plan.md#approach" || len(m.To) != 0 || m.Author.Name != "Ana" {
		t.Errorf("at ben: %+v", m)
	}

	// AC-5: Ben asks Ana; Ana's reply answers it.
	q, err := ben.s.Ask(ben.dir, short, []string{"ana@example.com"}, "plan.md#AC-1", "Is AC-1 enough?")
	if err != nil {
		t.Fatal(err)
	}
	ben.sync()
	ana.sync()
	if m := ana.message(short, "Is AC-1 enough?"); m.Answered == nil || *m.Answered {
		t.Errorf("question before the reply: %+v", m)
	}
	r, err := ana.s.Reply(ana.dir, q.ID, nil, "Yes.")
	if err != nil {
		t.Fatal(err)
	}
	if r.ReplyTo != q.ID {
		t.Errorf("reply %+v", r)
	}
	if m := ana.message(short, "Is AC-1 enough?"); m.Answered == nil || !*m.Answered {
		t.Errorf("question after the reply: %+v", m)
	}

	// AC-9: an unknown addressee is bfc's error.
	if _, err := ana.s.Ask(ana.dir, short, []string{"bob"}, "", "?"); err == nil || !strings.Contains(err.Error(), "bob") {
		t.Errorf("unknown addressee: %v", err)
	}

	// AC-8: offline, the sync fails, reading and writing work; the next
	// sync pushes.
	bare := git(t, ana.dir, "remote", "get-url", "origin")
	git(t, ana.dir, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	if r := ana.s.SyncNow(ana.dir); r.OK || r.Error == "" {
		t.Errorf("offline sync: %+v", r)
	}
	if _, err := ana.s.Comment(ana.dir, short, "", "Written offline."); err != nil {
		t.Fatal(err)
	}
	ana.message(short, "Written offline.")
	git(t, ana.dir, "remote", "set-url", "origin", bare)
	ana.sync()
	ben.sync()
	ben.message(short, "Written offline.")
	// Ana: 3 writes in the background, 4 syncs here; Ben: 1 and 3.
	anaSyncs.wait(t, 7)
	benSyncs.wait(t, 4)
}

// bfc-x8ak AC-3: the turn runs the real bfc answer (with the fake Claude
// Code of the agent adapter writing the reply); the reply is reported and,
// after sync, the second clone sees Question and reply.
//
// Not parallel: the fake Claude Code reads its script from the process
// environment (t.Setenv).
func TestClaudeAnswersInTwoClones(t *testing.T) {
	ana, ben, short := twoClones(t)
	claudeBin := filepath.Join(t.TempDir(), "claude")
	if runtime.GOOS == "windows" {
		claudeBin += ".exe"
	}
	build := exec.Command("go", "build", "-o", claudeBin, "./internal/agent/claude/testdata/fakeclaude")
	build.Dir = "../../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fakeclaude: %v\n%s", err, out)
	}
	cfg := filepath.Join(ana.dir, ".beforecode", "config.yaml")
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// bfc init writes a claude section; point its command at the fake.
	conf := regexp.MustCompile(`(?m)^claude:\r?\n(?:[ \t].*\r?\n)*`).ReplaceAllString(string(data), "")
	if err := os.WriteFile(cfg, []byte(conf+"claude:\n  command: '"+filepath.ToSlash(claudeBin)+"'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fixture, _ := filepath.Abs("../../../internal/agent/claude/testdata/hello.jsonl")
	t.Setenv("FAKECLAUDE_FIXTURE", fixture)

	q := strings.TrimSpace(ana.bfc("", "ask", short, "--to", "ai", "--ref", "plan.md#approach", "-m", "Why Stripe?"))
	t.Setenv("FAKECLAUDE_EXEC", "CLAUDECODE=1 '"+filepath.ToSlash(realBfc)+"' reply "+q+" -m 'Because the shop already uses it.'")
	rec, anaSyncs := record(ana.s), countSyncs(ana.s)
	if err := ana.s.Answer(ana.dir, short, q); err != nil {
		t.Fatal(err)
	}
	evs := rec.wait(t, "answered")
	last := evs[len(evs)-1]
	if last.Reply == nil || last.Reply.Body != "Because the shop already uses it." || last.Reply.Agent != "claude-code" {
		t.Fatalf("turn events %+v", evs)
	}
	ana.sync()
	ben.sync()
	if m := ben.message(short, "Why Stripe?"); m.Answered == nil || !*m.Answered || m.Ref != "plan.md#approach" {
		t.Errorf("question at ben: %+v", m)
	}
	ben.message(short, "Because the shop already uses it.")
	// Ana: the sync after the answer and 1 here.
	anaSyncs.wait(t, 2)
}

// bfc-gq0j AC-1, AC-2, AC-4, AC-5 with the real bfc: actions decide the
// box, an open Question blocks it, and the Approval with its note reaches
// the author's clone.
func TestApproveInTwoClones(t *testing.T) {
	t.Parallel()
	ana, ben, short := twoClones(t)
	benSyncs := countSyncs(ben.s)
	ana.bfc("", "submit", short)
	ana.sync()
	ben.sync()

	approve := func(c *clone) Action {
		t.Helper()
		p, err := c.s.Plan(c.dir, short)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range p.Actions {
			if a.Name == "approve" {
				return a
			}
		}
		t.Fatalf("no approve in %+v", p.Actions)
		return Action{}
	}
	if a := approve(ana); a.Allowed || a.Reason == "" {
		t.Errorf("author: %+v", a)
	}
	q := strings.TrimSpace(ben.bfc("", "ask", short, "--to", "ana@example.com", "-m", "Refunds?"))
	if a := approve(ben); a.Allowed || !strings.Contains(a.Reason, q) {
		t.Errorf("with an open Question: %+v", a)
	}
	if _, err := ben.s.Approve(ben.dir, short, "x"); err == nil {
		t.Error("approved with an open Question")
	}
	ben.sync()
	ana.sync()
	ana.bfc("", "reply", q, "-m", "Later.")
	ana.sync()
	ben.sync()
	if a := approve(ben); !a.Allowed {
		t.Fatalf("after the answer: %+v", a)
	}
	got, err := ben.s.Approve(ben.dir, short, "Looks good.")
	if err != nil || got.State != "approved" || got.Approvals != 1 {
		t.Fatalf("approve: %+v, %v", got, err)
	}
	ben.sync()
	ana.sync()
	p, err := ana.s.Plan(ana.dir, short)
	if err != nil {
		t.Fatal(err)
	}
	if p.State != "approved" || len(p.Approvers) != 1 || p.Approvers[0] != "ben@example.com" {
		t.Errorf("at ana: %s %v", p.State, p.Approvers)
	}
	ana.message(short, "Looks good.")
	// Ben: the Approval's sync in the background and 4 syncs here.
	benSyncs.wait(t, 5)
}

// bfc-hctm AC-1, AC-3 with the real bfc: only the author may submit; under
// self-approval from the config (still one Approval, ADR 0016) the author
// may approve the submitted plan next; the other clone sees it in review.
func TestSubmitInTwoClones(t *testing.T) {
	t.Parallel()
	ana, ben, short := twoClones(t)
	cfg := filepath.Join(ana.dir, ".beforecode", "config.yaml")
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	selfApproval := regexp.MustCompile(`required_approvals: \d+`).ReplaceAll(data, []byte("required_approvals: 0"))
	if err := os.WriteFile(cfg, selfApproval, 0o644); err != nil {
		t.Fatal(err)
	}

	action := func(c *clone, name string) Action {
		t.Helper()
		p, err := c.s.Plan(c.dir, short)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range p.Actions {
			if a.Name == name {
				return a
			}
		}
		t.Fatalf("no %s in %+v", name, p.Actions)
		return Action{}
	}
	if a := action(ben, "submit"); a.Allowed || !strings.Contains(a.Reason, "only the plan author") {
		t.Errorf("ben: %+v", a)
	}
	if _, err := ben.s.Submit(ben.dir, short); err == nil {
		t.Error("ben submitted ana's plan")
	}
	if a := action(ana, "submit"); !a.Allowed {
		t.Fatalf("ana: %+v", a)
	}
	got, err := ana.s.Submit(ana.dir, short)
	if err != nil || got.ShortID != short || got.State != "in-review" || got.RequiredApprovals != 1 || got.Approvers == nil {
		t.Fatalf("submit: %+v, %v", got, err)
	}
	if a := action(ana, "approve"); !a.Allowed {
		t.Errorf("approve after a submit under self-approval: %+v", a)
	}
	ana.sync()
	ben.sync()
	if p, err := ben.s.Plan(ben.dir, short); err != nil || p.State != "in-review" {
		t.Errorf("at ben: %+v, %v", p.State, err)
	}
}
