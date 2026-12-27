package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is bfc crew steer and bfc crew stop (issue #324, ADR 0057).

// What bfc crew steer says of the words.
const (
	steerRead     = "read"
	steerWaiting  = "waiting"
	steerStarting = "starting"
)

// steerWait is how long bfc crew steer waits for the words to be read.
const steerWait = 5 * time.Second

// steerJSON is the --json shape of bfc crew steer, and without Words of bfc
// crew stop; documented in docs/design.md.
type steerJSON struct {
	ID string `json:"id"`
	// Words is the ID of the words, as in bfc crew log.
	Words   string `json:"words,omitempty"`
	State   string `json:"state"`
	Message string `json:"message"`
}

func newCrewSteerCmd() *cobra.Command {
	var text string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "steer <Short ID>/T-<n> | <crew-ID> [-m <text>]",
		Short: "Say something to a crewmate while it works, or start a stopped one again",
		Long: `Says something to a crewmate. A working one reads it when the command it runs
ends, and goes on with it in the same session, and a queued one when it starts. A stopped, stuck, interrupted or
paused one is started again with it, and one that answered a question is asked
further. The text comes from -m or, without it, from stdin.

It waits up to 5 seconds and says one of: read, waiting (the crewmate reads it
when its command ends) or starting. The words say how to do the Task; they do
not change what was approved. A completed or a blocked crewmate, and one whose
work is being merged, takes no words.

It is for the developer and their First mate: it refuses to run in any other
agent.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			from, err := crewSender(cmd)
			if err != nil {
				return fmt.Errorf("bfc crew steer: %w", err)
			}
			body, err := messageText(cmd, text)
			if err != nil {
				return err
			}
			out, err := steer(cmd, args[0], from, body)
			if err != nil {
				return err
			}
			return printSteer(cmd, out, asJSON)
		},
	}
	cmd.Flags().StringVarP(&text, "message", "m", "", "what to say (default: read from stdin)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

func newCrewStopCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "stop <Short ID>/T-<n> | <crew-ID>",
		Short: "Stop a crewmate and keep its session, its Task and its work",
		Long: `Ends the turn of a working crewmate, and the command it runs. Its Claim, its
session and its worktree with every change stay, and the other Tasks go on. It
stays stopped, also for bfc run <id>, until bfc crew steer says something to
it. A queued one leaves the line. bfc run stop <id> gives the Tasks back instead.

It is for the developer and their First mate: it refuses to run in any other
agent.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			by, err := crewSender(cmd)
			if err != nil {
				return fmt.Errorf("bfc crew stop: %w", err)
			}
			out, err := stopCrewmate(cmd, args[0], by)
			if err != nil {
				return err
			}
			return printSteer(cmd, out, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

func printSteer(cmd *cobra.Command, out steerJSON, asJSON bool) error {
	if asJSON {
		return printIndented(cmd.OutOrStdout(), out)
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), out.Message)
	return err
}

// crewSender says who runs the command: the developer or their First mate.
// Every other agent is refused, so that no Crewmate steers another.
func crewSender(cmd *cobra.Command) (string, error) {
	by, unattended := sessionKind(cmd)
	switch {
	case by == firstmateMark:
		return fromFirstmate, nil
	case unattended || insideAgent(cmd) != "":
		return "", errors.New("only the developer and their First mate steer and stop a crewmate, not an agent; tell the developer what you would say to it")
	}
	return fromDeveloper, nil
}

// crewTarget is the Crewmate a command is about, as it is now.
type crewTarget struct {
	crewmateJSON
	s    *store.Store
	d    runDir
	plan index.Plan // the zero Plan for a question
}

func (c crewTarget) isQuestion() bool { return c.ShortID == questionDir }

// claim is what the files of the Crewmate hold for: its Claim, or for a
// question, which has none, its ID.
func (c crewTarget) claim() string {
	if c.isQuestion() {
		return c.ID
	}
	ts := c.plan.Status.Tasks[c.Task]
	if ts.State != core.TaskClaimed {
		return "" // a Queued one that has not begun
	}
	return ts.Claim.Event.String()
}

// startCrewmate starts the process that takes the Crewmate up again, or tells
// the runner that is alive, and says which.
func startCrewmate(cmd *cobra.Command, d runDir, short, task string) (string, error) {
	if short != questionDir {
		return startRunner(cmd, d, short)
	}
	return "it works in the background, and bfc crew show " + task + " has what it finds.", startQuestion(cmd, d, task)
}

// openCrew returns the files of the runner and the parts of the ID.
func openCrew(cmd *cobra.Command, id string) (*store.Store, runDir, string, string, error) {
	short, task, err := parseCrewID(id)
	if err != nil {
		return nil, "", "", "", err
	}
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return nil, "", "", "", err
	}
	d, err := runDirOf(cmd.Context(), s)
	if err == nil && !isFile(d.taskLog(short, task)) && !isFile(d.taskRecord(short, task)) {
		if _, queued := d.waiting()[id]; !queued { // one that has not begun has no files
			err = noCrewmate(id) // before the lock, which is a file too
		}
	}
	return s, d, short, task, err
}

func noCrewmate(id string) error {
	return fmt.Errorf("this clone has no crewmate %s; `%s` lists those it has", id, crewCommand)
}

// lookUp reads the Crewmate. A command that changes something calls it under
// the lock of the Task, so that the merge cannot begin in between.
func lookUp(ctx context.Context, s *store.Store, d runDir, id string) (crewTarget, error) {
	if store.IsCrewID(id) {
		limit, _ := maxCrewCost(ctx, s)
		q, ok, err := d.questionOf(id, time.Now(), limit)
		if err == nil && !ok {
			err = noCrewmate(id)
		}
		return crewTarget{crewmateJSON: q.target(), s: s, d: d}, err
	}
	crew, err := gatherCrew(ctx, s, time.Now())
	if err != nil {
		return crewTarget{}, err
	}
	i := slices.IndexFunc(crew, func(c crewmateJSON) bool { return c.ID == id })
	if i < 0 {
		return crewTarget{}, noCrewmate(id)
	}
	v, err := resolvePlan(ctx, s, crew[i].ShortID)
	return crewTarget{crewmateJSON: crew[i], s: s, d: d, plan: v}, err
}

// refuseTurn says why the Crewmate gets no other turn and what to do instead,
// nil when it may.
func (c crewTarget) refuseTurn(ctx context.Context) error {
	if c.isQuestion() {
		if c.State == crewClosed {
			return fmt.Errorf("%s is closed and its worktree is gone, so it takes no words; bfc crew show %s has its reports, and bfc crew spawn starts another one", c.ID, c.ID)
		}
		return nil
	}
	edit := "a different wish is an edit of the plan: bfc edit " + c.ShortID
	switch {
	case c.d.isMerging(c.ShortID, c.Task):
		return fmt.Errorf("%s has finished and its work is being merged, so it takes no words; %s", c.ID, edit)
	case c.State == crewCompleted:
		return fmt.Errorf("%s is completed and its work is merged, so it takes no words; %s", c.ID, edit)
	case c.State == crewBlocked:
		blocked, err := blockedOf(ctx, c.s, c.plan)
		if err != nil {
			return err
		}
		var asks []string
		for _, q := range blocked[c.Task] {
			asks = append(asks, fmt.Sprintf("%s (“%s”)", q.ID, firstLine(q.Body)))
		}
		return fmt.Errorf("%s is blocked: it waits for the answer to its Question %s, which belongs in the plan; answer it with bfc reply", c.ID, strings.Join(asks, ", "))
	case c.State != crewWorking && !core.HasWork(c.plan.Status.State):
		return fmt.Errorf("%s cannot go on: its plan is %s; it takes words once the plan is approved", c.ID, c.plan.Status.State)
	}
	return nil
}

// refuseWords says why the Crewmate takes no words and what to do instead, nil
// when it takes them. Words need a turn, which one at its cost limit has not.
func (c crewTarget) refuseWords(ctx context.Context) error {
	if err := c.refuseTurn(ctx); err != nil {
		return err
	}
	b, err := budgetOf(ctx, c.s, c.d, c.ShortID, c.Task)
	switch {
	case err != nil && c.State != crewWorking:
		return fmt.Errorf("%s cannot go on: %w", c.ID, err)
	case err == nil && b.used():
		return fmt.Errorf("%s reached its cost limit (%s), so it takes no words; %s allows more, and only the developer may", c.ID, b, allowCommand(c.ID))
	}
	return nil
}

// fileChanges are files that a command changed for a Crewmate, with what they
// had before, nil for none, to put back when it did not work out.
type fileChanges map[string][]byte

// set writes the file, or removes it without data.
func (f fileChanges) set(path string, data []byte) error {
	f[path], _ = os.ReadFile(path)
	if data != nil {
		return os.WriteFile(path, data, 0o600)
	}
	_ = os.Remove(path)
	return nil
}

func (f fileChanges) putBack() error {
	var err error
	for path, data := range f {
		if data == nil {
			_ = os.Remove(path)
			continue
		}
		err = errors.Join(err, os.WriteFile(path, data, 0o600))
	}
	return err
}

// startAgain makes the runner take up a Crewmate that is stopped or stuck. The
// marks go first: the runner takes the wake without the lock, and must not
// find the Crewmate still stopped then.
func (f fileChanges) startAgain(d runDir, short, task string) error {
	err := errors.Join(f.set(d.mark(short, task), nil), f.set(d.stuckMark(short, task), nil), f.set(d.answeredMark(short, task), nil))
	if err == nil {
		err = os.WriteFile(d.wake(short, task), nil, 0o600)
	}
	return err
}

// steer gives the words to the Crewmate id and says what becomes of them.
func steer(cmd *cobra.Command, id, from, text string) (steerJSON, error) {
	ctx := cmd.Context()
	fail := func(err error) (steerJSON, error) { return steerJSON{}, err }
	s, d, short, task, err := openCrew(cmd, id)
	if err != nil {
		return fail(err)
	}
	wake, queued := false, false
	files := fileChanges{}
	if from == fromFirstmate {
		if wake, err = inWake(ctx, s); err != nil {
			return fail(err)
		}
	}
	m := crewWords{ID: ulid.Make().String(), From: from, Text: text, At: time.Now().UTC()}
	out := steerJSON{ID: id, Words: m.ID, State: steerWaiting, Message: id + " reads it when the command it runs ends."}
	err = d.locked(short, task, func() error {
		c, err := lookUp(ctx, s, d, id)
		if err == nil {
			err = c.refuseWords(ctx)
		}
		if err == nil && wake {
			err = c.refuseHelp()
		}
		if err != nil {
			return err
		}
		if err := d.addWords(short, task, m); err != nil {
			return err
		}
		if from == fromDeveloper {
			// The First mate may help it once more.
			_ = files.set(d.helped(short, task), nil)
		}
		// A stop that the runner has not followed yet leaves no turn to read
		// these words.
		if c.State == crewQueued && !isFile(d.halt(short, task)) {
			queued = true
			out.Message = id + " " + c.Wait.text() + " and reads it when it starts."
			if c.Wait.Reason == core.WaitsLimit && !d.goesOn(id) {
				out.Message += " " + resumeCommand + " starts it."
			}
			return nil
		}
		if c.State != crewWorking || isFile(d.halt(short, task)) {
			out.State = steerStarting
			var err error
			if from == fromFirstmate && c.State == crewStuck {
				err = files.set(d.helped(short, task), []byte(c.claim()))
			}
			if err == nil {
				err = files.startAgain(d, short, task)
			}
			if err != nil {
				d.dropWords(short, task, m.ID)
				return errors.Join(err, files.putBack())
			}
		}
		return nil
	})
	if err != nil {
		return fail(err)
	}
	if out.State == steerStarting {
		line, err := startCrewmate(cmd, d, short, task)
		if err != nil {
			// Nothing will read them: take them back, so that they are not
			// said twice.
			return fail(errors.Join(
				fmt.Errorf("%s was not told: its process did not start: %w", id, err),
				d.locked(short, task, func() error {
					d.dropWords(short, task, m.ID)
					d.takeWake(short, task)
					return files.putBack()
				})))
		}
		out.Message = id + " goes on with it: " + line
		if limit := d.limitLine(id); limit != "" {
			out.State, out.Message = steerWaiting, limit+" It reads the words then."
		}
		return out, nil
	}
	if queued {
		return out, nil
	}
	for deadline := time.Now().Add(steerWait); time.Now().Before(deadline); {
		if !isFile(d.wordsFile(short, task, m.ID)) {
			out.State, out.Message = steerRead, id+" read it."
			return out, nil
		}
		select {
		case <-ctx.Done():
			return out, nil // the words are there
		case <-time.After(stopPoll / 2):
		}
	}
	return out, nil
}

// stopCrewmate ends the turn of the Crewmate id and keeps its Task.
func stopCrewmate(cmd *cobra.Command, id, by string) (steerJSON, error) {
	ctx := cmd.Context()
	fail := func(err error) (steerJSON, error) { return steerJSON{}, err }
	s, d, short, task, err := openCrew(cmd, id)
	if err != nil {
		return fail(err)
	}
	out := steerJSON{ID: id, State: crewStopped, Message: id + " is stopped; its session and its worktree stay. " + steerCommand(short, task) + " starts it again."}
	req := crewStop{By: by, At: time.Now().UTC()}
	working, claim := false, ""
	err = d.locked(short, task, func() error {
		c, err := lookUp(ctx, s, d, id)
		if err == nil {
			claim = c.claim()
		}
		switch {
		case err != nil:
			return err
		case c.State == crewStopped:
			return fmt.Errorf("%s is stopped already; %s starts it again", id, startCommand(id, *c.StoppedBy))
		case d.isMerging(short, task):
			return fmt.Errorf("the stop came too late: %s has finished and its work is being merged", id)
		case c.State == crewQueued && c.isQuestion() && c.Wait.Reason == core.WaitsLimit:
			// Its process may have ended: nothing else takes it out.
			working = true
			d.takeWake(short, task)
			return errors.Join(writeJSON(d.halt(short, task), req), d.leaveLimit(func(e string) bool { return e == id }))
		case c.State == crewQueued && claim == "":
			return fmt.Errorf("%s has not begun: it %s and has no Claim; bfc run stop %s takes its plan from the runner", id, c.Wait.text(), short)
		case c.State == crewWorking || c.State == crewQueued && c.isQuestion():
			working = true
			d.takeWake(short, task) // of words before this stop, which wins
			return writeJSON(d.halt(short, task), req)
		case c.State == crewInterrupted || c.State == crewQueued:
			req.Claim = claim
			d.takeWake(short, task)
			return errors.Join(writeJSON(d.mark(short, task), req), d.leaveLimit(func(e string) bool { return e == id }))
		}
		return fmt.Errorf("%s is %s, so there is no turn to stop", id, c.State)
	})
	if err != nil || !working {
		return out, err
	}
	process := d
	if short == questionDir {
		process = d.questionRun(task)
	}
	for deadline := time.Now().Add(stopWait); isFile(d.halt(short, task)); {
		if _, alive, err := process.readLock(staleAfter); err == nil && !alive {
			if _, _, err := d.settleHalt(short, task, claim); err != nil {
				return fail(err)
			}
			break
		}
		if time.Now().After(deadline) {
			return fail(fmt.Errorf("bfc has not ended the turn of %s yet; bfc crew log %s has its session", id, id))
		}
		select {
		case <-ctx.Done():
			return fail(ctx.Err())
		case <-time.After(stopPoll / 2):
		}
	}
	c, err := lookUp(ctx, s, d, id)
	if err != nil {
		return fail(err)
	}
	if c.atLimit() {
		out.Message = id + " reached its cost limit as it was stopped; its session and its worktree stay. " + allowCommand(id) + " allows more and starts it again."
	}
	if c.State != crewStopped {
		return fail(fmt.Errorf("the stop came too late: %s ended its turn by itself or got new words, and is %s", id, c.State))
	}
	return out, nil
}
