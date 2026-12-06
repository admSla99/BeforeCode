package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Inbox is the start screen (issue #82): a summary box with what needs the
// current user, then four sections: Ready for you (Findings, reviews and
// Questions), Your work (the plans where they hold a Claim, as a tree of
// Done, Now and Next), Ready for an agent (the open Tasks) and Paused.
// Enter opens the plan of the selected line; c claims the selected Task.
type Inbox struct {
	plans  Plans
	keys   inboxKeys
	help   help.Model
	width  int
	height int

	data    InboxData
	loaded  bool
	loadErr error

	syncText string // set by the app: the sync status
	syncHint string // set by the app: why sync is offline or in conflict

	cursor   int    // index into items()
	hideHint bool   // x hid the footer hint for the rest of the session
	claiming string // "T-n of bfc-…" while a Claim runs
	claimErr error  // the error of the last Claim
}

// NewInbox returns the Inbox screen. It loads when the program starts.
func NewInbox(plans Plans) Inbox {
	return Inbox{plans: plans, keys: newInboxKeys(), help: help.New()}
}

type inboxLoadedMsg struct {
	data InboxData
	err  error
}

// claimDoneMsg reports the end of a Claim from the Inbox; a nil err is a
// local change, after which the app syncs.
type claimDoneMsg struct {
	shortID, task string
	err           error
}

// switchScreenMsg asks the app to switch between the Inbox and the plan
// list.
type switchScreenMsg struct{}

func (m Inbox) load() tea.Msg {
	d, err := m.plans.Inbox(context.Background())
	return inboxLoadedMsg{d, err}
}

// Init loads what waits.
func (m Inbox) Init() tea.Cmd { return m.load }

// inboxItem is one selectable line of the Inbox: enter opens its plan, and
// c claims its Task when task is set.
type inboxItem struct {
	key     string // names the item across loads
	shortID string
	task    string // the Task c claims; "" when the line is not claimable
	line    string
}

// inboxSection is a section of the Inbox: its header and its lines, some
// of them items.
type inboxSection struct {
	name  string
	count string // the count, or what an empty section says
	lines []inboxLine
}

// inboxLine is a line of a section; item is nil for a line the cursor
// skips.
type inboxLine struct {
	text string
	item *inboxItem
}

// sections returns the sections of the Inbox in screen order.
func (m Inbox) sections() []inboxSection {
	w, work := m.data.Waiting, m.data.Work
	count := func(n int, none string) string {
		if n == 0 {
			return none
		}
		return fmt.Sprint(n)
	}
	item := func(key, shortID, task, line string) inboxLine {
		return inboxLine{line, &inboxItem{key, shortID, task, line}}
	}

	var ready []inboxLine
	for _, f := range w.Findings {
		key := fmt.Sprintf("finding %s %d %s %s", f.ShortID, f.Finding.PR, f.Finding.Criterion, f.Finding.OutOfScope)
		ready = append(ready, item(key, f.ShortID, "", fmt.Sprintf("Finding   %s  PR #%d  %s", styleShort.Render(f.ShortID), f.Finding.PR, f.Finding.Text())))
	}
	for _, r := range w.Reviews {
		ready = append(ready, item("review "+r.ShortID, r.ShortID, "", "Review    "+styleShort.Render(r.ShortID)+"  "+r.Title))
	}
	for _, q := range w.Questions {
		ready = append(ready, item("question "+q.Message.ID.String(), q.ShortID, "",
			fmt.Sprintf("Question  %s  from %s: %s", styleShort.Render(q.ShortID), q.Message.Author.Email, firstLine(q.Message.Body))))
	}

	var yours []inboxLine
	for _, p := range work.Yours {
		yours = append(yours, m.planLines(p)...)
	}

	var agent []inboxLine
	for _, r := range work.Ready {
		agent = append(agent, item("ready "+r.ShortID+" "+r.Task.ID, r.ShortID, r.Task.ID,
			styleShort.Render(r.ShortID)+"  "+r.Task.ID+"  "+oneLine(r.Task.Text)))
	}

	var paused []inboxLine
	for _, p := range work.Paused {
		by := "  by " + m.holder(p.Task, false)
		if p.Note != "" {
			by += " · " + p.Note
		}
		paused = append(paused, item("paused "+p.ShortID+" "+p.Task.ID, p.ShortID, p.Task.ID,
			styleShort.Render(p.ShortID)+"  "+p.Task.ID+"  "+oneLine(p.Task.Text)+styleDim.Render(by)))
	}

	return []inboxSection{
		{"Ready for you", count(len(ready), "nothing ready"), ready},
		{"Your work", count(len(work.Yours), "nothing claimed"), yours},
		{"Ready for an agent", count(len(agent), "nothing ready"), agent},
		{"Paused", count(len(paused), "nothing paused"), paused},
	}
}

// planLines returns a plan of Your work: its line, then the tree of its
// Tasks by state; a part with no Tasks is left out.
func (m Inbox) planLines(p core.YourPlan) []inboxLine {
	head := styleTitle.Render(p.Title) + "  " + styleShort.Render(p.ShortID)
	if len(p.Labels) > 0 {
		head += "  " + strings.Join(p.Labels, " ")
	}
	head += "  " + stateStyle(p.State).Render(string(p.State))
	out := []inboxLine{{head, &inboxItem{"plan " + p.ShortID, p.ShortID, "", head}}}

	titles := func(vs []core.TaskView) string {
		s := make([]string, len(vs))
		for i, v := range vs {
			s[i] = oneLine(v.Text)
		}
		return strings.Join(s, " → ")
	}
	type part struct {
		lines []inboxLine
	}
	var parts []part
	if len(p.Done) > 0 {
		parts = append(parts, part{[]inboxLine{{text: styleDim.Render(fmt.Sprintf("Done (%d)  %s", len(p.Done), oneLine(p.Done[0].Text)))}}})
	}
	if len(p.Now) > 0 {
		now := []inboxLine{{text: "▾ Now"}}
		for i, v := range p.Now {
			branch := "├── "
			if i == len(p.Now)-1 {
				branch = "└── "
			}
			line := styleWarn.Render("◐") + " " + oneLine(v.Text) + "  " + styleWarn.Render(string(v.State)) + "  " + v.ID + "  " + m.holder(v, true)
			now = append(now, inboxLine{branch + line, &inboxItem{"now " + p.ShortID + " " + v.ID, p.ShortID, "", line}})
		}
		parts = append(parts, part{now})
	}
	if len(p.Next) > 0 {
		parts = append(parts, part{[]inboxLine{{text: styleDim.Render(fmt.Sprintf("Next (%d)  %s", len(p.Next), titles(p.Next)))}}})
	}
	for i, pt := range parts {
		last := i == len(parts)-1
		for j, l := range pt.lines {
			prefix := "├── "
			switch {
			case j > 0 && last:
				prefix = "    "
			case j > 0:
				prefix = "│   "
			case last:
				prefix = "└── "
			}
			l.text = prefix + l.text
			out = append(out, l)
		}
	}
	return out
}

// holder names who holds a Task: "you" for the current user (highlighted
// when mark is set), the name otherwise, with the harness of an agent.
func (m Inbox) holder(v core.TaskView, mark bool) string {
	var name string
	switch {
	case strings.EqualFold(v.Holder.Email, m.data.Me.Email) && mark:
		name = styleYou.Render(" you ")
	case strings.EqualFold(v.Holder.Email, m.data.Me.Email):
		name = "you"
	case v.Holder.Name != "":
		name = v.Holder.Name
	default:
		name = v.Holder.Email
	}
	if v.Agent != "" {
		name += " (" + v.Agent + ")"
	}
	return name
}

// items returns every selectable line, in screen order.
func (m Inbox) items() []inboxItem {
	var out []inboxItem
	for _, s := range m.sections() {
		for _, l := range s.lines {
			if l.item != nil {
				out = append(out, *l.item)
			}
		}
	}
	return out
}

// selected returns the item under the cursor.
func (m Inbox) selected() (inboxItem, bool) {
	items := m.items()
	if m.cursor >= len(items) {
		return inboxItem{}, false
	}
	return items[m.cursor], true
}

// hint reports whether the footer hint is shown.
func (m Inbox) hint() bool { return m.loaded && m.loadErr == nil && m.data.Work.Alone && !m.hideHint }

// Update handles a message.
func (m Inbox) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
	case inboxLoadedMsg:
		before := m.items()
		m.data, m.loadErr, m.loaded = msg.data, msg.err, true
		m.cursor = keepSelection(before, m.items(), m.cursor, func(it inboxItem) string { return it.key })
	case claimDoneMsg:
		m.claiming, m.claimErr = "", msg.err
		if msg.err == nil {
			return m, m.load
		}
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	m.updateKeys()
	return m, nil
}

// key handles a key press.
func (m Inbox) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, m.keys.Down):
		m.cursor = min(m.cursor+1, max(len(m.items())-1, 0))
	case key.Matches(msg, m.keys.Open):
		if it, ok := m.selected(); ok {
			cmd = func() tea.Msg { return openPlanMsg{it.shortID} }
		}
	case key.Matches(msg, m.keys.Claim) && m.claiming == "":
		if it, ok := m.selected(); ok && it.task != "" {
			m.claiming, m.claimErr = it.task+" of "+it.shortID, nil
			plans := m.plans
			cmd = func() tea.Msg {
				return claimDoneMsg{it.shortID, it.task, plans.Claim(context.Background(), it.shortID, it.task)}
			}
		}
	case key.Matches(msg, m.keys.HideHint):
		m.hideHint = true
	case key.Matches(msg, m.keys.Plans):
		cmd = func() tea.Msg { return switchScreenMsg{} }
	}
	m.updateKeys()
	return m, cmd
}

// updateKeys shows only the keys that act now.
func (m *Inbox) updateKeys() {
	it, ok := m.selected()
	m.keys.Claim.SetEnabled(ok && it.task != "" && m.claiming == "")
	m.keys.HideHint.SetEnabled(m.hint())
}

// View draws the screen: a header line, the summary box, the sections,
// and the help line on the bottom row. Every line is cut to the width.
func (m Inbox) View() tea.View {
	header := []string{m.header()}
	if m.loaded && m.loadErr == nil {
		header = append(header, strings.Split(m.summary(), "\n")...)
	} else {
		header = append(header, "")
	}
	var footer []string
	switch {
	case m.claiming != "":
		footer = append(footer, styleDim.Render("Claiming "+m.claiming+"…"))
	case m.claimErr != nil:
		footer = append(footer, styleError.Render(oneLine(m.claimErr.Error())))
	}
	if m.syncHint != "" {
		footer = append(footer, styleError.Render(m.syncHint))
	}
	helpLine := m.help.View(m.keys)
	if m.hint() {
		prefix := styleDim.Render("Working alone · ")
		h := m.help
		h.SetWidth(max(m.width-lipgloss.Width(prefix), 1))
		helpLine = prefix + h.View(m.keys)
	}
	footer = append(footer, helpLine)
	bodyHeight := max(m.height-len(header)-len(footer), 1)
	body, focus := m.body()
	start := min(max(focus-bodyHeight+1, 0), max(len(body)-bodyHeight, 0))
	body = body[start:min(len(body), start+bodyHeight)]
	for len(body) < bodyHeight {
		body = append(body, "")
	}
	lines := append(append(header, body...), footer...)
	for i := range lines {
		lines[i] = truncate(lines[i], m.width)
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	return v
}

func (m Inbox) header() string {
	return withSyncText(styleTitle.Render("BeforeCode · inbox"), m.syncText, m.width)
}

// summary is the box on top: what needs the current user, by kind.
func (m Inbox) summary() string {
	w := m.data.Waiting
	text := styleTitle.Render("You're clear.") + "  " + styleDim.Render("Nothing needs you right now.")
	if n := len(w.Findings) + len(w.Reviews) + len(w.Questions); n > 0 {
		head := fmt.Sprintf("%d things need you.", n)
		if n == 1 {
			head = "1 thing needs you."
		}
		var kinds []string
		for _, k := range []struct {
			n    int
			noun string
		}{{len(w.Findings), "Finding"}, {len(w.Reviews), "review"}, {len(w.Questions), "Question"}} {
			if k.n > 0 {
				kinds = append(kinds, plural(k.n, k.noun))
			}
		}
		text = styleTitle.Render(head) + "  " + styleDim.Render(strings.Join(kinds, ", "))
	}
	return styleBox.Width(max(m.width, 4)).Render(text)
}

// body returns the lines below the summary and the index of the line of
// the selected item.
func (m Inbox) body() ([]string, int) {
	var nse *NotSetUpError
	switch {
	case !m.loaded:
		return []string{"  Loading…"}, 0
	case errors.As(m.loadErr, &nse):
		return notSetUp(nse.Advice, m.width), 0
	case m.loadErr != nil:
		return []string{styleError.Render("  " + m.loadErr.Error())}, 0
	}
	var lines []string
	focus, n := 0, 0
	for i, s := range m.sections() {
		if i > 0 {
			lines = append(lines, "")
		}
		title := styleTitle.Render(s.name) + "  " + styleDim.Render(s.count) + " "
		lines = append(lines, title+styleDim.Render(strings.Repeat("─", max(m.width-lipgloss.Width(title), 0))))
		for _, l := range s.lines {
			line := "  " + l.text
			if l.item != nil {
				if n == m.cursor {
					line = styleSelected.Render("▶ " + ansi.Strip(l.text))
					focus = len(lines)
				}
				n++
			}
			lines = append(lines, line)
		}
	}
	return lines, focus
}
