package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
)

func newCheckRunCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "run <id> [--json]",
		Short: "Run the plan check of each pull request of a plan that needs one",
		Long: `Run the plan check of each pull request of the plan that needs one: an open
or merged pull request, read through gh, with no check of the current
plan.md and of its head (plan bfc-0q9e). Each check is a new headless
Claude Code turn with only the tools of a plan check, the same as v in the
TUI (ADR 0023); it stores its result with bfc check record and sends it
with bfc push. The checks run one after another, and bfc check run waits
for each: the tools it uses go to stderr, then for each pull request its
number, the last line of the answer and the log of the turn.

It runs whatever check.run says, and inside an agent too: it is not a
Gate. With nothing to check it says so and succeeds. When a check fails,
it goes on with the next pull request and fails at the end, naming each
failed one. With --json it prints a list with one object per checked pull
request: {"pr", "log", "result", "error"}.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runChecks(cmd, args[0], asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the checks as JSON")
	return cmd
}

// checkRunJSON is the --json shape of one check of bfc check run.
type checkRunJSON struct {
	PR     int    `json:"pr"`
	Log    string `json:"log"`
	Result string `json:"result"`
	Error  string `json:"error"`
}

// runChecks runs a plan check turn for each pull request of the plan query
// that needs one, to its end, and reports each.
func runChecks(cmd *cobra.Command, query string, asJSON bool) error {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, query)
	if err != nil {
		return err
	}
	prs, err := pendingChecks(ctx, extraEnv(cmd), s, v)
	if err != nil {
		return err
	}
	out, w := cmd.OutOrStdout(), cmd.ErrOrStderr()
	if len(prs) == 0 && !asJSON {
		_, err := fmt.Fprintf(out, "no pull request of %s needs a plan check\n", v.ShortID)
		return err
	}
	checks := []checkRunJSON{}
	var failed []string
	for _, pr := range prs {
		turn, err := newCheckTurn(ctx, extraEnv(cmd), s, v, pr)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(w, "Checking pull request #%d with Claude Code; its output goes to %s\n", pr, turn.Log)
		result, err := turn.run(ctx, func(e agent.Event) {
			if e.Kind == agent.ToolUse {
				_, _ = fmt.Fprintln(w, "  "+e.Tool)
			}
		})
		c := checkRunJSON{PR: pr, Log: turn.Log, Result: result}
		if err != nil {
			c.Error = err.Error()
			failed = append(failed, fmt.Sprintf("  pull request #%d, log %s", pr, turn.Log))
		}
		checks = append(checks, c)
		if !asJSON {
			if err := writeCheckRun(cmd, c); err != nil {
				return err
			}
		}
	}
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(checks); err != nil {
			return err
		}
	}
	if len(failed) > 0 {
		return errors.New("the plan check failed for:\n" + strings.Join(failed, "\n"))
	}
	return nil
}

// writeCheckRun prints one check of bfc check run: the pull request, the
// last line of the answer or the error, and the log.
func writeCheckRun(cmd *cobra.Command, c checkRunJSON) error {
	line := lastLine(c.Result)
	if c.Error != "" {
		line = "the plan check failed: " + firstLine(c.Error)
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "pull request #%d: %s\n  log: %s\n", c.PR, line, c.Log)
	return err
}
