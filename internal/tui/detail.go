package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// PlanDetailScreen shows one plan: a header line with the document tabs,
// the document rendered with Glamour in a viewport, a status bar and the
// help line. It writes nothing itself: edits and review actions go through
// Plans, and the app syncs after them.
type PlanDetailScreen struct {
	plans   Plans
	shortID string
	keys    detailKeys
	th      Theme
	help    help.Model
	view    viewport.Model
	width   int
	height  int

	detail  PlanDetail
	loaded  bool
	loadErr error
	doc     Doc
	status  string // the last action's result or refusal
	failed  bool   // status is a refusal or error
	// typing is the action whose reason is being typed on the line above
	// the status bar, "" when none: request changes, or close and done,
	// where the line is also the confirmation.
	typing   ReviewAction
	reason   string
	syncText string // set by the app before each View
	syncHint string // set by the app: why sync is offline or in conflict
	canGrill bool   // set by the app: the Grill is available
	rendered string // the document as last rendered, to keep the scroll
	// reading is set while the pull requests of the plan are read.
	reading bool
	// taskAt is the selected Task of the tasks tab, and handoffs says
	// whether its Handoffs are shown instead of the Tasks.
	taskAt   int
	handoffs bool
	runs     []TaskRun
	runLog   bool
	stopTask string
	// msgAt is the selected Message of the discussion tab, and msgStart the
	// first line of each Message there, as last rendered.
	msgAt    int
	msgStart []int
	// compose is the step of a Message being written on the discussion
	// tab: the ref picker (refAt selected), the to line, then the text.
	// replyID and replyBy name the Message a reply answers; replyAI is set
	// when the AI wrote it, so that the reply asks the AI again.
	compose          composeStep
	refAt            int
	to, text         string
	replyID, replyBy string
	replyAI          bool
	// wrote is set after a Message was written here, so that the reload
	// that shows it does not announce it as new.
	wrote bool
	// implement starts an agent on the Tasks, set by the app (nil leaves
	// it out); confirm is the run that waits for confirmation, and run the
	// app's run, set by the app (ADR 0020).
	implement Implementer
	confirm   *ImplementRun
	run       implementStatus
	// thread answers Questions to ai, set by the app (nil leaves the AI
	// out); turn is its turn on this plan.
	thread ThreadTurns
	turn   aiTurn
	// canCheck is set by the app when plan checks can run, and check is
	// the app's checks (ADR 0035).
	canCheck bool
	check    checkStatus
	// checkAt is the selected check of the checks tab, and checkStart the
	// first line of each check there, as last rendered. acking is the
	// check whose Acknowledgement reason is typed in reason, nil when none.
	checkAt    int
	checkStart []int
	acking     *CheckRow
}

// newMessages counts the Messages of next that prev does not have.
func newMessages(prev, next []MessageRow) int {
	known := make(map[string]bool, len(prev))
	for _, r := range prev {
		known[r.ID] = true
	}
	n := 0
	for _, r := range next {
		if !known[r.ID] {
			n++
		}
	}
	return n
}

// composeStep is a step of writing a Message on the discussion tab.
type composeStep int

const (
	composeNone composeStep = iota
	composeRef
	composeTo
	composeText
)

// pickerRows is the number of ref choices the picker shows at a time.
const pickerRows = 6

// NewPlanDetail returns the detail screen of the plan with this Short ID.
// It loads the plan when its Init runs.
func NewPlanDetail(plans Plans, shortID string, th Theme) PlanDetailScreen {
	th = th.orDefault()
	return PlanDetailScreen{plans: plans, shortID: shortID, keys: newDetailKeys(), th: th, help: th.newHelp(), view: viewport.New()}
}

// backMsg asks the app to return to the list.
type backMsg struct{}

// openGrillMsg asks the app to open the Grill of the plan.
type openGrillMsg struct{ shortID string }

// implementPreparedMsg is the run Implementer.Prepare returned, for the
// confirmation.
type implementPreparedMsg struct {
	run ImplementRun
	err error
}

// startImplementMsg asks the app to start the confirmed run.
type startImplementMsg struct{ run ImplementRun }

type detailLoadedMsg struct {
	detail PlanDetail
	err    error
}

// pullRequestsReadMsg reports the read of a plan's pull requests.
type pullRequestsReadMsg struct {
	short string
	err   error
}

// reviewDoneMsg reports a review action; a nil err is a local change.
type reviewDoneMsg struct {
	action ReviewAction
	err    error
}

// checkAckedMsg reports an Acknowledgement from the checks tab; a nil err
// is a local change.
type checkAckedMsg struct{ err error }

func (m PlanDetailScreen) load() tea.Msg {
	d, err := m.plans.Detail(context.Background(), m.shortID)
	return detailLoadedMsg{d, err}
}

// readPullRequests starts the read of the pull requests when the detail
// just loaded lacks them or has old ones, and none goes: the plan shows
// without waiting for GitHub (plan bfc-pn5b).
func (m *PlanDetailScreen) readPullRequests() tea.Cmd {
	r, ok := m.plans.(PullRequestReader)
	if !ok || !m.detail.PullRequestsStale || m.reading {
		return nil
	}
	m.reading = true
	short := m.shortID
	return func() tea.Msg {
		return pullRequestsReadMsg{short, r.ReadPullRequests(context.Background(), short)}
	}
}

// Init loads the plan.
func (m PlanDetailScreen) Init() tea.Cmd { return tea.Batch(m.load, m.readRuns) }

// Update handles a message.
func (m PlanDetailScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if next, cmd, ok := m.updateTurn(msg); ok {
		return next, cmd
	}
	switch msg := msg.(type) {
	case taskRunsTick:
		if msg.short == m.shortID {
			return m, m.readRuns
		}
	case taskRunsMsg:
		if msg.short != m.shortID {
			return m, nil
		}
		m.runs = msg.runs
		if msg.err != nil {
			m.status, m.failed = "run: "+msg.err.Error(), true
		}
		m.refresh()
		if m.runLog {
			m.view.GotoBottom()
		} else if m.doc == DocTasks && !m.handoffs {
			m.followTask()
		}
		if _, ok := m.plans.(TaskRuns); ok {
			return m, m.runsTick()
		}
		return m, nil
	case taskRetriedMsg:
		m.status, m.failed = msg.task+": retry requested", msg.err != nil
		if msg.err != nil {
			m.status = msg.err.Error()
		}
		m.refresh()
		return m, m.load
	case taskStoppedMsg:
		m.status, m.failed = msg.task+": stop requested", msg.err != nil
		if msg.err != nil {
			m.status = msg.err.Error()
		}
		m.refresh()
		return m, m.load
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
		m.refresh()
	case pullRequestsReadMsg:
		if msg.short != m.shortID {
			return m, nil
		}
		m.reading = false
		if msg.err == nil {
			return m, m.load
		}
		// Not loaded again, which would read again at once: the next sync
		// or change of the plans does.
		m.status, m.failed = "pull requests: "+msg.err.Error(), true
		m.refresh()
	case detailLoadedMsg:
		m.loaded = true
		m.loadErr = msg.err
		if msg.err == nil {
			first := m.detail.ShortID == ""
			if n := newMessages(m.detail.Messages, msg.detail.Messages); n > 0 && !first && !m.wrote {
				m.status, m.failed = plural(n, "new Message")+" in the discussion.", false
			}
			m.wrote = false
			m.msgAt = keepMessage(m.detail.Messages, msg.detail.Messages, m.msgAt)
			m.detail = msg.detail
			if first && m.detail.Plan == nil {
				m.doc = DocIntent
			}
			m.taskAt = min(m.taskAt, max(len(m.detail.Tasks)-1, 0))
			m.checkAt = min(m.checkAt, max(len(m.detail.Checks)-1, 0))
		}
		var read tea.Cmd
		if msg.err == nil {
			read = m.readPullRequests()
		}
		m.refresh()
		return m, read
	case implementPreparedMsg:
		m.failed = msg.err != nil
		if msg.err != nil {
			m.status = "implement: " + msg.err.Error()
		} else {
			m.confirm = &msg.run
		}
		m.refresh()
	case reviewDoneMsg:
		m.failed = msg.err != nil
		m.status = string(msg.action) + ": done"
		if msg.err != nil {
			m.status = msg.err.Error()
		}
		return m, m.load
	case checkAckedMsg:
		m.failed = msg.err != nil
		m.status = "acknowledge: done"
		if msg.err != nil {
			m.status = msg.err.Error()
		}
		return m, m.load
	case PlanEditedMsg:
		m.failed = msg.Err != nil
		m.status = ""
		if msg.Err != nil {
			m.status = "edit: " + msg.Err.Error()
		}
		return m, m.load
	case MessageWrittenMsg:
		m.failed, m.wrote = msg.Err != nil, msg.Err == nil
		m.status = "Message written."
		if msg.Err != nil {
			m.status = msg.Err.Error()
			return m, m.load
		}
		if !msg.AskedAI || m.thread == nil {
			return m, m.load
		}
		if m.turn.running {
			m.status = "Message written. The AI is busy; press A on the Question later."
			return m, m.load
		}
		return m, tea.Batch(m.load, m.startTurn(msg.ID))
	case tea.KeyPressMsg:
		return m.press(msg)
	}
	return m, nil
}

func (m PlanDetailScreen) press(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if next, cmd, ok := m.pressRun(msg); ok {
		return next, cmd
	}
	if m.compose != composeNone {
		return m.pressCompose(msg)
	}
	if m.confirm != nil {
		r := *m.confirm
		switch {
		case key.Matches(msg, m.keys.Start):
			m.confirm = nil
			m.refresh()
			return m, func() tea.Msg { return startImplementMsg{r} }
		case key.Matches(msg, m.keys.Cancel):
			m.confirm = nil
			m.refresh()
		}
		return m, nil
	}
	if m.acking != nil {
		return m.typeAckReason(msg)
	}
	if m.typing != "" {
		done, cancelled := editLine(&m.reason, msg)
		if !done {
			return m, nil
		}
		a, reason := m.typing, strings.TrimSpace(m.reason)
		m.typing, m.reason = "", ""
		// Request changes needs a reason; for close it is optional. Done
		// that a required plan check keeps back needs the reason to skip
		// it (ADR 0035).
		skip := a == ActionDone && len(m.detail.CheckProblems) > 0
		if cancelled || reason == "" && (a == ActionRequestChanges || skip) {
			return m, nil
		}
		switch {
		case skip:
			a = ActionDoneSkipCheck
		case a == ActionDone && m.detail.AllMerged():
			// Done for the merged pull requests takes no note (plan
			// bfc-1qqj).
			a, reason = ActionDoneMerged, ""
		}
		return m, m.review(a, reason)
	}
	if next, cmd, ok := m.pressTurn(msg); ok {
		return next, cmd
	}
	if m.doc == DocTasks {
		if next, cmd, ok := m.pressTasks(msg); ok {
			return next, cmd
		}
	}
	if m.doc == DocDiscussion {
		if next, cmd, ok := m.pressDiscussion(msg); ok {
			return next, cmd
		}
	}
	if m.doc == DocChecks {
		if next, cmd, ok := m.pressChecks(msg); ok {
			return next, cmd
		}
	}
	switch {
	case key.Matches(msg, m.keys.Quit):
		m.stopTurn()
		return m, tea.Quit
	case key.Matches(msg, m.keys.Back):
		m.stopTurn() // leaving the plan stops its turn
		return m, func() tea.Msg { return backMsg{} }
	case key.Matches(msg, m.keys.SwitchDoc):
		m.doc, m.handoffs, m.runLog = m.doc.next(), false, false
		m.rendered = ""
		m.refresh()
		m.view.GotoTop()
		return m, nil
	case key.Matches(msg, m.keys.Check) && m.canStartCheck():
		m.status = ""
		short, prs := m.shortID, slices.Clone(m.detail.CheckablePRs)
		return m, func() tea.Msg { return startChecksMsg{short, prs} }
	case key.Matches(msg, m.keys.Grill) && m.canGrill && m.detail.Editable && m.loadErr == nil:
		return m, func() tea.Msg { return openGrillMsg{m.shortID} }
	case key.Matches(msg, m.keys.Edit) && m.detail.Editable && m.loadErr == nil && m.doc.Editable():
		m.status = ""
		return m, m.plans.Edit(m.shortID, m.doc)
	}
	for _, a := range m.detail.Actions {
		if !key.Matches(msg, m.keys.Review[a]) {
			continue
		}
		if a == ActionRequestChanges || a == ActionClose || a == ActionDone {
			m.typing, m.status = a, ""
			return m, nil
		}
		return m, m.review(a, "")
	}
	var cmd tea.Cmd
	m.view, cmd = m.view.Update(msg)
	return m, cmd
}

// pressTasks handles the keys of the tasks tab: ↑↓ select a Task, Enter
// shows its Handoffs and esc returns to the Tasks. ok is false for a key
// the rest of the screen handles.
func (m PlanDetailScreen) pressTasks(msg tea.KeyPressMsg) (_ tea.Model, _ tea.Cmd, ok bool) {
	n := len(m.detail.Tasks)
	switch {
	case m.handoffs && key.Matches(msg, m.keys.Back):
		m.handoffs = false
	case m.handoffs:
		return m, nil, false
	case key.Matches(msg, m.keys.Up) && n > 0:
		m.taskAt = max(m.taskAt-1, 0)
	case key.Matches(msg, m.keys.Down) && n > 0:
		m.taskAt = min(m.taskAt+1, n-1)
	case key.Matches(msg, m.keys.Handoffs) && n > 0:
		if r, ok := m.selectedRun(); ok && r.Running {
			m.runLog = true
		} else {
			m.handoffs = true
		}
	case key.Matches(msg, m.keys.CopyPrompt) && m.canCopyPrompt():
		m.status, m.failed = "implementation prompt copied", false
		// On a plan that is not the Current plan the agent runs bfc start
		// first (ADR 0025).
		if b := m.detail.ImplementBranch; b != "" {
			m.status += "; the agent switches to " + b + " (" + m.detail.ImplementBranchKind + ")"
		}
		return m, tea.SetClipboard(m.implement.Prompt(m.shortID)), true
	case key.Matches(msg, m.keys.Implement) && m.canStartRun():
		m.status = ""
		im, short := m.implement, m.shortID
		return m, func() tea.Msg {
			r, err := im.Prepare(context.Background(), short)
			return implementPreparedMsg{r, err}
		}, true
	default:
		return m, nil, false
	}
	m.rendered = ""
	m.refresh()
	if m.runLog {
		m.view.GotoBottom()
	} else if m.handoffs {
		m.view.GotoTop()
	} else {
		m.followTask()
	}
	return m, nil, true
}

// canCopyPrompt reports whether the implementation prompt is offered: an
// agent may be started on the plan now (ADR 0020).
func (m PlanDetailScreen) canCopyPrompt() bool {
	return m.implement != nil && m.loaded && m.loadErr == nil && m.detail.CanImplement
}

// canStartRun reports whether a non-interactive run is offered: as the
// prompt, while no run goes.
func (m PlanDetailScreen) canStartRun() bool {
	return m.canCopyPrompt() && !m.run.running && !m.check.running
}

// canStartCheck reports whether v starts the plan check of the pull
// requests that lack a valid one: only under check.run: auto, which fills
// CheckablePRs, and while no run or check goes.
func (m PlanDetailScreen) canStartCheck() bool {
	return m.canCheck && m.loadErr == nil && len(m.detail.CheckablePRs) > 0 && !m.run.running && !m.check.running
}

// checkLines are the lines of the app's plan checks of this plan.
func (m PlanDetailScreen) checkLines() []string {
	c := m.check
	switch {
	case c.shortID != m.shortID:
		return nil
	case c.running:
		return []string{m.th.dim.Render(fmt.Sprintf("Checking pull request #%d with Claude Code…", c.pr))}
	case c.last == nil:
		return nil
	case c.last.Err != nil && c.last.PR == 0:
		return []string{m.th.err.Render("Plan check not started: " + firstLine(c.last.Err.Error()))}
	case c.last.Err != nil:
		return []string{m.th.err.Render(fmt.Sprintf("Plan check of pull request #%d failed: %s", c.last.PR, firstLine(c.last.Err.Error())))}
	}
	return []string{m.th.dim.Render(fmt.Sprintf("Plan check of pull request #%d: %s", c.last.PR, lastLine(c.last.Result)))}
}

// implementLines are the lines of the run above the status bar: the
// confirmation, or the run of this plan, and on the tasks tab why an agent
// may not start when only the plan's branch is in the way.
func (m PlanDetailScreen) implementLines() []string {
	if r := m.confirm; r != nil {
		lines := []string{"Start Claude Code on " + r.ShortID + " in the background?"}
		// Each Task works in a worktree of its own and never in the
		// developer's checkout (ADR 0036).
		lines = append(lines, truncate("Each open or Paused Task works in a worktree of its own:", m.width))
		for _, l := range wrap(r.Worktrees+worktreeSep(r.Worktrees)+"T-<n>", m.width-2) {
			lines = append(lines, "  "+m.th.dim.Render(l))
		}
		lines = append(lines, truncate("on the branch "+r.Branch+"--T-<n>", m.width))
		lines = append(lines, wrap("Its commits are merged into "+r.Branch+" ("+r.BranchKind+"); your checkout, index and branch stay as they are.", m.width)...)
		if r.HeldBy != "" {
			for _, l := range wrap(r.HeldBy+" has "+r.Branch+" checked out, so a merge waits: the run ends after the first Task, which stays completed until you switch that checkout to another branch.", m.width) {
				lines = append(lines, m.th.warn.Render(l))
			}
		}
		for _, l := range wrap(r.CommandLine, m.width-2) {
			lines = append(lines, "  "+m.th.dim.Render(l))
		}
		for _, l := range wrap("it may use only: "+strings.Join(r.Tools, " "), m.width-2) {
			lines = append(lines, "  "+m.th.dim.Render(l))
		}
		for _, l := range wrap("log: "+r.Log, m.width-2) {
			lines = append(lines, "  "+m.th.dim.Render(l))
		}
		// A headless run cannot ask for a permission: the person adds the
		// commands it needs before it starts (bfc-rw5r).
		lines = append(lines, m.th.warn.Render(truncate("It may run any command through bfc evidence run. Besides the tools", m.width)))
		lines = append(lines, m.th.warn.Render(truncate("above, it may run only the commands allowed in", m.width)))
		settings := r.Settings
		if !r.SettingsFound {
			settings += " (not found)"
		}
		for _, l := range wrap(settings, m.width-2) {
			lines = append(lines, "  "+m.th.warn.Render(l))
		}
		// The confirmation is the person's yes to the pull request (ADR 0021).
		lines = append(lines, "When every Task is done, it opens a pull request.")
		return append(lines, m.th.dim.Render("(enter: start, esc: cancel)"))
	}
	var lines []string
	if m.doc == DocTasks && m.implement != nil && m.detail.ImplementHint != "" {
		for _, l := range strings.Split(m.detail.ImplementHint, "\n") {
			lines = append(lines, m.th.warn.Render(truncate(l, m.width)))
		}
	}
	if r := m.run; r.shortID == m.shortID {
		switch {
		case r.running:
			lines = append(lines, m.th.dim.Render("Implementing: running since "+r.since.Format("15:04")+" · log: "+r.log))
		case r.err != nil:
			lines = append(lines, m.th.err.Render("Implementing failed: "+firstLine(r.err.Error())))
		default:
			lines = append(lines, m.th.dim.Render("Implementing ended: "+lastLine(r.result)))
		}
	}
	return lines
}

// followTask scrolls the list of Tasks just enough to show the selected
// one and its output line when it has a local run.
func (m *PlanDetailScreen) followTask() {
	h := m.view.Height()
	at := m.taskAt
	for i := 0; i < m.taskAt; i++ {
		if r, ok := m.runFor(m.detail.Tasks[i].ID); ok && r.Running {
			at++
		}
	}
	end := at
	if r, ok := m.selectedRun(); ok && r.Running {
		end++
	}
	switch off := m.view.YOffset(); {
	case at < off:
		m.view.SetYOffset(at)
	case end >= off+h:
		m.view.SetYOffset(end - h + 1)
	}
}

// pressDiscussion handles the keys of the discussion tab: ↑↓ select a
// Message; on a writable plan enter replies to it and n starts a new
// Message. ok is false for a key the rest of the screen handles.
func (m PlanDetailScreen) pressDiscussion(msg tea.KeyPressMsg) (_ tea.Model, _ tea.Cmd, ok bool) {
	n := len(m.detail.Messages)
	switch {
	case key.Matches(msg, m.keys.Up) && n > 0:
		m.msgAt = max(m.msgAt-1, 0)
	case key.Matches(msg, m.keys.Down) && n > 0:
		m.msgAt = min(m.msgAt+1, n-1)
	case key.Matches(msg, m.keys.Reply) && n > 0 && m.writable():
		r := m.detail.Messages[min(m.msgAt, n-1)]
		m.compose, m.replyID, m.replyBy, m.replyAI, m.status = composeText, r.ID, r.By, r.AI && m.thread != nil, ""
		return m, nil, true
	case key.Matches(msg, m.keys.AskAI) && m.canAskAI():
		cmd := m.startTurn(m.detail.Messages[min(m.msgAt, n-1)].ID)
		m.rendered = ""
		m.refresh()
		return m, cmd, true
	case key.Matches(msg, m.keys.NewMessage) && m.writable():
		m.compose, m.refAt, m.replyID, m.status = composeRef, 0, "", ""
		if len(m.detail.Refs) == 0 {
			m.compose = composeTo
		}
		return m, nil, true
	default:
		return m, nil, false
	}
	m.rendered = ""
	m.refresh()
	m.followMessage()
	return m, nil, true
}

// pressChecks handles the keys of the checks tab: ↑↓ select a check, and
// K asks for the reason to acknowledge it when the current user may. ok
// is false for a key the rest of the screen handles.
func (m PlanDetailScreen) pressChecks(msg tea.KeyPressMsg) (_ tea.Model, _ tea.Cmd, ok bool) {
	n := len(m.detail.Checks)
	switch {
	case key.Matches(msg, m.keys.Up) && n > 0:
		m.checkAt = max(m.checkAt-1, 0)
	case key.Matches(msg, m.keys.Down) && n > 0:
		m.checkAt = min(m.checkAt+1, n-1)
	case key.Matches(msg, m.keys.Acknowledge) && m.canAcknowledge():
		c := m.detail.Checks[m.checkAt]
		m.acking, m.reason, m.status = &c, "", ""
		m.refresh()
		return m, nil, true
	default:
		return m, nil, false
	}
	m.rendered = ""
	m.refresh()
	m.follow(m.checkStart, m.checkAt)
	return m, nil, true
}

// canAcknowledge reports whether K acknowledges the selected check: the
// adapter allows it (CheckRow.CanAcknowledge).
func (m PlanDetailScreen) canAcknowledge() bool {
	return m.loaded && m.loadErr == nil && m.doc == DocChecks && m.checkAt < len(m.detail.Checks) && m.detail.Checks[m.checkAt].CanAcknowledge
}

// typeAckReason edits the reason of an Acknowledgement: enter writes it,
// esc or an empty reason cancels.
func (m PlanDetailScreen) typeAckReason(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	done, cancelled := editLine(&m.reason, msg)
	if !done {
		return m, nil
	}
	id, reason := m.acking.ID, strings.TrimSpace(m.reason)
	m.acking, m.reason = nil, ""
	m.refresh()
	if cancelled || reason == "" {
		return m, nil
	}
	plans := m.plans
	return m, func() tea.Msg {
		return checkAckedMsg{plans.Acknowledge(context.Background(), id, reason)}
	}
}

// writable reports whether Messages may be written on the plan shown: it
// loaded and is not closed or done (core.CheckWritable).
func (m PlanDetailScreen) writable() bool { return m.loaded && m.loadErr == nil && m.detail.Editable }

// pressCompose handles the keys while a Message is written: the picker
// takes ↑↓, enter and esc; the to and text lines are typed, enter goes on
// and esc cancels. An empty text writes nothing.
func (m PlanDetailScreen) pressCompose(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.compose {
	case composeRef:
		switch {
		case key.Matches(msg, m.keys.Up):
			m.refAt = max(m.refAt-1, 0)
		case key.Matches(msg, m.keys.Down):
			m.refAt = min(m.refAt+1, len(m.detail.Refs)-1)
		case key.Matches(msg, m.keys.Choose):
			m.compose = composeTo
		case key.Matches(msg, m.keys.Cancel):
			m.endCompose()
		}
		return m, nil
	case composeTo:
		done, cancelled := editLine(&m.to, msg)
		switch {
		case cancelled:
			m.endCompose()
		case done:
			m.compose = composeText
		}
		return m, nil
	}
	done, cancelled := editLine(&m.text, msg)
	if !done {
		return m, nil
	}
	body := strings.TrimSpace(m.text)
	cmd := m.write(body)
	m.endCompose()
	if cancelled || body == "" {
		return m, nil
	}
	return m, cmd
}

// endCompose leaves writing a Message.
func (m *PlanDetailScreen) endCompose() {
	m.compose, m.to, m.text, m.replyID, m.replyBy, m.replyAI = composeNone, "", "", "", "", false
}

// composeRef is the ref of the new Message, "" for the whole plan.
func (m PlanDetailScreen) composeRef() string {
	if m.replyID != "" || m.refAt >= len(m.detail.Refs) {
		return ""
	}
	return m.detail.Refs[m.refAt].Ref
}

// addressees are the entries of the to line, trimmed, empty ones left out.
func (m PlanDetailScreen) addressees() []string {
	var to []string
	for _, a := range strings.Split(m.to, ",") {
		if a = strings.TrimSpace(a); a != "" {
			to = append(to, a)
		}
	}
	return to
}

// write returns the command that writes the Message being composed with
// this text: a reply, or a new Message with its to and ref.
func (m PlanDetailScreen) write(body string) tea.Cmd {
	plans, short := m.plans, m.shortID
	if id := m.replyID; id != "" {
		var to []string
		if m.replyAI {
			to = []string{core.AI}
		}
		return func() tea.Msg {
			rid, err := plans.Reply(context.Background(), id, to, body)
			return MessageWrittenMsg{ID: rid, AskedAI: asksAI(to), Err: err}
		}
	}
	to, ref := m.addressees(), m.composeRef()
	return func() tea.Msg {
		id, err := plans.Ask(context.Background(), short, to, ref, body)
		return MessageWrittenMsg{ID: id, AskedAI: asksAI(to), Err: err}
	}
}

// composeLines are the lines of the Message being written, above the
// status bar.
func (m PlanDetailScreen) composeLines() []string {
	switch m.compose {
	case composeRef:
		lines := []string{"About " + m.th.dim.Render("(↑↓ select, enter: choose, esc: cancel)")}
		from := max(m.refAt-pickerRows+1, 0)
		for i := from; i < min(from+pickerRows, len(m.detail.Refs)); i++ {
			if i == m.refAt {
				lines = append(lines, m.th.selected.Render("▶ "+m.detail.Refs[i].Label))
			} else {
				lines = append(lines, "  "+m.detail.Refs[i].Label)
			}
		}
		return lines
	case composeTo:
		return []string{m.typedLine("To (emails or ai, empty for none): ", m.to, "enter: next")}
	case composeText:
		return []string{m.typedLine(m.textPrompt(), m.text, "enter: send")}
	}
	return nil
}

// textPrompt says what the text line writes: a reply, a Question with its
// addressees, or a Message about its ref.
func (m PlanDetailScreen) textPrompt() string {
	if m.replyID != "" && m.replyAI {
		return "Question to ai: "
	}
	if m.replyID != "" {
		return "Reply to " + m.replyBy + ": "
	}
	about := m.composeRef()
	if to := m.addressees(); len(to) > 0 {
		p := "Question to " + strings.Join(to, ", ")
		if about != "" {
			p += " about " + about
		}
		return p + ": "
	}
	if about == "" {
		about = "the whole plan"
	}
	return "Message about " + about + ": "
}

// typedLine is a line being typed after prompt, with the cursor and the
// hint; when the text does not fit, its end is shown.
func (m PlanDetailScreen) typedLine(prompt, text, hint string) string {
	if room := m.width - lipgloss.Width(prompt) - 2; m.width > 0 && lipgloss.Width(text) > room {
		r := []rune(text)
		text = "…" + string(r[max(len(r)-room+1, 0):])
	}
	return prompt + text + "▌  " + m.th.dim.Render("("+hint+", esc: cancel)")
}

// followMessage scrolls the discussion just enough to show the selected
// Message, from its first line down as far as the view allows.
func (m *PlanDetailScreen) followMessage() { m.follow(m.msgStart, m.msgAt) }

// follow scrolls the view just enough to show the entry at of a list
// whose entries start at the lines starts, from its first line down as far
// as the view allows.
func (m *PlanDetailScreen) follow(starts []int, at int) {
	if at >= len(starts) {
		return
	}
	h := m.view.Height()
	start, end := starts[at], m.view.TotalLineCount()
	if at+1 < len(starts) {
		end = starts[at+1]
	}
	end = min(end, start+h) // the line after the part to show
	switch off := m.view.YOffset(); {
	case start < off:
		m.view.SetYOffset(start)
	case end > off+h:
		m.view.SetYOffset(end - h)
	}
}

// keepMessage returns the index in next of the Message selected at in
// prev, so that a reload keeps the selection; the same index, kept in
// range, when that Message is gone.
func keepMessage(prev, next []MessageRow, at int) int {
	if at < len(prev) {
		for i, r := range next {
			if r.ID == prev[at].ID {
				return i
			}
		}
	}
	return min(at, max(len(next)-1, 0))
}

func (m PlanDetailScreen) review(a ReviewAction, reason string) tea.Cmd {
	plans, short := m.plans, m.shortID
	return func() tea.Msg {
		return reviewDoneMsg{a, plans.Review(context.Background(), short, a, reason)}
	}
}

// footer returns the lines below the document.
func (m PlanDetailScreen) footer() []string {
	lines := append(m.composeLines(), m.turnLines()...)
	if m.stopTask != "" {
		lines = append(lines, "Stop "+m.stopTask+"'s run? Its crewmate ends, and its Task is released with a Handoff.")
	}
	lines = append(lines, m.implementLines()...)
	lines = append(lines, m.checkLines()...)
	if m.reading && m.detail.PullRequestsUnread {
		lines = append(lines, m.th.dim.Render("Reading pull requests…"))
	}
	if c := m.acking; c != nil {
		lines = append(lines, m.typedLine(fmt.Sprintf("Acknowledge the check of PR #%d? Reason: ", c.PR), m.reason, "enter: acknowledge"))
	}
	switch m.typing {
	case ActionRequestChanges:
		lines = append(lines, "Reason: "+m.reason+"▌  "+m.th.dim.Render("(enter: request changes, esc: cancel)"))
	case ActionClose:
		lines = append(lines, "Close "+m.shortID+"? Reason (optional): "+m.reason+"▌  "+m.th.dim.Render("(enter: close, esc: cancel)"))
	case ActionDone:
		for _, w := range m.detail.DoneWarnings {
			lines = append(lines, m.th.warn.Render("warning: "+w))
		}
		if len(m.detail.CheckProblems) > 0 {
			for _, p := range m.detail.CheckProblems {
				lines = append(lines, m.th.warn.Render(p))
			}
			lines = append(lines, "Mark "+m.shortID+" done without a plan check? Reason: "+m.reason+"▌  "+m.th.dim.Render("(enter: done, esc: cancel)"))
			break
		}
		if m.detail.AllMerged() {
			lines = append(lines, "Mark "+m.shortID+" done: pull requests "+prList(m.detail.MergedPRs)+" merged? "+m.th.dim.Render("(enter: done, esc: cancel)"))
			break
		}
		lines = append(lines, "Mark "+m.shortID+" done? It is final. Note (optional): "+m.reason+"▌  "+m.th.dim.Render("(enter: done, esc: cancel)"))
	}
	if m.typing == "" && m.compose == composeNone {
		if hint := m.blockingHint(); hint != "" {
			lines = append(lines, m.th.warn.Render(hint))
		}
	}
	if n := m.detail.SkippedGrillQuestions; n > 0 && m.typing == "" && m.compose == composeNone {
		lines = append(lines, m.th.dim.Render(plural(n, "Grill Question")+" skipped"))
	}
	if m.status != "" {
		style := m.th.dim
		if m.failed {
			style = m.th.err
		}
		lines = append(lines, style.Render(m.status))
	}
	if m.syncHint != "" {
		lines = append(lines, m.th.err.Render(m.syncHint))
	}
	return append(lines, m.statusBar(), m.helpLine())
}

// helpLine renders the keys valid now on one line. When they do not fit
// the width, the hints the screen shows anyway give way first: ↑↓, then
// tab, whose tabs the header lists; the actions, back and quit stay.
func (m PlanDetailScreen) helpLine() string {
	keys := m.helpKeys()
	full := m.help // measured without the help's own cut
	full.SetWidth(0)
	for _, drop := range []key.Binding{m.keys.Up, m.keys.Scroll, m.keys.SwitchDoc} {
		if m.width <= 0 || lipgloss.Width(full.ShortHelpView(keys)) <= m.width {
			break
		}
		keys = slices.DeleteFunc(keys, func(k key.Binding) bool { return k.Help() == drop.Help() })
	}
	return m.help.ShortHelpView(keys)
}

// helpKeys lists the keys valid now.
func (m PlanDetailScreen) helpKeys() []key.Binding {
	if m.stopTask != "" {
		return []key.Binding{m.keys.ConfirmStop, m.keys.Cancel}
	}
	if m.doc == DocTasks && m.runLog {
		keys := []key.Binding{m.keys.Scroll, m.keys.Back, m.keys.Quit}
		if r, ok := m.selectedRun(); ok && r.Running {
			keys = append([]key.Binding{m.keys.StopRun}, keys...)
		}
		return keys
	}
	switch m.compose {
	case composeRef:
		return []key.Binding{m.keys.Up, m.keys.Choose, m.keys.Cancel}
	case composeTo, composeText:
		return []key.Binding{m.keys.Cancel}
	}
	if m.confirm != nil {
		return []key.Binding{m.keys.Start, m.keys.Cancel}
	}
	if m.acking != nil {
		return []key.Binding{m.keys.Cancel}
	}
	keys := []key.Binding{m.keys.SwitchDoc}
	if m.doc == DocTasks && !m.handoffs && len(m.detail.Tasks) > 0 {
		keys = append(keys, m.keys.Up)
		if _, ok := m.plans.(TaskRetrier); ok && m.detail.Tasks[m.taskAt].RetryModel != "" {
			retry := m.keys.Retry
			retry.SetHelp("R", "retry on "+m.detail.Tasks[m.taskAt].RetryModel)
			keys = append(keys, retry)
		}
		if r, ok := m.selectedRun(); ok && r.Running {
			keys = append(keys, m.keys.RunLog, m.keys.StopRun)
		} else {
			keys = append(keys, m.keys.Handoffs)
		}
		if m.canCopyPrompt() {
			keys = append(keys, m.keys.CopyPrompt)
		}
		if m.canStartRun() {
			keys = append(keys, m.keys.Implement)
		}
	}
	if m.doc == DocDiscussion {
		if len(m.detail.Messages) > 0 {
			keys = append(keys, m.keys.Up)
			if m.writable() && !m.turn.over() {
				keys = append(keys, m.keys.Reply)
			}
			if m.canAskAI() {
				keys = append(keys, m.keys.AskAI)
			}
		}
		if m.writable() {
			keys = append(keys, m.keys.NewMessage)
		}
	}
	if m.doc == DocChecks && len(m.detail.Checks) > 0 {
		keys = append(keys, m.keys.Up)
		if m.canAcknowledge() {
			keys = append(keys, m.keys.Acknowledge)
		}
	}
	if m.detail.Editable && m.doc.Editable() {
		keys = append(keys, m.keys.Edit)
		if m.canGrill {
			keys = append(keys, m.keys.Grill)
		}
	}
	for _, a := range reviewActionOrder {
		if slices.Contains(m.detail.Actions, a) {
			keys = append(keys, m.keys.Review[a])
		}
	}
	if m.canStartCheck() {
		keys = append(keys, m.keys.Check)
	}
	if m.doc.Editable() || m.handoffs {
		keys = append(keys, m.keys.Scroll)
	}
	switch {
	case m.turn.running:
		return append(keys, m.keys.StopTurn, m.keys.Quit)
	case m.turn.over():
		return append(append([]key.Binding{m.keys.AskAgain}, keys...), m.keys.Dismiss, m.keys.Quit)
	}
	return append(keys, m.keys.Back, m.keys.Quit)
}

// statusBar shows state, Approvals, author and sync in reverse video.
func (m PlanDetailScreen) statusBar() string {
	d := m.detail
	parts := []string{string(d.State)}
	if d.Rigor != "" {
		parts = append(parts, "rigor: "+d.Rigor)
	}
	if d.State == core.StateInProgress && len(d.Tasks) > 0 {
		completed := 0
		for _, t := range d.Tasks {
			if t.State == core.TaskCompleted {
				completed++
			}
		}
		parts = append(parts, fmt.Sprintf("%d/%d tasks", completed, len(d.Tasks)))
	}
	if m := detailMerge(d); m != "" {
		parts = append(parts, m)
	}
	if d.RequiredApprovals > 0 {
		a := fmt.Sprintf("%d/%d approvals", len(d.Approvers), d.RequiredApprovals)
		if len(d.Approvers) > 0 {
			names := make([]string, len(d.Approvers))
			for i, e := range d.Approvers {
				names[i], _, _ = strings.Cut(e, "@")
			}
			a += " (" + strings.Join(names, ", ") + ")"
		}
		parts = append(parts, a)
	}
	if d.Author != "" {
		parts = append(parts, d.Author)
	}
	// The sync status keeps its place; the plan's facts give way.
	right := " " + m.syncText + " "
	left := truncate(" "+strings.Join(parts, " · "), max(m.width-lipgloss.Width(right), 1))
	gap := max(m.width-lipgloss.Width(left)-lipgloss.Width(right), 0)
	return m.th.selected.Render(truncate(left+strings.Repeat(" ", gap)+right, m.width))
}

// detailMerge names the merged pull requests of the plan (plan bfc-1qqj):
// "#12 merged", "#12 merged (1/2)" when only some counted ones are, and
// "finished: #12, #14 merged" for a plan done because they were merged.
func detailMerge(d PlanDetail) string {
	if len(d.MergedPRs) == 0 {
		return ""
	}
	nums := prList(d.MergedPRs)
	switch {
	case d.State == core.StateDone:
		return "finished: " + nums + " merged"
	case d.State != core.StateInProgress:
		return ""
	case len(d.MergedPRs) < len(d.CountedPRs):
		return fmt.Sprintf("%s merged (%d/%d)", nums, len(d.MergedPRs), len(d.CountedPRs))
	}
	return nums + " merged"
}

// prList is pull request numbers as "#12, #14".
func prList(prs []int) string {
	s := make([]string, len(prs))
	for i, n := range prs {
		s[i] = fmt.Sprintf("#%d", n)
	}
	return strings.Join(s, ", ")
}

// header is the Short ID and title, cut so that the tabs fit, and the
// tabs in the order Tab goes through them.
func (m PlanDetailScreen) header() string {
	tabs := make([]string, len(docTabs))
	for i, d := range docTabs {
		name := d.String()
		if d == DocDiscussion && m.detail.OpenQuestions > 0 {
			name += fmt.Sprintf(" (%d open)", m.detail.OpenQuestions)
		}
		tabs[i] = m.th.dim.Render(name)
		if d == m.doc {
			tabs[i] = m.th.tab.Render(name)
		}
	}
	right := "   " + strings.Join(tabs, "   ")
	title := m.shortID + "  " + m.detail.Title
	if m.width > 0 {
		title = truncate(title, max(m.width-lipgloss.Width(right), len(m.shortID)))
	}
	return m.th.title.Render(title) + right
}

// bodyHeight is the height of the viewport: what the header and footer
// leave.
func (m PlanDetailScreen) bodyHeight() int {
	return max(m.height-1-len(m.footer()), 1)
}

// refresh sizes the viewport and renders the shown document again with
// Glamour, keeping the scroll position. It runs on resize, load and
// document switch only; View never renders Markdown.
func (m *PlanDetailScreen) refresh() {
	m.view.SetWidth(m.width)
	m.view.SetHeight(m.bodyHeight())
	content := m.render()
	m.msgStart, m.checkStart = nil, nil
	if m.doc == DocDiscussion && m.loaded && m.loadErr == nil {
		_, m.msgStart = m.renderDiscussion()
	}
	if m.doc == DocChecks && m.loaded && m.loadErr == nil {
		_, m.checkStart = m.renderChecks()
	}
	if content == m.rendered {
		return
	}
	offset := m.view.YOffset()
	m.view.SetContent(content)
	m.view.SetYOffset(offset)
	m.rendered = content
}

func (m PlanDetailScreen) render() string {
	switch {
	case !m.loaded:
		return "  Loading " + m.shortID + "…"
	case m.loadErr != nil:
		return m.th.err.Render("  " + m.loadErr.Error())
	}
	switch m.doc {
	case DocTasks:
		return m.renderTasks()
	case DocDiscussion:
		content, _ := m.renderDiscussion()
		return content
	case DocChecks:
		content, _ := m.renderChecks()
		return content
	}
	text := m.detail.Plan
	if m.doc == DocIntent {
		text = m.detail.Intent
	}
	if text == nil {
		return fmt.Sprintf("  No %s yet. Press e to write it.", m.doc)
	}
	return renderMarkdown(withoutFrontMatter(string(text)), m.width, m.th)
}

// renderTasks is the tasks tab: one line per Task with its state, holder
// and the first line of its latest Handoff, or the Handoffs of the selected
// Task.
func (m PlanDetailScreen) renderTasks() string {
	tasks := m.detail.Tasks
	if len(tasks) == 0 {
		return "  No Tasks yet: plan.md lists them under ## Tasks."
	}
	at := min(m.taskAt, len(tasks)-1)
	if m.runLog {
		if r, ok := m.selectedRun(); ok {
			return m.renderRunLog(r)
		}
	}
	if m.handoffs {
		t := tasks[at]
		first := firstLine(t.Text)
		lines := []string{m.th.title.Render(t.ID + "  " + first), ""}
		if len(t.Handoffs) == 0 {
			lines = append(lines, "  No Handoffs yet.")
		}
		for _, h := range t.Handoffs {
			what := "released"
			if h.Done {
				what = "completed"
			}
			lines = append(lines, m.th.dim.Render(fmt.Sprintf("Handoff %s · %s by %s", h.ID, what, h.By)))
			for _, l := range h.Evidence {
				lines = append(lines, "  "+l)
			}
			if len(h.Evidence) > 0 {
				lines = append(lines, "")
			}
			for _, l := range strings.Split(h.Note, "\n") {
				lines = append(lines, "  "+l)
			}
			lines = append(lines, "")
		}
		return strings.Join(lines, "\n")
	}
	var lines []string
	for i, t := range tasks {
		first := firstLine(t.Text)
		holder := t.Holder
		switch {
		case holder == "":
			holder = "-"
		case t.Mine:
			holder += " (you)"
		}
		state := string(t.State)
		if r, ok := m.runFor(t.ID); ok && r.Running {
			state = r.state()
		}
		line := fmt.Sprintf("%s  %s  %s  %s", t.ID, state, holder, first)
		if t.Latest != "" {
			line += "  · " + t.Latest
		}
		switch {
		case i == at:
			line = m.th.selected.Render("▶ " + line)
		case t.Mine:
			line = m.th.title.Render("  " + line)
		default:
			line = "  " + line
		}
		lines = append(lines, line)
		if r, ok := m.runFor(t.ID); ok && (r.Running || r.Queued != "") {
			lines = append(lines, "    crewmate: "+r.lastOutput(m.shortID))
		}
	}
	return strings.Join(lines, "\n")
}

// renderDiscussion is the discussion tab: every Message in Discussion
// order, a line with its author, time, addressees, open or answered and
// ref, then its text, indented two spaces per depth, with a blank line
// between Threads. It also returns the first line of each Message.
func (m PlanDetailScreen) renderDiscussion() (string, []int) {
	msgs := m.detail.Messages
	if len(msgs) == 0 {
		if m.detail.Editable {
			return "  No Discussion yet. Press n to start one.", nil
		}
		return "  No Discussion.", nil
	}
	at := min(m.msgAt, len(msgs)-1)
	var lines []string
	starts := make([]int, len(msgs))
	// The turn's text goes under the Thread of its Question.
	turnDepth, inTurn := -1, false
	for i, r := range msgs {
		if i > 0 && r.Depth == 0 {
			if inTurn {
				lines, inTurn = append(lines, m.turnUnder(turnDepth)...), false
			}
			lines = append(lines, "")
		}
		if m.turn.question != "" && r.ID == m.turn.question {
			turnDepth, inTurn = r.Depth, true
		}
		starts[i] = len(lines)
		indent := strings.Repeat("  ", r.Depth)
		head := indent + messageHead(r)
		if i == at {
			head = m.th.selected.Render("▶ " + head)
		} else {
			head = "  " + m.th.dim.Render(head)
		}
		lines = append(lines, head)
		body := "    " + indent
		for _, l := range wrap(r.Body, m.width-len(body)) {
			lines = append(lines, body+l)
		}
	}
	if inTurn {
		lines = append(lines, m.turnUnder(turnDepth)...)
	}
	return strings.Join(lines, "\n"), starts
}

// renderChecks is the checks tab: for each pull request its newest check,
// a line with the pull request, ULID, stale marker and time, then its
// Acknowledgement, Findings and unverified criteria, as bfc show lists
// them, with a blank line between checks. It also returns the first line
// of each check.
func (m PlanDetailScreen) renderChecks() (string, []int) {
	checks := m.detail.Checks
	if len(checks) == 0 {
		return "  No plan checks yet.", nil
	}
	at := min(m.checkAt, len(checks)-1)
	var lines []string
	starts := make([]int, len(checks))
	for i, c := range checks {
		if i > 0 {
			lines = append(lines, "")
		}
		starts[i] = len(lines)
		fields := []string{fmt.Sprintf("PR #%d", c.PR), c.ID}
		if c.Stale {
			fields = append(fields, "stale: plan.md changed since")
		}
		if len(c.Findings) == 0 {
			fields = append(fields, "no findings")
		}
		head := strings.Join(append(fields, c.At.Format("01-02 15:04")), "  ")
		if i == at {
			head = m.th.selected.Render("▶ " + head)
		} else {
			head = "  " + head
		}
		lines = append(lines, head)
		if c.AcknowledgedBy != "" {
			lines = append(lines, "    "+m.th.dim.Render("acknowledged by "+c.AcknowledgedBy+": "+c.Acknowledgement))
		}
		for _, f := range c.Findings {
			lines = append(lines, "    "+f)
		}
		for _, id := range c.Unverified {
			lines = append(lines, "    cannot verify: "+id)
		}
	}
	return strings.Join(lines, "\n"), starts
}

// messageHead is the first line of a Message on the discussion tab.
func messageHead(r MessageRow) string {
	parts := []string{r.By, r.At.Format("01-02 15:04")}
	if r.Question {
		status := "open"
		switch {
		case r.SkippedBy != "":
			status = "skipped by " + r.SkippedBy
		case r.Answered:
			status = "answered"
		}
		parts = append(parts, "to "+strings.Join(r.To, ", "), status)
	}
	if r.Ref != "" {
		ref := r.Ref
		if r.Stale {
			ref += " (stale)"
		}
		parts = append(parts, ref)
	}
	return strings.Join(parts, " · ")
}

// firstLine is the first line of a text.
func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}

// lastLine is the last line of a text that is not blank: an agent ends its
// result with its final word, such as that every Task is done.
func lastLine(s string) string {
	s = strings.TrimSpace(s)
	return strings.TrimSpace(s[strings.LastIndex(s, "\n")+1:])
}

// withoutFrontMatter drops the YAML front matter of intent.md; its title
// is already in the header.
func withoutFrontMatter(doc string) string {
	rest, ok := strings.CutPrefix(doc, "---\n")
	if !ok {
		return doc
	}
	if _, body, ok := strings.Cut(rest, "\n---\n"); ok {
		return body
	}
	return doc
}

// renderMarkdown renders a document with Glamour for the given width, in
// the theme's style.
func renderMarkdown(md string, width int, th Theme) string {
	r, err := glamour.NewTermRenderer(glamour.WithStyles(th.markdownStyle()), glamour.WithWordWrap(max(width-4, 20)))
	if err != nil {
		return md
	}
	out, err := r.Render(md)
	if err != nil {
		return md
	}
	return strings.Trim(out, "\n")
}

// View draws the screen; the app sets the sync text first.
func (m PlanDetailScreen) View() tea.View {
	m.view.SetHeight(m.bodyHeight())
	lines := append([]string{m.header()}, strings.Split(m.view.View(), "\n")...)
	lines = append(lines, m.footer()...)
	for i := range lines {
		lines[i] = truncate(lines[i], m.width)
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	return v
}

// blockingHint says what open Questions approval waits on and who acts on
// them: the plan author answers or skips Grill Questions in the Grill; a
// reviewer waits for the author (ADR 0019). "" when nothing waits.
func (m PlanDetailScreen) blockingHint() string {
	d := m.detail
	if n := d.SkippableGrillQuestions; n > 0 && m.canGrill && d.Editable {
		return "Approval waits on " + plural(n, "open Question") + "; g opens the Grill to answer or skip them"
	}
	n := d.BlockingQuestions
	switch {
	case n == 0:
		return ""
	case d.GrillBlocking:
		return "Approval waits on " + plural(n, "open Question") + "; the author answers or skips them in the Grill"
	default:
		return "Approval waits on " + plural(n, "open Question") + "; tab to the discussion to answer them"
	}
}

// worktreeSep is the separator of a path, as that path spells it.
func worktreeSep(dir string) string {
	if strings.Contains(dir, `\`) {
		return `\`
	}
	return "/"
}
