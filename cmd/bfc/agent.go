package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
)

// This file is the one place that knows which harnesses mark bfc as run by
// an agent and which commands are the Gates (ADR 0011). core only gets a
// plain "inside an agent" flag. The check guards against mistakes, not
// against an agent that unsets the variable.

// agentEnv is the variable Claude Code sets for the commands it runs.
const agentEnv = "CLAUDECODE"

// claudeCode is the agent field of what bfc writes inside Claude Code.
const claudeCode = "claude-code"

// harnesses are the variables that tell bfc an agent, not a person, runs
// it, each with the harness it names. A new harness adds its variable here.
var harnesses = []struct{ env, name string }{
	{agentEnv, claudeCode},
}

// gateCommands are the commands that are for people and refuse to run
// inside an agent: the Gates, and acknowledge (ADR 0011, ADR 0013 section
// 7).
var gateCommands = append(slices.Clone(core.Gates), "acknowledge")

// insideAgent returns the harness bfc runs in, or "" when a person runs it.
func insideAgent(cmd *cobra.Command) string {
	for _, h := range harnesses {
		if v, _ := lookupEnv(cmd, h.env); v != "" {
			return h.name
		}
	}
	return ""
}

// checkPerson refuses a Gate inside an agent.
func checkPerson(cmd *cobra.Command) error {
	return core.CheckPerson(insideAgent(cmd) != "")
}

// guardGates makes each Gate among the subcommands of root refuse to run
// inside an agent, before it does anything, unless the agent quotes the
// developer's words that ask for it (ADR 0049); acknowledge always refuses.
// The check is the Gate's own PreRunE, so a PersistentPreRunE added later
// cannot replace it.
func guardGates(root *cobra.Command) {
	for _, c := range root.Commands() {
		if !slices.Contains(gateCommands, c.Name()) {
			continue
		}
		next := c.PreRunE
		check := checkWords
		if _, ok := gateEvents[c.Name()]; ok {
			addWordsFlags(c)
		} else {
			check = func(cmd *cobra.Command, _ []string) error { return checkPerson(cmd) }
		}
		c.PreRunE = func(cmd *cobra.Command, args []string) error {
			if err := check(cmd, args); err != nil {
				return fmt.Errorf("bfc %s: %w", cmd.Name(), err)
			}
			if next != nil {
				return next(cmd, args)
			}
			return nil
		}
	}
}

// lookupEnv returns the variable as the command sees it: from the variables
// of its place (the last one wins), otherwise from the process.
func lookupEnv(cmd *cobra.Command, name string) (string, bool) {
	env := extraEnv(cmd)
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], name+"="); ok {
			return v, true
		}
	}
	return os.LookupEnv(name)
}

// runEnv is the variable that marks a session that bfc started (ADR 0042).
// The shell gate (bfc hook shell) applies only where it is set, so that a
// developer's own Claude Code session keeps its permission settings.
const runEnv = "BFC_RUN"

// runMark is the runEnv assignment for a session of the plan with the Short
// ID shortID: what the session works on is a Task ("T-2"), or the work of
// bfc that is not one: "review-fix", "pull-request", "check" or "thread".
func runMark(shortID, what string) string { return runEnv + "=" + shortID + "/" + what }

// pullRequestWork is the work of the session that opens the pull request.
const pullRequestWork = "pull-request"
