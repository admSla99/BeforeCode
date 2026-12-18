package tui

import (
	"fmt"
	"strings"

	"github.com/admSla99/BeforeCode/internal/core"
)

// mergeSummaryMsg carries the summary a Merge item opens (issue #234).
type mergeSummaryMsg struct {
	sum core.MergeSummary
	err error
}

// summaryLines draws the summary of a Merge item within the width: each
// acceptance criterion with the verdict of the plan check, each Task with
// its Evidence, the verdict of the Change review with its advice, and what
// is not done.
func (m Inbox) summaryLines(s core.MergeSummary) []string {
	w := max(m.width-4, 20)
	var out []string
	add := func(indent int, text string) {
		for _, l := range wrap(text, w-indent) {
			out = append(out, strings.Repeat(" ", indent)+l)
		}
	}
	section := func(name string) {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, m.th.heading.Render(name))
	}

	section("Acceptance criteria")
	for _, c := range s.Criteria {
		verdict := m.th.dim.Render("not checked")
		switch c.Status {
		case core.Met:
			verdict = m.th.ok.Render("met")
		case core.NotMet:
			verdict = m.th.err.Render("not met")
		case core.CannotVerify:
			verdict = m.th.warn.Render("cannot verify")
		}
		out = append(out, "  "+c.ID+"  "+verdict)
		add(4, c.Text)
	}

	section("Evidence")
	for _, t := range s.Tasks {
		out = append(out, "  "+m.th.short.Render(t.ID)+"  "+oneLine(t.Text))
		if !t.Recorded {
			out = append(out, "    "+m.th.dim.Render("no Evidence recorded"))
			continue
		}
		for _, c := range t.Evidence.Checks {
			mark := c.Result
			if c.Rejects {
				mark += " (against code it should reject)"
			}
			add(4, mark+"  "+oneLine(c.Command))
		}
		if t.Evidence.NoChecks != "" {
			add(4, "no check: "+t.Evidence.NoChecks)
		}
		for _, f := range t.Evidence.Files {
			add(4, "file "+f.Name)
		}
	}

	section("Change review: " + s.Verdict)
	if s.ReviewSummary != "" {
		add(2, s.ReviewSummary)
	}
	for _, a := range s.Advice {
		place := ""
		if a.File != "" {
			place = a.File
			if a.Line > 0 {
				place += fmt.Sprintf(":%d", a.Line)
			}
			place += "  "
		}
		add(2, "advice  "+place+oneLine(a.Text))
	}

	section("Not done")
	if len(s.NotDone) == 0 {
		out = append(out, "  "+m.th.dim.Render("nothing"))
	}
	for _, n := range s.NotDone {
		add(2, n)
	}
	return out
}

// summaryTitle is the heading line of the summary.
func (m Inbox) summaryTitle() string {
	s := m.sum
	return m.th.title.Render("Merge") + "  " + m.th.short.Render(s.ShortID) + "  PR #" + fmt.Sprint(s.PR) + "  " + s.Title
}
