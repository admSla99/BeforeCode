package service

import (
	"os/exec"
	"path/filepath"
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
func TestDiscussionInTwoClones(t *testing.T) {
	t.Parallel()
	bare := filepath.Join(t.TempDir(), "remote.git")
	git(t, ".", "init", "-q", "--bare", "-b", "main", bare)
	ana := newClone(t, bare, "Ana")
	git(t, ana.dir, "checkout", "-q", "-b", "main")
	git(t, ana.dir, "commit", "-q", "--allow-empty", "-m", "Start")
	ana.bfc("", "init")
	git(t, ana.dir, "add", ".beforecode")
	git(t, ana.dir, "commit", "-q", "-m", "Set up BeforeCode")
	git(t, ana.dir, "push", "-q", "origin", "main")
	short := strings.Fields(ana.bfc("", "new", "--no-edit", "Payments"))[0]
	ana.bfc(planMD, "edit", short, "--stdin")
	ana.sync()

	ben := newClone(t, bare, "Ben")
	ben.bfc("", "bootstrap")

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
}
