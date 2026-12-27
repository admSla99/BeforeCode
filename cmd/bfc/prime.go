package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// primeTopics are the topics of bfc prime <topic> [id], each printing what
// an agent needs for one task.
var primeTopics = map[string]func(cmd *cobra.Command, args []string) error{
	"grill":     runPrimeGrill,
	"plan":      runPrimePlan,
	"check":     runPrimeCheck,
	"implement": runPrimeImplement,
	"thread":    runPrimeThread,
	"firstmate": runPrimeFirstmate,
}

func newPrimeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "prime [topic] [id] [T-n]",
		Short: "Print the instructions for an agent and the Current plan",
		Long: `Print Markdown for an AI agent: how to work with bfc, what waits on the
git author of this clone, then the Current plan (or the plan given by ID)
with its open Questions and plan.md, or intent.md while there is no plan.md.
The output is capped at 8 kB. bfc prime reads only this clone and never
fails over plans: what it cannot show it says.

A topic as the first argument prints the instructions for one task instead:
check, firstmate, grill, implement, plan, or thread <message-ULID>.`,
		Args: cobra.MaximumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				if topic, ok := primeTopics[args[0]]; ok {
					return topic(cmd, args[1:])
				}
				if len(args) >= 2 {
					known := "none yet"
					if len(primeTopics) > 0 {
						known = strings.Join(slices.Sorted(maps.Keys(primeTopics)), ", ")
					}
					return fmt.Errorf("unknown topic %q; known topics: %s", args[0], known)
				}
			}
			return renderPrime(cmd.OutOrStdout(), gatherPrime(cmd, args))
		},
	}
}

// openPrime opens the plans of this clone for bfc prime and its topics,
// reading only the local Plans ref. setup says why it cannot, "" when it
// can.
func openPrime(cmd *cobra.Command) (s *store.Store, setup string) {
	s, err := openStore(cmd)
	if err != nil {
		return nil, err.Error()
	}
	// Only the local ref: openPlans would ask the remote about a missing one.
	if _, err := s.Read(cmd.Context(), "format-version"); errors.Is(err, store.ErrNotInitialised) {
		return nil, errNotInitialised.Error()
	}
	if s, err = openPlans(cmd, forReading); err != nil {
		return nil, err.Error()
	}
	return s, ""
}

// primePlan returns the plan named by args, or the Current plan without
// one; current says which. Without a Current plan it fails with
// errNoCurrentPlan.
func primePlan(ctx context.Context, s *store.Store, args []string) (p index.Plan, current bool, err error) {
	if len(args) == 1 {
		p, err = resolvePlan(ctx, s, args[0])
		return p, false, err
	}
	p, err = currentPlan(ctx, s)
	return p, true, err
}

// gatherPrime collects what bfc prime prints. Problems become part of the
// view instead of errors.
func gatherPrime(cmd *cobra.Command, args []string) primeView {
	ctx := cmd.Context()
	s, setup := openPrime(cmd)
	if setup != "" {
		return primeView{Setup: setup}
	}
	var v primeView
	v.Identity, _ = currentUser(ctx, s)
	if cfg, _, err := readConfig(s); err == nil && cfg.Enforce() {
		v.Exempt = cfg.Exempt
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return primeView{Setup: err.Error()}
	}
	p, current, err := primePlan(ctx, s, args)
	v.Current = current
	switch {
	case errors.Is(err, errNoCurrentPlan):
	case err != nil:
		v.Note = err.Error()
	default:
		v.Plan = &p
	}
	if v.Plan != nil {
		if msgs, err := readMessages(ctx, s, v.Plan.ID); err == nil {
			v.Open = core.OpenQuestions(msgs)
		}
		if notes, err := handoffNotes(ctx, s, *v.Plan); err == nil {
			v.Handoffs = notes
		}
	}
	v.Waiting = gatherWaiting(ctx, s, extraEnv(cmd), &mergeCache{}, v.Identity, views)
	for _, pv := range views {
		if v.Plan == nil && pv.Status.State == core.StateApproved {
			v.Approved = append(v.Approved, core.PlanRef{ID: pv.ID, ShortID: pv.ShortID, Title: pv.Title})
		}
	}
	return v
}

// primeInstructions is how an agent works with bfc. bfc prime is the only
// source of these instructions (ADR 0008); the beforecode skill only points
// to it.
const primeInstructions = "# BeforeCode\n\n" +
	"This repository plans its work with BeforeCode (`bfc`). Every change is made against a Plan: " +
	"a short `intent.md` written by a person and a `plan.md` written for agents, with acceptance criteria `AC-1`, `AC-2`, …\n\n" +
	"## How to work with bfc\n\n" +
	"- The user works in the TUI (`bfc` without arguments) and does not run the CLI. You run it, with `--json` where you read.\n" +
	"- Commands you may use:\n" +
	"  - `bfc prime [id]`: these instructions and the Current plan.\n" +
	"  - `bfc show [id] --json`: one plan with `intent.md`, `plan.md`, its acceptance criteria, open Questions and every Message (`messages`).\n" +
	"  - `bfc list --json` and `bfc search <text>`: find plans.\n" +
	"  - `bfc ask <id> --to <email|ai> [--ref plan.md#AC-n] -m <text> [--wait]`: ask a Question. When the decision is a person's to make, add `--wait` and run it through Bash with `timeout: 600000`: it prints the answer, or exits with code 2 when the wait is over, and `bfc wait <ULID>` waits again.\n" +
	"  - `bfc reply <message-ULID> -m <text>`: answer a Question; add `--verbatim` when you record the user's own words.\n" +
	"  - `bfc start <id>`: only when the user asks to work on a plan; it switches the branch, which makes the plan the Current plan.\n" +
	"  - `bfc ready [id] --json` and `bfc claim [id] [T-n] --json`: list the open and Paused Tasks of approved plans, and take one before you work on it; the first Claim wins, so when it fails, take another.\n" +
	"  - `bfc evidence run [--rejects] -- <command>`: run each check of a Task you hold this way, so `bfc` records the reading; `--rejects` for a new test against code it should reject.\n" +
	"  - `bfc handoff [id] T-n -m <what is done, what comes next> [--done]`: before you stop working on a Task you hold, hand it off: `--done` when it is finished (it needs a reading from `bfc evidence run`, or `--no-checks \"<reason>\"`), else it is Paused for the next one. Then run `bfc push`.\n" +
	"  - `bfc prime implement [id] [T-n]`: when the user asks you to implement a plan or a Task; it prints the steps, from the Claim to the Handoff, with the Task, its acceptance criteria and earlier Handoffs.\n" +
	"  - `bfc prime check`: when the user asks you to check a pull request against its plan; it prints the steps, from the pull request to the stored check.\n" +
	"- Gates are the user's decisions: `submit`, `approve`, `request-changes`, `withdraw`, `close` and `done`. Run one only when their message asks for it, with their own whole sentence: `bfc approve <id> --words \"<sentence>\"`. It is stored in the plan. Under Self-approval (`required_approvals: 0`) `approve` takes the user's own `draft` and submits it too. `close` and `done` make you ask once more. " +
	"Find the plan they mean; when none or more than one fits, ask. \"OK\" or \"looks good\" is no Approval by itself. Then name the plan's ID, title and goal. Otherwise tell them what waits. `acknowledge` is for them alone: they open `bfc`, select the Finding in the Inbox, or the check on the plan's `checks` tab, and press `K`.\n" +
	"- Edit code while the Current plan is `approved` or `in-progress`; a hook blocks file edits in its other states.\n" +
	"- Implement `plan.md` as approved. When the work must depart from it, record the deviation with " +
	"`bfc ask <id> --to <plan author email> --ref plan.md#AC-n -m <what and why>` and tell the user.\n"

// primeLimit caps the output of bfc prime; a longer plan.md is cut.
const primeLimit = 8 << 10

// primeListLimit caps each list of bfc prime. The lists of short lines stay
// well within primeLimit; the Tasks with their Handoffs may not, and then
// fitDoc cuts what comes after them.
const primeListLimit = 10

// writeList writes the lines of the first primeListLimit items, then how
// many more there are and where to see them.
func writeList[T any](b *strings.Builder, items []T, line func(T) string, more string) {
	for i, it := range items {
		if i == primeListLimit {
			fmt.Fprintf(b, "- … and %d more: %s\n", len(items)-i, more)
			return
		}
		b.WriteString(line(it) + "\n")
	}
}

// primeView is what bfc prime prints, gathered by gatherPrime.
type primeView struct {
	// Setup says how to set BeforeCode up when the clone has no plans ref;
	// then nothing else is known.
	Setup    string
	Identity core.Person
	// Waiting is what waits on this user (core.WaitingOn).
	Waiting core.Waiting
	// Plan is the Current plan (Current) or the one given, with its open
	// Questions; nil when there is none.
	Plan    *index.Plan
	Current bool
	Open    []core.Message
	// Handoffs are the notes of the plan's Handoffs, by ULID.
	Handoffs map[string]string
	// Note says why the plan asked for could not be shown.
	Note string
	// Approved are the approved plans, listed when there is no plan.
	Approved []core.PlanRef
	// Exempt are the entries of claude.exempt, the paths the hook allows
	// without a plan (plan bfc-94vc); nil when the hook is off.
	Exempt []string
}

// renderPrime prints v as Markdown for an agent, at most primeLimit bytes:
// lists stop after primeListLimit items, and plan.md is cut to fit.
func renderPrime(w io.Writer, v primeView) error {
	var head strings.Builder
	head.WriteString(primeInstructions)
	writeExempt(&head, v.Exempt)
	if v.Setup != "" {
		fmt.Fprintf(&head, "\n## Setup\n\n%s\n", v.Setup)
		_, err := io.WriteString(w, head.String())
		return err
	}
	writeWaiting(&head, v)
	if v.Plan == nil {
		writeNoPlan(&head, v)
		_, err := io.WriteString(w, head.String())
		return err
	}
	doc, name := v.Plan.Plan, "plan.md"
	if doc == nil {
		doc, name = v.Plan.Intent, "intent.md"
	}
	writePlanHeader(&head, v, name)
	_, err := io.WriteString(w, fitDoc(head.String(), doc, "", name, v.Plan.ShortID))
	return err
}

// writeExempt adds the paths of claude.exempt to the edit rule, at most
// primeListLimit of them.
func writeExempt(b *strings.Builder, exempt []string) {
	if len(exempt) == 0 {
		return
	}
	shown := exempt[:min(len(exempt), primeListLimit)]
	quoted := make([]string, len(shown))
	for i, p := range shown {
		quoted[i] = "`" + p + "`"
	}
	list := strings.Join(quoted, ", ")
	if more := len(exempt) - len(shown); more > 0 {
		list += fmt.Sprintf(" and %d more in `%s`", more, config.Path)
	}
	fmt.Fprintf(b, "- Files that match `claude.exempt` in `%s` are edited without a plan, whatever the state of the Current plan: %s.\n", config.Path, list)
}

// fitDoc returns head, then doc in a Markdown fence, then tail, within
// primeLimit bytes. doc is cut at a line first, with a note naming it (name)
// and bfc show <short>; when head and tail alone do not fit, head is cut
// at a line too and doc is left out. tail is never cut.
func fitDoc(head string, doc []byte, tail, name, short string) string {
	body := string(doc)
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	fence := fenceFor(body)
	opening, closing := fence+"markdown\n", fence+"\n"
	room := primeLimit - len(head) - len(opening) - len(closing) - len(tail)
	if len(body) <= room {
		return head + opening + body + closing + tail
	}
	cut := fmt.Sprintf("\n%s is cut here; run `bfc show %s` for all of it.\n", name, short)
	if room-len(cut) > 0 {
		return head + opening + cutAtLine(body, room-len(cut)) + closing + cut + tail
	}
	cut = fmt.Sprintf("\nThe rest is cut here; run `bfc show %s` for all of it.\n", short)
	return cutAtLine(head, primeLimit-len(tail)-len(cut)) + cut + tail
}

// cutAtLine returns the longest prefix of s of at most n bytes that ends
// at a line end.
func cutAtLine(s string, n int) string {
	if n >= len(s) {
		return s
	}
	return s[:strings.LastIndex(s[:max(n, 0)], "\n")+1]
}

// writeWaiting prints what waits on the user whose git identity bfc uses.
func writeWaiting(b *strings.Builder, v primeView) {
	fmt.Fprintf(b, "\n## Waiting on you\n\nFor %s <%s>, the git author of this clone, who runs you:\n\n", orDash(v.Identity.Name), orDash(v.Identity.Email))
	w := v.Waiting
	if w.Empty() {
		b.WriteString("Nothing waits on you.\n")
		return
	}
	writeList(b, w.Findings, func(f core.WaitingFinding) string {
		return fmt.Sprintf("- Finding in %s %s, pull request #%d: %s (check %s).", f.ShortID, f.Title, f.Finding.PR, f.Finding.Text(), f.Finding.Check)
	}, "`bfc inbox --json`")
	if len(w.Findings) > 0 {
		b.WriteString("\nA Finding is where a pull request departs from its plan. Tell the user: they fix the code, update the plan, or accept it on purpose in `bfc`: they select the Finding in the Inbox, or the check on the plan's `checks` tab, press `K` and give the reason.\n\n")
	}
	writeList(b, w.Reviews, func(r core.PlanRef) string {
		return fmt.Sprintf("- Review %s %s: it waits for the user's Approval: they press `a` on it in `bfc`, or tell you to approve it.", r.ShortID, r.Title)
	}, "`bfc list --state in-review --json`")
	writeList(b, w.Submits, func(r core.WaitingSubmit) string {
		return fmt.Sprintf("- Submit %s %s: the Grill is finished and plan.md is valid: it waits for the user to submit it: they press `s` on it in `bfc`, or tell you to.", r.ShortID, r.Title)
	}, "`bfc inbox --json`")
	writeList(b, w.Merges, func(m core.WaitingMerge) string {
		return fmt.Sprintf("- Merge %s %s: every Task is completed, the Change review passed and pull request #%d is open: tell the user to open `bfc`, select it to read the summary, then merge it on GitHub.", m.ShortID, m.Title, m.PR)
	}, "`bfc inbox --json`")
	writeList(b, w.Blocked, func(bl core.WaitingBlocked) string {
		return fmt.Sprintf("- Blocked %s %s in %s: %s", bl.Task, bl.Text, bl.ShortID, bl.Note)
	}, "`bfc inbox --json`")
	if len(w.Blocked) > 0 {
		b.WriteString("\nA Blocked Task waits on the user: its agent stopped on a failure it could not repair, or asked them a Question. Tell the user; do not claim it for them.\n\n")
	}
	if w.Limit != nil {
		b.WriteString("- " + w.Limit.Text() + " Tell the user: they start it, not you.\n")
	}
	writeList(b, w.Questions, func(q core.WaitingQuestion) string {
		return fmt.Sprintf("- Question %s in %s from %s%s%s: %s", q.Message.ID, q.ShortID, q.Message.Author.Email, refSuffix(q.Message.Ref), blocksSuffix(q.Blocks), firstLine(q.Message.Body))
	}, "`bfc show <id> --json` lists the open Questions of a plan")
	if len(w.Questions) > 0 {
		b.WriteString("\nAsk the user and record the answer with `bfc reply <ULID> --verbatim -m <their words>`.\n")
	}
}

func writeNoPlan(b *strings.Builder, v primeView) {
	b.WriteString("\n## Current plan\n\n")
	if v.Note != "" {
		b.WriteString(v.Note + "\n\n")
	} else {
		b.WriteString("There is no Current plan.\n\n")
	}
	if len(v.Approved) == 0 {
		b.WriteString("No plan is approved yet.\n")
	} else {
		b.WriteString("Approved plans:\n\n")
		writeList(b, v.Approved, func(p core.PlanRef) string {
			return fmt.Sprintf("- %s %s", p.ShortID, p.Title)
		}, "`bfc list --state approved --json`")
	}
	b.WriteString("\nTo work on a plan, the user asks you to run `bfc start <id>`, which switches to its branch.\n")
}

func writePlanHeader(b *strings.Builder, v primeView, doc string) {
	p := v.Plan
	which := "Plan"
	if v.Current {
		which = "Current plan"
	}
	fmt.Fprintf(b, "\n## %s: %s %s\n\n", which, p.ShortID, p.Title)
	fmt.Fprintf(b, "- State: %s. %s\n", p.Status.State, stateAdvice(p.Status.State))
	fmt.Fprintf(b, "- Author: %s <%s>\n", orDash(p.Status.Author.Name), orDash(p.Status.Author.Email))
	if p.Status.RequiredApprovals > 0 {
		fmt.Fprintf(b, "- Approvals: %d of %d", len(p.Status.Approvers), p.Status.RequiredApprovals)
		if len(p.Status.Approvers) > 0 {
			fmt.Fprintf(b, " (%s)", strings.Join(p.Status.Approvers, ", "))
		}
		b.WriteString("\n")
	}
	if len(v.Open) > 0 {
		b.WriteString("\n### Open Questions\n\n")
		writeList(b, v.Open, func(q core.Message) string {
			return fmt.Sprintf("- %s to %s%s: %s", q.ID, strings.Join(q.To, ", "), refSuffix(q.Ref), firstLine(q.Body))
		}, fmt.Sprintf("`bfc show %s --json`", p.ShortID))
	}
	writeQuestionsToAI(b, v)
	writePrimeTasks(b, v)
	fmt.Fprintf(b, "\n### %s\n\n", doc)
}

// writeQuestionsToAI lists the plan's open Questions to ai, each with the
// command that prints how to answer it.
func writeQuestionsToAI(b *strings.Builder, v primeView) {
	var toAI []core.Message
	for _, q := range v.Open {
		if slices.Contains(q.To, core.AI) {
			toAI = append(toAI, q)
		}
	}
	if len(toAI) == 0 {
		return
	}
	b.WriteString("\n### Questions to the AI\n\n")
	writeList(b, toAI, func(q core.Message) string {
		return fmt.Sprintf("- %s: %s\n  Answer it: run `bfc prime thread %s` and follow it.", q.ID, firstLine(q.Body), q.ID)
	}, fmt.Sprintf("`bfc show %s --json`", v.Plan.ShortID))
}

// writePrimeTasks lists the Tasks of the plan with their state and holder,
// and the latest Handoff of a claimed or Paused Task in full.
func writePrimeTasks(b *strings.Builder, v primeView) {
	tasks := core.TaskViews(v.Plan.Status, v.Plan.Plan)
	if len(tasks) == 0 {
		return
	}
	b.WriteString("\n### Tasks\n\n")
	writeList(b, tasks, func(t core.TaskView) string {
		var line string
		switch t.State {
		case core.TaskOpen:
			line = fmt.Sprintf("- %s (open): %s", t.ID, firstLine(t.Text))
		case core.TaskClaimed:
			line = fmt.Sprintf("- %s (claimed by %s): %s", t.ID, t.Holder.Email, firstLine(t.Text))
		default:
			line = fmt.Sprintf("- %s (%s, last held by %s): %s", t.ID, t.State, t.Holder.Email, firstLine(t.Text))
		}
		if note, ok := v.Handoffs[t.Handoff]; ok && t.State != core.TaskCompleted {
			line += "\n  Latest Handoff:\n  " + strings.ReplaceAll(note, "\n", "\n  ")
		}
		return line
	}, fmt.Sprintf("`bfc show %s --json`", v.Plan.ShortID))
}

// stateAdvice says what an agent can do with a plan in this state.
func stateAdvice(s core.State) string {
	switch s {
	case core.StateApproved, core.StateInProgress:
		return "You may implement it."
	case core.StateInReview:
		return "It waits for approval; do not edit code yet."
	case core.StateDraft:
		return "It is not approved; do not edit code yet."
	case core.StateDone:
		return "It is done."
	case core.StateClosed:
		return "It is closed; do not work on it."
	default:
		return "It is not a valid plan; run `bfc doctor`."
	}
}

func refSuffix(ref string) string {
	if ref == "" {
		return ""
	}
	return " about " + ref
}

// fenceFor returns a backtick fence longer than any in doc.
func fenceFor(doc string) string {
	longest, run := 0, 0
	for _, r := range doc {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", max(3, longest+1))
}
