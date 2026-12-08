package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

func newDoneCmd() *cobra.Command {
	var note, skipReason string
	var yes bool
	cmd := &cobra.Command{
		Use:   "done <id> [-m <note> | --skip-check <reason>] [--yes]",
		Short: "Mark an in-progress plan done, for good",
		Long: `Mark an in-progress plan done (ADR 0013): the work is finished. Done is
final like closed: the plan can no longer be edited, claimed or reviewed,
and bfc list hides it unless asked with --state done or --all. The note, if
given, is stored as a Message of the plan.

bfc done warns, without refusing, when a Task is not completed or a plan
check of a pull request has Findings that nobody acknowledged, and on a
terminal it asks before it writes (--yes does not ask). It is a Gate: a
person runs it, not an agent.

With check.required: true in .beforecode/config.yaml (ADR 0023) it refuses
a plan whose open or merged pull requests, read through gh, have no passing
plan check: a newest check of the current plan.md and of the pull
request's head, with no Findings or cannot-verify criteria that nobody
acknowledged. --skip-check marks the plan done without one: the reason is
stored as the plan's Message and bfc show says the check was skipped.

bfc done does not read whether the pull requests are merged. When every
counted pull request of a plan is merged, the plan detail of the TUI offers
done for them (d, then enter), and under done.on_merge: auto bfc sync and
the TUI's background sync take it on their own; that done names the merged
pull requests, and bfc show says the plan was finished because they were
merged (ADR 0026).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			skip := cmd.Flags().Changed("skip-check")
			switch {
			case skip && cmd.Flags().Changed("message"):
				return errors.New("--skip-check takes the reason as its note; leave out -m")
			case skip && strings.TrimSpace(skipReason) == "":
				return errors.New("--skip-check needs a reason")
			}
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			v, err := resolvePlan(cmd.Context(), s, args[0])
			if err != nil {
				return err
			}
			// A plan that cannot be done gets the refusal, not the warnings.
			var warnings []string
			if core.CheckDone(v.Status) == nil {
				if warnings, err = doneWarnings(cmd.Context(), s, v); err != nil {
					return err
				}
				if !skip {
					if err := requireCheck(cmd, s, v, !yes && stdinIsTerminal(cmd)); err != nil {
						return err
					}
				}
			}
			w := cmd.ErrOrStderr()
			for _, warning := range warnings {
				_, _ = fmt.Fprintln(w, "warning: "+warning)
			}
			if !yes && stdinIsTerminal(cmd) {
				ok, err := confirm(cmd, fmt.Sprintf("Mark %s done? Done is final. [y/N] ", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					return errors.New("not marked done")
				}
			}
			if skip {
				return runDone(cmd, args[0], skipReason, true)
			}
			return runReview(cmd, args[0], core.Done, note)
		},
	}
	cmd.Flags().StringVarP(&note, "message", "m", "", "a note, stored as a Message of the plan")
	cmd.Flags().StringVar(&skipReason, "skip-check", "", "mark it done without a passing plan check, for this reason")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask before marking it done")
	return cmd
}

// doneWarnings says what is unfinished in the plan v: Tasks that are not
// completed and Findings of the newest checks that wait.
func doneWarnings(ctx context.Context, s *store.Store, v index.Plan) ([]string, error) {
	var out []string
	for _, t := range core.TaskViews(v.Status, v.Plan) {
		if t.State != core.TaskCompleted {
			out = append(out, fmt.Sprintf("%s is %s, not completed", t.ID, t.State))
		}
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return nil, err
	}
	checks, err := planChecks(ctx, s, v.ID, msgs)
	if err != nil {
		return nil, err
	}
	for _, p := range checks {
		n := 0
		for _, f := range p.Findings {
			if !f.Acknowledged {
				n++
			}
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("pull request #%d has %d Findings that nobody acknowledged", p.Check.PR, n))
		}
	}
	return out, nil
}

// stdinIsTerminal reports whether the command reads from a terminal.
func stdinIsTerminal(cmd *cobra.Command) bool {
	if placeOf(cmd).terminal {
		return true
	}
	in, ok := cmd.InOrStdin().(*os.File)
	return ok && term.IsTerminal(in.Fd())
}

// confirm asks a yes-or-no question on the terminal.
func confirm(cmd *cobra.Command, question string) (bool, error) {
	_, _ = fmt.Fprint(cmd.ErrOrStderr(), question)
	answer, err := readLine(cmd.InOrStdin())
	if err != nil && answer == "" {
		return false, err
	}
	a := strings.ToLower(strings.TrimSpace(answer))
	return a == "y" || a == "yes", nil
}

// skipHint says how to mark a plan done without a passing plan check.
const skipHint = `bfc done --skip-check "<reason>" marks it done without one`

// requireCheck refuses, under check.required, a plan whose pull requests
// have no passing plan check (ADR 0023). Without the requirement it does
// nothing, and does not start gh. With check.run: auto and ask set (a
// person on a terminal), it first offers to run each missing check.
func requireCheck(cmd *cobra.Command, s *store.Store, v index.Plan, ask bool) error {
	cfg, _, err := readConfig(s)
	if err != nil || !cfg.CheckRequired {
		return err
	}
	problems, err := checkProblems(cmd.Context(), extraEnv(cmd), s, v)
	if err == nil && ask && cfg.AutoCheck() {
		var ran bool
		if ran, err = offerChecks(cmd, s, v, problems); err == nil && ran {
			problems, err = checkProblems(cmd.Context(), extraEnv(cmd), s, v)
		}
	}
	if err != nil {
		return fmt.Errorf("bfc done needs a passing plan check (check.required), but %w\n%s", err, skipHint)
	}
	return checkRefusal(v, problems)
}

// checkRefusal is the refusal of done for problems under a required plan
// check, nil when there are none.
func checkRefusal(v index.Plan, problems []core.RequirementProblem) error {
	if len(problems) == 0 {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s needs a passing plan check before it is done (check.required):\n", v.ShortID)
	for _, p := range problems {
		fmt.Fprintf(&b, "  %s\n", p.Text)
	}
	b.WriteString("Ask Claude Code to check the pull request against the plan, or bfc acknowledge the check; " + skipHint)
	return errors.New(b.String())
}

// checkProblems reads the pull requests of v through gh and says what keeps
// v from done under a required plan check. env holds the variables of the
// command's place.
func checkProblems(ctx context.Context, env []string, s *store.Store, v index.Plan) ([]core.RequirementProblem, error) {
	_, problems, err := planGhState(ctx, env, s, v)
	return problems, err
}

// planGhState reads the pull requests of v through gh, and says what keeps
// v from done under a required plan check.
func planGhState(ctx context.Context, env []string, s *store.Store, v index.Plan) ([]core.PullRequest, []core.RequirementProblem, error) {
	prs, err := readPlanPullRequests(ctx, env, s, v)
	if err != nil {
		return nil, nil, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return nil, nil, err
	}
	checks, err := planChecks(ctx, s, v.ID, msgs)
	if err != nil {
		return nil, nil, err
	}
	return prs, core.CheckRequirement(prs, checks), nil
}

// readPlanPullRequests reads the pull requests of v through gh, found
// with gh from env.
func readPlanPullRequests(ctx context.Context, env []string, s *store.Store, v index.Plan) ([]core.PullRequest, error) {
	g, err := ghFromEnv(env, s)
	if err != nil {
		return nil, err
	}
	views, err := loadPlans(ctx, s)
	if err != nil {
		return nil, err
	}
	_, plans := planHandles(views)
	return planPullRequests(ctx, g, s, v, plans)
}

// runDone marks the plan done like runReview, with skipCheck written on
// the done Event.
func runDone(cmd *cobra.Command, query, reason string, skipCheck bool) error {
	s, err := openPlans(cmd, forWriting)
	if err != nil {
		return err
	}
	after, err := writeDone(cmd.Context(), s, query, reason, skipCheck, nil)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s  %s (%s)\n", after.ShortID, after.Status.State, reviewActions[core.Done].detail(after.Status))
	return err
}

// offerChecks asks, for each pull request that a new plan check would let
// through, whether to run that check now, and runs it with Claude Code. ran
// is set when a check ran, so that the requirement is evaluated again.
func offerChecks(cmd *cobra.Command, s *store.Store, v index.Plan, problems []core.RequirementProblem) (ran bool, err error) {
	w := cmd.ErrOrStderr()
	asked := map[int]bool{}
	for _, p := range problems {
		if !p.NeedsCheck || asked[p.PR] {
			continue
		}
		asked[p.PR] = true
		_, _ = fmt.Fprintln(w, p.Text)
		ok, err := confirm(cmd, fmt.Sprintf("Run the plan check of pull request #%d now with Claude Code? [y/N] ", p.PR))
		if err != nil || !ok {
			continue
		}
		turn, err := newCheckTurn(cmd.Context(), extraEnv(cmd), s, v, p.PR)
		if err != nil {
			return ran, err
		}
		_, _ = fmt.Fprintf(w, "Checking pull request #%d with Claude Code; its output goes to %s\n", p.PR, turn.Log)
		result, err := turn.run(cmd.Context(), func(e agent.Event) {
			if e.Kind == agent.ToolUse {
				_, _ = fmt.Fprintln(w, "  "+e.Tool)
			}
		})
		ran = true
		if err != nil {
			_, _ = fmt.Fprintf(w, "The plan check of pull request #%d failed: %s\n", p.PR, firstLine(err.Error()))
			continue
		}
		_, _ = fmt.Fprintln(w, lastLine(result))
	}
	return ran, nil
}

// readLine reads one line from r a byte at a time, so that a later
// question still finds its own answer in r.
func readLine(r io.Reader) (string, error) {
	var b strings.Builder
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				return b.String(), nil
			}
			b.WriteByte(buf[0])
		}
		if err != nil {
			return b.String(), err
		}
	}
}

// lastLine is the last line of s that is not empty.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
