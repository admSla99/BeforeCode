## Context

Today the plan check is advisory (ADR 0015): it runs only when a developer asks Claude Code ("check PR #42 against its plan"), and `bfc done` only warns about Tasks that are not completed and Findings nobody acknowledged (`doneWarnings` in `cmd/bfc/done.go`). This plan makes the check a configurable step before `done`, and lets it start on its own.

Decisions of the author (Questions 01M95SMVK41VYCAAJ1JMA18F34 and 01M95SMWXW5EHMKXT2NNR4PXSY in the Discussion):

- Both automatic triggers: after a non-interactive run (ADR 0021) opened or found the pull request, and from `bfc done` / the TUI when a valid check is missing.
- With a required check, a `cannot-verify` criterion needs an Acknowledgement like a Finding: a person confirms they verified it.
- `bfc done --skip-check "<reason>"` marks a plan done without a passing check; the reason is stored.
- A plan with no pull request is not held back by the requirement.
- `bfc` may **read** pull requests through the `gh` CLI (`gh pr list`, `gh pr view`), started as a subprocess like `git`. It never writes to GitHub (no comment, review, label, edit, merge). This narrows the rule "bfc never calls the GitHub API" of ADR 0015; CI, GitHub Actions and a shared API key stay rejected.

What exists and stays: the check file and `bfc check record` (ADR 0013), `core.PullRequestChecks` (newest check per pull request, `Stale` when plan.md changed, `Unverified` for cannot-verify), `bfc acknowledge <check-ULID>` (one Acknowledgement covers the whole check), `bfc check find` (Short ID in the branch name, else a `Plan: bfc-…` line in the description), the `plan-check` Skill printed by `bfc prime check`, and the agent adapter with which the TUI already runs headless Claude Code turns (Grill, AI in Threads, the implementation run).

Event files ignore unknown fields (`internal/core/event_test.go`, "unknown fields are ignored"), so a new optional field on the `done` Event is readable by older `bfc`; a new Event type is not.

## Approach

**Configuration.** `.beforecode/config.yaml` gets an optional section:

```yaml
check:
  required: false   # true: bfc done refuses without a passing check
  run: manual       # manual | auto
```

Missing means `required: false`, `run: manual`: `bfc` behaves exactly as today and never starts `gh` for `done`. Any other value of `run` is an error that names the allowed ones. This is version 5 of the config file (ADR 0003).

**The plan's pull requests.** A new function in `cmd/bfc` finds the pull requests of a plan with `gh`: `gh pr list --state all --search <Short ID> --json number,state,headRefName,headRefOid,body`, together with `gh pr list --state all --head <branch>` for each local or `origin` branch whose name holds the Short ID, keeping a pull request only when `bfc check find`'s rule names this plan (one shared function, not a copy). Open and merged pull requests count; one closed without merging does not. `gh` is found on `PATH`, or through the variable `BFC_GH`, which tests set with `setEnv` to a fake `gh` script, so no test changes `PATH` or goes to the network. When `gh` is missing or not authenticated, the function returns an error that says so.

**The rule (core, no I/O).** `core.CheckRequirement(prs []PullRequest, checks []PullRequestCheck) []string` returns what keeps the plan from `done`, one line per problem, for each counted pull request:

- it has no check;
- its newest check is stale (checked another plan.md);
- its newest check is of another head commit than the pull request's current head;
- its newest check has Findings or cannot-verify criteria and no Acknowledgement.

No problems, or no pull requests, means the check is passed.

**`bfc done`.** With `required: true` it runs the rule after `core.CheckDone` allows the plan, and refuses with the problems and the hint `bfc done --skip-check "<reason>"` (and, with `run: auto`, the offer below). `gh` failing is a refusal too, with the same hint. `--skip-check <reason>` skips the rule (and `gh`), writes the `done` Event with the new field `skip_check: true` and its reason as the Event's Message; it cannot be combined with `-m`. `bfc show`, and the plan detail, show "done without a plan check: <reason>". With `required: false` nothing changes except that `--skip-check` is still accepted.

**Starting a check (one function).** `checkTurn` in `cmd/bfc` starts one headless Claude Code turn through the agent adapter, in a new session that never sees the implementation's context, prompted "Check pull request #<n> against plan <Short ID>: run `bfc prime check <Short ID>` and follow it", allowed only `Bash(gh pr view:*)`, `Bash(git fetch:*)`, `Bash(git diff:*)`, `Bash(git log:*)`, `Bash(git show:*)`, `Bash(git cat-file:*)`, `Bash(bfc prime:*)`, `Bash(bfc pull:*)`, `Bash(bfc bootstrap:*)`, `Bash(bfc check:*)`, `Bash(bfc push:*)`, `Read`, `Grep` and `Glob`, with no permission to edit files. Its output goes to `.git/beforecode/check/<plan ULID>-<ULID>.log`. The result is what the agent stores with `bfc check record`; `bfc` reads it from the ref afterwards.

**Automatic triggers (`run: auto` only).**

- A. When the TUI's non-interactive run ends with every Task completed, the TUI finds the plan's pull requests with `gh` and starts `checkTurn` for each one without a valid check, one at a time, showing it like the run (status, last line, log path), then syncs.
- B. `bfc done` on a terminal, when the rule names a pull request without a valid check, asks "Run the plan check of pull request #<n> now with Claude Code? [y/N]", runs `checkTurn`, then evaluates the rule again. In the TUI plan detail, `k` starts it for the same case and is shown only then; `d` shows the rule's problems above its confirmation and, when they refuse, asks for a skip reason on one line instead (empty cancels).

With `run: manual` neither trigger exists; `bfc done` lists the problems and says to ask Claude Code to check the pull request.

**Why this way.** A check by the context that wrote the code would review itself, hence a fresh session. Reading pull requests through `gh` is the only way to see merged pull requests whose branch is gone and their current head, and `gh` already holds the user's login, so `bfc` stores no token. A field on `done` instead of a new Event type keeps older `bfc` able to read the ref.

## Affected areas

- `internal/config`: `check.required`, `check.run`, defaults and validation; `bfc init` writes nothing new.
- `internal/core`: `PullRequest`, `CheckRequirement`; `Done` Event field `SkipCheck`; reading and writing it in the event format.
- `cmd/bfc`: `done.go` (`--skip-check`, the rule, the offer), a new file for the `gh` lookup, a new file for `checkTurn`, `show.go` (the skip reason), `tui.go` (adapter methods for the TUI), `doctor` wiring.
- `internal/tui`: `detail.go` (`k`, `d` with problems and skip reason), `implement.go` (the check after a run), `keys.go`, golden files.
- `internal/doctor`: a warning when `check.required` is true or `check.run` is `auto` and `gh` is missing or not authenticated.
- Docs: a new ADR 0023, `docs/adr/0003-config-file-v1.md` (version 5), `docs/design.md` (lifecycle, plan check, `bfc done`, TUI detail, config), `CONTEXT.md` (Plan check, Required check, Skipped check), `CLAUDE.md` (the settled line about the GitHub API).

## Out of scope

- Running the check in CI or GitHub Actions, or with a shared API key.
- Writing anything to GitHub: no comment, review, label, edit, status or merge, from `bfc` or from the check's agent.
- Making the check run tests, read CI results or judge code quality; the `plan-check` Skill's procedure stays as it is.
- Blocking merges on GitHub.
- Harnesses other than Claude Code for `checkTurn`.
- A new Event type, or any change that older `bfc` cannot read.

## Tasks

- T-1: Config: parse and validate `check.required` and `check.run` with their defaults in `internal/config`, with tests, and record version 5 in ADR 0003.
- T-2: Core: `PullRequest` and `CheckRequirement` with table tests for every problem (no check, stale, older head, unacknowledged Finding, unacknowledged cannot-verify, acknowledged, no pull requests, closed without merge not counted), and the `skip_check` field of the `done` Event, readable when missing.
- T-3: The `gh` lookup of a plan's pull requests in `cmd/bfc`, sharing the plan-matching rule with `bfc check find`, with `BFC_GH` and a fake `gh` script in tests; clear errors when `gh` is missing or not authenticated.
- T-4: `bfc done`: the required rule, the refusal with its hint, `--skip-check <reason>` and its display in `bfc show`, with tests against temporary repositories and the fake `gh`.
- T-5: `checkTurn` and trigger B in `bfc done` (`run: auto`, on a terminal): the prompt, the allowed tools, the log, asking first and evaluating the rule again afterwards, with a fake agent in tests.
- T-6: TUI: trigger A after a non-interactive run, `k` in the plan detail, and `d` with the problems and a skip reason, through the adapter, with teatest golden files.
- T-7: `bfc doctor` warns when the check is required or automatic and `gh` is missing or not authenticated.
- T-8: Docs: ADR 0023 (partly supersedes ADR 0015 and narrows the GitHub rule to reading through `gh`), `docs/design.md`, `CONTEXT.md` and the settled decisions in `CLAUDE.md`.

## Acceptance criteria

- AC-1: Without a `check` section in `.beforecode/config.yaml`, `bfc done` behaves as before: it warns without refusing and does not start `gh`.
- AC-2: `check.run` other than `manual` or `auto`, or `check.required` that is not a boolean, makes `bfc` report an error naming the key and the allowed values.
- AC-3: With `required: true`, `bfc done` refuses a plan with an open or merged pull request that has no check, and the message names the pull request number and `--skip-check`.
- AC-4: With `required: true`, `bfc done` refuses when the newest check of a pull request is stale, or its head commit differs from the pull request's current head as `gh` reports it.
- AC-5: With `required: true`, `bfc done` refuses while the newest check has a `not-met` criterion, an out-of-scope change or a `cannot-verify` criterion without an Acknowledgement, and succeeds after `bfc acknowledge` of that check.
- AC-6: With `required: true`, a plan whose only pull requests were closed without merging, or that has none, is marked done without a check.
- AC-7: With `required: true` and `gh` missing or not authenticated, `bfc done` refuses and says why; `bfc done --skip-check "<reason>"` still works.
- AC-8: `bfc done --skip-check "<reason>"` marks the plan done without starting `gh`, the `done` Event has `skip_check: true` and the reason as its Message, `bfc show` prints "done without a plan check: <reason>", and an Event file without the field still reads as before.
- AC-9: `bfc done --skip-check` together with `-m` is refused.
- AC-10: With `run: auto`, after a non-interactive run in the TUI ends with every Task completed, a plan check turn starts for each of the plan's pull requests without a valid check, in a new session with only the allowed tools listed in Approach, and its output is logged under `.git/beforecode/check/`.
- AC-11: With `run: auto`, `bfc done` on a terminal offers to run the missing check, runs it only on yes, and then evaluates the requirement again; with `--yes` or without a terminal it does not offer.
- AC-12: With `run: auto`, the plan detail shows `k` only when a pull request of the plan lacks a valid check, and `k` starts the check turn; with `run: manual` `k` is never shown and no check starts on its own.
- AC-13: With `required: true`, `d` in the plan detail lists the problems and, when they refuse, asks for a skip reason; an empty reason cancels, a given one marks the plan done as `--skip-check` does.
- AC-14: No code path of `bfc` runs a `gh` command other than `gh pr list`, `gh pr view` and `gh auth status`, and the check turn's allowed tools contain no `gh` command other than `gh pr view`.
- AC-15: `bfc doctor` warns when `check.required` is true or `check.run` is `auto` and `gh` is missing or not authenticated.
- AC-16: ADR 0023 exists and `docs/design.md`, `CONTEXT.md`, ADR 0003 and `CLAUDE.md` describe the required check, the triggers, `--skip-check` and reading pull requests through `gh`.
