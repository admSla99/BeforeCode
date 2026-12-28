package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// TaskRuns reads clone-local runs, the sessions of the Crewmates (ADR 0055); a Claim in another clone has no local log.
type TaskRuns interface {
	TaskRuns(context.Context, string) ([]TaskRun, error)
	StopTask(context.Context, string, string) error
}

type TaskRun struct {
	Task    string
	Running bool   // it holds the Task, so that x can give it back
	Stopped bool   // its crewmate is stopped (bfc crew stop)
	AtLimit string // what its stopped crewmate cost of its cost limit, "" when that did not stop it
	Stuck   bool   // its crewmate cannot go on and waits for the First mate
	Queued  string // what its crewmate waits for before it starts, "" when it does not
	Elapsed time.Duration
	Lines   []string
}

type taskRunsMsg struct {
	short string
	runs  []TaskRun
	err   error
}
type taskRunsTick struct{ short string }
type taskStoppedMsg struct {
	task string
	err  error
}

func (m PlanDetailScreen) readRuns() tea.Msg {
	reader, ok := m.plans.(TaskRuns)
	if !ok {
		return taskRunsMsg{short: m.shortID}
	}
	runs, err := reader.TaskRuns(context.Background(), m.shortID)
	return taskRunsMsg{short: m.shortID, runs: runs, err: err}
}
func (m PlanDetailScreen) runsTick() tea.Cmd {
	short := m.shortID
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return taskRunsTick{short: short} })
}
func (m PlanDetailScreen) selectedRun() (TaskRun, bool) {
	if m.taskAt >= len(m.detail.Tasks) {
		return TaskRun{}, false
	}
	return m.runFor(m.detail.Tasks[m.taskAt].ID)
}
func (m PlanDetailScreen) runFor(task string) (TaskRun, bool) {
	for _, r := range m.runs {
		if r.Task == task {
			return r, true
		}
	}
	return TaskRun{}, false
}
func elapsed(d time.Duration) string {
	seconds := max(int(d.Seconds()), 0)
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	return fmt.Sprintf("%dm%02ds", seconds/60, seconds%60)
}
func (m PlanDetailScreen) pressRun(msg tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	if m.stopTask != "" {
		task := m.stopTask
		switch {
		case key.Matches(msg, m.keys.Cancel):
			m.stopTask = ""
			m.refresh()
		case key.Matches(msg, m.keys.Choose):
			m.stopTask = ""
			m.status = task + ": stopping…"
			m.refresh()
			reader := m.plans.(TaskRuns)
			short := m.shortID
			return m, func() tea.Msg {
				return taskStoppedMsg{task: task, err: reader.StopTask(context.Background(), short, task)}
			}, true
		}
		return m, nil, true
	}
	if m.doc != DocTasks {
		return m, nil, false
	}
	if !m.handoffs && !m.runLog && m.taskAt < len(m.detail.Tasks) && key.Matches(msg, m.keys.Retry) {
		t := m.detail.Tasks[m.taskAt]
		if _, ok := m.plans.(TaskRetrier); ok && t.RetryModel != "" {
			m.status = t.ID + ": retrying on " + t.RetryModel
			m.refresh()
			return m, func() tea.Msg { return retryTask(m.plans, m.shortID, t.ID) }, true
		}
	}
	r, ok := m.selectedRun()
	if key.Matches(msg, m.keys.StopRun) && ok && r.Running {
		if _, can := m.plans.(TaskRuns); can {
			m.stopTask = r.Task
			m.refresh()
			return m, nil, true
		}
	}
	if !m.runLog {
		return m, nil, false
	}
	switch {
	case key.Matches(msg, m.keys.Back):
		m.runLog = false
		m.refresh()
		m.followTask()
	case key.Matches(msg, m.keys.SwitchDoc):
		return m, nil, false
	case key.Matches(msg, m.keys.Quit):
		return m, nil, false
	default:
		var cmd tea.Cmd
		m.view, cmd = m.view.Update(msg)
		return m, cmd, true
	}
	return m, nil, true
}

// state is what the crewmate of a running Task does.
func (r TaskRun) state() string {
	if r.Queued != "" {
		return "queued"
	}
	if r.AtLimit != "" {
		return "at its cost limit"
	}
	if r.Stopped {
		return "stopped"
	}
	if r.Stuck {
		return "stuck"
	}
	return "running " + elapsed(r.Elapsed)
}

// lastOutput is the line of the crewmate under a running Task of the plan
// short: what one that is stuck or at its cost limit waits for, else the last output.
func (r TaskRun) lastOutput(short string) string {
	switch {
	case r.Queued != "":
		return r.Queued
	case r.AtLimit != "":
		return "cost " + r.AtLimit + "; bfc crew allow " + short + "/" + r.Task + " allows more"
	case r.Stuck:
		return "waits for the First mate; bfc crew steer " + short + "/" + r.Task + " says something to it"
	case len(r.Lines) > 0:
		return r.Lines[len(r.Lines)-1]
	}
	return "Waiting for output…"
}

func (m PlanDetailScreen) renderRunLog(r TaskRun) string {
	state := "finished"
	if r.Running || r.Queued != "" {
		state = r.state()
	}
	lines := []string{m.th.title.Render(r.Task + " · run log of its crewmate · " + state), ""}
	if len(r.Lines) == 0 {
		lines = append(lines, "  Waiting for output…")
	}
	for _, line := range r.Lines {
		lines = append(lines, truncate(line, m.width))
	}
	return strings.Join(lines, "\n")
}
