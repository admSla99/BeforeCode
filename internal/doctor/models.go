package doctor

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/config"
)

// modelTimeout bounds the probe of one model.
const modelTimeout = 2 * time.Minute

// modelProbe is the prompt of the shortest turn that shows whether Claude
// Code accepts a model.
const modelProbe = "Reply with exactly: ok"

// checkClaudeModels starts each model of claude.models (ADR 0041) with one
// short headless turn and fails for each one Claude Code refuses. A probe
// is a real turn on that model, so the check runs only when the list is
// set.
func checkClaudeModels(ctx context.Context, e *env) Result {
	switch {
	case e.cfgErr != nil:
		return skip("needs a valid " + config.Path)
	case len(e.cfg.Models) == 0:
		return skip("claude.models is not set in " + config.Path + "; bfc names no model")
	}
	command := e.cfg.Command()
	if _, err := lookPath(command, e.vars); err != nil {
		return skip("needs " + command + " (see the claude check)")
	}
	dir := e.dir
	if e.s != nil {
		dir = e.s.Root()
	}
	// CLAUDECODE is unset so that the probe starts from inside a Claude Code
	// session too, as the plan check does.
	a := claude.New(claude.Options{Command: command, Env: e.vars, Unset: []string{"CLAUDECODE"}})
	var refused []string
	for _, m := range e.cfg.Models {
		if err := probeModel(ctx, e, a, dir, m); err != nil {
			refused = append(refused, fmt.Sprintf("%s: %v", m, err))
		}
	}
	if len(refused) > 0 {
		r := fail("correct claude.models in "+config.Path+" to models that "+command+" accepts (claude --model <name>)",
			"%d of %d models refused by %s", len(refused), len(e.cfg.Models), command)
		r.Items = refused
		return r
	}
	return pass("%s accepts %s", command, strings.Join(e.cfg.Models, ", "))
}

// probeModel runs the shortest turn on model and returns why Claude Code
// refused it, nil when the turn ended with a result.
func probeModel(ctx context.Context, e *env, a claude.Agent, dir, model string) error {
	ctx, cancel := context.WithTimeout(ctx, modelTimeout)
	defer cancel()
	t := agent.Task{Prompt: modelProbe, Model: model, Dir: dir}
	start := a.Run
	if e.self.Start != nil && e.s != nil {
		start = func(ctx context.Context, t agent.Task) (<-chan agent.Event, error) {
			return e.self.Start(ctx, e.s, a, t)
		}
	}
	events, err := start(ctx, t)
	if err != nil {
		return err
	}
	var failure error
	answered := false
	for ev := range events {
		switch ev.Kind {
		case agent.Error:
			if failure == nil {
				failure = ev.Err
			}
		case agent.Result:
			answered = true
		}
	}
	switch {
	case failure != nil:
		return fmt.Errorf("%s", firstLine(failure))
	case !answered:
		return fmt.Errorf("no answer")
	}
	return nil
}
