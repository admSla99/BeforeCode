# ADR 0041: A person may retry a Blocked Task on a stronger model

Date: 2026-12-17. Status: accepted. Decided by the maintainer after a Grill of the questions in #250.

## Context

A Task its agent cannot finish is Blocked ([ADR 0037](0037-the-runner.md), #224): the agent asks the plan author and stops. The only ways on are the author's answer or a retry on the same model. `bfc` never names a model: the Claude Code adapter (`internal/agent`) passes no `--model`, so every session runs on Claude Code's default. Harness independence (#22) is a later phase; a stronger model of the same harness is a smaller step.

## Decision

- `claude.models` in `.beforecode/config.yaml` lists models from the one that runs Tasks to stronger ones, for example `[sonnet, opus]`. Without the list, `bfc` names no model, as today, and offers no retry.
- The first model runs every Task. A Blocked Task offers, in the Inbox and on the tasks tab, one key that retries it on the next model of the list.
- Only a person's press starts a retry, never the runner on its own, because a stronger model costs more. It is offered for every Blocked Task, whatever blocked it.
- The retry is a new session in the Task's worktree, with its commits, briefed with the Task's Handoffs and Questions. It does not continue the old session.
- At most two steps up per Task. When the last model of the list also leaves the Task Blocked, no retry is offered.
- Each Handoff records the model its session ran on, in a front-matter field `model`. The field is additive; the data format stays v2.
- `agent.Task` gains `Model`, which the Claude Code adapter passes as `--model`. The Change review ([ADR 0040](0040-a-change-review-before-the-pull-request.md)) and the shell gate ([ADR 0042](0042-a-gate-on-shell-commands.md)) choose their models from the same list.

## Considered options

- **An automatic retry on the next model.** Spends money no person decided to spend.
- **A retry on the same model.** Tends to fail the same way.
- **Another harness (#22).** A larger change, left to that phase.
- **A ladder in the config and one press by a person (chosen).** The person sees why the Task is Blocked and decides whether a stronger model is worth it.

## Consequences

- `claude.models` comes with the next config version; an older `bfc` refuses that config, as it refuses every newer version.
- `bfc doctor` checks that each model of the list starts.
- The Inbox's Blocked Task gains the retry key; the help line names the model it would use.
- Slices: the adapter runs a turn on a named model, and the Inbox retries a Blocked Task on the next model.
