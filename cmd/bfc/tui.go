package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Open the terminal UI (also what bfc without a command does)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !inTerminal(cmd) {
				return errors.New("bfc tui needs a terminal; use bfc list in scripts")
			}
			return runTUI(cmd)
		},
	}
}

// inTerminal reports whether the command reads from and writes to a
// terminal.
func inTerminal(cmd *cobra.Command) bool {
	in, ok1 := cmd.InOrStdin().(*os.File)
	out, ok2 := cmd.OutOrStdout().(*os.File)
	return ok1 && ok2 && term.IsTerminal(in.Fd()) && term.IsTerminal(out.Fd())
}

func runTUI(cmd *cobra.Command) error {
	// Warnings written while the screen is up would garble it; show them
	// after it closes.
	var warnings bytes.Buffer
	stderr := cmd.ErrOrStderr()
	cmd.SetErr(&warnings)
	defer func() {
		cmd.SetErr(stderr)
		_, _ = io.Copy(stderr, &warnings)
	}()
	opts := tuiOptions(cmd)
	opts.Grill = &tuiGrill{cmd: cmd}
	opts.Implement = &tuiImplement{cmd: cmd}
	opts.Thread = &tuiThread{cmd: cmd}
	opts.Watcher = &tuiWatcher{cmd: cmd}
	opts.Checker = &tuiChecker{cmd: cmd}
	in, _ := cmd.InOrStdin().(*os.File)
	out, _ := cmd.OutOrStdout().(*os.File)
	var profile colorprofile.Profile
	opts.Theme, profile = tuiTheme(append(os.Environ(), extraEnv(cmd)...), out, func() bool { return darkBackground(in, out) })
	app := tui.NewApp(&tuiPlans{cmd: cmd}, &tuiSyncer{cmd: cmd}, opts)
	_, err := tea.NewProgram(app, tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()),
		tea.WithColorProfile(profile)).Run()
	return err
}

// tuiTheme picks the TUI's colors before the program starts, so that they
// never change after the first frame (plan bfc-26mt): the light theme when
// dark says the terminal's background is light, otherwise the dark one, in
// the color profile of out and the environment env, where NO_COLOR turns
// colors off. The program renders with the same profile, so the theme's
// explicit 256 and 16 color fallbacks reach the terminal as they are.
func tuiTheme(env []string, out io.Writer, dark func() bool) (tui.Theme, colorprofile.Profile) {
	profile := colorprofile.Detect(out, env)
	return tui.NewTheme(dark(), profile), profile
}

// darkBackground asks the terminal for its background color. It is dark
// when in or out is no terminal or the terminal does not answer.
func darkBackground(in, out *os.File) bool {
	if in == nil || out == nil || !term.IsTerminal(in.Fd()) || !term.IsTerminal(out.Fd()) {
		return true
	}
	return lipgloss.HasDarkBackground(in, out)
}

// tuiOptions reads the sync interval and local mode from the config file.
// Without a repository or a readable config file, the defaults apply.
func tuiOptions(cmd *cobra.Command) tui.AppOptions {
	opts := tui.AppOptions{Interval: config.DefaultSyncInterval}
	if s, err := openStore(cmd); err == nil {
		if set, err := syncSettings(s); err == nil {
			opts.Interval, opts.Local = set.interval, set.local
		}
	}
	return opts
}

var _ tui.PullRequestReader = (*tuiPlans)(nil)

// tuiPlans is the Plans adapter of the TUI on the Plans ref. It reads and
// writes plans with the code of the CLI commands, and runs bfc new and
// bfc edit for anything that needs the editor.
type tuiPlans struct {
	cmd *cobra.Command
	// checks keeps what gh said about the plans' pull requests (ADR 0035).
	checks checkCache
	// merges keeps the plan list's repository-wide gh pr list (plan
	// bfc-1qqj).
	merges mergeCache
}

// open opens the plans for reading, with a missing Plans ref as a
// *tui.NotSetUpError.
func (p *tuiPlans) open() (*store.Store, error) {
	s, err := openPlans(p.cmd, forReading)
	var nse *notSetUpError
	switch {
	case errors.As(err, &nse) && nse.remoteHasPlans:
		return nil, &tui.NotSetUpError{Advice: nse.Error()}
	case errors.As(err, &nse):
		return nil, &tui.NotSetUpError{}
	}
	return s, err
}

// Load returns every plan, newest activity first, or a *tui.NotSetUpError.
func (p *tuiPlans) Load(ctx context.Context) ([]tui.PlanRow, error) {
	s, err := p.open()
	if err != nil {
		return nil, err
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return nil, err
	}
	// One gh pr list for every plan, and only when a plan may have merged
	// pull requests to show (plan bfc-1qqj). Without gh the list shows no
	// merge, without an error.
	var prs map[ulid.ULID][]core.PullRequest
	if slices.ContainsFunc(views, func(v index.Plan) bool { return v.Status.State == core.StateInProgress }) {
		prs, _ = p.merges.pullRequests(ctx, extraEnv(p.cmd), s, views)
	}
	plans := make([]tui.PlanRow, len(views))
	for i, v := range views {
		plans[i] = tui.PlanRow{
			ShortID: v.ShortID, State: v.Status.State, Title: v.Title,
			Author: v.Status.Author.Email, LastActivity: v.LastActivity,
		}
		if v.Status.State == core.StateInProgress {
			m := core.MergeState(prs[v.ID])
			plans[i].MergedPRs, plans[i].CountedPRs = len(m.Merged), len(m.Counted)
		}
	}
	return plans, nil
}

// Inbox returns what waits on the current user, as bfc inbox lists it,
// and their work (core.WorkOf), or a *tui.NotSetUpError.
func (p *tuiPlans) Inbox(ctx context.Context) (tui.InboxData, error) {
	s, err := p.open()
	if err != nil {
		return tui.InboxData{}, err
	}
	me, err := currentUser(ctx, s)
	if err != nil {
		return tui.InboxData{}, err
	}
	views, err := loadPlansWithDocuments(ctx, s)
	if err != nil {
		return tui.InboxData{}, err
	}
	retries := map[string]map[string]string{}
	for _, v := range views {
		opts, err := retryOptions(ctx, p.cmd, s, v)
		if err != nil {
			return tui.InboxData{}, err
		}
		retries[v.ShortID] = opts
	}
	return tui.InboxData{Retries: retries, Me: me, Waiting: gatherWaiting(ctx, s, extraEnv(p.cmd), &p.merges, me, views), Work: gatherWork(ctx, s, me, views)}, nil
}

// MergeSummary reads the plan and what core.SummarizeMerge needs of it: its
// Handoffs, Change reviews and plan checks.
func (p *tuiPlans) MergeSummary(ctx context.Context, shortID string, pr int) (core.MergeSummary, error) {
	s, err := p.open()
	if err != nil {
		return core.MergeSummary{}, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return core.MergeSummary{}, err
	}
	doc, err := s.Read(ctx, core.PlanDir(v.ID)+"/plan.md")
	if err != nil {
		return core.MergeSummary{}, err
	}
	pw := core.PlanWork{ID: v.ID, ShortID: v.ShortID, Title: v.Title, Status: v.Status, Plan: doc}
	if pw.Handoffs, err = readHandoffs(ctx, s, v.ID); err != nil {
		return core.MergeSummary{}, err
	}
	if pw.Reviews, err = readReviews(ctx, s, v.ID); err != nil {
		return core.MergeSummary{}, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return core.MergeSummary{}, err
	}
	if pw.Checks, err = planChecks(ctx, s, v.ID, msgs); err != nil {
		return core.MergeSummary{}, err
	}
	return core.SummarizeMerge(pw, pr), nil
}

// Claim takes the Task as the current user with the code of bfc claim.
func (p *tuiPlans) Claim(ctx context.Context, shortID, task string) error {
	_, _, err := claimTask(ctx, p.cmd, shortID, task)
	return err
}

// NewPlan runs bfc new with the title, which opens the editor on intent.md
// while the screen is suspended. A failure carries the last line bfc new
// printed to stderr.
func (p *tuiPlans) NewPlan(title string) tea.Cmd {
	return p.runSelf([]string{"new", title}, func(err error) tea.Msg { return tui.PlanCreatedMsg{Err: err} })
}

// Edit runs bfc edit on the document, which opens the editor while the
// screen is suspended.
// Edit reports Changed when the Plans ref moved, so that an editor closed
// without a change does not count as a local change.
func (p *tuiPlans) Edit(shortID string, doc tui.Doc) tea.Cmd {
	if !doc.Editable() {
		return func() tea.Msg { return tui.PlanEditedMsg{Err: fmt.Errorf("%s is not a document to edit", doc)} }
	}
	args := []string{"edit", shortID}
	if doc == tui.DocIntent {
		args = append(args, "--intent")
	}
	before := p.tip()
	return p.runSelf(args, func(err error) tea.Msg {
		return tui.PlanEditedMsg{Err: err, Changed: err == nil && p.tip() != before}
	})
}

// tip is the commit of the Plans ref, or "" when it cannot be read.
func (p *tuiPlans) tip() string {
	s, err := openStore(p.cmd)
	if err != nil {
		return ""
	}
	tip, _ := s.Tip(context.Background())
	return tip
}

// runSelf runs this bfc with args while the screen is suspended. A failure
// carries the last line the command printed to stderr.
// It runs in the place of the TUI's command.
func (p *tuiPlans) runSelf(args []string, done func(error) tea.Msg) tea.Cmd {
	self, err := os.Executable()
	if err != nil {
		return func() tea.Msg { return done(err) }
	}
	var stderr bytes.Buffer
	c := exec.Command(self, args...)
	if pl := placeOf(p.cmd); pl.dir != "" || len(pl.env) > 0 {
		c.Dir = pl.dir
		c.Env = append(os.Environ(), pl.env...)
	}
	c.Stderr = io.MultiWriter(os.Stderr, &stderr)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
			if last := strings.TrimPrefix(lines[len(lines)-1], "Error: "); last != "" {
				err = errors.New(last)
			}
		}
		return done(err)
	})
}

// reviewEvents maps the TUI's review actions to their events.
var reviewEvents = map[tui.ReviewAction]core.EventType{
	tui.ActionSubmit:         core.Submitted,
	tui.ActionApprove:        core.Approved,
	tui.ActionRequestChanges: core.ChangesRequested,
	tui.ActionClose:          core.Closed,
	tui.ActionDone:           core.Done,
}

// ReadPullRequests implements tui.PullRequestReader: it asks gh for the
// pull requests of the plan and keeps the answer for Detail.
func (p *tuiPlans) ReadPullRequests(ctx context.Context, shortID string) error {
	s, err := openPlans(p.cmd, forReading)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return err
	}
	p.checks.read(ctx, extraEnv(p.cmd), s, v)
	return nil
}

// Detail returns one plan with the review actions the current user may
// take, checked with the same rules as the CLI commands. It starts no gh:
// what it shows of the pull requests of an in-progress plan is what
// ReadPullRequests last read (plan bfc-pn5b).
func (p *tuiPlans) Detail(ctx context.Context, shortID string) (tui.PlanDetail, error) {
	s, err := openPlans(p.cmd, forReading)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	v, refs, err := resolvePlanAmong(ctx, s, shortID)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	if ctx, err = readPlanDir(ctx, s, v.ID, refs); err != nil {
		return tui.PlanDetail{}, err
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	d := tui.PlanDetail{
		ShortID: v.ShortID, Title: v.Title, State: v.Status.State, Author: v.Status.Author.Email,
		RequiredApprovals: v.Status.RequiredApprovals, Approvers: v.Status.Approvers,
		Intent: v.Intent, Plan: v.Plan, Editable: core.CheckWritable(v.Status) == nil,
		Rigor: string(rigorOf(s, v).Level),
	}
	if d.Tasks, err = tuiTasks(ctx, s, v, actor); err != nil {
		return tui.PlanDetail{}, err
	}
	opts, err := retryOptions(ctx, p.cmd, s, v)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	for i := range d.Tasks {
		d.Tasks[i].RetryModel = opts[d.Tasks[i].ID]
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	open := core.OpenQuestions(msgs)
	d.Messages, d.OpenQuestions, d.Refs = tuiMessages(msgs, v.Plan), len(open), refChoices(v.Plan)
	checks, err := planChecks(ctx, s, v.ID, msgs)
	if err != nil {
		return tui.PlanDetail{}, err
	}
	d.Checks = tuiChecks(v.Status, actor, checks, checkPerson(p.cmd) == nil)
	var gh checkCacheEntry
	if v.Status.State == core.StateInProgress {
		e, known, fresh := p.checks.peek(ctx, s, v.ShortID)
		gh, d.PullRequestsStale, d.PullRequestsUnread = e, !fresh, !known
	}
	detailMerges(gh, v, &d)
	author := v.Status.Author.Email
	for _, r := range core.GrillRounds(msgs, author) {
		for _, q := range r {
			if q.Skipped {
				d.SkippedGrillQuestions++
			}
		}
	}
	// The review actions are Gates, for people only (ADR 0011), and so is
	// skipping a Grill Question.
	if checkPerson(p.cmd) != nil {
		return d, nil
	}
	// On a plan that is not the Current plan the agent runs bfc start
	// first, so the screen names the branch it switches to (ADR 0025).
	if core.CheckImplement(v.Status, v.Plan, false) == nil {
		if b, err := implementBranch(ctx, s, v); err != nil {
			d.ImplementHint = err.Error()
		} else {
			d.CanImplement, d.ImplementBranch, d.ImplementBranchKind = true, b.name, b.kindText
		}
	}
	for _, q := range open {
		if core.CheckSkip(msgs, q.ID, author, actor.Email) == nil {
			d.SkippableGrillQuestions++
		}
	}
	actions := planActions(p.cmd, v, actor, open, selfApproval(s))
	for _, a := range []tui.ReviewAction{tui.ActionSubmit, tui.ActionApprove, tui.ActionRequestChanges, tui.ActionClose} {
		if allowed(actions, string(a)) {
			d.Actions = append(d.Actions, a)
		}
	}
	if core.CheckApprove(v.Status, actor) == nil && !allowed(actions, actionApprove) {
		// Only an open Question blocks it, as in writeEvent.
		d.BlockingQuestions = len(open)
		d.GrillBlocking = !slices.ContainsFunc(open, func(q core.Message) bool { return !core.IsGrillQuestion(q, author) })
	}
	// done waits for the first read of the pull requests, which says whether
	// they are merged and what the plan check misses.
	if allowed(actions, actionDone) && !d.PullRequestsUnread {
		d.Actions = append(d.Actions, tui.ActionDone)
		if d.DoneWarnings, err = doneWarnings(ctx, s, v); err != nil {
			return tui.PlanDetail{}, err
		}
		cfg, _, err := readConfig(s)
		if err != nil {
			return tui.PlanDetail{}, err
		}
		detailCheck(gh, cfg, &d)
	}
	return d, nil
}

// tuiMessages returns the Discussion for the discussion tab, as
// writeDiscussion lists it, with the refs plan.md no longer has marked.
func tuiMessages(msgs []core.Message, plan []byte) []tui.MessageRow {
	var rows []tui.MessageRow
	for _, p := range core.Discussion(msgs) {
		by := p.Author.Name
		if by == "" {
			by = p.Author.Email
		}
		row := tui.MessageRow{
			ID: p.ID.String(), Depth: p.Depth, By: throughAgent(orDash(by), p.Agent), AI: p.Agent != "", At: p.At.Local(),
			To: p.To, Ref: p.Ref, Stale: core.StaleRef(p.Ref, plan),
			Question: p.IsQuestion(), Answered: p.Answered, Body: p.Body,
		}
		if p.Skipped() {
			row.SkippedBy = orDash(cmp.Or(p.Answer.Author.Name, p.Answer.Author.Email))
		}
		rows = append(rows, row)
	}
	return rows
}

// refChoices are what a new Message may be about, for the ref picker: the
// whole plan, intent.md, each heading of plan.md and each AC.
func refChoices(plan []byte) []tui.RefChoice {
	refs := []tui.RefChoice{{Label: "the whole plan"}, {Label: "intent.md", Ref: "intent.md"}}
	for _, h := range core.Headings(plan) {
		refs = append(refs, tui.RefChoice{Label: strings.Repeat("#", h.Level) + " " + h.Text, Ref: "plan.md#" + h.Anchor})
	}
	for _, c := range core.Criteria(plan) {
		refs = append(refs, tui.RefChoice{Label: c.ID + ": " + firstLine(c.Text), Ref: "plan.md#" + c.ID})
	}
	return refs
}

// tuiChecks returns the plan checks of the plan with Status st for the
// checks tab, in the wording of bfc show; nil without any. CanAcknowledge
// follows core.CheckAcknowledge for me, and is never set when person is
// false: acknowledge is for people.
func tuiChecks(st core.Status, me core.Person, checks []core.PullRequestCheck, person bool) []tui.CheckRow {
	var rows []tui.CheckRow
	for _, p := range checks {
		r := tui.CheckRow{
			ID: p.Check.ID.String(), PR: p.Check.PR, At: p.Check.At, Stale: p.Stale, Unverified: p.Unverified,
			CanAcknowledge: person && core.CheckAcknowledge(st, me, p) == nil,
		}
		for _, f := range p.Findings {
			r.Findings = append(r.Findings, findingLine(f))
		}
		if a := p.Acknowledgement; a != nil {
			r.AcknowledgedBy, r.Acknowledgement = orDash(a.Author.Name), firstLine(a.Body)
		}
		rows = append(rows, r)
	}
	return rows
}

// tuiTasks returns the Tasks of the plan v for the tasks tab: state,
// holder, whether me holds it, and the Handoffs of each with their Event.
func tuiTasks(ctx context.Context, s *store.Store, v index.Plan, me core.Person) ([]tui.TaskRow, error) {
	views := core.TaskViews(v.Status, v.Plan)
	if len(views) == 0 {
		return nil, nil
	}
	hs, events, err := planHandoffs(ctx, s, v)
	if err != nil {
		return nil, err
	}
	rows := make([]tui.TaskRow, 0, len(views))
	for _, t := range views {
		r := tui.TaskRow{ID: t.ID, Text: t.Text, State: t.State}
		if t.State != core.TaskOpen {
			r.Holder = throughAgent(orDash(t.Holder.Name), t.Agent)
			r.Mine = t.State == core.TaskClaimed && strings.EqualFold(t.Holder.Email, me.Email)
		}
		for _, h := range hs {
			if h.Task != t.ID || events[h.ID] == "" {
				continue
			}
			r.Handoffs = append(r.Handoffs, tui.HandoffRow{ID: h.ID.String(), By: throughAgent(orDash(h.Author.Name), h.Agent), Done: h.Done, Note: h.Note, Evidence: core.EvidenceLines(h.Done, h.Evidence)})
			if h.ID.String() == t.Handoff {
				r.Latest = firstLine(h.Note)
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// Review writes a review event the way the CLI command does.
func (p *tuiPlans) Review(ctx context.Context, shortID string, a tui.ReviewAction, reason string) error {
	if err := checkPerson(p.cmd); err != nil {
		return err
	}
	s, err := openPlans(p.cmd, forWriting)
	if err != nil {
		return err
	}
	switch a {
	case tui.ActionDoneSkipCheck:
		_, err = writeDone(ctx, s, shortID, reason, true, nil)
		return err
	case tui.ActionDoneMerged:
		// The merges and bfc done's rule, read again rather than from the
		// detail's cache (plan bfc-1qqj).
		if err := tuiRequireCheck(ctx, extraEnv(p.cmd), s, shortID); err != nil {
			return err
		}
		merged, err := mergedForDone(ctx, extraEnv(p.cmd), s, shortID)
		if err != nil {
			return err
		}
		_, err = writeDone(ctx, s, shortID, "", false, merged)
		return err
	case tui.ActionDone:
		// bfc done's rule, read again rather than from the detail's cache.
		if err := tuiRequireCheck(ctx, extraEnv(p.cmd), s, shortID); err != nil {
			return err
		}
	}
	_, err = writeReview(ctx, s, shortID, reviewEvents[a], reason)
	return err
}

// Acknowledge writes the Acknowledgement of a plan check with
// writeAcknowledgement, as bfc acknowledge does, after the TUI's rule
// (core.CheckAcknowledge) read again from the stored plan: only the plan
// author, only a check with something unacknowledged.
func (p *tuiPlans) Acknowledge(ctx context.Context, checkID, reason string) error {
	if err := checkPerson(p.cmd); err != nil {
		return err
	}
	id, err := ulid.ParseStrict(checkID)
	if err != nil {
		return fmt.Errorf("%q is not the ULID of a plan check", checkID)
	}
	s, err := openPlans(p.cmd, forWriting)
	if err != nil {
		return err
	}
	plan, err := findCheck(ctx, s, id)
	if err != nil {
		return err
	}
	v, err := loadPlan(ctx, s, plan)
	if err != nil {
		return err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return err
	}
	checks, err := planChecks(ctx, s, v.ID, msgs)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(checks, func(c core.PullRequestCheck) bool { return c.Check.ID == id })
	if i < 0 {
		return fmt.Errorf("plan check %s is not the newest check of its pull request on %s", id, v.ShortID)
	}
	actor, err := currentUser(ctx, s)
	if err != nil {
		return err
	}
	if err := core.CheckAcknowledge(v.Status, actor, checks[i]); err != nil {
		return err
	}
	_, _, err = writeAcknowledgement(p.cmd, s, id, reason)
	return err
}

// Ask writes a Message on the plan with writeMessage, as bfc ask does, with
// the addressees and ref checked the same way.
func (p *tuiPlans) Ask(ctx context.Context, shortID string, to []string, ref, body string) (string, error) {
	m, err := newMessage(to, ref)
	if err != nil {
		return "", err
	}
	m.Body = body
	s, err := openPlans(p.cmd, forWriting)
	if err != nil {
		return "", err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return "", err
	}
	if m, err = writeMessage(p.cmd, s, v, "ask", m, false); err != nil {
		return "", err
	}
	return m.ID.String(), nil
}

// Reply writes a reply with writeMessage, as bfc reply [--to] does.
func (p *tuiPlans) Reply(_ context.Context, messageID string, to []string, body string) (string, error) {
	id, err := ulid.ParseStrict(messageID)
	if err != nil {
		return "", fmt.Errorf("%q is not the ULID of a Message", messageID)
	}
	r, err := newMessage(to, "")
	if err != nil {
		return "", err
	}
	s, err := openPlans(p.cmd, forWriting)
	if err != nil {
		return "", err
	}
	v, m, err := writeReply(p.cmd, s, id, r.To, body, false)
	if err != nil {
		return "", err
	}
	// The answer to a Blocked Task's Question is the person's yes to going
	// on, as bfc reply gives it; the TUI shows no line of it.
	_ = resumeAfterReply(p.cmd, s, v, id)
	return m.ID.String(), nil
}

// tuiWatcher is the Watcher of the TUI: it reads the tip of the local Plans
// ref, every tui.DefaultWatchInterval. The app runs one read at a time and
// starts the next only after the previous one's result arrived, so the
// store opened by the first read is kept without a lock.
type tuiWatcher struct {
	cmd *cobra.Command
	s   *store.Store
}

// Tip returns the commit the Plans ref points to, or "" without a Plans ref.
func (w *tuiWatcher) Tip(ctx context.Context) (string, error) {
	if w.s == nil {
		s, err := openStore(w.cmd)
		if err != nil {
			return "", err
		}
		w.s = s
	}
	tip, err := w.s.Tip(ctx)
	if errors.Is(err, store.ErrNotInitialised) {
		return "", nil
	}
	return tip, err
}

// tuiSyncer is the Syncer of the TUI: bfc sync without printing, on the
// remote of the config file.
type tuiSyncer struct {
	cmd *cobra.Command
	// merges keeps the repository-wide gh pr list of the automatic done
	// between syncs (plan bfc-1qqj).
	merges mergeCache
}

// Sync pulls, then pushes, and reports how it went.
func (y *tuiSyncer) Sync(ctx context.Context) tui.SyncResult {
	offline := func(err error) tui.SyncResult {
		return tui.SyncResult{Outcome: tui.SyncOffline, Message: firstLine(err.Error())}
	}
	s, err := openStore(y.cmd)
	if err != nil {
		return offline(err)
	}
	var closed []string
	if d, err := runDirOf(ctx, s); err == nil {
		closed = closeOldQuestions(ctx, s, d, time.Now())
	}
	set, err := syncSettings(s)
	switch {
	case err != nil:
		return offline(err)
	case set.local:
		return tui.SyncResult{Outcome: tui.SyncLocalOnly}
	}
	pulled, _, err := s.Sync(ctx, set.remote, store.KeepNeither)
	var ce *store.ConflictError
	var re *store.RemoteError
	switch {
	case errors.As(err, &ce):
		var files []string
		for _, c := range ce.Conflicts {
			if name := path.Base(c.Path); !slices.Contains(files, name) {
				files = append(files, name)
			}
		}
		return tui.SyncResult{Outcome: tui.SyncConflict, Message: strings.Join(files, ", ")}
	case errors.As(err, &re):
		return tui.SyncResult{Outcome: tui.SyncOffline, Message: strings.TrimPrefix(firstLine(re.Message), "fatal: ")}
	case err != nil:
		return offline(err)
	}
	changed := pulled.Outcome == store.PullCreated || pulled.Outcome == store.PullFastForward || pulled.Outcome == store.PullMerged
	// Under done.on_merge: auto, finish the plans whose pull requests are
	// all merged, and push them (plan bfc-1qqj).
	lines, done := autoDone(ctx, y.cmd, s, &y.merges)
	if done > 0 {
		changed = true
		if _, err := s.Push(ctx, set.remote); err != nil {
			return offline(err)
		}
	}
	return tui.SyncResult{Outcome: tui.SyncOK, Changed: changed, Notice: strings.Join(append(closed, lines...), "; ")}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
