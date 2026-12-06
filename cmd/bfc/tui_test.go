package main

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// adapterIn returns the TUI's Plans adapter for the repository in dir.
func adapterIn(t *testing.T, dir string) tui.Plans {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	return &tuiPlans{cmd: cmd}
}

func TestTUIAdapterLoadsThePlansLikeBfcList(t *testing.T) {
	t.Parallel()
	clock(t, 10)
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	clock(t, 30)
	other, _ := newPlan(t, dir, "Newer plan")

	plans, err := adapterIn(t, dir).Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 {
		t.Fatalf("plans = %+v", plans)
	}
	got := plans[0]
	if got.ShortID != other || got.State != core.StateDraft || got.Title != "Newer plan" || got.Author != adaP.Email || got.LastActivity.IsZero() {
		t.Errorf("newest plan = %+v", got)
	}
	if plans[1].ShortID != short || plans[1].State != core.StateInReview || plans[1].Title != "Payments" {
		t.Errorf("older plan = %+v", plans[1])
	}
}

func TestTUIAdapterReportsAMissingPlansRef(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	_, err := adapterIn(t, dir).Load(context.Background())
	var nse *tui.NotSetUpError
	if !errors.As(err, &nse) || nse.Advice != "" {
		t.Errorf("err = %#v, want NotSetUpError with the general advice", err)
	}
}

func TestTUIAdapterGivesThePreciseAdviceWhenTheRemoteHasPlans(t *testing.T) {
	t.Parallel()
	_, bare := sharedProject(t, "First")
	ben := plainClone(t, bare)
	_, err := adapterIn(t, ben).Load(context.Background())
	var nse *tui.NotSetUpError
	if !errors.As(err, &nse) || !strings.Contains(nse.Advice, "bfc bootstrap") {
		t.Errorf("err = %#v, want advice to run bfc bootstrap", err)
	}
}

func TestBareBfcPrintsUsageWhenNotInATerminal(t *testing.T) {
	t.Parallel()
	out := run(t, "dev")
	if !strings.Contains(out, "Usage:") || !strings.Contains(out, "tui") {
		t.Errorf("bfc without a terminal:\n%s", out)
	}
}

func TestTUIRefusesWithoutATerminal(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	if out, err := bfcIn(t, dir, "tui"); err == nil || !strings.Contains(out, "terminal") {
		t.Errorf("bfc tui without a terminal: %v\n%s", err, out)
	}
}

func TestTUIAdapterGivesNoAdviceWhenTheRemoteHasNoPlans(t *testing.T) {
	t.Parallel()
	ana, _ := newClone(t)
	_, err := adapterIn(t, ana).Load(context.Background())
	var nse *tui.NotSetUpError
	if !errors.As(err, &nse) || nse.Advice != "" {
		t.Errorf("err = %#v, want NotSetUpError without advice (the screen already lists bfc init)", err)
	}
}

func reviewAdapter(t *testing.T, dir string) *tuiPlans {
	t.Helper()
	return adapterIn(t, dir).(*tuiPlans)
}

// The detail carries the actions valid for the current user.
func TestTUIAdapterDetailListsTheActionsOfTheCurrentUser(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	ctx := context.Background()

	d, err := reviewAdapter(t, dir).Detail(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	if d.ShortID != short || d.Title != "Payments" || d.State != core.StateDraft || d.Author != adaP.Email ||
		!strings.Contains(string(d.Plan), "## Acceptance criteria") || !strings.Contains(string(d.Intent), "title: Payments") {
		t.Errorf("detail = %+v", d)
	}
	if !slices.Equal(d.Actions, []tui.ReviewAction{tui.ActionSubmit, tui.ActionClose}) || !d.Editable {
		t.Errorf("author's actions on a draft = %v (editable %v), want submit and close", d.Actions, d.Editable)
	}

	mustBfc(t, dir, "submit", short)
	if d, _ := reviewAdapter(t, dir).Detail(ctx, short); !slices.Equal(d.Actions, []tui.ReviewAction{tui.ActionClose}) || d.RequiredApprovals != 1 {
		t.Errorf("author's actions in review = %v, required %d", d.Actions, d.RequiredApprovals)
	}
	as(t, dir, janaP)
	d, _ = reviewAdapter(t, dir).Detail(ctx, short)
	if !slices.Equal(d.Actions, []tui.ReviewAction{tui.ActionApprove, tui.ActionRequestChanges, tui.ActionClose}) {
		t.Errorf("reviewer's actions = %v", d.Actions)
	}
}

func TestTUIAdapterReviewWritesLikeTheCLI(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	ctx := context.Background()
	if err := reviewAdapter(t, dir).Review(ctx, short, tui.ActionSubmit, ""); err != nil {
		t.Fatal(err)
	}
	if err := reviewAdapter(t, dir).Review(ctx, short, tui.ActionApprove, ""); err == nil || !strings.Contains(err.Error(), "your own plan") {
		t.Errorf("approve by the author: %v", err)
	}
	as(t, dir, janaP)
	if err := reviewAdapter(t, dir).Review(ctx, short, tui.ActionRequestChanges, "Split AC-1."); err != nil {
		t.Fatal(err)
	}
	e := last(t, dir, id)
	if e.Type != core.ChangesRequested || e.Message == "" {
		t.Errorf("event = %+v", e)
	}
	if got := state(t, dir, short); got != "draft" {
		t.Errorf("state = %s", got)
	}
}

func TestTUISyncerReportsEachOutcome(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("ok and changed", func(t *testing.T) {
		t.Parallel()
		ana, ben, _ := twoClones(t)
		if r := syncerIn(t, ben).Sync(ctx); r.Outcome != tui.SyncOK || r.Changed {
			t.Errorf("nothing new: %+v", r)
		}
		mustBfc(t, ana, "new", "--no-edit", "From Ana")
		mustBfc(t, ana, "push")
		if r := syncerIn(t, ben).Sync(ctx); r.Outcome != tui.SyncOK || !r.Changed {
			t.Errorf("ana's plan: %+v", r)
		}
	})
	t.Run("offline", func(t *testing.T) {
		t.Parallel()
		ana, _ := newClone(t)
		mustBfc(t, ana, "init")
		gitIn(t, ana, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
		r := syncerIn(t, ana).Sync(ctx)
		if r.Outcome != tui.SyncOffline || !strings.Contains(r.Message, "does not appear to be a git repository") {
			t.Errorf("result = %+v", r)
		}
	})
	t.Run("conflict", func(t *testing.T) {
		t.Parallel()
		ana, ben, _ := twoClones(t)
		mustBfc(t, ana, "new", "--no-edit", "Shared plan")
		mustBfc(t, ana, "push")
		mustBfc(t, ben, "pull")
		editIntent(t, ana, `Ana wants this.\n`)
		editIntent(t, ben, `Ben wants that.\n`)
		mustBfc(t, ana, "push")
		r := syncerIn(t, ben).Sync(ctx)
		if r.Outcome != tui.SyncConflict || r.Message != "intent.md" {
			t.Errorf("result = %+v", r)
		}
	})
	t.Run("local mode", func(t *testing.T) {
		t.Parallel()
		if r := syncerIn(t, newLocalRepo(t)).Sync(ctx); r.Outcome != tui.SyncLocalOnly {
			t.Errorf("result = %+v", r)
		}
	})
}

func syncerIn(t *testing.T, dir string) tui.Syncer {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	return &tuiSyncer{cmd: cmd}
}

// Submit is offered only when core.CheckSubmit allows it, and a closed plan
// is not editable.
func TestTUIAdapterHidesSubmitForAnUnreadyPlanAndEditForAClosedOne(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, id := newPlan(t, dir, "Payments")
	ctx := context.Background()
	if d, _ := reviewAdapter(t, dir).Detail(ctx, short); !slices.Equal(d.Actions, []tui.ReviewAction{tui.ActionClose}) || !d.Editable {
		t.Errorf("draft without plan.md: actions %v, editable %v", d.Actions, d.Editable)
	}
	addEvent(t, dir, id, core.Event{Type: core.Closed, Author: adaP})
	if d, _ := reviewAdapter(t, dir).Detail(ctx, short); d.Editable || len(d.Actions) != 0 {
		t.Errorf("closed plan: actions %v, editable %v", d.Actions, d.Editable)
	}
}

// #49: close through the TUI writes what bfc close writes; the reason is
// optional.
func TestTUIAdapterClosesLikeTheCLI(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	as(t, dir, janaP)
	if err := reviewAdapter(t, dir).Review(context.Background(), short, tui.ActionClose, ""); err != nil {
		t.Fatal(err)
	}
	if e := last(t, dir, id); e.Type != core.Closed || e.Author.Email != janaP.Email || e.Message != "" {
		t.Errorf("event = %+v", e)
	}
	if got := state(t, dir, short); got != "closed" {
		t.Errorf("state = %s", got)
	}
}

// An open Question hides approve in the TUI, like bfc approve refuses it.
func TestTUIAdapterHidesApproveWhileAQuestionIsOpen(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	as(t, dir, janaP)
	mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "Why?")
	d, err := reviewAdapter(t, dir).Detail(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.Actions, []tui.ReviewAction{tui.ActionRequestChanges, tui.ActionClose}) {
		t.Errorf("reviewer's actions with an open Question = %v", d.Actions)
	}
	// #92: the detail says why approve is missing.
	if d.BlockingQuestions != 1 {
		t.Errorf("BlockingQuestions = %d, want 1", d.BlockingQuestions)
	}
	as(t, dir, adaP)
	if d, err := reviewAdapter(t, dir).Detail(context.Background(), short); err != nil || d.BlockingQuestions != 0 {
		t.Errorf("for the author, who may not approve anyway: BlockingQuestions = %d, %v", d.BlockingQuestions, err)
	}
}

// Issue #115 (bfc-mmst) AC-3: the detail carries the Discussion in
// core.Discussion order, with stale refs, the open count and the refs a new
// Message may be about.
func TestTUIAdapterDetailCarriesTheDiscussion(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ai", "--ref", "plan.md#AC-1", "-m", "Which card?"))
	mustBfc(t, dir, "ask", short, "--to", "ben@example.com", "--ref", "plan.md#rollout", "-m", "When?\nSoon?")
	as(t, dir, janaP)
	mustBfc(t, dir, "reply", q, "-m", "A Visa one.")

	d, err := reviewAdapter(t, dir).Detail(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Messages) != 3 {
		t.Fatalf("Messages = %+v", d.Messages)
	}
	first, reply, second := d.Messages[0], d.Messages[1], d.Messages[2]
	if first.ID != q || first.By != "Ada Lovelace" || first.Depth != 0 || !first.Question || first.Answered ||
		!slices.Equal(first.To, []string{"ai"}) || first.Ref != "plan.md#AC-1" || first.Stale || first.Body != "Which card?" || first.At.IsZero() {
		t.Errorf("first Message = %+v", first)
	}
	if reply.Depth != 1 || reply.By != janaP.Name || reply.Question || reply.Body != "A Visa one." {
		t.Errorf("reply = %+v", reply)
	}
	if second.Ref != "plan.md#rollout" || !second.Stale || second.Body != "When?\nSoon?" {
		t.Errorf("second Question = %+v", second)
	}
	if d.OpenQuestions != 2 {
		t.Errorf("OpenQuestions = %d, want 2", d.OpenQuestions)
	}
	want := []tui.RefChoice{
		{Label: "the whole plan", Ref: ""},
		{Label: "intent.md", Ref: "intent.md"},
		{Label: "## Context", Ref: "plan.md#context"},
		{Label: "## Approach", Ref: "plan.md#approach"},
		{Label: "## Affected areas", Ref: "plan.md#affected-areas"},
		{Label: "## Out of scope", Ref: "plan.md#out-of-scope"},
		{Label: "## Tasks", Ref: "plan.md#tasks"},
		{Label: "## Acceptance criteria", Ref: "plan.md#acceptance-criteria"},
		{Label: "AC-1: An invalid card returns 402.", Ref: "plan.md#AC-1"},
	}
	if !slices.Equal(d.Refs, want) {
		t.Errorf("Refs =\n%+v\nwant\n%+v", d.Refs, want)
	}
}

// showMessages returns the messages of bfc show --json.
func showMessages(t *testing.T, dir, short string) []postJSON {
	t.Helper()
	var got struct {
		Messages []postJSON `json:"messages"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	return got.Messages
}

// Issue #115 (bfc-mmst) AC-5: Ask writes a Thread or a Question as bfc ask
// does, and bfc show --json lists it.
func TestTUIAdapterAskWritesLikeBfcAsk(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	p, ctx := reviewAdapter(t, dir), context.Background()
	if _, err := p.Ask(ctx, short, nil, "plan.md#affected-areas", "Is checkout/ in it?"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Ask(ctx, short, []string{"ben@example.com", "AI"}, "", "Ready?"); err != nil {
		t.Fatal(err)
	}
	msgs := showMessages(t, dir, short)
	if len(msgs) != 2 {
		t.Fatalf("messages = %+v", msgs)
	}
	thread, q := msgs[0], msgs[1]
	if thread.Ref != "plan.md#affected-areas" || len(thread.To) != 0 || thread.Body != "Is checkout/ in it?" || thread.Author != adaP || thread.Agent != "" {
		t.Errorf("Thread = %+v", thread)
	}
	if !slices.Equal(q.To, []string{"ben@example.com", "ai"}) || q.Ref != "" || q.Body != "Ready?" || q.Answered == nil || *q.Answered {
		t.Errorf("Question = %+v", q)
	}
}

// Issue #115 (bfc-mmst) AC-7: an invalid to or ref writes nothing, and a
// closed plan refuses a Message, as bfc ask does.
func TestTUIAdapterAskRefusesLikeBfcAsk(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	p, ctx := reviewAdapter(t, dir), context.Background()
	if _, err := p.Ask(ctx, short, []string{"jana"}, "", "Hi"); err == nil || !strings.Contains(err.Error(), "neither an email address nor ai") {
		t.Errorf("invalid to: %v", err)
	}
	if _, err := p.Ask(ctx, short, nil, "plan.md#Not An Anchor", "Hi"); err == nil {
		t.Error("an invalid ref was accepted")
	}
	mustBfc(t, dir, "close", short)
	if _, err := p.Ask(ctx, short, nil, "", "Hi"); err == nil {
		t.Error("a closed plan took a Message")
	}
	if msgs := showMessages(t, dir, short); len(msgs) != 0 {
		t.Errorf("written: %+v", msgs)
	}
}

// Issue #115 (bfc-mmst) AC-6: Reply writes reply_to as bfc reply does, and
// a reply of the addressee answers the Question.
func TestTUIAdapterReplyWritesLikeBfcReply(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	as(t, dir, janaP)
	q := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", adaP.Email, "-m", "Which card?"))
	as(t, dir, adaP)
	p := reviewAdapter(t, dir)
	if _, err := p.Reply(context.Background(), q, nil, "A Visa one."); err != nil {
		t.Fatal(err)
	}
	msgs := showMessages(t, dir, short)
	if len(msgs) != 2 || msgs[1].ReplyTo != q || msgs[1].Body != "A Visa one." || msgs[1].Author != adaP {
		t.Fatalf("messages = %+v", msgs)
	}
	if msgs[0].Answered == nil || !*msgs[0].Answered {
		t.Errorf("the Question is not answered: %+v", msgs[0])
	}
	if _, err := p.Reply(context.Background(), "nope", nil, "x"); err == nil {
		t.Error("a reply to no ULID was accepted")
	}
}

// Issue #106 AC-1: the Inbox gets what bfc inbox lists.
func TestTUIAdapterInboxIsWhatBfcInboxLists(t *testing.T) {
	t.Parallel()
	dir, mine, theirs, _, question := inboxFixture(t)
	in, err := adapterIn(t, dir).Inbox(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	w := in.Waiting
	if len(w.Findings) != 2 || w.Findings[0].ShortID != mine || len(w.Reviews) != 1 || w.Reviews[0].ShortID != theirs ||
		len(w.Questions) != 1 || w.Questions[0].Message.ID.String() != question {
		t.Errorf("waiting = %+v", w)
	}

	empty := t.TempDir()
	gitIn(t, empty, "init", "-q", "-b", "main")
	_, err = adapterIn(t, empty).Inbox(context.Background())
	var nse *tui.NotSetUpError
	if !errors.As(err, &nse) {
		t.Errorf("err = %#v, want NotSetUpError", err)
	}
}

// bfc-z3wd AC-9: the TUI's Watcher reads the tip of the Plans ref; a plan
// written by the CLI moves it; without a Plans ref the tip is empty.
func TestTUIWatcherReadsTheTipOfThePlansRef(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	w := &tuiWatcher{cmd: cmd}
	ctx := context.Background()
	before, err := w.Tip(ctx)
	if want := strings.TrimSpace(gitIn(t, dir, "rev-parse", plansRef)); err != nil || before != want {
		t.Fatalf("Tip = %q, %v; want %q", before, err, want)
	}
	newPlan(t, dir, "Written by the agent")
	after, err := w.Tip(ctx)
	if want := strings.TrimSpace(gitIn(t, dir, "rev-parse", plansRef)); err != nil || after != want || after == before {
		t.Errorf("after bfc new Tip = %q, %v; want the new tip %q", after, err, want)
	}
	// A write by another process: git itself moves the ref.
	moved := strings.TrimSpace(gitIn(t, dir, "commit-tree", after+"^{tree}", "-p", after, "-m", "outside"))
	gitIn(t, dir, "update-ref", plansRef, moved)
	if tip, err := w.Tip(ctx); err != nil || tip != moved {
		t.Errorf("after another process moved the ref Tip = %q, %v; want %q", tip, err, moved)
	}

	empty := t.TempDir()
	gitIn(t, empty, "init", "-q", "-b", "main")
	none := &cobra.Command{}
	none.SetContext(inPlace(t, empty))
	if tip, err := (&tuiWatcher{cmd: none}).Tip(ctx); tip != "" || err != nil {
		t.Errorf("without a Plans ref Tip = %q, %v; want \"\", nil", tip, err)
	}
}

// bfc-mraj AC-7, AC-9: Ask and Reply return the ULID they wrote; a reply
// with addressees asks in the Thread like bfc reply --to; the Discussion
// marks the Messages an agent wrote.
func TestTUIAdapterAsksTheAIInTheThread(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	p, ctx := reviewAdapter(t, dir), context.Background()
	q, err := p.Ask(ctx, short, []string{"ai"}, "", "Why EUR?")
	if err != nil {
		t.Fatal(err)
	}
	setEnv(t, agentEnv, "1")
	a := strings.TrimSpace(mustBfc(t, dir, "reply", q, "-m", "The shop sells in EUR."))
	setEnv(t, agentEnv, "")
	f, err := p.Reply(ctx, a, []string{"ai"}, "And later USD?")
	if err != nil {
		t.Fatal(err)
	}
	if m := message(t, dir, id, f); m.ReplyTo != a || strings.Join(m.To, ",") != "ai" || m.Agent != "" {
		t.Errorf("reply to the AI: %+v", m)
	}
	if _, err := p.Reply(ctx, a, []string{"jana"}, "x"); err == nil {
		t.Error("an invalid addressee was accepted")
	}
	d, err := p.Detail(ctx, short)
	if err != nil {
		t.Fatal(err)
	}
	var ai []string
	for _, r := range d.Messages {
		if r.AI {
			ai = append(ai, r.ID)
		}
	}
	if len(d.Messages) != 3 || strings.Join(ai, ",") != a {
		t.Errorf("Messages marked as the AI's: %v of %+v", ai, d.Messages)
	}
}
