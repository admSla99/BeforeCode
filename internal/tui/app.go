package tui

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// App is the root model of the TUI: it shows the Inbox (the start screen)
// or the plan list, the detail of one plan or its Grill, and owns the
// background sync. The screens know nothing about
// sync; the app syncs on a timer and after every local change, shows the
// status in the detail's status bar, and reloads the screens when a sync
// brings changes. It also watches the tip of the local Plans ref and
// reloads the screens when another process, such as an agent running the
// CLI, moved it.
type App struct {
	plans  Plans
	syncer Syncer
	opts   AppOptions
	now    func() time.Time

	inbox  Inbox
	list   PlanList
	onList bool // the plan list is shown instead of the Inbox
	detail *PlanDetailScreen
	grill  *GrillScreen // the Grill of the detail's plan, over the detail
	sync   syncState
	watch  watchState
	width  int
	height int

	// run is the non-interactive run on a plan, at most one at a time
	// (ADR 0020); stopRun cancels it while it goes, askQuit is set while
	// the app asks whether to stop it and quit, and stopping once the
	// person said yes: the app quits when the run has ended, so that the
	// agent's process never outlives bfc.
	run      implementStatus
	stopRun  context.CancelFunc
	askQuit  bool
	stopping bool
	// check is the app's plan checks, one at a time and never while a run
	// goes (ADR 0035); stopCheck cancels the one running.
	check     checkStatus
	stopCheck context.CancelFunc
}

// AppOptions configures the app.
type AppOptions struct {
	// Interval is the time between background syncs.
	Interval time.Duration
	// Local is local mode: nothing is synced.
	Local bool
	// Grill runs the Grill screen; nil leaves the Grill out.
	Grill Grill
	// Implement starts an agent on the Tasks of a plan; nil leaves the
	// actions of the tasks tab out (ADR 0020).
	Implement Implementer
	// Thread answers Questions to ai in the Discussion; nil leaves the
	// AI's turns out.
	Thread ThreadTurns
	// Checker runs plan checks after a run and from the plan detail; nil
	// leaves them out (ADR 0035).
	Checker Checker
	// Watcher reads the tip of the local Plans ref; nil leaves watching
	// out.
	Watcher Watcher
	// WatchInterval is the time between two reads of the tip;
	// DefaultWatchInterval when zero.
	WatchInterval time.Duration
	// Theme is the TUI's colors (theme.go); the dark true color theme
	// when it was never built with NewTheme.
	Theme Theme
}

// DefaultWatchInterval is the time between two reads of the Plans ref's
// tip: a write by an agent shows within a few seconds, at the cost of one
// git rev-parse.
const DefaultWatchInterval = 2 * time.Second

// Watcher reads the tip of the local Plans ref, so that the app notices a
// write by another process. cmd/bfc implements it on the Plans ref; tests
// use a fake.
type Watcher interface {
	// Tip returns the commit the Plans ref points to, or "" when there is
	// no Plans ref.
	Tip(ctx context.Context) (string, error)
}

// NewApp returns the TUI.
func NewApp(plans Plans, syncer Syncer, opts AppOptions) App {
	if opts.WatchInterval <= 0 {
		opts.WatchInterval = DefaultWatchInterval
	}
	opts.Theme = opts.Theme.orDefault()
	return App{
		plans: plans, syncer: syncer, opts: opts, now: time.Now,
		inbox: NewInbox(plans, opts.Theme), list: NewPlanList(plans, opts.Theme), sync: newSyncState(opts.Local),
	}
}

type syncTickMsg struct{}

type syncDoneMsg struct{ result SyncResult }

func (m App) tickLater() tea.Cmd {
	return tea.Tick(m.opts.Interval, func(time.Time) tea.Msg { return syncTickMsg{} })
}

func (m App) runSync() tea.Msg {
	return syncDoneMsg{m.syncer.Sync(context.Background())}
}

// watchState is what the app knows about the tip of the Plans ref. The
// screens are reloaded only after a read of the tip, so they never show an
// older state than the tip recorded. One read runs at a time: a read asked
// for while one runs follows it, so an older read never overwrites a newer
// one.
type watchState struct {
	tip     string // the tip the screens were last loaded for
	known   bool   // tip was read at least once
	reading bool   // a read is in flight
	again   bool   // read once more when the running read ends
}

// watchTickMsg is the watch timer: read the tip.
type watchTickMsg struct{}

// watchDoneMsg is the result of one read of the tip.
type watchDoneMsg struct {
	tip string
	err error
}

func (m App) watchLater() tea.Cmd {
	return tea.Tick(m.opts.WatchInterval, func(time.Time) tea.Msg { return watchTickMsg{} })
}

// readTip starts a read of the tip, or queues one when a read runs.
func (m *App) readTip() tea.Cmd {
	if m.watch.reading {
		m.watch.again = true
		return nil
	}
	m.watch.reading = true
	w := m.opts.Watcher
	return func() tea.Msg {
		tip, err := w.Tip(context.Background())
		return watchDoneMsg{tip, err}
	}
}

// tipRead applies a read of the tip: the screens reload when it moved, and
// at the first read, which loads them in the first place.
func (m *App) tipRead(msg watchDoneMsg) []tea.Cmd {
	m.watch.reading = false
	var cmds []tea.Cmd
	switch {
	case msg.err != nil && !m.watch.known:
		m.watch.known = true
		cmds = m.reloadScreens() // the screens show the error
	case msg.err == nil && (!m.watch.known || msg.tip != m.watch.tip):
		m.watch.tip, m.watch.known = msg.tip, true
		cmds = m.reloadScreens()
	}
	if m.watch.again {
		m.watch.again = false
		cmds = append(cmds, m.readTip())
	}
	return cmds
}

// reloadScreens reloads every screen that is open.
func (m App) reloadScreens() []tea.Cmd {
	cmds := []tea.Cmd{m.inbox.load, m.list.load}
	if m.detail != nil {
		cmds = append(cmds, m.detail.load)
	}
	if m.grill != nil {
		cmds = append(cmds, func() tea.Msg { return reloadGrillMsg{} })
	}
	return cmds
}

// Init starts the first sync at once and loads the Inbox and the list:
// with a Watcher after the first read of the tip, so that a write between
// the load and the read is not missed.
func (m App) Init() tea.Cmd {
	syncNow := func() tea.Msg { return syncTickMsg{} }
	if m.opts.Watcher != nil {
		return tea.Batch(syncNow, func() tea.Msg { return watchTickMsg{} })
	}
	return tea.Batch(m.inbox.Init(), m.list.Init(), syncNow)
}

// Update handles a message.
func (m App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && (m.askQuit || m.stopping) {
		return m.answerQuit(k)
	}
	var cmds []tea.Cmd
	start := false
	switch msg := msg.(type) {
	case quitAskedMsg:
		if !m.run.running && !m.check.running {
			return m, tea.Quit
		}
		m.askQuit = true
		return m, nil
	case startImplementMsg:
		return m, m.startRun(msg.run)
	case implementDoneMsg:
		m.run.running, m.run.result, m.run.err = false, msg.event.Result, msg.event.Err
		if m.stopRun != nil {
			m.stopRun()
			m.stopRun = nil
		}
		if m.stopping {
			return m, tea.Quit
		}
		m.showRun()
		// The agent wrote Claims and Handoffs: show them and sync.
		m.sync, start = m.sync.localChange()
		if start {
			cmds = append(cmds, m.runSync)
		}
		if m.detail != nil {
			cmds = append(cmds, m.detail.load)
		}
		// Under check.run: auto, the plan's pull requests are checked next
		// (ADR 0035).
		if msg.event.Err == nil && m.opts.Checker != nil && m.run.shortID != "" {
			ch, short := m.opts.Checker, m.run.shortID
			cmds = append(cmds, func() tea.Msg {
				prs, err := ch.Pending(context.Background(), short)
				return checksPendingMsg{short, prs, err}
			})
		}
		return m, tea.Batch(cmds...)
	case checksPendingMsg:
		if msg.err != nil {
			m.check = checkStatus{shortID: msg.shortID, last: &CheckOutcome{Err: msg.err}}
			m.showCheck()
			return m, nil
		}
		return m, m.startChecks(msg.shortID, msg.prs)
	case startChecksMsg:
		return m, m.startChecks(msg.shortID, msg.prs)
	case checkDoneMsg:
		if m.stopCheck != nil {
			m.stopCheck()
			m.stopCheck = nil
		}
		m.check.running, m.check.last = false, &msg.outcome
		if m.stopping {
			return m, tea.Quit
		}
		// The check wrote its result: show it and sync.
		m.sync, start = m.sync.localChange()
		if start {
			cmds = append(cmds, m.runSync)
		}
		if m.detail != nil {
			cmds = append(cmds, m.detail.load)
		}
		if len(m.check.queue) > 0 {
			next := m.check.queue
			m.check.queue = nil
			cmds = append(cmds, m.startChecks(m.check.shortID, next))
		} else {
			m.showCheck()
		}
		return m, tea.Batch(cmds...)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case syncTickMsg:
		m.sync, start = m.sync.tick()
		if !m.opts.Local {
			cmds = append(cmds, m.tickLater())
		}
	case syncDoneMsg:
		m.sync, start = m.sync.done(msg.result, m.now())
		switch {
		case msg.result.Changed && m.opts.Watcher != nil:
			// The read reloads once, unless the timer already did for
			// the tip the sync made.
			cmds = append(cmds, m.readTip())
		case msg.result.Changed:
			cmds = append(cmds, m.reloadScreens()...)
		}
	case watchTickMsg:
		return m, tea.Batch(m.readTip(), m.watchLater())
	case watchDoneMsg:
		return m, tea.Batch(m.tipRead(msg)...)
	case PlanCreatedMsg:
		if msg.Err == nil {
			m.sync, start = m.sync.localChange()
		}
	case PlanEditedMsg:
		if msg.Err == nil && msg.Changed {
			m.sync, start = m.sync.localChange()
		}
		if m.grill != nil && m.detail != nil {
			// The Grill wrote plan.md: show it on the detail.
			m.grill = nil
			m.detail.doc, m.detail.rendered = DocPlan, ""
		}
	case GrillChangedMsg:
		m.sync, start = m.sync.localChange()
	case reviewDoneMsg:
		if msg.err == nil {
			m.sync, start = m.sync.localChange()
		}
	case claimDoneMsg:
		if msg.err == nil {
			m.sync, start = m.sync.localChange()
		}
	case ackDoneMsg:
		if msg.err == nil {
			m.sync, start = m.sync.localChange()
		}
	case checkAckedMsg:
		if msg.err == nil {
			m.sync, start = m.sync.localChange()
		}
	case MessageWrittenMsg:
		if msg.Err == nil {
			m.sync, start = m.sync.localChange()
		}
	case AITurnEndedMsg:
		if msg.Answered {
			m.sync, start = m.sync.localChange()
		}
	case openPlanMsg:
		d := NewPlanDetail(m.plans, msg.shortID, m.opts.Theme)
		d.canGrill = m.opts.Grill != nil
		d.implement, d.run, d.thread = m.opts.Implement, m.run, m.opts.Thread
		d.canCheck, d.check = m.opts.Checker != nil, m.check
		next, _ := d.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		d = next.(PlanDetailScreen)
		m.detail = &d
		return m, d.Init()
	case openGrillMsg:
		if m.opts.Grill == nil {
			return m, nil
		}
		g := NewGrill(m.opts.Grill, msg.shortID, m.opts.Theme)
		next, _ := g.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		g = next.(GrillScreen)
		m.grill = &g
		return m, g.Init()
	case closeGrillMsg:
		m.grill = nil
		if m.detail != nil {
			return m, m.detail.load
		}
		return m, nil
	case backMsg:
		m.detail = nil
		return m, tea.Batch(m.inbox.load, m.list.load)
	case switchScreenMsg:
		m.onList = !m.onList
		return m, nil
	}
	if start {
		cmds = append(cmds, m.runSync)
	}
	cmds = append(cmds, m.forward(msg)...)
	return m, tea.Batch(cmds...)
}

// startRun starts the confirmed run, unless one goes already.
func (m *App) startRun(r ImplementRun) tea.Cmd {
	im := m.opts.Implement
	if im == nil || m.run.running {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.run = implementStatus{shortID: r.ShortID, running: true, since: m.now(), log: r.Log}
	m.stopRun = cancel
	m.showRun()
	return func() tea.Msg {
		ch, err := im.Run(ctx, r)
		if err != nil {
			return implementDoneMsg{ImplementEvent{Err: err}}
		}
		ev, ok := <-ch
		if !ok {
			ev.Err = errors.New("the run ended without a result")
		}
		// Let the agent's goroutines end.
		go func() {
			for range ch {
			}
		}()
		return implementDoneMsg{ev}
	}
}

// startChecks starts the plan check of the first of prs and queues the
// others, unless a run or a check goes already.
func (m *App) startChecks(shortID string, prs []int) tea.Cmd {
	ch := m.opts.Checker
	if ch == nil || len(prs) == 0 || m.run.running || m.check.running {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	pr := prs[0]
	m.check = checkStatus{shortID: shortID, running: true, pr: pr, queue: prs[1:]}
	m.stopCheck = cancel
	m.showCheck()
	return func() tea.Msg {
		out := ch.Check(ctx, shortID, pr)
		out.PR = pr
		return checkDoneMsg{out}
	}
}

// showCheck hands the checks to the detail.
func (m *App) showCheck() {
	if m.detail != nil {
		m.detail.check = m.check
		m.detail.refresh()
	}
}

// showRun hands the run to the detail.
func (m *App) showRun() {
	if m.detail != nil {
		m.detail.run = m.run
		m.detail.refresh()
	}
}

// answerQuit handles a key while the app asks whether to stop the run and
// quit: enter or y stops it, and the app quits when it has ended
// (implementDoneMsg); esc or n keeps it going. While the run stops, ctrl+c
// quits at once, for a process that does not end; every other key waits.
func (m App) answerQuit(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.stopping {
		if k.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil
	}
	switch k.String() {
	case "enter", "y", "ctrl+c":
		if m.stopRun != nil {
			m.stopRun()
		}
		if m.stopCheck != nil {
			m.stopCheck()
		}
		m.askQuit, m.stopping = false, true
	case "esc", "n":
		m.askQuit = false
	}
	return m, nil
}

// guardQuit turns a screen's quit into quitAskedMsg, so that the app asks
// first while a run goes.
func guardQuit(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		msg := cmd()
		if _, ok := msg.(tea.QuitMsg); ok {
			return quitAskedMsg{}
		}
		return msg
	}
}

// forward hands a message to the screens: input to the one shown, size and
// results to the ones they belong to.
func (m *App) forward(msg tea.Msg) []tea.Cmd {
	top := m.detail == nil
	toInbox, toList, toDetail, toGrill := top && !m.onList, top && m.onList, m.detail != nil && m.grill == nil, m.grill != nil
	switch msg.(type) {
	case tea.WindowSizeMsg:
		toInbox, toList, toDetail = true, true, m.detail != nil
	case inboxLoadedMsg, claimDoneMsg, ackDoneMsg:
		toInbox, toList, toDetail, toGrill = true, false, false, false
	case plansLoadedMsg, PlanCreatedMsg:
		toInbox, toList, toDetail, toGrill = false, true, false, false
	case detailLoadedMsg, pullRequestsReadMsg, reviewDoneMsg, checkAckedMsg, PlanEditedMsg, MessageWrittenMsg, aiTurnStartedMsg, aiTurnEventMsg, AITurnEndedMsg:
		toInbox, toList, toDetail, toGrill = false, false, m.detail != nil, false
	case grillLoadedMsg, grillEventMsg, grillStartedMsg, grillAnsweredMsg, grillTickMsg, reloadGrillMsg:
		toInbox, toList, toDetail = false, false, false
	case syncTickMsg, syncDoneMsg, GrillChangedMsg:
		return nil
	}
	var cmds []tea.Cmd
	if toInbox {
		next, cmd := m.inbox.Update(msg)
		m.inbox = next.(Inbox)
		cmds = append(cmds, guardQuit(cmd))
	}
	if toList {
		next, cmd := m.list.Update(msg)
		m.list = next.(PlanList)
		cmds = append(cmds, guardQuit(cmd))
	}
	if toDetail {
		next, cmd := m.detail.Update(msg)
		d := next.(PlanDetailScreen)
		m.detail = &d
		cmds = append(cmds, guardQuit(cmd))
	}
	if toGrill {
		next, cmd := m.grill.Update(msg)
		g := next.(GrillScreen)
		m.grill = &g
		cmds = append(cmds, guardQuit(cmd))
	}
	return cmds
}

// View draws the screen shown; while the app asks whether to quit, and
// while the run stops before it quits, that takes the help line.
func (m App) View() tea.View {
	v := m.screenView()
	line := ""
	switch {
	case m.askQuit:
		line = m.opts.Theme.warn.Render("A run of "+m.run.shortID+" is going; quit and stop it?") + "  " +
			m.opts.Theme.dim.Render("(enter: quit, esc: keep it running)")
	case m.stopping:
		line = m.opts.Theme.warn.Render("Stopping the run of "+m.run.shortID+"; bfc quits when it has ended") + "  " +
			m.opts.Theme.dim.Render("(ctrl+c: quit now)")
	}
	if line != "" {
		lines := strings.Split(v.Content, "\n")
		lines[len(lines)-1] = truncate(line, m.width)
		v.Content = strings.Join(lines, "\n")
	}
	return v
}

// screenView draws the screen shown.
func (m App) screenView() tea.View {
	if m.grill != nil {
		g := *m.grill
		g.syncText = m.sync.label(m.now())
		return g.View()
	}
	if m.detail != nil {
		d := *m.detail
		d.syncText, d.syncHint, d.run = m.sync.label(m.now()), m.sync.hint(m.opts.Theme), m.run
		return d.View()
	}
	if !m.onList {
		in := m.inbox
		in.syncText, in.syncHint = m.sync.label(m.now()), m.sync.hint(m.opts.Theme)
		return in.View()
	}
	l := m.list
	l.syncText, l.syncHint = m.sync.label(m.now()), m.sync.hint(m.opts.Theme)
	return l.View()
}
