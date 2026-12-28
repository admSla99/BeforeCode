package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newInboxCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "inbox",
		Short: "List what waits on you: Findings, reviews, submits, merges, Blocked Tasks and Questions",
		Long: `List what waits on the git author of this clone, as the TUI's Inbox and
Prime's Waiting on you do: the Findings of plan checks on your plans that are
not acknowledged, the plans in review you may approve now, the open
Questions addressed to you, the plans of yours that wait only for the
merge of their open pull request (every Task completed and the last Change
review passed), which it reads with gh, and the Blocked Tasks: Paused Tasks
that wait for your answer or that an agent stopped on a failure, each with
the first line of its Handoff, and your drafts that wait only for you to
submit them: no open Question to you and a plan.md that is written and
valid, and as one item what waits at the limit of the Claude subscription
until bfc crew resume starts it. A Task an agent is working on never waits. It reads only this clone; bfc pull
brings what others wrote.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			me, w, err := loadWaiting(cmd.Context(), s, extraEnv(cmd), &mergeCache{})
			if err != nil {
				return err
			}
			if asJSON {
				views, err := loadPlansWithDocuments(cmd.Context(), s)
				if err != nil {
					return err
				}
				return printInboxJSON(cmd.OutOrStdout(), me, w, selfApproval(s), gatherWork(cmd.Context(), s, me, views))
			}
			return printInbox(cmd.OutOrStdout(), w)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// loadWaiting returns the git author of the clone and what waits on them.
func loadWaiting(ctx context.Context, s *store.Store, env []string, prs *mergeCache) (core.Person, core.Waiting, error) {
	me, err := currentUser(ctx, s)
	if err != nil {
		return core.Person{}, core.Waiting{}, err
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return core.Person{}, core.Waiting{}, err
	}
	return me, gatherWaiting(ctx, s, env, prs, me, views), nil
}

// gatherWaiting reads the Messages and plan checks of the plans that can
// have something waiting and returns what waits on me (core.WaitingOn). A
// plan whose files cannot be read is left out, so one broken plan does not
// hide the rest; bfc doctor reports it. The pull requests are read with gh
// (env says which, prs keeps its answer) only when a plan of mine has all
// its Tasks completed and a passing Change review; without gh, or logged
// out, no plan waits for its merge, without an error.
func gatherWaiting(ctx context.Context, s *store.Store, env []string, prs *mergeCache, me core.Person, views []index.Plan) core.Waiting {
	var work []core.PlanWork
	var maybe []int // indexes in work of plans that may be ready to merge
	var tpl *[]byte // the plan.md template, read for the first draft of mine
	for _, v := range views {
		if !core.Waits(v.Status.State) {
			continue
		}
		msgs, err := readMessages(ctx, s, v.ID)
		if err != nil {
			continue
		}
		checks, err := planChecks(ctx, s, v.ID, msgs)
		if err != nil {
			continue
		}
		pw := core.PlanWork{ID: v.ID, ShortID: v.ShortID, Title: v.Title, Status: v.Status, Messages: msgs, Checks: checks, Plan: v.Plan}
		if pw.Handoffs, err = pausedHandoffs(ctx, s, v); err != nil {
			continue
		}
		if v.Status.State == core.StateDraft && strings.EqualFold(v.Status.Author.Email, me.Email) {
			pw.Plan = writtenPlan(ctx, s, v, &tpl)
		}
		if mergeCandidate(ctx, s, me, v, &pw) {
			maybe = append(maybe, len(work))
		}
		work = append(work, pw)
	}
	if len(maybe) > 0 {
		if byPlan, err := prs.pullRequests(ctx, env, s, views); err == nil {
			for _, i := range maybe {
				work[i].PullRequests = byPlan[work[i].ID]
			}
		}
	}
	out := core.WaitingOn(me, work)
	if d, err := runDirOf(ctx, s); err == nil {
		if l, err := limitOf(ctx, s, d); err == nil && l != nil && !l.AutoResume {
			out.Limit = &core.WaitingLimit{Since: l.Since, Reset: l.Reset, Waiting: l.Waiting, Command: resumeCommand}
		}
	}
	return out
}

// writtenPlan returns the plan.md of v, or nil while there is none or it
// is still the plan.md template (read once into *tpl), so that
// core.ReadyToSubmit does not offer to submit a plan nobody wrote. A
// plan.md that cannot be read is nil too.
func writtenPlan(ctx context.Context, s *store.Store, v index.Plan, tpl **[]byte) []byte {
	doc := v.Plan
	if doc == nil {
		var err error
		if doc, err = s.Read(ctx, core.PlanDir(v.ID)+"/plan.md"); err != nil {
			return nil
		}
	}
	if *tpl == nil {
		t, _ := readTemplate(s.Root(), planTemplate) // none: nothing is the template
		*tpl = &t
	}
	if len(**tpl) > 0 && sameText(doc, **tpl) {
		return nil
	}
	return doc
}

// mergeCandidate reads the plan.md and the Change reviews of v into pw and
// reports whether the plan may be ready to merge: it is mine, in progress,
// every Task is completed and its newest Change review passed. A plan whose
// files cannot be read is no candidate.
func mergeCandidate(ctx context.Context, s *store.Store, me core.Person, v index.Plan, pw *core.PlanWork) bool {
	if v.Status.State != core.StateInProgress || !strings.EqualFold(v.Status.Author.Email, me.Email) {
		return false
	}
	doc := v.Plan
	if doc == nil {
		var err error
		if doc, err = s.Read(ctx, core.PlanDir(v.ID)+"/plan.md"); err != nil {
			return false
		}
	}
	tasks := core.TaskViews(v.Status, doc)
	if len(tasks) == 0 || slices.ContainsFunc(tasks, func(t core.TaskView) bool { return t.State != core.TaskCompleted }) {
		return false
	}
	rs, err := readReviews(ctx, s, v.ID)
	if err != nil || len(rs) == 0 {
		return false
	}
	pw.Plan, pw.Reviews = doc, rs
	return slices.MaxFunc(rs, func(a, b core.ChangeReview) int { return a.ID.Compare(b.ID) }).Verdict == core.VerdictPass
}

// pausedHandoffs returns the Handoffs of v when it has a Paused Task, else
// none: they say why a Task was released, and which Questions block it.
func pausedHandoffs(ctx context.Context, s *store.Store, v index.Plan) ([]core.Handoff, error) {
	if !slices.ContainsFunc(slices.Collect(maps.Values(v.Status.Tasks)), func(ts core.TaskStatus) bool { return ts.State == core.TaskPaused }) {
		return nil, nil
	}
	return readHandoffs(ctx, s, v.ID)
}

// blockedOf returns the Blocked Tasks of v with their open Questions
// (core.BlockedTasks).
func blockedOf(ctx context.Context, s *store.Store, v index.Plan) (map[string][]core.Message, error) {
	hs, err := pausedHandoffs(ctx, s, v)
	if err != nil {
		return nil, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return nil, err
	}
	return core.BlockedTasks(v.Status, hs, msgs), nil
}

// gatherWork returns the work of me among the plans (core.WorkOf), with
// the Handoffs of the plans that have a Paused Task. A plan whose Handoffs
// cannot be read is left out, as in gatherWaiting.
func gatherWork(ctx context.Context, s *store.Store, me core.Person, views []index.Plan) core.Work {
	var work []core.PlanWork
	for _, v := range views {
		if !core.Waits(v.Status.State) {
			continue
		}
		pw := core.PlanWork{ID: v.ID, ShortID: v.ShortID, Title: v.Title, Labels: v.Labels, Status: v.Status, Plan: v.Plan}
		hs, err := pausedHandoffs(ctx, s, v)
		if err != nil {
			continue
		}
		pw.Handoffs = hs
		work = append(work, pw)
	}
	return core.WorkOf(me, work)
}

// printInbox prints the three lists, each with a heading and a count, or
// one line when nothing waits.
func printInbox(w io.Writer, in core.Waiting) error {
	if in.Empty() {
		_, err := fmt.Fprintln(w, "Nothing waits on you.")
		return err
	}
	var b strings.Builder
	section := func(name string, n int) {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%s (%d)\n", name, n)
	}
	if len(in.Findings) > 0 {
		section("Findings", len(in.Findings))
		for _, f := range in.Findings {
			fmt.Fprintf(&b, "  %s  PR #%d  %s  (%s)\n", f.ShortID, f.Finding.PR, f.Finding.Text(), f.Title)
		}
	}
	if len(in.Reviews) > 0 {
		section("Reviews", len(in.Reviews))
		for _, r := range in.Reviews {
			fmt.Fprintf(&b, "  %s  %s\n", r.ShortID, r.Title)
		}
	}
	if len(in.Submits) > 0 {
		section("Submits", len(in.Submits))
		for _, r := range in.Submits {
			fmt.Fprintf(&b, "  %s  %s\n", r.ShortID, r.Title)
		}
	}
	if len(in.Merges) > 0 {
		section("Merges", len(in.Merges))
		for _, m := range in.Merges {
			fmt.Fprintf(&b, "  %s  PR #%d  %s\n", m.ShortID, m.PR, m.Title)
		}
	}
	if len(in.Blocked) > 0 {
		section("Blocked", len(in.Blocked))
		for _, bl := range in.Blocked {
			fmt.Fprintf(&b, "  %s  %s  %s\n", bl.ShortID, bl.Task, bl.Note)
		}
	}
	if in.Limit != nil {
		section("Limit", 1)
		fmt.Fprintf(&b, "  %s\n", in.Limit.Text())
	}
	if len(in.Questions) > 0 {
		section("Questions", len(in.Questions))
		for _, q := range in.Questions {
			fmt.Fprintf(&b, "  %s  %s  from %s%s%s: %s\n", q.ShortID, q.Message.ID, q.Message.Author.Email, refSuffix(q.Message.Ref), blocksSuffix(q.Blocks), firstLine(q.Message.Body))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// blocksSuffix is how a line says which Tasks a Question blocks.
func blocksSuffix(tasks []string) string {
	if len(tasks) == 0 {
		return ""
	}
	return " (blocks " + strings.Join(tasks, ", ") + ")"
}

// inboxJSON is the --json shape of bfc inbox, documented in docs/design.md.
type inboxJSON struct {
	Identity core.Person        `json:"identity"`
	Findings []inboxFindingJSON `json:"findings"`
	Reviews  []inboxPlanJSON    `json:"reviews"`
	// Submits are the drafts that wait only for their author to submit
	// them (core.ReadyToSubmit, #265).
	Submits   []inboxSubmitJSON   `json:"submits"`
	Questions []inboxQuestionJSON `json:"questions"`
	Merges    []inboxMergeJSON    `json:"merges"`
	// Blocked are the Paused Tasks that wait on a person (#235).
	Blocked []inboxBlockedJSON `json:"blocked"`
	// Limit is what waits at the limit of the subscription for bfc crew resume,
	// null when nothing does.
	Limit *limitJSON    `json:"limit"`
	Work  inboxWorkJSON `json:"work"`
}

// inboxSubmitJSON is a draft to submit. Approve says that its author may
// approve it in the same step (ADR 0049): under self-approval, with no open
// Question.
type inboxSubmitJSON struct {
	inboxPlanJSON
	Approve bool `json:"approve"`
}

type inboxMergeJSON struct {
	inboxPlanJSON
	PR int `json:"pr"`
}

type inboxBlockedJSON struct {
	inboxPlanJSON
	Task string `json:"task"`
	Text string `json:"text"`
	// Note is the first line of the latest Handoff of the Task.
	Note string `json:"note"`
	// Questions are the ULIDs of the open Questions it waits for; none when
	// its agent stopped on a failure.
	Questions []string `json:"questions"`
}

type inboxPlanJSON struct {
	Plan    string `json:"plan"`
	ShortID string `json:"short_id"`
	Title   string `json:"title"`
}

type inboxFindingJSON struct {
	inboxPlanJSON
	PR         int    `json:"pr"`
	Check      string `json:"check"`
	Criterion  string `json:"criterion,omitempty"`
	OutOfScope string `json:"out_of_scope,omitempty"`
}

type inboxQuestionJSON struct {
	inboxPlanJSON
	ID     string      `json:"id"`
	Author core.Person `json:"author"`
	At     string      `json:"at"`
	To     []string    `json:"to"`
	Ref    string      `json:"ref,omitempty"`
	Body   string      `json:"body"`
	// Blocks lists the Blocked Tasks that wait for the answer (#224); it
	// is always an array.
	Blocks []string `json:"blocks"`
	// Options and Recommended are as bfc ask --option and --recommend gave
	// them (#265); Options is always an array. Grill says that bfc reply
	// --skip may skip it.
	Options     []string `json:"options"`
	Recommended string   `json:"recommended,omitempty"`
	Grill       bool     `json:"grill"`
}

func toInboxPlanJSON(r core.PlanRef) inboxPlanJSON {
	return inboxPlanJSON{Plan: r.ID.String(), ShortID: r.ShortID, Title: r.Title}
}

// newInboxJSON is the --json shape of what waits on me. selfApproval is the
// policy in force now.
func newInboxJSON(me core.Person, in core.Waiting, selfApproval bool) inboxJSON {
	out := inboxJSON{
		Identity: me, Findings: []inboxFindingJSON{}, Reviews: []inboxPlanJSON{}, Submits: []inboxSubmitJSON{}, Questions: []inboxQuestionJSON{}, Merges: []inboxMergeJSON{}, Blocked: []inboxBlockedJSON{},
	}
	if l := in.Limit; l != nil {
		out.Limit = &limitJSON{Since: l.Since, Reset: l.Reset, Waiting: l.Waiting}
	}
	for _, f := range in.Findings {
		out.Findings = append(out.Findings, inboxFindingJSON{
			inboxPlanJSON: toInboxPlanJSON(f.PlanRef), PR: f.Finding.PR, Check: f.Finding.Check.String(),
			Criterion: f.Finding.Criterion, OutOfScope: f.Finding.OutOfScope,
		})
	}
	for _, r := range in.Reviews {
		out.Reviews = append(out.Reviews, toInboxPlanJSON(r))
	}
	for _, r := range in.Submits {
		out.Submits = append(out.Submits, inboxSubmitJSON{toInboxPlanJSON(r.PlanRef), selfApproval && r.Open == 0})
	}
	for _, m := range in.Merges {
		out.Merges = append(out.Merges, inboxMergeJSON{inboxPlanJSON: toInboxPlanJSON(m.PlanRef), PR: m.PR})
	}
	for _, b := range in.Blocked {
		out.Blocked = append(out.Blocked, inboxBlockedJSON{inboxPlanJSON: toInboxPlanJSON(b.PlanRef), Task: b.Task, Text: b.Text, Note: b.Note, Questions: append([]string{}, b.Questions...)})
	}
	for _, q := range in.Questions {
		m := q.Message
		out.Questions = append(out.Questions, inboxQuestionJSON{
			inboxPlanJSON: toInboxPlanJSON(q.PlanRef), ID: m.ID.String(), Author: m.Author,
			At: m.At.UTC().Format(time.RFC3339), To: m.To, Ref: m.Ref, Body: m.Body, Blocks: append([]string{}, q.Blocks...),
			Options: append([]string{}, m.Options...), Recommended: m.Recommended, Grill: q.Grill,
		})
	}
	return out
}

func printInboxJSON(w io.Writer, me core.Person, in core.Waiting, selfApproval bool, work core.Work) error {
	out := newInboxJSON(me, in, selfApproval)
	out.Work = toInboxWorkJSON(work)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

type inboxWorkJSON struct {
	Yours  []inboxYourPlanJSON   `json:"yours"`
	Ready  []inboxWorkTaskJSON   `json:"ready"`
	Paused []inboxPausedTaskJSON `json:"paused"`
	Alone  bool                  `json:"alone"`
}
type inboxYourPlanJSON struct {
	inboxPlanJSON
	Labels []string   `json:"labels"`
	State  core.State `json:"state"`
	Done   []taskJSON `json:"done"`
	Now    []taskJSON `json:"now"`
	Next   []taskJSON `json:"next"`
}
type inboxWorkTaskJSON struct {
	inboxPlanJSON
	Task taskJSON `json:"task"`
}
type inboxPausedTaskJSON struct {
	inboxWorkTaskJSON
	Note string `json:"note"`
}

func toInboxWorkJSON(w core.Work) inboxWorkJSON {
	out := inboxWorkJSON{Yours: []inboxYourPlanJSON{}, Ready: []inboxWorkTaskJSON{}, Paused: []inboxPausedTaskJSON{}, Alone: w.Alone}
	tasks := func(vs []core.TaskView) []taskJSON {
		out := []taskJSON{}
		for _, v := range vs {
			out = append(out, toTaskJSON(v))
		}
		return out
	}
	for _, y := range w.Yours {
		labels := y.Labels
		if labels == nil {
			labels = []string{}
		}
		out.Yours = append(out.Yours, inboxYourPlanJSON{toInboxPlanJSON(y.PlanRef), labels, y.State, tasks(y.Done), tasks(y.Now), tasks(y.Next)})
	}
	for _, r := range w.Ready {
		out.Ready = append(out.Ready, inboxWorkTaskJSON{toInboxPlanJSON(r.PlanRef), toTaskJSON(r.Task)})
	}
	for _, p := range w.Paused {
		out.Paused = append(out.Paused, inboxPausedTaskJSON{inboxWorkTaskJSON{toInboxPlanJSON(p.PlanRef), toTaskJSON(p.Task)}, p.Note})
	}
	return out
}
