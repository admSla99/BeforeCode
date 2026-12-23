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

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// tuiGrill is the Grill adapter of the TUI (ADR 0012): it reads the Grill
// from the Plans ref, runs Claude Code headless through the agent adapter
// and stores the author's answers with the code of bfc reply --verbatim.
type tuiGrill struct {
	cmd *cobra.Command
}

// Snapshot returns the plan's Grill: the Questions from the AI to the
// author with the author's answers, and every other Message.
func (g *tuiGrill) Snapshot(ctx context.Context, shortID string) (tui.GrillSnapshot, error) {
	s, err := openPlans(g.cmd, forReading)
	if err != nil {
		return tui.GrillSnapshot{}, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return tui.GrillSnapshot{}, err
	}
	msgs, err := readMessages(ctx, s, v.ID)
	if err != nil {
		return tui.GrillSnapshot{}, err
	}
	tpl, err := readTemplate(s.Root(), planTemplate)
	if err != nil {
		return tui.GrillSnapshot{}, err
	}
	snap := tui.GrillSnapshot{
		ShortID: v.ShortID, Title: v.Title, State: v.Status.State,
		Author: v.Status.Author.Name, AuthorEmail: v.Status.Author.Email,
		PlanWritten: v.Plan != nil && !sameText(v.Plan, tpl),
	}
	open := core.OpenQuestions(msgs)
	grill := map[string]bool{} // the Grill's Questions and their replies
	for i, round := range core.GrillRounds(msgs, v.Status.Author.Email) {
		for _, gq := range round {
			m := gq.Question
			id := m.ID.String()
			grill[id] = true
			snap.Questions = append(snap.Questions, tui.GrillQuestion{
				ID: id, Text: m.Body, Open: slices.ContainsFunc(open, func(o core.Message) bool { return o.ID == m.ID }),
				Round: i + 1, Options: m.Options, Recommended: m.Recommended, Answer: gq.Answer.Body, Skipped: gq.Skipped,
			})
		}
	}
	for _, m := range msgs {
		answer := grill[m.ReplyTo] && m.Agent == "" && strings.EqualFold(m.Author.Email, v.Status.Author.Email)
		if grill[m.ID.String()] || answer {
			continue
		}
		who := m.Author.Name
		if who == "" {
			who = m.Author.Email
		}
		if m.Agent != "" {
			who += " (AI)"
		}
		snap.Others = append(snap.Others, tui.GrillMessage{Who: who, Text: m.Body})
	}
	return snap, nil
}

// Answer stores the author's answer like bfc reply --verbatim: the person's
// own words, without the agent.
func (g *tuiGrill) Answer(ctx context.Context, shortID, questionID, text string) error {
	if _, err := ulid.ParseStrict(questionID); err != nil {
		return fmt.Errorf("not the ULID of a Question: %q: %w", questionID, err)
	}
	s, err := openPlans(g.cmd, forWriting)
	if err != nil {
		return err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return err
	}
	_, err = writeMessage(g.cmd, s, v, "reply", core.Message{ReplyTo: questionID, Body: text}, true)
	return err
}

// Skip skips the open Grill Question with the code of bfc reply --skip.
func (g *tuiGrill) Skip(_ context.Context, _, questionID string) error {
	id, err := ulid.ParseStrict(questionID)
	if err != nil {
		return fmt.Errorf("not the ULID of a Question: %q: %w", questionID, err)
	}
	if err := checkPerson(g.cmd); err != nil {
		return err
	}
	s, err := openPlans(g.cmd, forWriting)
	if err != nil {
		return err
	}
	_, _, err = writeSkip(g.cmd, s, id, "")
	return err
}

// Tools a Grill turn may use: read the plan and record its Question. The
// TUI records the answer itself (ADR 0012).
var grillTools = []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc ask:*)"}

// Tools the write-plan turn may use.
var writePlanTools = []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc edit:*)"}

// Turn runs one turn of Claude Code for the Grill of the plan. It resumes
// the session kept in the clone's git directory and keeps the new one; when
// resuming fails before any output, it starts a new session from
// bfc prime grill, which holds the whole Grill so far.
func (g *tuiGrill) Turn(ctx context.Context, shortID string, t tui.GrillTurn) (<-chan tui.GrillEvent, error) {
	s, err := openPlans(g.cmd, forReading)
	if err != nil {
		return nil, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return nil, err
	}
	wd, err := workDir(g.cmd)
	if err != nil {
		return nil, err
	}
	loc, err := store.Locate(ctx, wd, extraEnv(g.cmd)...)
	if err != nil {
		return nil, err
	}
	command, model, err := claudeSettings(s)
	if err != nil {
		return nil, err
	}
	r := grillRun{
		// bfc grill runs inside the First mate's Claude Code session, so
		// CLAUDECODE is dropped as in the plan check (checkTurn).
		agent:    claude.New(claude.Options{Command: command, Env: extraEnv(g.cmd), Unset: []string{agentEnv}}),
		plan:     v,
		turn:     t,
		dir:      loc.Root,
		model:    model,
		sessions: sessionsOf(ctx, s),
		session:  filepath.Join(loc.GitDir, "beforecode", "grill", v.ID.String()+".session"),
		planBlob: func() string {
			// The version of plan.md now; a write-plan turn compares it at the end.
			s, err := openStore(g.cmd)
			if err != nil {
				return ""
			}
			id, _ := s.ObjectID(context.Background(), core.PlanDir(v.ID)+"/plan.md")
			return id
		},
	}
	out := make(chan tui.GrillEvent)
	go r.run(ctx, out)
	return out, nil
}

// grillRun is one Grill turn in progress.
type grillRun struct {
	agent    agent.Agent
	plan     index.Plan
	turn     tui.GrillTurn
	dir      string
	model    string
	session  string // the file that keeps the session id
	sessions sessions
	// planBlob returns the object of plan.md in the Plans ref, "" when
	// there is none.
	planBlob func() string
}

func (r grillRun) run(ctx context.Context, out chan<- tui.GrillEvent) {
	defer close(out)
	send := func(e tui.GrillEvent) bool {
		select {
		case out <- e:
			return true
		case <-ctx.Done():
			return false
		}
	}
	data, _ := os.ReadFile(r.session)
	session := strings.TrimSpace(string(data))
	before := ""
	if r.turn.Kind == tui.TurnWritePlan {
		before = r.planBlob()
	}
	resumeFailed, err := r.attempt(ctx, session, send)
	if resumeFailed {
		_ = os.Remove(r.session)
		_, err = r.attempt(ctx, "", send)
	}
	if r.turn.Kind == tui.TurnWritePlan {
		// The Grill is over only once plan.md was stored, whatever the
		// agent says.
		if after := r.planBlob(); after != "" && after != before {
			_ = os.Remove(r.session)
			if !send(tui.GrillEvent{PlanSaved: true}) {
				return
			}
		}
	}
	if err != nil {
		send(tui.GrillEvent{Err: err})
	}
}

// attempt runs the turn once, resuming session when it is set. It reports
// resumeFailed when resuming failed before any text, so that the caller
// starts a new session.
func (r grillRun) attempt(ctx context.Context, session string, send func(tui.GrillEvent) bool) (resumeFailed bool, err error) {
	what := work{role: roleGrill, plan: r.plan.ShortID}
	task := r.grillTask(session)
	if r.turn.Kind == tui.TurnWritePlan {
		what.role = roleWritePlan
		task = r.writePlanTask(session)
	}
	events, err := r.sessions.start(ctx, r.agent, what, task)
	if err != nil {
		return false, err
	}
	// On an early return the agent's events are drained, so that it never
	// blocks on a send.
	defer func() {
		go func() {
			for range events {
			}
		}()
	}()
	wrote, acted := false, false
	for e := range events {
		switch e.Kind {
		case agent.Text:
			text := e.Text
			if wrote {
				text = "\n\n" + text
			}
			wrote = true
			if !send(tui.GrillEvent{Text: text}) {
				return false, ctx.Err()
			}
		case agent.ToolUse:
			acted = true
			if cmdline := toolCommand(e); cmdline != "" && !send(tui.GrillEvent{Tool: cmdline}) {
				return false, ctx.Err()
			}
		case agent.Result:
			if err := r.keep(e.Session); err != nil {
				return false, err
			}
		case agent.Error:
			// Only a resume that failed before the agent did anything
			// starts a new session; otherwise a Question could be asked
			// twice.
			if session != "" && !wrote && !acted && ctx.Err() == nil {
				return true, nil
			}
			return false, errors.New(firstLine(e.Text))
		}
	}
	return false, nil
}

// keep saves the session id for the next turn.
func (r grillRun) keep(session string) error {
	if session == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(r.session), 0o755); err != nil {
		return err
	}
	return os.WriteFile(r.session, []byte(session+"\n"), 0o600)
}

// prompt is what the agent is told in this turn; resumed says whether it
// continues its session.
func (r grillRun) prompt(resumed bool) string {
	id := r.plan.ShortID
	round := max(r.turn.Round, 1)
	rules := fmt.Sprintf("This turn asks Grill round %d of %d (ADR 0017). ", round, core.MaxGrillRounds) +
		"Ask the whole round in this turn: every Question whose prerequisites are settled; a Question that depends on the answer to another Question of this round waits for the next round. " +
		"Look up facts yourself in the Intent, the code and the docs, and ask the author only for decisions; use no sub-agents. " +
		"Record each Question, in order, with `bfc ask " + id + " --to " + r.plan.Status.Author.Email +
		" --ref intent.md --option \"<likely answer>\" --option \"<another>\" --recommend \"<the option you recommend>\" -m \"<question>\"`: " +
		"2 to 5 one-line options when the Question has likely answers, and your recommendation among them; no --option when it has none. " +
		"Never give an option that only means \"something else\": the TUI always lets the author write their own answer. " +
		"Then end your turn with the Questions of the round, numbered, as your reply. " +
		"The bfc TUI shows them to the author one at a time and records the answers itself, so do not run `bfc reply`. "
	if round >= core.MaxGrillRounds {
		rules += "This is the last round: no round follows it, so ask now what still matters most. "
	}
	rules += "When nothing is left to ask, record no Question: say so in one line and end your turn; the author finishes the Grill in the TUI. " +
		"Never record a Question that only asks whether to go on or finish: it would stay open and block approval."
	switch r.turn.Kind {
	case tui.TurnSummary:
		p := "Finish the Grill of " + id + " now: write a short summary of what was decided and what is still open. Ask no new Question."
		if !resumed {
			p = "Read the Grill of plan " + id + " with `bfc prime grill " + id + "`. " + p
		}
		return p
	case tui.TurnWritePlan:
		if r.turn.Force {
			// Finishing the Grill is the author's agreement to adapt the
			// written plan.md (bfc-agh0): the ask-first rule does not apply.
			return "The Grill of " + id + " is finished, and plan.md is already written: `bfc prime plan " + id + "` shows it. " +
				"Finishing the Grill is the author's agreement to change it, so do not ask the author anything in this turn: " +
				"the rule of `bfc prime plan` and the write-plan skill to ask before changing a written plan.md does not apply here. " +
				"Run `bfc prime plan " + id + "` and follow it to adapt it to the Grill's answers: build on its text and keep every existing `AC-n` and `T-n` ID, " +
				"so `AC-3` stays `AC-3` and `T-2` stays `T-2`; a removed criterion or Task leaves a gap, and a new one takes the next unused number. " +
				"Check the document with `bfc edit " + id + " --stdin --check` until it has no problems, then store it once with `bfc edit " + id + " --stdin --force`. " +
				"End with one line saying plan.md is saved."
		}
		return "The Grill of " + id + " is finished. Write its plan.md now: run `bfc prime plan " + id + "` and follow it, without asking the author anything in this turn. " +
			"Check the document with `bfc edit " + id + " --stdin --check` until it has no problems, then store it once with `bfc edit " + id + " --stdin`. " +
			"End with one line saying plan.md is saved."
	}
	switch {
	case !resumed && len(r.turn.Answers) > 0:
		return "You are grilling the Intent of plan " + id + " with its author in the bfc TUI. Run `bfc prime grill " + id + "` and follow it; it shows the Grill so far, including the author's latest answers. " + rules
	case !resumed:
		return "You are grilling the Intent of plan " + id + " with its author in the bfc TUI. Run `bfc prime grill " + id + "` and follow it. " + rules
	case len(r.turn.Answers) > 0:
		var b strings.Builder
		b.WriteString("The author answered the round:\n")
		for i, a := range r.turn.Answers {
			fmt.Fprintf(&b, "\n%d. %s\n   Answer: %s\n", i+1, strings.ReplaceAll(a.Question, "\n", " "), a.Answer)
		}
		return b.String() + "\nThe answers are recorded on the plan. Ask your next round. " + rules
	}
	return "Continue the Grill of " + id + ": ask your next round. " + rules
}

// toolCommand returns the first line of the command of a Bash tool call,
// or the tool's name for any other tool.
func toolCommand(e agent.Event) string {
	var in struct {
		Command string `json:"command"`
	}
	if e.Tool == "Bash" && json.Unmarshal(e.Input, &in) == nil && in.Command != "" {
		return firstLine(in.Command)
	}
	return e.Tool
}

func (r grillRun) grillTask(session string) agent.Task {
	return agent.Task{Prompt: r.prompt(session != ""), Session: session, AllowedTools: grillTools, Model: r.model, Dir: r.dir}
}

func (r grillRun) writePlanTask(session string) agent.Task {
	return agent.Task{Prompt: r.prompt(session != ""), Session: session, AllowedTools: writePlanTools, Model: r.model, Dir: r.dir}
}
