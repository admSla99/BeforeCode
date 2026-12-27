package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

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
	// Crewmate is <Short ID>/T-<n>, or crew-<4 characters>.
	Crewmate, short, task string
	// goal is what a Crewmate for a question finds out.
	goal string
	// waits says that the Crewmate is stuck now and this is why.
	waits bool
	// over says that the Crewmate went on after it.
	over bool
	// now is what it does, for the First mate.
	now string
}

// wakes reports whether the report starts a turn of its own: work that is done
// and a Crewmate that went on need nobody, and one that a limit stopped waits for
// the developer.
func (r toldReport) wakes() bool {
	return r.Kind != reportDone && r.Kind != reportLimit && r.Kind != reportSpend && !r.over
}

// spendAdvice is what the First mate does about a Crewmate that the account
// stopped.
const spendAdvice = "It waits for the developer, not for you: tell them what Claude Code said. Once they solved it, their words start it again."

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
		atLimit := stopped && (st.By == byLimit || st.By == bySpend)
		// The turn is over once the Crewmate is stuck or a limit stopped it, or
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
			case rep.Kind == reportSpend && atLimit && i == len(reps)-1:
				r.now = spendAdvice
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

// gatherQuestionReports is gatherReports for the open Crewmates for a question
// (ADR 0060). Each report is told once, also one that a Crewmate still waits
// with: nothing makes it Blocked, so the developer hears of it from this turn.
// While one works nothing is told: the turn that its last report ends may not
// be over.
func gatherQuestionReports(d runDir, now time.Time, first bool, before, told map[string]string) []toldReport {
	var out []toldReport
	for _, id := range d.questionIDs() {
		rec, ok := d.readQuestion(id)
		if !ok || rec.Question.Closed != nil {
			continue
		}
		last := before[id]
		if last != "" {
			told[id] = last
		}
		state, st := d.questionState(id, rec, now)
		if state == crewWorking || state == crewQueued {
			continue
		}
		reps := d.reports(questionDir, id, last)
		for i, rep := range reps {
			told[id] = rep.ID
			if first {
				continue
			}
			r := toldReport{crewReport: rep, Crewmate: id, short: questionDir, task: id, goal: rec.Question.Goal}
			switch {
			case i < len(reps)-1:
				r.over, r.now = true, "Nothing to do: it went on."
			case state == crewAnswered:
				r.now = "Tell the developer the answer and how sure it is. It stays open: they can ask further."
			case state == crewStuck && d.helpUsed(questionDir, id, id):
				r.now = "You helped it once already: tell the developer why it is stuck. It stays as it is."
			case state == crewStuck:
				r.now = "Help it once, or tell the developer why it is stuck. It stays as it is."
			case state == crewStopped && st.By == byLimit:
				r.now = "It waits for the developer, not for you: tell them what it cost, and that " + allowCommand(id) + " or the button in the app allows more."
			case state == crewStopped && st.By == bySpend:
				r.now = spendAdvice
			default:
				r.over, r.now = true, "Nothing to do: it is "+state+"."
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
		about, kind := "", r.Kind
		if r.goal != "" {
			about = " (“" + r.goal + "”)"
		}
		if r.Sure != "" {
			kind += ", how sure: " + r.Sure
		}
		fmt.Fprintf(&b, "- Crewmate %s%s reports %s: %s", r.Crewmate, about, kind, strings.ReplaceAll(r.Text, "\n", "\n  "))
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

// checkSpawnWords refuses a Crewmate that no message of the developer asks for,
// so no wake starts one.
func checkSpawnWords(ctx context.Context, s *store.Store, words string) error {
	return checkTurnWords(ctx, s, words, "start a crewmate for a question; offer it to them")
}

// checkTurnWords refuses what only the words of the developer do: words must be
// whole sentences of the message that this turn of the First mate answers.
func checkTurnWords(ctx context.Context, s *store.Store, words, do string) error {
	r, err := openWords(ctx, s, firstmateMark)
	if err != nil {
		return err
	}
	entries, err := r.read()
	if err != nil {
		return err
	}
	for _, e := range slices.Backward(entries) {
		switch {
		case e.Ask != "":
			continue
		case e.Wake:
			return errors.New("no message of the developer started this turn, and only their words " + do)
		case !quotes(e.Text, words):
			return fmt.Errorf("the developer did not write %q in the message of this turn: quote one or more whole sentences of it, word for word", words)
		}
		return nil
	}
	return errors.New("bfc has no message of the developer for this turn, so it cannot check the words")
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
	// A stuck Task that was helped is Blocked already; a question only stays
	// stuck, so there bfc looks whether the attempt is used.
	if c.State == crewStuck && (!c.isQuestion() || !c.d.helpUsed(c.ShortID, c.Task, c.claim())) {
		return nil
	}
	if used := c.d.helpUsed(c.ShortID, c.Task, c.claim()); used && c.isQuestion() {
		return fmt.Errorf("you helped %s once already, and it is %s; tell the developer how it is", c.ID, c.State)
	} else if used {
		return fmt.Errorf("you helped %s once already, and it is %s; when it is stuck again, bfc asks the developer", c.ID, c.State)
	}
	return fmt.Errorf("%s is %s, not stuck; without a message of your developer you say something only to a stuck crewmate", c.ID, c.State)
}
