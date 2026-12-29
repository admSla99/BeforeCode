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
	"github.com/admSla99/BeforeCode/internal/config"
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
// bfc crew resume starts what waited. With it they stay, and one of what waits
// tries again: its first answer ends the limit for all. It changes under
// room.lock.

// limitMark is the content of limit.json.
type limitMark struct {
	Since time.Time `json:"since"`
	// Reset is when the limit resets, nil when Claude Code did not say.
	Reset *time.Time `json:"reset,omitempty"`
	// Last is when it refused a turn last.
	Last    time.Time    `json:"last"`
	Waiting []limitEntry `json:"waiting"`
	// Trying is the one of Waiting that asks Claude Code again, with the lock of
	// its process, nil without one. It counts as no longer waiting.
	Trying *roomEntry `json:"trying,omitempty"`
}

// limitEntry is work that waits: a Crewmate by its ID, or a step of the runner
// as <Short ID>/<step>. At is since when.
type limitEntry struct {
	ID string    `json:"id"`
	At time.Time `json:"at"`
}

func (d runDir) limitFile() string { return filepath.Join(string(d), "limit.json") }

// readLimit returns the mark, the zero mark when nothing waits. A try whose
// process is gone is none: its work waits like the rest.
func (d runDir) readLimit() (m limitMark) {
	var data []byte
	if whileInUse(func() (err error) {
		data, err = os.ReadFile(d.limitFile())
		return err
	}) != nil || json.Unmarshal(data, &m) != nil {
		return limitMark{}
	}
	if m.Trying != nil && !d.holds(*m.Trying) {
		m.Trying = nil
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
		if m.Trying != nil && !m.waits(m.Trying.ID) {
			m.Trying = nil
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

// tries reports whether the work asks Claude Code again for all that waits.
func (m limitMark) tries(id string) bool { return m.Trying != nil && m.Trying.ID == id }

// holds reports whether the work must not start: it waited already and nobody
// resumed it, or the limit did not reset yet. With auto resume nothing but the
// one that tries starts until that got an answer.
func (m limitMark) holds(id string, auto bool, now time.Time) bool {
	return !m.tries(id) && (m.waits(id) || m.usedUp(now) || auto && len(m.Waiting) > 0)
}

// next is when auto resume tries again: at the known reset, else autoEvery
// after the last refusal.
func (m limitMark) next() time.Time {
	if m.Reset != nil {
		return *m.Reset
	}
	return m.Last.Add(autoEvery)
}

// free reports whether auto resume may try now.
func (m limitMark) free(now time.Time) bool { return !now.Before(m.next()) && m.Trying == nil }

func (m *limitMark) add(id string, now time.Time) {
	if !m.waits(id) {
		m.Waiting = append(m.Waiting, limitEntry{ID: id, At: now})
	}
}

// refuse notes that Claude Code refused the work, with the reset it named, the
// zero time for none. Two limits may be used up at once: the later reset
// counts.
func (m *limitMark) refuse(id string, reset, now time.Time) {
	if m.tries(id) {
		m.Trying = nil
	}
	m.Last = now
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
// that it does. Nothing that asks for it starts otherwise. With auto resume it
// may be the one that tries again; token is that of the lock of its process.
func (d runDir) holdAtLimit(id, token string) (held bool, err error) {
	if !isFile(d.limitFile()) {
		return false, nil
	}
	auto := d.autoResume()
	err = d.changeLimit(func(m *limitMark) bool {
		now := time.Now().UTC()
		if held = m.holds(id, auto, now); !held {
			return false
		}
		waited := m.waits(id)
		m.add(id, now)
		if auto && m.free(now) {
			m.Trying, held = &roomEntry{ID: id, At: now, Token: token}, false
			return true
		}
		return !waited
	})
	return held, err
}

// endTry ends the try of the work that ended with neither an answer nor a
// refusal, so that another one tries. Interrupted work waits on, as when its
// process died: the developer resumes it. Any other end takes it out of the
// mark. A try of another process stays.
func (w *implementWork) endTry(id string) error {
	mine := func(m limitMark) bool { return m.tries(id) && m.Trying.Token == w.token }
	if !mine(w.dir.readLimit()) {
		return nil
	}
	return w.dir.changeLimit(func(m *limitMark) bool {
		if !mine(*m) {
			return false
		}
		m.Trying = nil
		if !wasInterrupted(w.ctx) {
			m.Waiting = slices.DeleteFunc(m.Waiting, func(e limitEntry) bool { return e.ID == id })
		}
		return true
	})
}

// endTryOfPlan is endTry for whatever of the plan tries.
func (w *implementWork) endTryOfPlan() error {
	if m := w.dir.readLimit(); m.Trying != nil && strings.HasPrefix(m.Trying.ID, w.su.plan.ShortID+"/") {
		return w.endTry(m.Trying.ID)
	}
	return nil
}

// wasInterrupted reports whether the context ended other than by bfc run stop
// or bfc crew stop.
func wasInterrupted(ctx context.Context) bool {
	cause := context.Cause(ctx)
	return cause != nil && !errors.Is(cause, errStopped) && !errors.Is(cause, errHalted)
}

// waitsInterrupted is the line of work that was interrupted and waits at the
// limit, "" when it does not wait there.
func (d runDir) waitsInterrupted(name, id string) string {
	if !d.readLimit().waits(id) {
		return ""
	}
	return name + " is interrupted and still waits at " + limitText(nil) + "; `" + resumeCommand + "` starts it again."
}

// answers looks for the first answer of the work that tries again. That ends the
// limit: everything else that waited starts too.
func (w *implementWork) answers(id string) func(agent.Event) {
	tries := w.dir.readLimit().tries(id)
	return func(e agent.Event) {
		if !tries || e.Kind != agent.ToolUse && e.Kind != agent.Result {
			return
		}
		tries = false
		var m limitMark
		err := w.dir.changeLimit(func(now *limitMark) bool {
			if !now.tries(id) {
				return false
			}
			m = *now
			now.Waiting = nil
			return true
		})
		own, _, _ := strings.Cut(id, "/")
		m.Waiting = slices.DeleteFunc(m.Waiting, func(e limitEntry) bool {
			of, _, _ := strings.Cut(e.ID, "/")
			return of == own
		})
		if err == nil {
			w.say("the limit of the Claude subscription is over: %s got an answer.", id)
			_, err = startWaiting(w.cmd, w.s, w.dir, m)
		}
		if err != nil {
			w.say("%v", err)
		}
	}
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
	m, now, auto := d.readLimit(), time.Now(), d.autoResume()
	return auto && len(m.Waiting) > 0 && m.free(now) || slices.ContainsFunc(ids, func(id string) bool { return !m.holds(id, auto, now) })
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
	waits := slices.ContainsFunc(m.Waiting, func(e limitEntry) bool {
		return !m.tries(e.ID) && (e.ID == id || strings.HasPrefix(e.ID, id+"/"))
	})
	if !waits && !m.usedUp(time.Now()) {
		return ""
	}
	if d.autoResume() {
		return id + " waits at " + limitText(m.Reset) + autoText(m) + "."
	}
	return id + " waits at " + limitText(m.Reset) + "; " + resumeCommand + " starts it."
}

// autoText says how the work goes on by itself.
func autoText(m limitMark) string {
	if m.Reset != nil || m.Trying != nil {
		return ", and goes on by itself"
	}
	return ", and goes on by itself; the next try is at " + formatTime(m.next())
}

// limitJSON is the limit in bfc crew status and bfc inbox.
type limitJSON struct {
	Since time.Time `json:"since"`
	// Reset is null when Claude Code did not say when.
	Reset *time.Time `json:"reset"`
	// Waiting are the IDs of the Crewmates, and <Short ID>/<step> for a step
	// of the runner.
	Waiting []string `json:"waiting"`
	// AutoResume says that all of it goes on by itself, Next when auto resume
	// tries again, null without it and while one tries.
	AutoResume bool       `json:"auto_resume"`
	Next       *time.Time `json:"next"`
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
	out.AutoResume = d.autoResume()
	for _, e := range m.Waiting {
		if !m.tries(e.ID) && d.stillWaits(e.ID, waiting, views) {
			out.Waiting = append(out.Waiting, e.ID)
			out.AutoResume = out.AutoResume && waiting[e.ID].auto
		}
	}
	if len(out.Waiting) == 0 {
		return nil, nil
	}
	if out.AutoResume && m.Trying == nil {
		out.Next = crewTime(m.next())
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

// waitAtLimit waits with auto resume until the work may start. Without it the
// work does not start (held), and its process has nothing left to do.
func (w *implementWork) waitAtLimit(id string) (held bool, err error) {
	for said := ""; ; {
		if held, err = w.dir.holdAtLimit(id, w.token); err != nil || !held {
			return false, err
		}
		if !w.dir.autoResume() {
			return true, nil
		}
		if line := w.dir.limitLine(id); line != said {
			said = line
			w.say("%s", line)
		}
		resume := w.idle()
		select {
		case <-w.ctx.Done():
		case <-time.After(stopPoll):
		}
		resume()
		if err := w.ctx.Err(); err != nil {
			return false, err
		}
	}
}

// waitForStep waits until a session of the step of the plan may start: not at
// the limit of the subscription and with room on this computer. It counts in
// the room like a Crewmate until the caller calls leave, when the session ended.
// held says that the limit keeps it from starting, as in waitAtLimit.
func (w *implementWork) waitForStep(step string) (leave func(), held bool, err error) {
	short := w.su.plan.ShortID
	id := short + "/" + step
	leave = func() {
		if err := w.dir.leaveRoom(id); err != nil {
			w.say("%v", err)
		}
	}
	what := "the Change review"
	if step == core.StepPullRequest {
		what = "the pull request"
	}
	said := false
	for {
		held, err = w.dir.holdAtLimit(id, w.token)
		if err == nil && held {
			// One that waits at the limit is not in the line.
			leave()
			held, err = w.waitAtLimit(id)
		}
		if err == nil && !held {
			var starts bool
			if starts, err = w.dir.askRoom(id, w.token); err == nil && starts {
				if said {
					w.say("%s of %s has room now.", what, short)
				}
				return leave, false, nil
			}
		}
		if err == nil && !held {
			if !said {
				said = true
				w.say("%s of %s %s.", what, short, waitsForRoom)
			}
			var problem string
			// A reading takes a while: the other plans go on meanwhile.
			resume := w.idle()
			problem, err = w.dir.lookAround(w.ctx, readRoomOf(placeOf(w.cmd)))
			resume()
			if problem != "" {
				w.say("%s", unreadRoom(problem))
			}
		}
		if err == nil && !held {
			resume := w.idle()
			select {
			case <-w.ctx.Done():
			case <-time.After(stopPoll):
			}
			resume()
			err = w.ctx.Err()
		}
		if err != nil || held {
			leave()
			return nil, held, err
		}
	}
}

// errHeld ends a step of the runner whose next session must not start.
var errHeld = errors.New("the limit of the Claude subscription is used up")

// stepAtLimit ends the work on the plan when the limit keeps the step of the
// runner from its session.
func (w *implementWork) stepAtLimit(step string) (stop bool, err error) {
	held, err := w.waitAtLimit(w.su.plan.ShortID + "/" + step)
	switch {
	case w.ctx.Err() != nil:
		return true, w.interrupted("")
	case held:
		w.stop(runLimit, "%s", w.dir.limitLine(w.su.plan.ShortID))
	}
	return held || err != nil, err
}

// stepRefused ends the work on the plan after a limit refused the session of
// the step. what names it. With auto resume the step begins again when it may.
func (w *implementWork) stepRefused(step, what string, limit *agent.LimitError) (again bool, err error) {
	if errors.Is(limit, agent.ErrSpendLimit) {
		w.stop(runStopped, "%s stopped, because Claude Code was refused: %s. The credits are used up or a spending cap is reached; once it is solved, bfc run %s goes on.", what, strings.TrimSuffix(limit.Message, "."), w.su.plan.ShortID)
		return false, nil
	}
	if err := w.dir.refusedAtLimit(w.su.plan.ShortID+"/"+step, limit); err != nil {
		return false, err
	}
	if w.dir.autoResume() {
		return true, nil
	}
	w.stop(runLimit, "%s", w.dir.limitLine(w.su.plan.ShortID))
	return false, nil
}

// resumeJSON is what bfc crew resume did.
type resumeJSON struct {
	// Resumed are the plans and the Crewmates for a question that go on.
	Resumed []string `json:"resumed"`
	Message string   `json:"message"`
}

func newCrewResumeCmd() *cobra.Command {
	var asJSON bool
	var words string
	cmd := &cobra.Command{
		Use:   "resume",
		Short: "Start everything in this clone that waits at the limit of the subscription",
		Long: `Starts everything in this clone that waits at the limit of the Claude
subscription, each crewmate in its session and as the computer has room. When
the limit is still used up, the first refusal makes everything wait again, and
nothing is lost.

With bfc config set crewmate.auto_resume on the work goes on by itself instead.

It is for people. The First mate may run it when the message of its developer
asks for it, with whole sentences of that message as --words.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := mayResume(cmd, words); err != nil {
				return err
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
	cmd.Flags().StringVar(&words, "words", "", "for the First mate: the sentences with which the developer asked for it")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// mayResume refuses every agent but the First mate whose developer asks for it
// in the message that its turn answers.
func mayResume(cmd *cobra.Command, words string) error {
	if byPerson(cmd) {
		return nil
	}
	if by, _ := sessionKind(cmd); by != firstmateMark {
		return errors.New("bfc crew resume is for people and refuses to run inside an agent; the developer runs it")
	}
	if strings.TrimSpace(words) == "" {
		return errors.New("--words is missing: the words with which the developer asked to go on; without them tell the developer that work waits at the limit")
	}
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	return checkTurnWords(cmd.Context(), s, strings.TrimSpace(words), "resume the work; tell them that it waits")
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
					now.Since, now.Reset, now.Last = m.Since, m.Reset, m.Last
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
		if d.goesOn(of) {
			return true, nil // its process waits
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

// autoEvery is how long auto resume waits after a refusal when nobody knows the
// reset.
const autoEvery = 30 * time.Minute

// autoResume reports whether the developer turned on auto resume. A file that
// cannot be read turns it off: then a person resumes, and nothing is lost.
func (d runDir) autoResume() bool {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(string(d)), filepath.Base(config.PersonalPath)))
	if err != nil {
		return false
	}
	personal, err := config.ParsePersonal(data)
	return err == nil && personal[config.CrewmateRole].AutoResume == config.On
}

// goesOn reports whether the plan, the step or the Crewmate goes on by itself:
// auto resume is on and the process that waits is alive. After a restart of the
// computer none is, and a person resumes.
func (d runDir) goesOn(id string) bool {
	if !d.autoResume() {
		return false
	}
	if store.IsCrewID(id) {
		d = d.questionRun(id)
	}
	_, alive, err := d.readLock(staleAfter)
	return err == nil && alive
}

// turnOnAutoResume starts a process for the work that waits already, and says
// what goes on by itself now.
func turnOnAutoResume(cmd *cobra.Command) error {
	s, err := openStore(cmd)
	if err != nil {
		return err
	}
	d, err := runDirOf(cmd.Context(), s)
	if err != nil {
		return err
	}
	m := d.readLimit()
	if len(m.Waiting) == 0 {
		return nil
	}
	if s, err = openPlans(cmd, forReading); err != nil {
		return err
	}
	var errs []error
	var tried []string
	for _, e := range m.Waiting {
		of, _, _ := strings.Cut(e.ID, "/")
		if slices.Contains(tried, of) {
			continue
		}
		tried = append(tried, of)
		if starts, err := startOne(cmd, s, d, of); err != nil {
			errs = append(errs, fmt.Errorf("%s did not start and waits for %s: %w", of, resumeCommand, err))
		} else if starts {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s goes on by itself after the limit.\n", of)
		}
	}
	return errors.Join(errs...)
}
