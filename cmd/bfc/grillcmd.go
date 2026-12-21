package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// This file is bfc grill (#263, ADR 0044 decision 4): one round of the
// Grill outside the TUI. It runs the turns of the Grill screen through the
// same adapter (tuiGrill.Turn, so the same prompts, preset and kept
// session) and takes the next step from the same rule (NextTurn).

func newGrillCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "grill <id> [--json]",
		Short: "Run the next Grill round of a draft plan, or write plan.md once the Grill is done",
		Long: `Runs the next Grill round of a draft plan (ADR 0017, ADR 0044) as the
Grill screen of the TUI does: one headless Claude Code turn that records the
round's Questions with bfc ask, resuming the session kept in
.git/beforecode/grill/. The answers are recorded by whoever the author uses to
answer, such as bfc reply, the TUI or the Desktop app.

When every Question of the last round is answered or skipped, it asks the next
round with those answers. When the last of the 3 rounds is answered, or a round
asks nothing because nothing is left to ask, it runs the write-plan turn
instead (ADR 0028) and says that plan.md was saved; it never asks a fourth round.

It refuses a plan that is not a draft and a plan with an open Grill Question,
which it names.

--json prints what happened: the action ("ask" or "write-plan"), the round, the
Questions that were recorded with their options, and whether plan.md was saved.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGrill(cmd, args[0], asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the Questions that were recorded as JSON for scripts and agents")
	return cmd
}

// grillResult is what bfc grill reports.
type grillResult struct {
	Plan   string `json:"plan"`
	Action string `json:"action"` // "ask" or "write-plan"
	// Round is the round that was asked, 0 for the write-plan turn.
	Round     int                 `json:"round"`
	Questions []grillQuestionJSON `json:"questions"`
	PlanSaved bool                `json:"plan_saved"`
}

type grillQuestionJSON struct {
	ID          string   `json:"id"`
	Round       int      `json:"round"`
	Text        string   `json:"text"`
	Options     []string `json:"options,omitempty"`
	Recommended string   `json:"recommended,omitempty"`
}

func runGrill(cmd *cobra.Command, query string, asJSON bool) error {
	ctx := cmd.Context()
	g := &tuiGrill{cmd: cmd}
	snap, err := g.Snapshot(ctx, query)
	if err != nil {
		return err
	}
	if snap.State != core.StateDraft {
		return fmt.Errorf("%s is %s: the Grill runs on a draft plan", snap.ShortID, snap.State)
	}
	if open := snap.OpenQuestions(); len(open) > 0 {
		return openQuestionsError(snap.ShortID, open)
	}
	progress := cmd.ErrOrStderr()
	say := func(tool string) { _, _ = fmt.Fprintf(progress, "› %s\n", tool) }

	turn, _ := snap.NextTurn() // none is open, so there is a next turn
	res := grillResult{Plan: snap.ShortID, Action: "ask", Round: turn.Round, Questions: []grillQuestionJSON{}}
	if turn.Kind == tui.TurnAsk {
		if _, err := driveGrillTurn(ctx, g, snap.ShortID, turn, say); err != nil {
			return err
		}
		after, err := g.Snapshot(ctx, snap.ShortID)
		if err != nil {
			return err
		}
		res.Questions = recordedQuestions(snap, after)
		if len(res.Questions) == 0 {
			_, _ = fmt.Fprintf(progress, "Round %d asked nothing; writing plan.md.\n", turn.Round)
			// Nothing is left to ask (#92): finishing the Grill is the
			// next step, and the author already agreed to it by answering.
			turn = tui.GrillTurn{Kind: tui.TurnWritePlan, Force: after.PlanWritten}
		}
	}
	if turn.Kind == tui.TurnWritePlan {
		res.Action, res.Round = "write-plan", 0
		if res.PlanSaved, err = driveGrillTurn(ctx, g, snap.ShortID, turn, say); err != nil {
			return err
		}
		if !res.PlanSaved {
			return errors.New("the write-plan turn ended without saving plan.md")
		}
	}
	if asJSON {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	}
	printGrillResult(cmd.OutOrStdout(), snap.Author, res)
	return nil
}

// driveGrillTurn runs one turn to its end, handing the commands the agent
// runs to say, and reports whether it stored plan.md.
func driveGrillTurn(ctx context.Context, g *tuiGrill, short string, turn tui.GrillTurn, say func(string)) (planSaved bool, err error) {
	events, err := g.Turn(ctx, short, turn)
	if err != nil {
		return false, err
	}
	var failed error
	for ev := range events {
		switch {
		case ev.Err != nil:
			if failed == nil {
				failed = ev.Err
			}
		case ev.PlanSaved:
			planSaved = true
		case ev.Tool != "":
			say(ev.Tool)
		}
	}
	if failed == nil {
		failed = ctx.Err()
	}
	return planSaved, failed
}

// recordedQuestions returns the Questions of after that before did not have.
func recordedQuestions(before, after tui.GrillSnapshot) []grillQuestionJSON {
	known := map[string]bool{}
	for _, q := range before.Questions {
		known[q.ID] = true
	}
	out := []grillQuestionJSON{}
	for _, q := range after.Questions {
		if !known[q.ID] {
			out = append(out, grillQuestionJSON{ID: q.ID, Round: q.Round, Text: q.Text, Options: q.Options, Recommended: q.Recommended})
		}
	}
	return out
}

// openQuestionsError says which Questions keep the next round from being
// asked.
func openQuestionsError(short string, open []tui.GrillQuestion) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s has %d open Grill %s: the author answers or skips them first (bfc reply <id>)", short, len(open), plural(len(open), "Question"))
	for _, q := range open {
		fmt.Fprintf(&b, "\n  %s  %s", q.ID, firstLine(q.Text))
	}
	return errors.New(b.String())
}

func printGrillResult(w io.Writer, author string, res grillResult) {
	if res.Action == "write-plan" {
		_, _ = fmt.Fprintf(w, "plan.md of %s was saved.\n", res.Plan)
		return
	}
	_, _ = fmt.Fprintf(w, "Round %d of %d: %d %s recorded for %s.\n", res.Round, core.MaxGrillRounds, len(res.Questions), plural(len(res.Questions), "Question"), orDash(author))
	for _, q := range res.Questions {
		_, _ = fmt.Fprintf(w, "  %s  %s\n", q.ID, firstLine(q.Text))
		for _, o := range q.Options {
			mark := ""
			if o == q.Recommended {
				mark = " (recommended)"
			}
			_, _ = fmt.Fprintf(w, "      - %s%s\n", o, mark)
		}
	}
}
