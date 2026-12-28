package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/config"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the cost limit of a Crewmate (issue #326, ADR 0060). Claude Code
// counts what one process costs, so bfc adds up the turns of all of them in
//
//	T-<n>.cost.json  what the Crewmate cost, and what the developer allowed on
//	                 top of the limit; it outlives the Claim
//
// and gives each process only what is left.

// byLimit is who stopped a Crewmate that used up its limit.
const byLimit = "limit"

// crewCost is what cost.json has, in dollars.
type crewCost struct {
	Spent   float64 `json:"spent"`
	Allowed float64 `json:"allowed,omitempty"`
}

func (d runDir) costFile(short, task string) string { return d.taskFile(short, task, ".cost.json") }

// readCost returns what the Crewmate cost so far, zero before its first turn.
func (d runDir) readCost(short, task string) (c crewCost, err error) {
	var data []byte
	err = whileInUse(func() (err error) {
		data, err = os.ReadFile(d.costFile(short, task))
		return err
	})
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &c)
	}
	if err != nil {
		return c, fmt.Errorf("what %s cost cannot be read from %s: %w", crewName(short, task), d.costFile(short, task), err)
	}
	return c, nil
}

// addCost adds what a turn of the Crewmate cost.
func (d runDir) addCost(short, task string, usd float64) error {
	return d.locked(short, task, func() error {
		c, err := d.readCost(short, task)
		if err != nil {
			return err
		}
		c.Spent += usd
		return writeJSON(d.costFile(short, task), c)
	})
}

// crewBudget is what a Crewmate may cost and what it did, in dollars.
type crewBudget struct {
	crewCost
	// Max is the setting crewmate.max_cost, 0 without a limit.
	Max float64
}

// limit is all that the Crewmate may cost.
func (b crewBudget) limit() float64 { return b.Max + b.Allowed }

// left is what the next process may cost. It means nothing without a limit.
func (b crewBudget) left() float64 { return max(microDollars(b.limit()-b.Spent), 0) }

// used reports whether no process may start any more.
func (b crewBudget) used() bool { return b.Max > 0 && b.left() == 0 }

// String is the cost as a person reads it.
func (b crewBudget) String() string {
	if b.Max == 0 {
		return dollars(b.Spent)
	}
	return dollars(b.Spent) + " of " + dollars(b.limit())
}

// microDollars rounds away what adding floating-point numbers leaves.
func microDollars(d float64) float64 { return math.Round(d*1e6) / 1e6 }

func dollars(d float64) string {
	if d > 0 && d < 0.01 {
		return fmt.Sprintf("$%.4f", d)
	}
	return fmt.Sprintf("$%.2f", d)
}

// errNoBudget is the cause when bfc cannot tell what a Crewmate may cost. Then
// it starts none: a limit that silently does not hold is worse than one that
// stops the work (ADR 0060).
var errNoBudget = errors.New("bfc cannot tell what a crewmate may cost")

// maxCrewCost returns the developer's limit for each Crewmate, 0 without one.
func maxCrewCost(ctx context.Context, s *store.Store) (float64, error) {
	personal, err := personalRoles(ctx, s)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errNoBudget, err)
	}
	return personal[config.CrewmateRole].MaxCostUSD(), nil
}

// budgetOf returns the budget of a Crewmate as it is now.
func budgetOf(ctx context.Context, s *store.Store, d runDir, short, task string) (crewBudget, error) {
	limit, err := maxCrewCost(ctx, s)
	if err != nil {
		return crewBudget{}, err
	}
	c, err := d.readCost(short, task)
	if err != nil {
		return crewBudget{}, fmt.Errorf("%w: %w", errNoBudget, err)
	}
	return crewBudget{crewCost: c, Max: limit}, nil
}

// crewCostJSON is the cost of a Crewmate in bfc crew status, in dollars.
type crewCostJSON struct {
	Spent float64 `json:"spent"`
	// Limit is all that it may cost, with what the developer allowed on top;
	// null without a limit.
	Limit *float64 `json:"limit"`
	// Allow is what bfc crew allow adds without an amount, null without a limit.
	Allow *float64 `json:"allow"`
}

func (b crewBudget) json() crewCostJSON {
	out := crewCostJSON{Spent: microDollars(b.Spent)}
	if b.Max > 0 {
		limit := microDollars(b.limit())
		out.Limit, out.Allow = &limit, &b.Max
	}
	return out
}

// text is the cost as bfc crew status prints it, "" before the first turn.
func (c crewCostJSON) text() string {
	switch {
	case c.Limit != nil:
		return dollars(c.Spent) + " of " + dollars(*c.Limit)
	case c.Spent > 0:
		return dollars(c.Spent)
	}
	return ""
}

// budgetPrompt goes into the prompt of a session with a limit. Claude Code
// shows the session its budget, and near its end a crewmate stopped itself as
// stuck: then it waits for the First mate, which cannot allow more.
const budgetPrompt = "This session has a cost limit. That is no reason to stop, to do less or to report `stuck`: work on as if there were none, also when little is left. At the limit bfc itself stops you, keeps this session, the worktree and every change, and asks the developer for more; then you go on here."

// allowCommand is the command that lets a Crewmate at its limit go on.
func allowCommand(id string) string { return "bfc crew allow " + id }

// startCommand is what starts the Crewmate id again that by stopped.
func startCommand(id, by string) string {
	if by == byLimit {
		return allowCommand(id)
	}
	return "bfc crew steer " + id
}

// stopAtLimit stops the Crewmate with everything it has, as bfc crew stop does,
// and writes the report that says why. Words that it did not read stay unread:
// they do not start it again.
func (d runDir) stopAtLimit(short, task, claim string, b crewBudget) error {
	return d.stopWith(short, task, crewReport{Kind: reportLimit, By: byBfc, Claim: claim, Text: "It reached its cost limit: " + b.String() + ".\n\n" +
		"Its session, its worktree and every change stay. " + allowCommand(crewName(short, task)) + " allows more and starts it again, and only the developer may."},
		crewStop{By: byLimit, Claim: claim, Cost: b.String()})
}

// stopWith makes the Crewmate stopped with a report that bfc writes.
func (d runDir) stopWith(short, task string, rep crewReport, st crewStop) error {
	return d.locked(short, task, func() error {
		if _, err := d.addReport(short, task, rep); err != nil {
			return err
		}
		_ = os.Remove(d.halt(short, task))
		d.takeWake(short, task)
		st.At = time.Now().UTC()
		return writeJSON(d.mark(short, task), st)
	})
}

func newCrewAllowCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "allow <Short ID>/T-<n> | <crew-ID> [<dollars>]",
		Short: "Allow a crewmate at its cost limit more, and start it again",
		Long: `Allows a crewmate that used up its cost limit more, and starts it again in its
session: the amount, or without one the limit once more. The limit is
crewmate.max_cost of bfc config; bfc adds up all sessions of one crewmate.

It is for people and refuses to run inside an agent.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !byPerson(cmd) {
				return errors.New("bfc crew allow is for people and refuses to run inside an agent; the developer runs it")
			}
			more := 0.0
			if len(args) == 2 {
				cents, err := config.ParseDollars(args[1])
				if err != nil {
					return fmt.Errorf("the amount %w", err)
				}
				more = float64(cents) / 100
			}
			out, err := allowMore(cmd, args[0], more)
			if err != nil {
				return err
			}
			return printSteer(cmd, out, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON for scripts and agents")
	return cmd
}

// allowMore lets the Crewmate id cost more dollars than it did, 0 for the limit
// once more, and starts it again.
func allowMore(cmd *cobra.Command, id string, more float64) (steerJSON, error) {
	ctx := cmd.Context()
	s, d, short, task, err := openCrew(cmd, id)
	if err != nil {
		return steerJSON{}, err
	}
	starts := false
	files := fileChanges{}
	err = d.locked(short, task, func() error {
		c, err := lookUp(ctx, s, d, id)
		if err != nil {
			return err
		}
		if c.State != crewBlocked {
			if err := c.refuseTurn(ctx); err != nil {
				return err
			}
		}
		b, err := budgetOf(ctx, s, d, short, task)
		switch {
		case err != nil:
			return err
		case b.Max == 0:
			return fmt.Errorf("there is no cost limit now, so %s needs no permission; %s starts it again", id, steerCommand(short, task))
		case !b.used() && !c.atLimit():
			return fmt.Errorf("%s is not at its cost limit: it cost %s", id, b)
		}
		if more == 0 {
			more = b.Max
		}
		// The last request went over the limit: what is allowed counts from what
		// the Crewmate cost, so that it can always go on.
		b.Allowed = microDollars(max(b.limit(), b.Spent) + more - b.Max)
		data, err := json.Marshal(b.crewCost)
		if err == nil {
			err = files.set(d.costFile(short, task), data)
		}
		if starts = c.State != crewWorking && c.State != crewBlocked; err == nil && starts {
			err = files.startAgain(d, short, task)
		}
		if err != nil {
			return errors.Join(err, files.putBack())
		}
		return nil
	})
	if err != nil {
		return steerJSON{}, err
	}
	out := steerJSON{ID: id, State: steerWaiting, Message: id + " may cost " + dollars(more) + " more."}
	if !starts {
		return out, nil
	}
	line, err := startCrewmate(cmd, d, short, task)
	if err != nil {
		return steerJSON{}, errors.Join(
			fmt.Errorf("%s was allowed nothing: its process did not start: %w", id, err),
			d.locked(short, task, func() error {
				d.takeWake(short, task)
				return files.putBack()
			}))
	}
	out.State = steerStarting
	out.Message += " It goes on: " + line
	return out, nil
}
