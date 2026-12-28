package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/spf13/cobra"
)

func (d runDir) taskStop(short, task string) string {
	return filepath.Join(d.plan(short), task+".stop")
}
func (d runDir) taskStopRequested(short, task string) bool {
	_, err := os.Stat(d.taskStop(short, task))
	return err == nil
}
func (d runDir) clearTaskStop(short, task string) { _ = os.Remove(d.taskStop(short, task)) }

func stopOneTask(cmd *cobra.Command, short, task string) error {
	if err := checkPerson(cmd); err != nil {
		return err
	}
	ctx := cmd.Context()
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, short)
	if err != nil {
		return err
	}
	d, err := runDirOf(ctx, s)
	if err != nil {
		return err
	}
	_, ours := d.ours(v, task)
	if !ours || v.Status.Tasks[task].State != core.TaskClaimed {
		return fmt.Errorf("%s has no run in this clone", task)
	}
	if err := os.WriteFile(d.taskStop(v.ShortID, task), nil, 0o600); err != nil {
		return err
	}
	// No turn of a stopped or stuck Crewmate runs that the runner could end, and
	// none of one at the limit of the subscription once the run ended. One that
	// waits in a run is given back by the runner.
	id := crewName(v.ShortID, task)
	st, _ := d.readState(v.ShortID)
	atLimit := st.State == runLimit && d.readLimit().waits(id)
	if _, alive, _ := d.readLock(staleAfter); alive && !d.waitsForWords(v, task) && !atLimit {
		deadline := time.NewTimer(stopWait)
		defer deadline.Stop()
		tick := time.NewTicker(stopPoll)
		defer tick.Stop()
		for d.taskStopRequested(v.ShortID, task) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-deadline.C:
				return fmt.Errorf("%s's stop is still pending; its runner has not released it", task)
			case <-tick.C:
			}
		}
		after, err := loadPlan(ctx, s, v.ID)
		if err != nil {
			return err
		}
		if after.Status.Tasks[task].State == core.TaskClaimed {
			return fmt.Errorf("%s stopped but its Claim could not be released; read its log", task)
		}
		return nil
	}
	if err := handoffAndShare(ctx, cmd, s, v.ID, task, "The run was stopped; its worktree and branch stay.", "", false, ""); err != nil {
		return err
	}
	d.dropRecord(v.ShortID, task)
	d.clearTaskStop(v.ShortID, task)
	return d.leaveLimit(func(e string) bool { return e == id })
}
