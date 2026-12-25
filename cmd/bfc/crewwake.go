package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is how the reports of the Crewmates reach the First mate, and what
// becomes of a stuck one it did not help (issue #325, ADR 0058).

// toldReport is a report that a turn of the First mate is told of.
type toldReport struct {
	crewReport
	// Crewmate is <Short ID>/T-<n>.
	Crewmate, short, task string
	// waits says that the Crewmate is stuck now and this is why.
	waits bool
	// over says that the Crewmate went on after it.
	over bool
	// now is what it does, for the First mate.
	now string
}

// wakes reports whether the report starts a turn of its own: work that is done
// and a Crewmate that went on need nobody, and one at its cost limit waits for
// the developer.
func (r toldReport) wakes() bool { return r.Kind != reportDone && r.Kind != reportLimit && !r.over }

// gatherReports returns the reports of the Crewmates of v that came after
// before, the ID of the last one told by Crewmate, and brings told up to date.
// A report done is told once its work is merged, and any other once the turn that
// it ends is over: until then the session still runs, and the Crewmate waits for
// nobody yet. One that a Crewmate still
// waits with is told again: nothing else would go on with it. first says that no
// turn was told of anything yet; then older reports are no news.
func gatherReports(d runDir, v index.Plan, first bool, before, told map[string]string) []toldReport {
	var out []toldReport
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		id := v.ShortID + "/" + t.ID
		last := before[id]
		if last != "" {
			told[id] = last
		}
		mark, stuck := d.stuck(v, t.ID)
		stuck = stuck && core.CheckWritable(v.Status) == nil
		reps := d.reports(v.ShortID, t.ID, last)
		if stuck && !slices.ContainsFunc(reps, func(r crewReport) bool { return r.ID == mark.ID }) {
			reps = append(reps, mark)
		}
		st, stopped := d.stopped(v, t.ID)
		atLimit := stopped && st.By == byLimit
		// The turn is over once the Crewmate is stuck or at its cost limit, or
		// its Claim has ended.
		claim := ""
		if t.State == core.TaskClaimed && !stuck && !atLimit {
			claim = v.Status.Tasks[t.ID].Claim.Event.String()
		}
		for i, rep := range reps {
			if claim != "" && rep.Claim == claim {
				break
			}
			if rep.Kind == reportDone && (i < len(reps)-1 || t.State != core.TaskCompleted) {
				continue
			}
			told[id] = rep.ID
			if waits := stuck && rep.ID == mark.ID; first && !waits {
				continue
			}
			r := toldReport{crewReport: rep, Crewmate: id, short: v.ShortID, task: t.ID, waits: stuck && rep.ID == mark.ID}
			switch {
			case r.waits:
				r.now = "It waits for you: help it once, or say nothing to it and bfc makes its Task Blocked after this turn."
			case rep.Kind == reportDone:
				r.now = "Its work is merged."
			case rep.Kind == reportLimit && atLimit && i == len(reps)-1:
				r.now = "It waits for the developer, not for you: tell them what it cost, and that " + allowCommand(id) + " or the button in the app allows more."
			case t.State == core.TaskPaused:
				r.now = "Its Task is Blocked and in the Inbox."
			default:
				r.over, r.now = true, "Nothing to do: it went on."
			}
			out = append(out, r)
		}
	}
	return out
}

// reportLines are the reports as a turn is told of them, "" without one.
func reportLines(reports []toldReport) string {
	var b strings.Builder
	for _, r := range reports {
		fmt.Fprintf(&b, "- Crewmate %s reports %s: %s", r.Crewmate, r.Kind, strings.ReplaceAll(r.Text, "\n", "\n  "))
		if len(r.Options) > 0 {
			fmt.Fprintf(&b, "\n  Options: %s.", strings.Join(r.Options, "; "))
		}
		if r.Recommended != "" {
			fmt.Fprintf(&b, " It recommends: %s.", r.Recommended)
		}
		fmt.Fprintf(&b, "\n  %s\n", r.now)
	}
	return b.String()
}

// finishedLines say which plans the runner finished.
func finishedLines(d runDir, shorts []string) string {
	var b strings.Builder
	for _, short := range shorts {
		fmt.Fprintf(&b, "- The runner finished %s: every Task is merged.", short)
		if st, ok := d.readState(short); ok && st.State == runFinished && st.Message != "" {
			b.WriteString(" " + firstLine(st.Message))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// blockUnhelped makes the Task of each stuck Crewmate Blocked that a turn of
// the First mate was told of and said nothing to. One that cannot be written
// is told again: told gets back what before had for it.
func blockUnhelped(ctx context.Context, cmd *cobra.Command, s *store.Store, d runDir, reports []toldReport, before, told map[string]string) error {
	var errs []error
	for _, r := range reports {
		if !r.waits {
			continue
		}
		blocked := false
		err := d.locked(r.short, r.task, func() error {
			v, err := resolvePlan(ctx, s, r.short)
			if err != nil {
				return err
			}
			if rep, ok := d.stuck(v, r.task); !ok || rep.ID != r.ID {
				return nil
			}
			blocked = true
			return blockTask(ctx, cmd, s, d, v, r.task, r.crewReport)
		})
		if err != nil {
			told[r.Crewmate] = before[r.Crewmate]
			errs = append(errs, fmt.Errorf("%s stays stuck: its Task could not be given back: %w", r.Crewmate, err))
			continue
		}
		if blocked {
			errs = append(errs, shareHandoff(ctx, cmd, s, r.task))
		}
	}
	return errors.Join(errs...)
}

// warn prints err as a line beside the answer of a command, nothing for nil.
func warn(w io.Writer, err error) {
	if err != nil {
		_, _ = fmt.Fprintln(w, err)
	}
}

// inWake reports whether the turn of the First mate that runs answers no
// message of its developer.
func inWake(ctx context.Context, s *store.Store) (bool, error) {
	r, err := openWords(ctx, s, firstmateMark)
	if err != nil {
		return false, err
	}
	entries, err := r.read()
	for _, e := range slices.Backward(entries) {
		if e.Ask == "" {
			return e.Wake, err
		}
	}
	return false, err
}

// refuseHelp says why the First mate may not say something to the Crewmate in
// a wake, nil when it may: it helps a stuck one once (ADR 0058).
func (c crewTarget) refuseHelp() error {
	if c.State == crewStuck {
		return nil
	}
	if c.d.helpUsed(c.ShortID, c.Task, c.plan.Status.Tasks[c.Task].Claim.Event.String()) {
		return fmt.Errorf("you helped %s once already, and it is %s; when it is stuck again, bfc asks the developer", c.ID, c.State)
	}
	return fmt.Errorf("%s is %s, not stuck; without a message of your developer you say something only to a stuck crewmate", c.ID, c.State)
}
