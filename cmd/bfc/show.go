package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newShowCmd() *cobra.Command {
	var asJSON, noPRs bool
	cmd := &cobra.Command{
		Use:   "show [id]",
		Short: "Print a plan: header, intent.md, plan.md, checks and the discussion",
		Long: `Print a plan: a header with its IDs, state, author, approvals and open
Questions, then intent.md, plan.md if it exists, the newest plan check of each
pull request with its Findings, and the Discussion: every
Thread with its replies, each Question marked open or answered. The ID is a
Short ID (bfc-5v7x), a prefix of at least four characters, or the full ULID.
Without an ID it prints the Current plan (bfc start, bfc use). --json prints
one JSON object for scripts and agents, with the acceptance criteria IDs, the
Tasks, the newest plan check of each pull request and its Findings, the open
Questions and every Message. --no-prs does not ask gh about the pull requests
of an in-progress plan, so it says nothing of which are merged.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			var v index.Plan
			var refs []core.PlanHandle
			if len(args) == 0 {
				v, refs, err = currentPlanAmong(cmd.Context(), s)
			} else {
				v, refs, err = resolvePlanAmong(cmd.Context(), s, args[0])
			}
			if err != nil {
				return err
			}
			ctx, err := readPlanDir(cmd.Context(), s, v.ID, refs)
			if err != nil {
				return err
			}
			cmd.SetContext(ctx)
			msgs, err := readMessages(cmd.Context(), s, v.ID)
			if err != nil {
				return err
			}
			checks, err := planChecks(cmd.Context(), s, v.ID, msgs)
			if err != nil {
				return err
			}
			hs, hevents, err := planHandoffs(cmd.Context(), s, v)
			if err != nil {
				return err
			}
			reviews, err := readReviews(cmd.Context(), s, v.ID)
			if err != nil {
				return err
			}
			var merges core.Merges
			// A done plan names its pull requests from its done Event,
			// without gh.
			if !noPRs || v.Status.State != core.StateInProgress {
				merges = showMerges(cmd.Context(), extraEnv(cmd), s, v)
			}
			rigor := rigorOf(s, v)
			said, err := approvalsInWords(cmd.Context(), s, v)
			if err != nil {
				return err
			}
			if asJSON {
				viewer, err := currentUser(cmd.Context(), s)
				if err != nil {
					return err
				}
				created, err := planCreated(cmd.Context(), s, v.ID)
				if err != nil {
					return err
				}
				actions := planActions(cmd, v, viewer, core.OpenQuestions(msgs), selfApproval(s))
				return printPlanJSON(cmd, v, viewer, actions, said, created, msgs, checks, hs, hevents, reviews, merges, rigor)
			}
			return printPlan(cmd.OutOrStdout(), v, said, msgs, checks, hs, hevents, reviews, merges, rigor)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	cmd.Flags().BoolVar(&noPRs, "no-prs", false, "do not read the pull requests with gh")
	return cmd
}

// showJSON is the --json shape of bfc show, documented in docs/design.md:
// the shape of bfc list --json and the plan's contents.
type showJSON struct {
	planJSON
	Approvers []string `json:"approvers"`
	// ApprovalsInWords are the Approvals among them that an agent carried
	// out on the approver's own words (ADR 0049).
	ApprovalsInWords []approvalInWordsJSON `json:"approvals_in_words"`
	// Rigor is the level the plan works under, and RigorSource where it
	// comes from: "intent.md", "config.yaml" or "default" (issue #232).
	Rigor              string        `json:"rigor"`
	RigorSource        string        `json:"rigor_source"`
	Intent             string        `json:"intent"`
	Plan               *string       `json:"plan"`
	AcceptanceCriteria []string      `json:"acceptance_criteria"`
	Tasks              []taskJSON    `json:"tasks"`
	Handoffs           []handoffJSON `json:"handoffs"`
	// Reviews are the rounds of the Change reviews, oldest first (ADR 0040).
	Reviews       []reviewJSON        `json:"reviews"`
	Checks        []countingCheckJSON `json:"checks"`
	Findings      []findingJSON       `json:"findings"`
	OpenQuestions []messageJSON       `json:"open_questions"`
	Messages      []postJSON          `json:"messages"`
	// Refs are the parts of the plan a Message may point at (bfc-xvv2).
	Refs []refJSON `json:"refs"`
	// Viewer is the current git author and Actions what they may do now
	// (bfc-e7ma).
	Viewer core.Person `json:"viewer"`
	// Created is the time of the plan's created Event, null for an
	// invalid plan (bfc-9gfj).
	Created *string      `json:"created"`
	Actions []actionJSON `json:"actions"`
	// SkippedCheck is the reason of a done without a plan check (ADR 0035).
	SkippedCheck *string `json:"skipped_check,omitempty"`
	// MergedPRs are, for an in-progress plan, its merged pull requests as
	// gh reports them, and CountedPRs its open and merged ones; for a done
	// plan MergedPRs are those it was finished for (plan bfc-1qqj).
	MergedPRs  []int `json:"merged_prs,omitempty"`
	CountedPRs []int `json:"counted_prs,omitempty"`
}

// showMerges is what bfc show says of the merge of v (plan bfc-1qqj): for
// an in-progress plan its pull requests as gh reports them, nothing when
// gh is missing or logged out; for a done plan the merged pull requests
// its done Event names. Other plans start no gh.
func showMerges(ctx context.Context, env []string, s *store.Store, v index.Plan) core.Merges {
	switch v.Status.State {
	case core.StateDone:
		return core.Merges{Merged: v.Status.MergedPRs}
	case core.StateInProgress:
		prs, err := readPlanPullRequests(ctx, env, s, v)
		if err != nil {
			return core.Merges{}
		}
		return core.MergeState(prs)
	}
	return core.Merges{}
}

// pullRequestNumbers is pull request numbers as "#12, #14".
func pullRequestNumbers(prs []int) string {
	s := make([]string, len(prs))
	for i, n := range prs {
		s[i] = fmt.Sprintf("#%d", n)
	}
	return strings.Join(s, ", ")
}

// planCreated is the RFC 3339 time of the plan's created Event, the one
// core.Derive starts from, or nil when it has none.
func planCreated(ctx context.Context, s *store.Store, plan ulid.ULID) (*string, error) {
	es, err := readEvents(ctx, s, plan)
	if err != nil {
		return nil, err
	}
	for _, e := range es {
		if e.Type == core.Created && e.Plan == plan {
			at := e.At.UTC().Format(time.RFC3339)
			return &at, nil
		}
	}
	return nil, nil
}

// actionJSON is an action in the actions of bfc show --json: whether the
// viewer may take it now and, when not, why.
type actionJSON struct {
	Name    string `json:"name"`
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// refJSON is a part of the plan a Message may point at, in the refs of
// bfc show --json: its ref for --ref and a label to show.
type refJSON struct {
	Label string `json:"label"`
	Ref   string `json:"ref"`
}

// toRefsJSON returns the refs of refChoices without the whole plan, whose
// ref is empty: intent.md, each heading of plan.md, each criterion.
func toRefsJSON(plan []byte) []refJSON {
	out := []refJSON{}
	for _, c := range refChoices(plan) {
		if c.Ref != "" {
			out = append(out, refJSON{Label: c.Label, Ref: c.Ref})
		}
	}
	return out
}

// taskJSON is a Task of plan.md in bfc show --json and bfc list --json,
// with its state and, while claimed, its holder (ADR 0013).
type taskJSON struct {
	ID     string         `json:"id"`
	Text   string         `json:"text"`
	State  core.TaskState `json:"state"`
	Holder *core.Person   `json:"holder,omitempty"`
	Agent  string         `json:"agent,omitempty"`
}

// toTasksJSON returns the Tasks of the plan v, [] when it has none.
func toTasksJSON(v index.Plan) []taskJSON {
	out := []taskJSON{}
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		out = append(out, toTaskJSON(t))
	}
	return out
}

func toTaskJSON(t core.TaskView) taskJSON {
	j := taskJSON{ID: t.ID, Text: t.Text, State: t.State, Agent: t.Agent}
	if t.State != core.TaskOpen {
		holder := t.Holder
		j.Holder = &holder
	}
	return j
}

// postJSON is a Message in the messages of bfc show --json: the shape of
// open_questions, and answered for a Question.
type postJSON struct {
	messageJSON
	Answered *bool `json:"answered,omitempty"`
	// SkippedBy is set for a Question whose answer is a skip (ADR 0019).
	SkippedBy *core.Person `json:"skipped_by,omitempty"`
}

func printPlanJSON(cmd *cobra.Command, v index.Plan, viewer core.Person, actions []planAction, said []core.ApprovalInWords, created *string, msgs []core.Message, checks []core.PullRequestCheck, hs []core.Handoff, hevents map[ulid.ULID]string, reviews []core.ChangeReview, merges core.Merges, rigor rigorView) error {
	open := core.OpenQuestions(msgs)
	out := showJSON{
		MergedPRs:          merges.Merged,
		CountedPRs:         merges.Counted,
		planJSON:           toPlanJSON(v),
		Rigor:              string(rigor.Level),
		RigorSource:        string(rigor.Source),
		Approvers:          append([]string{}, v.Status.Approvers...),
		ApprovalsInWords:   []approvalInWordsJSON{},
		Intent:             string(v.Intent),
		AcceptanceCriteria: append([]string{}, core.AcceptanceCriteria(v.Plan)...),
		Tasks:              toTasksJSON(v),
		Handoffs:           make([]handoffJSON, 0, len(hs)),
		Reviews:            make([]reviewJSON, 0, len(reviews)),
		Checks:             make([]countingCheckJSON, 0, len(checks)),
		Findings:           []findingJSON{},
		OpenQuestions:      make([]messageJSON, 0, len(open)),
		Messages:           make([]postJSON, 0, len(msgs)),
		Refs:               toRefsJSON(v.Plan),
		Viewer:             viewer,
		Created:            created,
		Actions:            []actionJSON{},
	}
	for _, a := range said {
		out.ApprovalsInWords = append(out.ApprovalsInWords, approvalInWordsJSON(a))
	}
	for _, a := range actions {
		out.Actions = append(out.Actions, actionJSON(a))
	}
	if v.Plan != nil {
		plan := string(v.Plan)
		out.Plan = &plan
	}
	if reason, ok := skippedCheck(v, msgs); ok {
		out.SkippedCheck = &reason
	}
	for _, h := range hs {
		out.Handoffs = append(out.Handoffs, toHandoffJSON(v, h, hevents[h.ID]))
	}
	for _, r := range reviews {
		out.Reviews = append(out.Reviews, toReviewJSON(v, r))
	}
	for _, p := range checks {
		out.Checks = append(out.Checks, toCountingCheckJSON(v, p))
	}
	for _, f := range core.Findings(checks) {
		out.Findings = append(out.Findings, toFindingJSON(f))
	}
	for _, q := range open {
		out.OpenQuestions = append(out.OpenQuestions, toMessageJSON(v, q))
	}
	posts := map[ulid.ULID]core.DiscussionMessage{}
	for _, p := range core.Discussion(msgs) {
		posts[p.ID] = p
	}
	for _, m := range msgs {
		p := postJSON{messageJSON: toMessageJSON(v, m)}
		if m.IsQuestion() {
			d := posts[m.ID]
			p.Answered = &d.Answered
			if d.Skipped() {
				by := d.Answer.Author
				p.SkippedBy = &by
			}
		}
		out.Messages = append(out.Messages, p)
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// resolvePlan returns the plan the query names (see core.ResolveID), with
// its documents, and errors that list candidates or point to bfc list.
func resolvePlan(ctx context.Context, s *store.Store, query string) (index.Plan, error) {
	p, _, err := resolvePlanAmong(ctx, s, query)
	return p, err
}

// resolvePlanAmong is resolvePlan that also returns the handles of all
// plans, read with it.
func resolvePlanAmong(ctx context.Context, s *store.Store, query string) (index.Plan, []core.PlanHandle, error) {
	views, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		return index.Plan{}, nil, err
	}
	byID, refs := planHandles(views)
	id, err := core.ResolveID(query, refs)
	var amb *core.AmbiguousIDError
	switch {
	case errors.As(err, &amb):
		return index.Plan{}, nil, ambiguousError(amb, byID)
	case errors.Is(err, core.ErrUnknownID):
		return index.Plan{}, nil, &unknownPlanError{query: query}
	case err != nil:
		return index.Plan{}, nil, err
	}
	return byID[id], refs, nil
}

// planHandles returns the plans by ULID, and their handles for
// core.ResolveID and core.CurrentPlan.
func planHandles(views []index.Plan) (map[ulid.ULID]index.Plan, []core.PlanHandle) {
	byID := make(map[ulid.ULID]index.Plan, len(views))
	refs := make([]core.PlanHandle, len(views))
	for i, v := range views {
		byID[v.ID] = v
		refs[i] = core.PlanHandle{ID: v.ID, ShortID: v.Status.ShortID}
	}
	return byID, refs
}

// unknownPlanError is a plan ID that names no plan in this clone.
type unknownPlanError struct{ query string }

func (e *unknownPlanError) Error() string {
	return fmt.Sprintf("no plan %q; bfc list shows the plans", e.query)
}

func (e *unknownPlanError) Is(target error) bool { return target == core.ErrUnknownID }

// ambiguousError lists the candidates with their Short IDs, ULIDs and
// titles. The ULID always tells them apart.
func ambiguousError(amb *core.AmbiguousIDError, byID map[ulid.ULID]index.Plan) error {
	return fmt.Errorf("%q matches several plans; give a longer ID or the ULID:%s", amb.Query, candidates(amb, byID))
}

// candidates lists the plans of amb, one indented line each.
func candidates(amb *core.AmbiguousIDError, byID map[ulid.ULID]index.Plan) string {
	var b strings.Builder
	for _, c := range amb.Candidates {
		v := byID[c.ID]
		fmt.Fprintf(&b, "\n  %s  %s  %s", v.ShortID, c.ID, v.Title)
	}
	return b.String()
}

type approvalInWordsJSON struct {
	Email string `json:"email"`
	Agent string `json:"agent"`
	Words string `json:"words"`
}

// approvalsInWords returns the Approvals of v that an agent carried out.
func approvalsInWords(ctx context.Context, s *store.Store, v index.Plan) ([]core.ApprovalInWords, error) {
	if len(v.Status.Approvers) == 0 {
		return nil, nil
	}
	events, err := readEvents(ctx, s, v.ID)
	if err != nil {
		return nil, err
	}
	blob, err := s.ObjectID(ctx, core.PlanDir(v.ID)+"/plan.md")
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return core.ApprovalsInWords(events, blob, v.Status.Approvers), nil
}

// printPlan prints the header of the plan with its open Questions, then its
// documents and the Discussion of msgs, the plan's Messages.
func printPlan(w io.Writer, v index.Plan, said []core.ApprovalInWords, msgs []core.Message, checks []core.PullRequestCheck, hs []core.Handoff, hevents map[ulid.ULID]string, reviews []core.ChangeReview, merges core.Merges, rigor rigorView) error {
	open := core.OpenQuestions(msgs)
	approvals := "-"
	if v.Status.RequiredApprovals > 0 {
		approvals = fmt.Sprintf("%d/%d", len(v.Status.Approvers), v.Status.RequiredApprovals)
		if len(v.Status.Approvers) > 0 {
			approvals += " (" + strings.Join(v.Status.Approvers, ", ") + ")"
		}
	}
	author := "-"
	if v.Status.Author.Email != "" {
		author = fmt.Sprintf("%s <%s>", v.Status.Author.Name, v.Status.Author.Email)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", v.ShortID, v.Title)
	fmt.Fprintf(&b, "ID:         %s\n", v.ID)
	fmt.Fprintf(&b, "State:      %s\n", v.Status.State)
	fmt.Fprintf(&b, "Author:     %s\n", author)
	fmt.Fprintf(&b, "Approvals:  %s\n", approvals)
	for _, a := range said {
		fmt.Fprintf(&b, "In words:   %s through %s: %q\n", a.Email, a.Agent, clip(a.Words, 200))
	}
	fmt.Fprintf(&b, "Activity:   %s\n", formatTime(v.LastActivity))
	fmt.Fprintf(&b, "Rigor:      %s\n", rigor)
	if reason, ok := skippedCheck(v, msgs); ok {
		fmt.Fprintf(&b, "Check:      done without a plan check: %s\n", firstLine(reason))
	}
	switch {
	case len(merges.Merged) == 0:
	case v.Status.State == core.StateDone:
		fmt.Fprintf(&b, "Done:       finished because pull requests %s were merged\n", pullRequestNumbers(merges.Merged))
	case merges.AllMerged:
		fmt.Fprintf(&b, "Merged:     %s\n", pullRequestNumbers(merges.Merged))
	default:
		fmt.Fprintf(&b, "Merged:     %s (%d of %d pull requests)\n", pullRequestNumbers(merges.Merged), len(merges.Merged), len(merges.Counted))
	}
	if len(v.Labels) > 0 {
		fmt.Fprintf(&b, "Labels:     %s\n", strings.Join(v.Labels, ", "))
	}
	if len(open) > 0 {
		b.WriteString("\nOpen questions:\n")
		for _, q := range open {
			fields := []string{q.ID.String(), "to " + strings.Join(q.To, ", ")}
			if q.Ref != "" {
				fields = append(fields, q.Ref)
			}
			fmt.Fprintf(&b, "  %s\n", strings.Join(append(fields, firstLine(q.Body)), "  "))
		}
	}
	for _, f := range []struct {
		name string
		data []byte
	}{{"intent.md", v.Intent}, {"plan.md", v.Plan}} {
		if f.data == nil {
			continue
		}
		fmt.Fprintf(&b, "\n--- %s ---\n%s", f.name, f.data)
		if !strings.HasSuffix(string(f.data), "\n") {
			b.WriteString("\n")
		}
	}
	writeTasks(&b, v, hs, hevents)
	writeReviews(&b, reviews)
	writeChecks(&b, checks)
	writeDiscussion(&b, msgs)
	_, err := io.WriteString(w, b.String())
	return err
}

// skippedCheck returns the reason the plan v was marked done without a
// passing plan check (bfc done --skip-check, ADR 0035); ok is false when it
// was not.
func skippedCheck(v index.Plan, msgs []core.Message) (reason string, ok bool) {
	if v.Status.SkippedCheck == "" {
		return "", false
	}
	for _, m := range msgs {
		if m.ID.String() == v.Status.SkippedCheck {
			return m.Body, true
		}
	}
	return "(the reason is missing)", true
}

// throughAgent is the author by, with the harness when an AI wrote the
// Message.
func throughAgent(by, agent string) string {
	if agent == "" {
		return by
	}
	return by + " (through " + agent + ")"
}

// writeDiscussion prints every Message of msgs as the Threads read (see
// core.Discussion): a line with its ULID, author and time, a line with its
// addressees, ref and, for a Question, whether it is open, then its text
// and its options, the recommended one marked.
// Each reply is indented under the Message it replies to.
func writeDiscussion(b *strings.Builder, msgs []core.Message) {
	if len(msgs) == 0 {
		return
	}
	b.WriteString("\n--- Discussion ---\n")
	for _, p := range core.Discussion(msgs) {
		pad := strings.Repeat("  ", p.Depth)
		by := orDash(p.Author.Name)
		if p.Author.Email != "" {
			by += " <" + p.Author.Email + ">"
		}
		fmt.Fprintf(b, "\n%s%s  %s  %s\n", pad, p.ID, throughAgent(by, p.Agent), formatTime(p.At))
		var fields []string
		if p.Ref != "" {
			fields = append(fields, p.Ref)
		}
		if p.IsQuestion() {
			status := "Question, open"
			switch {
			case p.Skipped():
				status = "Question, skipped by " + orDash(p.Answer.Author.Name)
			case p.Answered:
				status = "Question, answered"
			}
			fields = append([]string{"to " + strings.Join(p.To, ", ")}, append(fields, status)...)
		}
		if len(fields) > 0 {
			fmt.Fprintf(b, "%s  %s\n", pad, strings.Join(fields, "  "))
		}
		for _, line := range strings.Split(p.Body, "\n") {
			fmt.Fprintf(b, "%s  %s\n", pad, line)
		}
		for _, o := range p.Options {
			if o == p.Recommended {
				o += " (recommended)"
			}
			fmt.Fprintf(b, "%s  - %s\n", pad, o)
		}
	}
}
