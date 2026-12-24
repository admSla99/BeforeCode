package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newAskCmd() *cobra.Command {
	var to, options, beside []string
	var ref, recommend, text string
	var asJSON, wait bool
	var wf waitFlags
	cmd := &cobra.Command{
		Use:   "ask <id> --to <email|ai>... [--ref <ref>] [--option <text>... [--recommend <text>]] [-m <text>]",
		Short: "Ask a Question on a plan",
		Long: `Ask a Question on a plan: a Message addressed to people (by email) and/or to
the AI (ai). It stays open until one of them answers with bfc reply, and an
open Question blocks bfc approve. --ref names the part of the plan it is
about: intent.md, plan.md, plan.md#<heading anchor>, plan.md#AC-<n> or
checks/<check ULID>. The
text comes from -m or, without it, from stdin. Prints the ULID of the
Question; bfc reply answers it by that ULID.

--option gives a likely answer; repeat it for 2 to 5 options, each one line.
--recommend names the option you recommend. The Grill screen of the TUI
offers them as a list; an answer is still plain text.

In the session of the First mate it refuses a Question to a person whom an
agent already asks about the same part of the plan, and lists the open ones.
For a different Question, --beside names each of them. It does nothing in any
other session.

With --wait it pushes the Question and waits for the answer like bfc wait:
it prints the answer, or after --timeout (default 9m) exits with code 2.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(to) == 0 {
				return errors.New("say whom the Question is for with --to <email> or --to ai")
			}
			q, err := newMessage(to, ref)
			if err != nil {
				return err
			}
			for i := range options {
				options[i] = strings.TrimSpace(options[i])
			}
			q.Options, q.Recommended = options, strings.TrimSpace(recommend)
			if err := core.CheckOptions(q); err != nil {
				return err
			}
			body, err := messageText(cmd, text)
			if err != nil {
				return err
			}
			s, err := openPlans(cmd, forWriting)
			if err != nil {
				return err
			}
			v, err := resolvePlan(cmd.Context(), s, args[0])
			if err != nil {
				return err
			}
			if err := checkBeside(cmd, s, v, q, beside); err != nil {
				return err
			}
			q.Body = body
			m, err := writeMessage(cmd, s, v, "ask", q, false)
			if err != nil {
				return err
			}
			if !wait {
				return printMessage(cmd, v, m, asJSON)
			}
			set, err := syncSettings(s)
			if err != nil {
				return err
			}
			if !set.local {
				if _, err := s.Push(cmd.Context(), set.remote); err != nil {
					return fmt.Errorf("the Question %s is written but not shared; run bfc push, then bfc wait %s: %w", m.ID, m.ID, syncError(cmd, s, err))
				}
			}
			return waitForAnswer(cmd, s, v, m.ID, wf, asJSON)
		},
	}
	cmd.Flags().StringSliceVar(&to, "to", nil, "who answers: an email address or ai (repeat or separate with commas)")
	cmd.Flags().StringVar(&ref, "ref", "", "the part of the plan the Question is about")
	cmd.Flags().StringArrayVar(&options, "option", nil, "a likely answer (repeat for 2 to 5 options; commas are kept)")
	cmd.Flags().StringVar(&recommend, "recommend", "", "the option you recommend")
	cmd.Flags().StringSliceVar(&beside, "beside", nil, "for the First mate: the ULID of an open Question that this one is asked beside (repeat for each one)")
	cmd.Flags().StringVarP(&text, "message", "m", "", "the text of the Question (default: read from stdin)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the Message as JSON for scripts and agents")
	cmd.Flags().BoolVar(&wait, "wait", false, "push the Question and wait for its answer, then print it (see bfc wait)")
	wf.add(cmd)
	return cmd
}

// checkBeside refuses the First mate the Question q while an agent has open
// Questions to the same person about the same part of v, unless beside names
// each of them (ADR 0055). A developer would read the same Question twice.
// The Grill asks several Questions about one part, so only the First mate's
// own session is checked.
func checkBeside(cmd *cobra.Command, s *store.Store, v index.Plan, q core.Message, beside []string) error {
	if by, _ := sessionKind(cmd); by != firstmateMark {
		return nil
	}
	msgs, err := readMessages(cmd.Context(), s, v.ID)
	if err != nil {
		return err
	}
	open := core.AskedAlready(msgs, q.To, q.Ref)
	missing := slices.ContainsFunc(open, func(o core.Message) bool {
		return !slices.ContainsFunc(beside, func(id string) bool { return strings.EqualFold(strings.TrimSpace(id), o.ID.String()) })
	})
	if !missing {
		return nil
	}
	var list, form strings.Builder
	for _, o := range open {
		part := o.Ref
		if part == "" {
			part = "the whole plan"
		}
		first, _, _ := strings.Cut(o.Body, "\n")
		fmt.Fprintf(&list, "  %s  to %s about %s: %s\n", o.ID, strings.Join(o.To, ", "), part, first)
		form.WriteString(" --beside " + o.ID.String())
	}
	return fmt.Errorf("not asked: an agent already asks this on %s, and it is open:\n%s"+
		"If it is the same Question, leave it: its answer reaches you or the Task that asked. "+
		"If yours is about another part of the plan, name that part with --ref. "+
		"If it is a different Question about the same part, run the command again with%s", v.ShortID, list.String(), form.String())
}

func newReplyCmd() *cobra.Command {
	var text string
	var to []string
	var verbatim, asJSON, skip bool
	cmd := &cobra.Command{
		Use:   "reply <message-ULID> [--to <email|ai>...] [-m <text>] | reply --skip <question-ULID> [-m <reason>]",
		Short: "Reply to a Message, such as a Question",
		Long: `Reply to a Message of any plan, named by its ULID. A reply from someone a
Question is addressed to answers it. Inside an agent the reply is marked as
written by the agent; with --verbatim it is not, for an answer the agent
records word for word for the person running it, so that it answers a
Question addressed to that person. The text comes from -m or, without it,
from stdin. Prints the ULID of the reply.

--to makes the reply also a Question in the same Thread, addressed like
bfc ask --to: an email address or ai. It stays open until one of them
answers it, as a Question from bfc ask does.

When the reply answers a Question that blocks a Task (a Paused Task whose
Handoff names it), a person running it in the clone that ran the plan also
hands the plan to the runner of this clone or starts one in the background, so
that the Task goes on; the line that says so goes to stderr. In another clone,
and inside an agent, it only writes the reply; in another clone the line says
that bfc run <id> in the clone that ran the plan takes the Task up.

--skip skips an open Grill Question addressed to you instead of answering
it, so that it no longer blocks approval (ADR 0019). -m gives a reason;
without it the reply says the Question was skipped. It is for people and
refuses to run inside an agent. A later answer with bfc reply replaces the
skip.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := ulid.ParseStrict(args[0])
			if err != nil {
				return fmt.Errorf("%q is not the ULID of a Message", args[0])
			}
			if skip {
				if len(to) > 0 {
					return errors.New("--skip answers no one; it takes no --to")
				}
				if verbatim {
					return errors.New("--skip is for people; it takes no --verbatim")
				}
				if err := checkPerson(cmd); err != nil {
					return fmt.Errorf("bfc reply --skip: %w", err)
				}
				s, err := openPlans(cmd, forWriting)
				if err != nil {
					return err
				}
				v, m, err := writeSkip(cmd, s, id, text)
				if err != nil {
					return err
				}
				return printMessage(cmd, v, m, asJSON)
			}
			r, err := newMessage(to, "")
			if err != nil {
				return err
			}
			body, err := messageText(cmd, text)
			if err != nil {
				return err
			}
			s, err := openPlans(cmd, forWriting)
			if err != nil {
				return err
			}
			v, m, err := writeReply(cmd, s, id, r.To, body, verbatim)
			if err != nil {
				return err
			}
			if err := printMessage(cmd, v, m, asJSON); err != nil {
				return err
			}
			// Stderr keeps stdout the ULID or the JSON that scripts read.
			if line := resumeAfterReply(cmd, s, v, id); line != "" {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), line)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&text, "message", "m", "", "the text of the reply (default: read from stdin)")
	cmd.Flags().StringSliceVar(&to, "to", nil, "also ask in the Thread: an email address or ai (repeat or separate with commas)")
	cmd.Flags().BoolVar(&verbatim, "verbatim", false, "inside an agent: the text is the person's own words, not the agent's")
	cmd.Flags().BoolVar(&skip, "skip", false, "skip an open Grill Question addressed to you instead of answering it")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the Message as JSON for scripts and agents")
	return cmd
}

// addressee returns a, trimmed, when it is a bare email address, or core.AI
// for the word ai in any case. Otherwise it returns "": a Question to
// anything else could never be answered.
func addressee(a string) string {
	a = strings.TrimSpace(a)
	if strings.EqualFold(a, core.AI) {
		return core.AI
	}
	if addr, err := mail.ParseAddress(a); err == nil && addr.Name == "" && addr.Address == a {
		return a
	}
	return ""
}

// messageText is the text of -m when given, otherwise stdin. A terminal on
// stdin is refused rather than waited on.
func messageText(cmd *cobra.Command, text string) (string, error) {
	if !cmd.Flags().Changed("message") {
		if in, ok := cmd.InOrStdin().(*os.File); ok && term.IsTerminal(in.Fd()) {
			return "", errors.New("give the text with -m or pipe it on stdin")
		}
		data, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", err
		}
		text = string(data)
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("the text is empty; give it with -m or on stdin")
	}
	return text, nil
}

// writeMessage completes m with the current user, the time, a new ULID and,
// inside an agent, the agent (unless verbatim: the text is the person's own
// words), and writes it as one new file in one commit.
func writeMessage(cmd *cobra.Command, s *store.Store, v index.Plan, command string, m core.Message, verbatim bool) (core.Message, error) {
	ctx := cmd.Context()
	short := v.ShortID
	if err := core.CheckWritable(v.Status); err != nil {
		return core.Message{}, err
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return core.Message{}, err
	}
	m.Author, m.At = actor, time.Now()
	if !verbatim {
		m.Agent = insideAgent(cmd)
	}
	m.ID = ulid.MustNew(ulid.Timestamp(m.At), rand.Reader)
	files := map[string][]byte{core.MessagePath(v.ID, m.ID): core.EncodeMessage(m)}
	if _, err := s.Write(ctx, "bfc "+command+" "+short, files); err != nil {
		return core.Message{}, err
	}
	// As stored: whole seconds, trimmed body.
	return core.ParseMessage(m.ID, core.EncodeMessage(m))
}

// newMessage returns a Message to the addressees about ref, as bfc ask
// checks them: each one an email address or ai, ref one of the forms of
// core.CheckRef or "".
func newMessage(to []string, ref string) (core.Message, error) {
	m := core.Message{Ref: ref}
	for _, a := range to {
		addr := addressee(a)
		if addr == "" {
			return core.Message{}, fmt.Errorf("--to %q is neither an email address nor ai", a)
		}
		m.To = append(m.To, addr)
	}
	if ref != "" {
		if err := core.CheckRef(ref); err != nil {
			return core.Message{}, err
		}
	}
	return m, nil
}

// writeReply writes a reply to the Message with this ULID, in whichever
// plan holds it, and returns that plan and the reply, as bfc reply does.
// With addressees in to, checked as newMessage does, the reply is also a
// Question in the same Thread.
func writeReply(cmd *cobra.Command, s *store.Store, id ulid.ULID, to []string, body string, verbatim bool) (index.Plan, core.Message, error) {
	plan, err := findMessage(cmd.Context(), s, id)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	v, err := loadPlan(cmd.Context(), s, plan)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	m, err := writeMessage(cmd, s, v, "reply", core.Message{ReplyTo: id.String(), To: to, Body: body}, verbatim)
	return v, m, err
}

// resumeAfterReply hands the plan back to the runner after a person's reply
// answered a Question that blocked a Task (issue #224, ADR 0037): to the
// runner that is alive in this clone, or to a new one that bfc run
// --background starts. It says what it did, or why the runner did not start;
// the reply is written either way. It does nothing inside an agent, where
// bfc run refuses, for a reply that is not an answer, for a plan whose Tasks
// are not taken, in a clone that did not run the plan (it only says where
// bfc run takes the Task up), and while another open Question still blocks the
// Task.
func resumeAfterReply(cmd *cobra.Command, s *store.Store, v index.Plan, question ulid.ULID) string {
	if insideAgent(cmd) != "" || !core.HasWork(v.Status.State) {
		return ""
	}
	ctx := cmd.Context()
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return ""
	}
	i := slices.IndexFunc(msgs, func(m core.Message) bool { return m.ID == question })
	if _, answered := core.AnswerOf(msgs, question); i < 0 || !answered {
		return ""
	}
	hs, err := pausedHandoffs(ctx, s, v)
	if err != nil {
		return ""
	}
	still := core.BlockedTasks(v.Status, hs, msgs)
	var freed []string
	for _, task := range core.PausedOn(v.Status, hs, msgs[i]) {
		if len(still[task]) == 0 {
			freed = append(freed, task)
		}
	}
	if len(freed) == 0 {
		return ""
	}
	d, err := runDirOf(ctx, s)
	if err == nil && !ranHere(ctx, s, d, v.ShortID, freed) {
		return fmt.Sprintf("The answer unblocks %s; bfc run %s in the clone that ran the plan takes it up.", strings.Join(freed, ", "), v.ShortID)
	}
	if err == nil {
		var line string
		if line, err = startRunner(cmd, d, v.ShortID); err == nil {
			return "The answer unblocks a Task; " + line
		}
	}
	return fmt.Sprintf("The answer is written, but the runner did not start: %v. bfc run %s --background starts it.", err, v.ShortID)
}

// ranHere reports whether this clone ran the plan: it holds the run state of
// the plan or the worktree of one of the freed Tasks. A runner started in any
// other clone would build the Task on a branch that lacks the commits and
// merges of the clone that ran it.
func ranHere(ctx context.Context, s *store.Store, d runDir, short string, tasks []string) bool {
	if _, ok := d.readState(short); ok {
		return true
	}
	have, err := s.TaskWorktrees(ctx)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(have, func(t store.TaskWorktree) bool {
		return t.ShortID == short && slices.Contains(tasks, t.Task)
	})
}

// writeSkip skips the Grill Question with this ULID, in whichever plan
// holds it, for the current user: a reply with Skipped and no agent whose
// body is reason, or core.SkipText without one (ADR 0019). core.CheckSkip
// decides whether it may; the caller has refused an agent. bfc reply --skip
// and the TUI both use it.
func writeSkip(cmd *cobra.Command, s *store.Store, id ulid.ULID, reason string) (index.Plan, core.Message, error) {
	ctx := cmd.Context()
	plan, err := findMessage(ctx, s, id)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	v, err := loadPlan(ctx, s, plan)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return index.Plan{}, core.Message{}, err
	}
	if err := core.CheckSkip(msgs, id, v.Status.Author.Email, actor.Email); err != nil {
		return index.Plan{}, core.Message{}, err
	}
	body := strings.TrimSpace(reason)
	if body == "" {
		body = core.SkipText
	}
	m, err := writeMessage(cmd, s, v, "reply --skip", core.Message{ReplyTo: id.String(), Skipped: true, Body: body}, true)
	return v, m, err
}

// findMessage returns the plan that holds the Message with this ULID, or
// an error when no plan does.
func findMessage(ctx context.Context, s *store.Store, id ulid.ULID) (ulid.ULID, error) {
	plan, ok, err := planHolding(ctx, s, func(p ulid.ULID) string { return core.MessagePath(p, id) })
	if err == nil && !ok {
		err = fmt.Errorf("no Message %s in any plan; bfc show <id> lists the open Questions of a plan", id)
	}
	return plan, err
}

// planHolding returns the plan whose file path(plan) exists at the tip of
// the plans ref; ok is false when no plan has it. A file named by its own
// ULID is in at most one plan.
func planHolding(ctx context.Context, s *store.Store, path func(plan ulid.ULID) string) (plan ulid.ULID, ok bool, err error) {
	tip, err := s.Tip(ctx)
	if err != nil {
		return ulid.ULID{}, false, err
	}
	plans, err := listPlanIDs(ctx, s)
	if err != nil {
		return ulid.ULID{}, false, err
	}
	paths := make([]string, len(plans))
	for i, p := range plans {
		paths[i] = path(p)
	}
	found, err := s.Existing(ctx, tip, paths)
	if err != nil || len(found) == 0 {
		return ulid.ULID{}, false, err
	}
	dir := strings.TrimPrefix(found[0], core.PlansDir+"/")
	return ulid.MustParseStrict(dir[:strings.Index(dir, "/")]), true, nil
}

// readMessages returns the Messages of a plan at the tip of the plans ref,
// in ULID order. A file that cannot be read as a Message is skipped.
func readMessages(ctx context.Context, s *store.Store, plan ulid.ULID) ([]core.Message, error) {
	files, err := readPlanFiles(ctx, s, plan, "messages", ".md")
	if err != nil {
		return nil, err
	}
	var msgs []core.Message
	for _, f := range files {
		if m, err := core.ParseMessage(f.id, f.data); err == nil {
			msgs = append(msgs, m)
		}
	}
	return msgs, nil
}

// messageJSON is the --json shape of a Message, documented in
// docs/design.md.
type messageJSON struct {
	ID      string      `json:"id"`
	Plan    string      `json:"plan"`
	ShortID string      `json:"short_id"`
	Author  core.Person `json:"author"`
	At      string      `json:"at"`
	Agent   string      `json:"agent,omitempty"`
	To      []string    `json:"to,omitempty"`
	ReplyTo string      `json:"reply_to,omitempty"`
	Ref     string      `json:"ref,omitempty"`
	// Options is [] and Recommended null when the Message has none.
	Options     []string `json:"options"`
	Recommended *string  `json:"recommended"`
	// Skipped is set on a reply that skips a Grill Question (ADR 0019).
	Skipped bool   `json:"skipped,omitempty"`
	Body    string `json:"body"`
}

// printMessage prints the ULID of m, or with asJSON the whole Message.
func printMessage(cmd *cobra.Command, v index.Plan, m core.Message, asJSON bool) error {
	if !asJSON {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), m.ID)
		return err
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(toMessageJSON(v, m))
}

// toMessageJSON is m of the plan v in its --json shape.
func toMessageJSON(v index.Plan, m core.Message) messageJSON {
	j := messageJSON{
		ID: m.ID.String(), Plan: v.ID.String(), ShortID: v.ShortID, Author: m.Author,
		At: m.At.UTC().Format(time.RFC3339), Agent: m.Agent, To: m.To, ReplyTo: m.ReplyTo, Ref: m.Ref,
		Options: append([]string{}, m.Options...), Skipped: m.Skipped, Body: m.Body,
	}
	if m.Recommended != "" {
		rec := m.Recommended
		j.Recommended = &rec
	}
	return j
}
