# ADR 0035: A plan check that can be required before done and run on its own

Date: 2026-12-06. Status: accepted. Decided by the maintainer in plan bfc-6ds2. Partly supersedes ADR 0015: the check may now start on its own, and `bfc` reads pull requests through `gh`. Running the check in CI, a shared API key and writing to the pull request stay rejected. Amended by [ADR 0031](0031-pasted-implementation-ends-with-a-plan-check.md) on 2026-12-15: decision 6 has a third trigger, `bfc check run` after an implementation from the pasted prompt, and the tools of decision 5 allow `bfc check record` and `bfc check find` instead of `bfc check`. Amended by [ADR 0059](0059-commands-behind-rtk.md) on 2026-12-25: a check turn runs with permission mode `dontAsk` and reads the diff past `rtk` (decision 5).

## Context

The plan check was advisory (ADR 0015). It ran only when a developer asked Claude Code for it, and `bfc done` only warned about Tasks that were not completed and Findings nobody acknowledged. A plan could be marked `done` although nobody had compared its pull request with its acceptance criteria, or after the code had changed since the last check. Teams that wanted the check to be a real step had no way to require it, and every check had to be started by hand, even right after a non-interactive run (ADR 0021) had opened the pull request.

To require a check, `bfc` must know a plan's pull requests and their current heads. It knew only the pull requests that already had a check. Branches are usually deleted after the merge, which is when `done` is taken, so `git ls-remote` on the plan's branch does not find them either.

## Decision

1. **Configuration.** `.beforecode/config.yaml` version 5 (ADR 0003) has an optional `check` section: `required` (`true`/`false`, default `false`) and `run` (`manual`/`auto`, default `manual`). Without it, `bfc` behaves as before and never starts `gh` for `done`.
2. **`bfc` reads pull requests through `gh`, and only reads.** Like `git`, `gh` is started as a subprocess, so `bfc` stores no token: `gh auth status`, `gh pr list --state all --search <Short ID>` and `gh pr list --state all --head <branch>` for each local or sync-remote branch with the Short ID. A pull request belongs to the plan by the rule of `bfc check find` (the Short ID in the branch name, else a `Plan: bfc-…` line in its description). Open and merged pull requests count; one closed without merging does not. `bfc` never comments, reviews, labels, edits or merges. `BFC_GH` names another `gh`, which the tests use for a fake.
3. **The rule** (`core.CheckRequirement`). Under `required: true`, each counted pull request needs a newest check of the current `plan.md` and of the pull request's current head, with no Findings and no `cannot-verify` criteria that nobody acknowledged. One Acknowledgement of the check covers both: the person says they verified the rest. A plan without counted pull requests is not held back.
4. **`bfc done`** refuses a plan that breaks the rule, naming each problem and `--skip-check`; `gh` missing or logged out is a refusal too. `bfc done --skip-check "<reason>"` marks the plan done without `gh`: the `done` Event gets `skip_check: true` and the reason as its Message. `bfc show` prints "done without a plan check: <reason>". `--skip-check` with `-m`, or with an empty reason, is refused.
5. **A check turn** is a new headless Claude Code session that has not seen the work it checks, prompted with "Check pull request #<n> against plan <id>: run `bfc prime check <id>` and follow it", allowed only `gh pr view`, `git fetch/diff/log/show/cat-file`, `bfc prime/pull/bootstrap/check/push`, `Read`, `Grep` and `Glob`, in the default permission mode, so it edits no file. Its output goes to `.git/beforecode/check/<plan ULID>-<ULID>.log`. The `plan-check` Skill is unchanged.
6. **Automatic triggers, under `run: auto` only.** (A) When a non-interactive run in the TUI ends without an error and every Task of the plan is completed, the app checks each of the plan's pull requests without a valid check, one at a time, and syncs after each. (B) `bfc done` on a terminal, without `--yes`, asks for each such pull request whether to run its check now, runs it on yes and evaluates the rule again. In the plan detail, `v` starts the same checks and is shown only when there are some to run. Under `run: manual` nothing starts on its own.
7. **The TUI keeps the rule.** `d` lists the problems and asks for the reason to skip the check instead of the note; an empty reason cancels. The detail reads `gh` at most every two minutes per tip of the Plans ref, because it reloads on every sync.
8. **`bfc doctor`** warns when the check is required or automatic and `gh` is missing or logged out.

## Considered options

- **Record the pull request in the Plans ref** (`bfc link <id> --pr <n>`, written by the run and the skill). Not chosen: the maintainer preferred reading through `gh`, which already knows the pull requests; a record would be a new file type and one more step that a pull request opened by hand misses.
- **Only the plan's checks name its pull requests.** Rejected: a plan nobody checked would pass a required check.
- **Find pull requests by branch with `git ls-remote`.** Rejected: the branch is often deleted after the merge, which is when `done` is taken.
- **A new Event type for a skipped check.** Rejected: older `bfc` reject unknown Event types, but ignore unknown fields, so `skip_check` on `done` stays readable.
- **`k` for the check in the plan detail**, as `plan.md` first said. Rejected during the work: `k` moves the selection up on the tasks and discussion tabs.
- **Check in the same session that implemented the plan.** Rejected: it would review its own work.

## Consequences

- With the section set, `bfc done` and the plan detail of an in-progress plan need `gh`, logged in; `--skip-check` remains the way out.
- An older `bfc` stops on a version 5 config file with "update bfc", and reads a `done` Event with `skip_check` as an ordinary `done`.
- The index stores the skipped check (schema version 6).
- `bfc` still writes nothing to GitHub; the check's result is seen in `bfc` only, as ADR 0015 decided.
