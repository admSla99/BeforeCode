package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
	"github.com/charmbracelet/x/ansi"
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
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		rec, ours := d.ours(v, t.ID)
		lines, err := readRunLines(d.taskLog(v.ShortID, t.ID))
		if err != nil {
			return nil, err
		}
		if !ours && len(lines) == 0 {
			continue
		}
		runs = append(runs, tui.TaskRun{Task: t.ID, Running: ours && alive && st.State == runRunning && t.State == core.TaskClaimed, Elapsed: time.Since(rec.Claimed), Lines: lines})
	}
	return runs, nil
}

// Bound the tail so a long-lived session cannot fill the TUI's memory.
const runTailBytes = 256 * 1024

func readRunLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	offset := max(st.Size()-runTailBytes, 0)
	if _, err = f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, runTailBytes))
	if err != nil {
		return nil, err
	}
	rows := strings.Split(string(data), "\n")
	if offset > 0 {
		rows = rows[1:]
	}
	var lines []string
	for _, row := range rows {
		var e logLine
		if json.Unmarshal([]byte(row), &e) != nil {
			continue
		}
		text := e.Text
		if text == "" && e.Tool != "" {
			text = e.Tool + " " + string(e.Input)
		}
		for _, line := range strings.Split(text, "\n") {
			line = strings.Map(func(r rune) rune {
				if r < 32 || r == 127 {
					if r == '\t' {
						return ' '
					}
					return -1
				}
				return r
			}, ansi.Strip(line))
			if strings.TrimSpace(line) != "" {
				lines = append(lines, line)
			}
		}
	}
	return lines, nil
}
func (p *tuiPlans) StopTask(ctx context.Context, short, task string) error {
	cmd := *p.cmd
	cmd.SetContext(withPlace(ctx, placeOf(p.cmd)))
	return stopOneTask(&cmd, short, task)
}
