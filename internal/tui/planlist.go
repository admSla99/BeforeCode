package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// stateFilter is one step of the state filter that the s key cycles.
type stateFilter struct {
	name  string
	match func(core.State) bool
}

var stateFilters = []stateFilter{
	{"open", func(s core.State) bool { return !s.Final() }},
	{"in-review", func(s core.State) bool { return s == core.StateInReview }},
	{"approved", func(s core.State) bool { return s == core.StateApproved }},
	{"in-progress", func(s core.State) bool { return s == core.StateInProgress }},
	{"draft", func(s core.State) bool { return s == core.StateDraft }},
	{"closed", func(s core.State) bool { return s.Final() }},
	{"all", func(core.State) bool { return true }},
}

// groupOrder is the order of the state groups on the screen. A done plan
// is in the closed group (groupOf): both are final.
var groupOrder = []core.State{
	core.StateInReview, core.StateApproved, core.StateInProgress, core.StateDraft, core.StateClosed, core.StateInvalid,
}

// typing says which line the keyboard is typing into.
type typing int

const (
	typingNothing typing = iota
	typingSearch
	typingTitle
)

// PlanList is the plan list screen: the plans grouped by state, with a
// text search and a state filter.
type PlanList struct {
	plans  Plans
	keys   listKeys
	th     Theme
	help   help.Model
	width  int
	height int

	all     []PlanRow
	loaded  bool
	loadErr error
	status  string // one line of feedback, such as a failed bfc new

	syncText string // set by the app: the sync status
	syncHint string // set by the app: why sync is offline or in conflict

	cursor    int // index into visible()
	filterAt  int // index into stateFilters
	search    string
	typing    typing
	planTitle string // the title being typed after n
}

// NewPlanList returns the plan list screen. It loads the plans when the
// program starts.
func NewPlanList(plans Plans, th Theme) PlanList {
	th = th.orDefault()
	return PlanList{plans: plans, keys: newListKeys(), th: th, help: th.newHelp()}
}

// openPlanMsg asks the app to show the detail of a plan.
type openPlanMsg struct{ shortID string }

type plansLoadedMsg struct {
	plans []PlanRow
	err   error
}

func (m PlanList) load() tea.Msg {
	plans, err := m.plans.Load(context.Background())
	return plansLoadedMsg{plans, err}
}

// Init loads the plans.
func (m PlanList) Init() tea.Cmd { return m.load }

// Update handles a message.
func (m PlanList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
	case plansLoadedMsg:
		shortID := func(p PlanRow) string { return p.ShortID }
		before := m.visible()
		m.all, m.loadErr, m.loaded = msg.plans, msg.err, true
		m.cursor = keepSelection(before, m.visible(), m.cursor, shortID)
	case PlanCreatedMsg:
		m.status = ""
		if msg.Err != nil {
			m.status = "bfc new: " + msg.Err.Error()
		}
		return m, m.load
	case tea.KeyPressMsg:
		return m.press(msg)
	}
	return m, nil
}

func (m PlanList) press(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.typing {
	case typingSearch:
		if done, _ := editLine(&m.search, msg); done {
			m.typing = typingNothing
		}
		m.cursor = 0
		return m, nil
	case typingTitle:
		done, cancelled := editLine(&m.planTitle, msg)
		if !done {
			return m, nil
		}
		title := strings.TrimSpace(m.planTitle)
		m.typing, m.planTitle = typingNothing, ""
		if cancelled || title == "" {
			return m, nil
		}
		return m, m.plans.NewPlan(title)
	}
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, m.keys.Down):
		m.cursor = min(m.cursor+1, max(len(m.visible())-1, 0))
	case key.Matches(msg, m.keys.Open):
		if vis := m.visible(); len(vis) > 0 {
			short := vis[m.cursor].ShortID
			return m, func() tea.Msg { return openPlanMsg{short} }
		}
	case key.Matches(msg, m.keys.Search):
		m.typing = typingSearch
	case key.Matches(msg, m.keys.ClearSearch):
		m.search, m.cursor = "", 0
	case key.Matches(msg, m.keys.StateFilter):
		m.filterAt = (m.filterAt + 1) % len(stateFilters)
		m.cursor = 0
	case key.Matches(msg, m.keys.New):
		m.typing, m.status = typingTitle, ""
	case key.Matches(msg, m.keys.Inbox):
		return m, func() tea.Msg { return switchScreenMsg{} }
	}
	return m, nil
}

// groupOf is the state group a plan in state s is listed in: a done plan
// with the closed ones.
func groupOf(s core.State) core.State {
	if s.Final() {
		return core.StateClosed
	}
	return s
}

// editLine applies a key press to a line being typed. Enter finishes it;
// esc finishes it and clears it, which also reports cancelled.
func editLine(line *string, msg tea.KeyPressMsg) (done, cancelled bool) {
	switch msg.String() {
	case "enter":
		return true, false
	case "esc":
		*line = ""
		return true, true
	case "backspace":
		if r := []rune(*line); len(r) > 0 {
			*line = string(r[:len(r)-1])
		}
	default:
		*line += msg.Text
	}
	return false, false
}

// visible returns the plans that pass the filters, in screen order: by
// group, and within a group in the loaded order (newest activity first).
// keepSelection returns the cursor into after that selects the row of
// before[cursor] again, named by key; when that row is gone, the cursor is
// clamped to after.
func keepSelection[T any](before, after []T, cursor int, key func(T) string) int {
	if cursor < len(before) {
		for i, row := range after {
			if key(row) == key(before[cursor]) {
				return i
			}
		}
	}
	return min(cursor, max(len(after)-1, 0))
}

func (m PlanList) visible() []PlanRow {
	var out []PlanRow
	q := strings.ToLower(m.search)
	for _, st := range groupOrder {
		for _, p := range m.all {
			if groupOf(p.State) != st || !stateFilters[m.filterAt].match(p.State) {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(p.Title+" "+p.ShortID+" "+p.Author), q) {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}

// View draws the screen: a header line, the body, and the help line on the
// bottom row. Every line is cut to the width.
func (m PlanList) View() tea.View {
	header := []string{m.header(), ""}
	footer := m.footer()
	bodyHeight := max(m.height-len(header)-len(footer), 1)
	body, focus := m.body()
	// Scroll just enough to keep the selected plan in view.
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

func (m PlanList) header() string {
	search := m.search
	switch {
	case m.typing == typingSearch:
		search += "▌"
	case search == "":
		search = m.th.dim.Render("(/ to search)")
	}
	left := m.th.heading.Render("BeforeCode · plans") + "   state: " + stateFilters[m.filterAt].name + "   search: " + search
	return withSyncText(left, m.syncText, m.width)
}

// withSyncText returns a header line: left, and the sync status on the
// right. The sync status keeps its place; left gives way.
func withSyncText(left, syncText string, width int) string {
	if syncText == "" {
		return left
	}
	right := "  " + syncText
	left = truncate(left, max(width-lipgloss.Width(right), 1))
	return left + strings.Repeat(" ", max(width-lipgloss.Width(left)-lipgloss.Width(right), 0)) + right
}

func (m PlanList) footer() []string {
	var lines []string
	if m.typing == typingTitle {
		lines = append(lines, "New plan title: "+m.planTitle+"▌  "+m.th.dim.Render("(enter: open the editor, esc: cancel)"))
	}
	if m.status != "" {
		lines = append(lines, m.th.err.Render(m.status))
	}
	if m.syncHint != "" {
		lines = append(lines, m.th.err.Render(m.syncHint))
	}
	return append(lines, m.help.View(m.keys))
}

// body returns the lines below the header and the index of the line of the
// selected plan.
func (m PlanList) body() ([]string, int) {
	var nse *NotSetUpError
	switch {
	case !m.loaded:
		return []string{"  Loading plans…"}, 0
	case errors.As(m.loadErr, &nse):
		return notSetUp(nse.Advice, m.width), 0
	case m.loadErr != nil:
		return []string{m.th.err.Render("  " + m.loadErr.Error())}, 0
	case len(m.all) == 0:
		return []string{
			"  No plans yet.",
			"",
			"  Press n to write the first intent,",
			"  or run bfc pull if your team already has plans.",
		}, 0
	}
	vis := m.visible()
	if len(vis) == 0 {
		return []string{"  No plans match. Esc clears the search, s changes the state filter."}, 0
	}
	var lines []string
	focus := 0
	for i := 0; i < len(vis); {
		st := groupOf(vis[i].State)
		n, done := 0, false
		for i+n < len(vis) && groupOf(vis[i+n].State) == st {
			done = done || vis[i+n].State == core.StateDone
			n++
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		name := strings.ToUpper(string(st))
		if done {
			name = "CLOSED OR DONE"
		}
		lines = append(lines, m.th.state(st).Bold(true).Render(fmt.Sprintf("%s (%d)", name, n)))
		for _, p := range vis[i : i+n] {
			title := "  " + p.Title
			if i == m.cursor {
				title = m.th.selected.Render("▶ " + p.Title)
				focus = len(lines) + 1 // keep the second line in view too
			}
			author := p.Author
			if author == "" {
				author = "-"
			}
			facts := m.th.dim.Render(p.ShortID + " · ")
			if mark := mergeMark(p); mark != "" {
				facts += m.th.ok.Render(mark) + m.th.dim.Render(" · ")
			}
			lines = append(lines, title, "  "+facts+m.th.dim.Render(author+" · "+formatTime(p.LastActivity)))
			i++
		}
	}
	return lines, focus
}

// mergeMark is what the list shows of the merge of an in-progress plan:
// "merged" when every counted pull request is merged, "1/2 merged" when
// only some are, "" when none is (plan bfc-1qqj).
func mergeMark(p PlanRow) string {
	switch {
	case p.State != core.StateInProgress || p.MergedPRs == 0:
		return ""
	case p.MergedPRs >= p.CountedPRs:
		return "merged"
	}
	return fmt.Sprintf("%d/%d merged", p.MergedPRs, p.CountedPRs)
}

// notSetUp lists what to run in a repository without a Plans ref, and the
// CLI's precise advice when there is one, wrapped to the width.
func notSetUp(advice string, width int) []string {
	lines := []string{
		"  BeforeCode is not set up in this repository.",
		"",
		"  bfc init        start using BeforeCode here",
		"  bfc bootstrap   get the plans of a team that already uses it",
	}
	if advice != "" {
		wrapped := lipgloss.NewStyle().Width(max(width-2, 20)).Render(advice)
		lines = append(lines, "")
		for _, l := range strings.Split(wrapped, "\n") {
			lines = append(lines, "  "+strings.TrimRight(l, " "))
		}
	}
	return lines
}

// formatTime shows a time in local time to the minute, as bfc list does.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04")
}
