package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

func (p *tuiPlans) TaskRuns(ctx context.Context, short string) ([]tui.TaskRun, error) {
	s, err := openPlans(p.cmd, forReading)
	if err != nil {
		return nil, err
	}
	v, err := resolvePlan(ctx, s, short)
	if err != nil {
		return nil, err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return nil, err
	}
	_, alive, err := d.readLock(staleAfter)
	if err != nil {
		return nil, err
	}
	st, _ := d.readState(v.ShortID)
	var runs []tui.TaskRun
	waiting := d.waiting()
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		rec, ours := d.ours(v, t.ID)
		lines, err := readRunLines(d.taskLog(v.ShortID, t.ID))
		if err != nil {
			return nil, err
		}
		wait, queued := d.queuedTask(waiting, v, t.ID)
		if !ours && len(lines) == 0 && !queued {
			continue
		}
		// x gives the Task of a stopped or stuck Crewmate back too.
		mark, stopped := d.stopped(v, t.ID)
		cost := ""
		if stopped {
			cost = mark.Cost
		}
		_, stuck := d.stuck(v, t.ID)
		run := tui.TaskRun{Task: t.ID, Running: stopped || stuck || ours && alive && st.State == runRunning && t.State == core.TaskClaimed, Stopped: stopped, AtLimit: cost, Stuck: stuck, Elapsed: time.Since(rec.Claimed), Lines: lines}
		if queued && !stopped && !stuck {
			run.Queued = wait.text()
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// readRunLines returns the tail of a Task's log as lines without control
// characters, [] without a log.
func readRunLines(path string) ([]string, error) {
	entries, _, err := readRunLog(path, -1)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, e := range entries {
		lines = append(lines, e.lines()...)
	}
	return lines, nil
}

func (p *tuiPlans) StopTask(ctx context.Context, short, task string) error {
	cmd := *p.cmd
	cmd.SetContext(withPlace(ctx, placeOf(p.cmd)))
	return stopOneTask(&cmd, short, task)
}
