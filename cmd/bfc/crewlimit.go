package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is how the work of a clone waits when the limit of the Claude
// subscription is used up (issue #323, ADR 0061). The runner and the processes
// of the questions share one mark:
//
//	limit.json  since when the limit is used up, when it resets and what waits;
//	            it goes when nothing waits any more
//
// Without auto resume the processes end then, as nothing is left to run, and
// bfc crew resume starts what waited. It changes under room.lock.

// limitMark is the content of limit.json.
type limitMark struct {
	Since time.Time `json:"since"`
	// Reset is when the limit resets, nil when Claude Code did not say.
	Reset   *time.Time   `json:"reset,omitempty"`
	Waiting []limitEntry `json:"waiting"`
}

// limitEntry is work that waits: a Crewmate by its ID, or a step of the runner
// as <Short ID>/<step>. At is since when.
type limitEntry struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

func (d runDir) limitFile() string { return filepath.Join(string(d), "limit.json") }

// readLimit returns the mark, the zero mark when nothing waits.
func (d runDir) readLimit() (m limitMark) {
	var data []byte
	if whileInUse(func() (err error) {
		data, err = os.ReadFile(d.limitFile())
		return err
	}) != nil || json.Unmarshal(data, &m) != nil {
		return limitMark{}
	}
	return m
}

// changeLimit lets f change the mark while no other process does. It is
// written when f says so.
func (d runDir) changeLimit(f func(m *limitMark) (changed bool)) error {
	if err := os.MkdirAll(string(d), 0o755); err != nil {
		return err
	}
	return lockedFile(filepath.Join(string(d), "room.lock"), "the mark of the limit", func() error {
		m := d.readLimit()
		if !f(&m) {
			return nil
		}
		if len(m.Waiting) == 0 {
			if err := os.Remove(d.limitFile()); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return nil
		}
		return writeJSON(d.limitFile(), m)
	})
}

// waits reports whether the work waits at the limit already.
func (m limitMark) waits(id string) bool {
	return slices.ContainsFunc(m.Waiting, func(e limitEntry) bool { return e.ID == id })
}

// usedUp reports whether new work would be refused, as far as bfc knows.
func (m limitMark) usedUp(now time.Time) bool {
	return len(m.Waiting) > 0 && (m.Reset == nil || now.Before(*m.Reset))
}

// holds reports whether the work must not start: it waited already and nobody
// resumed it, or the limit did not reset yet.
func (m limitMark) holds(id string, now time.Time) bool { return m.waits(id) || m.usedUp(now) }

func (m *limitMark) add(id string, now time.Time) {
	if !m.waits(id) {
		m.Waiting = append(m.Waiting, limitEntry{ID: id, At: now})
	}
}

// refuse notes that Claude Code refused the work, with the reset it named, the
// zero time for none. Two limits may be used up at once: the later reset
// counts.
func (m *limitMark) refuse(id string, reset, now time.Time) {
	if !m.usedUp(now) {
		m.Since, m.Reset = now, nil
	}
	if reset.After(now) && (m.Reset == nil || reset.After(*m.Reset)) {
		reset = reset.UTC()
		m.Reset = &reset
	}
	m.add(id, now)
}

// holdAtLimit reports whether the work must wait at the limit, and notes then
// that it does. Nothing that asks for it starts otherwise.
func (d runDir) holdAtLimit(id string) (held bool, err error) {
	if !isFile(d.limitFile()) {
		return false, nil
	}
	err = d.changeLimit(func(m *limitMark) bool {
		now := time.Now().UTC()
		held = m.holds(id, now)
		if !held || m.waits(id) {
			return false
		}
		m.add(id, now)
		return true
	})
	return held, err
}

// refusedAtLimit notes that the session of the work was refused.
func (d runDir) refusedAtLimit(id string, limit *agent.LimitError) error {
	return d.changeLimit(func(m *limitMark) bool {
		m.refuse(id, limit.Reset, time.Now().UTC())
		return true
	})
}

// leaveLimit takes out of the mark the work that gone says does not wait any
// more.
func (d runDir) leaveLimit(gone func(id string) bool) error {
	of := func(e limitEntry) bool { return gone(e.ID) }
	if !slices.ContainsFunc(d.readLimit().Waiting, of) {
		return nil
	}
	return d.changeLimit(func(m *limitMark) bool {
		m.Waiting = slices.DeleteFunc(m.Waiting, of)
		return true
	})
}

// staysAtLimit takes the Tasks of the plan out of the mark that are not among
// ids: they cannot start any more.
func (d runDir) staysAtLimit(short string, ids []string) error {
	return d.leaveLimit(func(id string) bool {
		of, task, _ := strings.Cut(id, "/")
		return of == short && !isStep(task) && !slices.Contains(ids, id)
	})
}

// lifted reports whether one of the IDs, which waited, need not wait any more.
func (d runDir) lifted(ids []string) bool {
	if len(ids) == 0 {
		return false
	}
	m, now := d.readLimit(), time.Now()
	return slices.ContainsFunc(ids, func(id string) bool { return !m.holds(id, now) })
}

func isStep(name string) bool {
	return name == core.StepChangeReview || name == core.StepPullRequest
}

// resumeCommand starts what waits at the limit.
const resumeCommand = "bfc crew resume"

// limitText says that the limit is used up, and until when.
func limitText(reset *time.Time) string {
	if reset == nil {
		return "the limit of the Claude subscription"
	}
	return "the limit of the Claude subscription, which resets at " + formatTime(*reset)
}

// limitLine says what the limit means for the plan or the Crewmate, "" when it
// may start.
func (d runDir) limitLine(id string) string {
	m := d.readLimit()
	// A plan waits when something of it does.
	waits := slices.ContainsFunc(m.Waiting, func(e limitEntry) bool { return e.ID == id || strings.HasPrefix(e.ID, id+"/") })
	if !waits && !m.usedUp(time.Now()) {
		return ""
	}
	return id + " waits at " + limitText(m.Reset) + "; " + resumeCommand + " starts it."
}

// limitJSON is the limit in bfc crew status and bfc inbox.
type limitJSON struct {
	Since time.Time `json:"since"`
	// Reset is null when Claude Code did not say when.
	Reset *time.Time `json:"reset"`
	// Waiting are the IDs of the Crewmates, and <Short ID>/<step> for a step
	// of the runner.
	Waiting []string `json:"waiting"`
}

// limitOf returns the limit with what still waits at it, nil when nothing does:
// a Task may have been taken elsewhere, or its plan closed.
func limitOf(ctx context.Context, s *store.Store, d runDir) (*limitJSON, error) {
	m := d.readLimit()
	if len(m.Waiting) == 0 {
		return nil, nil
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return nil, err
	}
	out := &limitJSON{Since: *crewTime(m.Since), Waiting: []string{}}
	if m.Reset != nil {
		out.Reset = crewTime(*m.Reset)
	}
	waiting := d.waiting()
	for _, e := range m.Waiting {
		if d.stillWaits(e.ID, waiting, views) {
			out.Waiting = append(out.Waiting, e.ID)
		}
	}
	if len(out.Waiting) == 0 {
		return nil, nil
	}
	return out, nil
}

func (d runDir) stillWaits(id string, waiting map[string]crewWait, views []index.Plan) bool {
	if store.IsCrewID(id) {
		rec, ok := d.readQuestion(id)
		if !ok {
			return false
		}
		state, _ := d.questionState(id, rec, time.Now())
		return state == crewQueued
	}
	short, task, _ := strings.Cut(id, "/")
	i := slices.IndexFunc(views, func(v index.Plan) bool { return v.ShortID == short })
	if i < 0 || !core.HasWork(views[i].Status.State) {
		return false
	}
	_, queued := d.queuedTask(waiting, views[i], task)
	return isStep(task) || queued && !d.waitsForWords(views[i], task)
}

// limited is what the end of a session means when a limit refused it, nil for
// any other end.
func limited(err error) *agent.LimitError {
	var limit *agent.LimitError
	if errors.As(err, &limit) {
		return limit
	}
	return nil
}

// atUsageLimit makes the Crewmate wait at the limit of the subscription, with
// everything it has. halted says that somebody stopped it first.
func (w *implementWork) atUsageLimit(short, task string, limit *agent.LimitError) (halted bool, err error) {
	id := crewName(short, task)
	err = w.dir.locked(short, task, func() error {
		if halted = isFile(w.dir.halt(short, task)); halted {
			return nil
		}
		return w.dir.refusedAtLimit(id, limit)
	})
	if err == nil && !halted {
		w.say("%s", w.dir.limitLine(id))
	}
	return halted, err
}

// bySpend is who stopped a Crewmate when the account may spend no more.
const bySpend = "spend"

// stopAtSpend stops the Crewmate with everything it has and the message of
// Claude Code as its report. Only a person can help, so nothing but words
// starts it again.
func (d runDir) stopAtSpend(short, task, claim string, limit *agent.LimitError) error {
	return d.stopWith(short, task, crewReport{Kind: reportSpend, By: byBfc, Claim: claim, Text: "Claude Code was refused: " + limit.Message + "\n\n" +
		"The credits are used up or a spending cap is reached, and that does not reset by itself. Its session, its worktree and every change stay. Once it is solved, " +
		steerCommand(short, task) + " starts it again."}, crewStop{By: bySpend, Claim: claim})
}

// stepAtLimit ends the work on the plan when the limit keeps the step of the
// runner from its session.
func (w *implementWork) stepAtLimit(step string) (stop bool, err error) {
	short := w.su.plan.ShortID
	held, err := w.dir.holdAtLimit(short + "/" + step)
	if err == nil && held {
		w.stop(runLimit, "%s", w.dir.limitLine(short))
	}
	return held || err != nil, err
}

// stepRefused ends the work on the plan after a limit refused the session of
// the step. what names it.
func (w *implementWork) stepRefused(step, what string, limit *agent.LimitError) error {
	if errors.Is(limit, agent.ErrSpendLimit) {
		w.stop(runStopped, "%s stopped, because Claude Code was refused: %s. The credits are used up or a spending cap is reached; once it is solved, bfc run %s goes on.", what, strings.TrimSuffix(limit.Message, "."), w.su.plan.ShortID)
		return nil
	}
	if err := w.dir.refusedAtLimit(w.su.plan.ShortID+"/"+step, limit); err != nil {
		return err
	}
	w.stop(runLimit, "%s", w.dir.limitLine(w.su.plan.ShortID))
	return nil
}

// resumeJSON is what bfc crew resume did.
type resumeJSON struct {
	// Resumed are the plans and the Crewmates for a question that go on.
	Resumed []string `json:"resumed"`
	Message string   `json:"message"`
}

func newCrewResumeCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "resume",
		Short: "Start everything in this clone that waits at the limit of the subscription",
		Long: `Starts everything in this clone that waits at the limit of the Claude
subscription, each crewmate in its session and as the computer has room. When
the limit is still used up, the first refusal makes everything wait again, and
nothing is lost.

It is for people and refuses to run inside an agent.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !byPerson(cmd) {
				return errors.New("bfc crew resume is for people and refuses to run inside an agent; the developer runs it")
			}
			out, err := resumeWork(cmd)
			if err != nil {
				return fmt.Errorf("bfc crew resume: %w", err)
			}
			if asJSON {
				return printIndented(cmd.OutOrStdout(), out)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), out.Message)
			return err
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// resumeWork takes the mark away and starts what waited.
func resumeWork(cmd *cobra.Command) (resumeJSON, error) {
	out := resumeJSON{Resumed: []string{}, Message: "Nothing waits at the limit of the Claude subscription."}
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return out, err
	}
	d, err := runDirOf(cmd.Context(), s)
	if err != nil {
		return out, err
	}
	var m limitMark
	if err := d.changeLimit(func(now *limitMark) bool {
		m = *now
		now.Waiting = nil
		return len(m.Waiting) > 0
	}); err != nil {
		return out, err
	}
	resumed, err := startWaiting(cmd, s, d, m)
	if len(resumed) > 0 {
		out.Resumed = resumed
		out.Message = "resumed " + strings.Join(resumed, ", ") + "; bfc crew status lists what each does."
	}
	return out, err
}

// startWaiting starts the work of a mark that was taken away: the plans through
// the runner and each question in its process. What does not start waits again.
func startWaiting(cmd *cobra.Command, s *store.Store, d runDir, m limitMark) (started []string, err error) {
	var errs []error
	done := map[string]error{}
	for _, e := range m.Waiting {
		of, _, _ := strings.Cut(e.ID, "/")
		err, tried := done[of]
		if !tried {
			starts := false
			starts, err = startOne(cmd, s, d, of)
			done[of] = err
			if starts {
				started = append(started, of)
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("%s did not start and waits as before: %w", of, err))
			}
		}
		if err != nil {
			errs = append(errs, d.changeLimit(func(now *limitMark) bool {
				if len(now.Waiting) == 0 {
					now.Since, now.Reset = m.Since, m.Reset
				}
				now.add(e.ID, e.At)
				return true
			}))
		}
	}
	return started, errors.Join(errs...)
}

// startOne starts the plan or the Crewmate for a question. One that ended
// meanwhile needs nothing.
func startOne(cmd *cobra.Command, s *store.Store, d runDir, of string) (starts bool, err error) {
	if store.IsCrewID(of) {
		rec, ok := d.readQuestion(of)
		if !ok || rec.Question.Closed != nil || isFile(d.mark(questionDir, of)) {
			return false, nil
		}
		// It says for a moment that the process is on its way.
		if err := os.WriteFile(d.wake(questionDir, of), nil, 0o600); err != nil {
			return false, err
		}
		if err := startQuestion(cmd, d, of); err != nil {
			d.takeWake(questionDir, of)
			return false, err
		}
		return true, nil
	}
	v, err := resolvePlan(cmd.Context(), s, of)
	if unknown := (*unknownPlanError)(nil); errors.As(err, &unknown) || err == nil && !core.HasWork(v.Status.State) {
		return false, nil
	}
	if err == nil {
		_, err = startRunner(cmd, d, v.ShortID)
	}
	return err == nil, err
}
