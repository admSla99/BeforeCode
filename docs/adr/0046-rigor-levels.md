# ADR 0046: Rigor levels are names, and the difference is text in the skill

Date: 2026-12-21. Status: accepted. Decided in the plan for #232 (part of #226). Builds on [ADR 0040](0040-a-change-review-before-the-pull-request.md), which named this issue as the one that may skip or deepen the Change review.

## Context

A small change and a change to sensitive code do not need the same proof. Hard-coding what each asks would put policy in `bfc` that a repository wants to word itself, and the sessions already follow the `implement-task` skill, which the repository's copy overrides (ADR 0002).

## Decision

- A plan works under `quick`, `default` or `careful`. The `rigor` line in the front matter of `intent.md` sets one plan's; `rigor` in `.beforecode/config.yaml` (config version 10) sets the repository's; `default` applies when neither is set. A value that is none of the three is refused where it is written.
- `bfc` knows the names and applies one rule in code: the runner starts no Change review at `quick`. At `default`, which is how it behaved before levels, and at `careful` it runs the review and opens the pull request only after a pass.
- What each level asks of an agent is the `## Rigor` section of the `implement-task` skill, one `###` subsection per level. `bfc prime implement` prints only the subsection of the level in force, names the level and its source, and says, once every Task is completed, whether the Change review is due. A repository's copy of the skill without a `## Rigor` section is printed whole.
- The level is an edit of `intent.md`. Only `plan.md` is approved, so changing the level after approval keeps the plan approved, like any other edit of the Intent.
- The Implementation prompt no longer names the review itself, because at `quick` it would contradict the level. It sends the agent to `bfc prime implement` once the Tasks are done.

## Considered options

- **`careful` as a second check in the runner.** The runner already opens the pull request only after a recorded pass, so a second read of the same fact adds no protection. `careful` differs for an agent that runs the Tasks itself, through the skill.
- **A level per Task.** A Change review is of the whole plan; the Task is too small a unit.
- **Levels in `plan.md`.** That would make a change of level a new Approval for no reason.

## Consequences

- `bfc show --json` has `rigor` and `rigor_source`; the status bar of the TUI's plan detail shows `rigor: <level>`. The Desktop app does not show it yet.
- A version 9 `bfc` stops on a config with `rigor` with "update bfc"; an older `bfc` ignores a `rigor:` line in an Intent and shows no level.
