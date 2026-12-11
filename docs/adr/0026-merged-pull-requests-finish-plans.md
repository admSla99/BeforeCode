# ADR 0026: Merged pull requests finish their plans

Date: 2026-12-08. Status: accepted. Decided by the maintainer in the Grill of plan bfc-1qqj.

## Context

A plan stays `in-progress` after its pull request is merged until a person opens `bfc` and takes `done` by hand. `bfc` already reads a plan's pull requests through `gh` (ADR 0023), but only for the required plan check. The plan list and the detail so showed finished work as still in progress, and every merge needed a second, manual step.

## Decision

1. **Showing.** `bfc` shows, for an `in-progress` plan, which of its pull requests are merged: the plan list marks the row `merged`, or `1/2 merged` when only some counted pull requests are; the detail's status bar says `#12 merged` (or `#12 merged (1/2)`); `bfc show` prints `Merged:     #12` and `--json` carries `merged_prs` and `counted_prs`. Counted pull requests are the open and merged ones, as for the required check; one closed without merging does not count. "Every counted pull request is merged" needs at least one and none open (`core.MergeState`).
2. **Reading.** The plan list reads all plans with one repository-wide `gh pr list --state all --limit 100`, matched to plans by the rule of `bfc check find` (`core.PullRequestPlan`), and only when a plan is `in-progress`; it keeps the answer for two minutes per tip of the Plans ref. Older pull requests show only in the detail and `bfc show`, which keep the per-plan lookup of ADR 0023. `bfc` still runs only `gh auth status` and `gh pr list` (and `gh pr view` in the check turn), and writes nothing to GitHub. Without `gh`, or with `gh` logged out, nothing is shown and nothing fails.
3. **The `done` Event names the merges.** A `done` taken because the pull requests are merged has `merged_prs: [12, 14]`. `Status.MergedPRs` and the index (schema version 7) keep it, so `bfc show` prints `Done:       finished because pull requests #12, #14 were merged` without `gh`. Older `bfc` ignore the field, as they ignore `skip_check`.
4. **Offering done.** In the detail of an `in-progress` plan whose counted pull requests are all merged, `d` asks "Mark <id> done: pull requests #… merged? (enter: done, esc: cancel)", without a note, and enter writes `done` with `merged_prs` through `writeDone`, after reading the pull requests again. Under `check.required` with problems, `d` keeps the path of ADR 0023 that lists them and asks for a reason to skip the check.
5. **Taking done on its own.** The new `done` section of `.beforecode/config.yaml` (version 6) has `on_merge: offer | auto`, default `offer`. Under `auto`, after each successful sync in the TUI and in `bfc sync`, `bfc` marks done every `in-progress` plan whose counted pull requests are all merged and that passes `core.CheckRequirement` when `check.required`, then pushes. The candidates come from the repository-wide list and each is confirmed with its own lookup. `bfc sync` prints `<id> done: pull requests #12 merged`, or `<id>: pull requests merged, not done: <problem>`; the TUI shows the same line under the screen and reloads. Other commands, such as `bfc show`, only display the merge.
6. **A Gate stays a Gate.** The automatic `done` is authored by the git commit author of the clone whose `bfc` notices the merge. Inside an agent (`checkPerson` refuses) `bfc` neither offers nor takes it, and a `done` Event with `agent` set stays invalid (ADR 0011). Two clones that take it at once write two `done` Events; the earlier wins, and state derivation skips the later one like any Event after `done`.

## Rejected

- **A webhook, a GitHub Action or a daemon that watches GitHub.** `bfc` has no server (ADR 0008, ADR 0015); it notices merges only while the TUI or `bfc sync` runs.
- **One `gh pr list` per plan in the list.** Too many calls on every refresh; the list uses one repository-wide call.
- **`bfc done` on the command line reading `gh` to fill `merged_prs`.** Out of scope: it behaves as before.
- **Closing a plan whose pull request was closed without merging.** Out of scope.

## Consequences

- `bfc show` and the detail of an `in-progress` plan now run `gh` whenever it is installed, also without a `check` section. Tests set `BFC_GH` to a missing file in their `TestMain`, so that no test runs the real `gh`.
- `bfc doctor` warns about a missing or logged-out `gh` also when `done.on_merge` is `auto`.
- An older `bfc` stops on a version 6 config file with "update bfc", and reads a `done` Event with `merged_prs` as an ordinary `done`.
