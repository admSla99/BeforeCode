package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
)

func newAnswerCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "answer <question-ULID> [--json]",
		Short: "Have Claude Code answer an open Question to ai",
		Long: `Answer an open Question to ai with a thread turn of Claude Code, the same
turn the TUI starts from the Discussion (ADR 0022): Claude Code runs headless
in this clone, follows bfc prime thread <ULID> and writes its reply with
bfc reply. bfc answer waits for the turn to end and prints the ULID of the
reply, or with --json the reply as bfc ask --json prints a Message. The
agent's text streams to stderr meanwhile, so stdout stays JSON.

It refuses a ULID that is not an open Question addressed to ai, and fails
when the turn ends without a reply or Claude Code cannot be started. Like
bfc reply, the reply is written locally; the next sync shares it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := ulid.ParseStrict(args[0])
			if err != nil {
				return fmt.Errorf("%q is not the ULID of a Message", args[0])
			}
			v, err := checkAnswerable(cmd, id)
			if err != nil {
				return err
			}
			_, events, err := startThreadTurn(cmd.Context(), cmd, id)
			if err != nil {
				return err
			}
			if err := streamTurn(cmd, events); err != nil {
				return err
			}
			s, err := openPlans(cmd, forReading)
			if err != nil {
				return err
			}
			msgs, err := readMessages(cmd.Context(), s, v.ID)
			if err != nil {
				return err
			}
			reply, ok := core.AnswerOf(msgs, id)
			if !ok {
				return fmt.Errorf("the turn ended without a reply to Question %s; run bfc answer %s again", id, id)
			}
			return printMessage(cmd, v, reply, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the reply as JSON for scripts and clients")
	return cmd
}

// checkAnswerable returns the plan that holds the Message with this ULID
// when it is an open Question addressed to ai on a plan that takes
// Messages, else an error that says why not.
func checkAnswerable(cmd *cobra.Command, id ulid.ULID) (index.Plan, error) {
	ctx := cmd.Context()
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return index.Plan{}, err
	}
	planID, err := findMessage(ctx, s, id)
	if err != nil {
		return index.Plan{}, err
	}
	v, err := loadPlan(ctx, s, planID)
	if err != nil {
		return index.Plan{}, err
	}
	msgs, err := readMessages(ctx, s, planID)
	if err != nil {
		return index.Plan{}, err
	}
	i := slices.IndexFunc(msgs, func(m core.Message) bool { return m.ID == id })
	switch {
	case i < 0:
		return index.Plan{}, fmt.Errorf("no Message %s in plan %s", id, v.ShortID)
	case !msgs[i].IsQuestion():
		return index.Plan{}, fmt.Errorf("the Message %s is not a Question; only a Question to ai is answered by bfc answer", id)
	case !slices.Contains(msgs[i].To, core.AI):
		return index.Plan{}, fmt.Errorf("the Question %s is not addressed to ai; its addressees answer it with bfc reply", id)
	}
	if a, ok := core.AnswerOf(msgs, id); ok {
		return index.Plan{}, fmt.Errorf("the Question %s is already answered by %s", id, a.ID)
	}
	if err := core.CheckWritable(v.Status); err != nil {
		return index.Plan{}, err
	}
	return v, nil
}

// streamTurn writes the agent's text and tool calls to stderr until the
// turn ends, and returns the first line of its error.
func streamTurn(cmd *cobra.Command, events <-chan agent.Event) error {
	w := cmd.ErrOrStderr()
	var failed error
	for e := range events {
		switch e.Kind {
		case agent.Text:
			_, _ = fmt.Fprintln(w, e.Text)
		case agent.ToolUse:
			_, _ = fmt.Fprintln(w, "> "+toolCommand(e))
		case agent.Error:
			if failed == nil {
				failed = errors.New("the Claude Code turn failed: " + firstLine(e.Text))
			}
		}
	}
	return failed
}
