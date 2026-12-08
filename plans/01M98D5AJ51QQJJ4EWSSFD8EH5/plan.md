## Context

A plan stays `in-progress` after its pull request is merged until a person takes `done` by hand. `bfc` already reads a plan's pull requests through `gh` (ADR 0023, `cmd/bfc/pullrequests.go`: `planPullRequests`, `core.PullRequest` with state `open`, `merged` or `closed`), but uses them only for the required plan check. This plan makes `bfc` show merges and finish plans whose pull requests are all merged.

Decisions from the Grill:

- The setting is a new `done` section in `.beforecode/config.yaml` version 6: `done.on_merge: offer | auto`, default `offer`. Without the section `bfc` offers `done` and never takes it on its own.
- `bfc` looks for merges, and under `auto` takes `done`, after each background sync in the TUI and in `bfc sync`. Other commands, such as `bfc show`, only display the merge. The automatic `done` is authored by the person whose `bfc` notices the merge (the git commit author), never by an agent.
- The plan list reads `gh` with one repository-wide `gh pr list --state all --limit 100` per refresh, cached for two minutes per tip of the Plans ref like the detail (`checkCacheFor`), and matched to plans by the rule of `bfc check find` (`core.PullRequestPlan`). Older pull requests show only in the plan detail, which keeps the per-plan lookup of ADR 0023.

Rules that stay:

- Counted pull requests are open and merged ones; one closed without merging does not count (ADR 0023). "Every counted pull request is merged" needs at least one, and none open.
- `check.required` (ADR 0023) still applies: a plan that breaks the rule is not finished on its own, and `bfc` names the problems (`core.CheckRequirement`).
- `done` is a Gate (ADR 0011): when `checkPerson` says the caller is an agent, `bfc` neither offers nor takes `done`. A `done` Event with `agent` set stays invalid in `core` state derivation.
- `bfc` writes nothing to GitHub; it only runs `gh auth status` and `gh pr list`. Without `gh`, or with `gh` logged out, `bfc` behaves as today and shows no merge, without an error.
- Two clones may take the automatic `done` at the same time; the earlier `done` wins and the later one is skipped by state derivation, as for any Event after `done`.

## Approach

1. **Core.** Add `core.MergeState(prs []PullRequest)`: the merged and the counted pull request numbers, and whether every counted one is merged. The `done` Event gets an optional field `merged_prs: [12, 14]` (unknown fields are ignored by older `bfc`, like `skip_check`); `Status` gets `MergedPRs`. The index stores it (schema version 7) so `bfc show` and the TUI read it without `gh`.
2. **Config.** `internal/config` version 6 with the `done` section; `Config.DoneOnMerge()`; `on_merge` other than `offer`/`auto`, or the section under version 5, is an error naming the key. `bfc doctor` warns when `on_merge: auto` and `gh` is missing or logged out, like it does for `check`.
3. **Reading merges.** A repository-wide `gh pr list` in `pullrequests.go` returns the pull requests of every plan in one call; the TUI caches it per Plans ref tip for two minutes. The detail and `bfc show` use `planPullRequests` for one plan. All of it reads through the existing `gh` type and `BFC_GH`, so the tests use the fake `gh` in `cmd/bfc/testdata/fakegh`.
4. **Showing.** The plan list marks an `in-progress` plan whose pull requests are merged (`merged`, or `1/2 merged` when only some are) next to its state, within 80 columns. The detail names the merged pull requests. `bfc show` prints a `Merged:` line for an `in-progress` plan, and for a `done` plan with `merged_prs` prints `Done:       finished because pull requests #12, #14 were merged`; `--json` carries both.
5. **Offering.** In the plan detail of an `in-progress` plan whose counted pull requests are all merged, `d` asks "Mark <id> done: pull requests #… merged? (enter: done, esc: cancel)" without a note, and enter writes `done` with `merged_prs`, through `writeDone` (the CLI's code). Under `check.required` with problems, `d` keeps today's path that lists the problems and asks for a reason to skip.
6. **Automatic done.** After a successful sync, in the TUI app and in `bfc sync`, when `done.on_merge: auto`, the caller is a person and `gh` is logged in: for each `in-progress` plan whose counted pull requests are all merged and that passes `core.CheckRequirement` when `check.required`, write `done` with `merged_prs`, then push. `bfc sync` prints one line per plan (`bfc-xxxx done: pull requests #12 merged`, or `bfc-xxxx: pull requests merged, not done: <problem>`); the TUI shows the same in its status line and reloads.
7. **Documents.** ADR 0026 records the decision; `docs/design.md`, `CONTEXT.md` (Merged pull request, automatic done), the ADR 0002/0013 event format notes, `bfc done --help` and the README follow.

This keeps `gh` read-only and reuses the pull request rule of ADR 0023, so a pull request counts the same for the check and for the merge.

## Affected areas

- `internal/core`: `requirement.go` (`MergeState`), `event.go` (`merged_prs` on `done`), `state.go` (`Status.MergedPRs`).
- `internal/config`: version 6, `done.on_merge`.
- `internal/index`: schema version 7, merged pull requests of a `done`.
- `internal/doctor`: warning for `on_merge: auto` without `gh`.
- `cmd/bfc`: `pullrequests.go` (repository-wide list), `tuicheck.go` (cache), `tui.go` (list rows, detail, done with merges, automatic done after sync), `sync.go`, `show.go`, `review.go` (`writeDone` with merged pull requests), `done.go` help text, `testdata/fakegh`.
- `internal/tui`: `planlist.go`, `detail.go`, `plans.go`, `app.go`/`sync.go` (automatic done after sync), `keys.go`, golden files.
- Docs: `docs/adr/0026-…`, `docs/design.md`, `CONTEXT.md`, `README.md`.

## Out of scope

- Webhooks, GitHub Actions, a server or a daemon; `bfc` notices merges only while the TUI or `bfc sync` runs.
- Writing to GitHub: comments, labels, merges.
- Closing a plan whose pull request was closed without merging.
- GitLab or other hosts.
- `bfc done` on the command line reading `gh` to fill `merged_prs`; it behaves as today.
- `bfc list` on the command line and the inbox showing merges.
- Taking `done` on its own in commands other than `bfc sync` and the TUI's background sync.

## Tasks

- T-1: Core and storage: `core.MergeState`, the `merged_prs` field of a `done` Event, `Status.MergedPRs`, index schema version 7, and `writeDone` taking the merged pull requests; tests in `internal/core`, `internal/index` and `cmd/bfc`.
- T-2: Config version 6 with `done.on_merge: offer | auto` (default `offer`), its validation errors, and the `bfc doctor` warning when it is `auto` and `gh` is missing or logged out.
- T-3: Reading and showing merges: the repository-wide `gh pr list` matched to plans, its two-minute cache per Plans ref tip, the merge mark in the TUI plan list, the merged pull requests in the plan detail, and the `Merged:` and `Done:` lines in `bfc show` and its `--json`; fake `gh` tests and golden files.
- T-4: The offer in the plan detail: `d` on an `in-progress` plan whose counted pull requests are all merged confirms with enter and writes `done` with `merged_prs`; under `check.required` with problems it keeps today's path; not shown to an agent.
- T-5: Automatic `done` after a successful sync in the TUI and in `bfc sync` under `done.on_merge: auto`, respecting `check.required`, never for an agent, silent without `gh`; the lines it prints and the TUI status text.
- T-6: Documents: ADR 0026, `docs/design.md`, `CONTEXT.md`, the event format notes, `bfc done --help` and the README.

## Acceptance criteria

- AC-1: For an `in-progress` plan whose pull request #12 `gh` reports as merged, the TUI plan list shows `merged` next to its state, the plan detail names #12 as merged, and `bfc show` prints `Merged:` with #12; with two counted pull requests of which one is merged, the list shows `1/2 merged`.
- AC-2: The plan list starts at most one `gh pr list` per refresh for all plans, and no new one while the Plans ref tip is the same and less than two minutes have passed.
- AC-3: In the plan detail of an `in-progress` plan whose counted pull requests are all merged, under `done.on_merge: offer` or without the `done` section, `d` followed by enter marks the plan `done`, and its `done` Event has `merged_prs` with those numbers; esc leaves it `in-progress`.
- AC-4: Under `done.on_merge: auto`, after a sync in the TUI or `bfc sync`, a plan whose counted pull requests are all merged is `done`, its `done` Event is authored by the git commit author of the clone and has `merged_prs`, and `bfc sync` prints `<id> done: pull requests #… merged`.
- AC-5: `bfc show` of a plan finished this way prints `finished because pull requests #… were merged`, and `bfc show --json` carries the numbers.
- AC-6: A plan with an open pull request, with only a pull request closed without merging, or with no pull request, is not offered `done` and is not marked `done` automatically.
- AC-7: Under `check.required: true` and `done.on_merge: auto`, a merged plan whose plan check breaks the rule stays `in-progress`, and `bfc sync` prints `<id>: pull requests merged, not done: ` with the problem; in the detail, `d` lists the problems as today.
- AC-8: When the caller is an agent (`checkPerson` refuses), `bfc sync` takes no `done` and the detail offers none, also under `auto`; a `done` Event with `agent` set stays invalid.
- AC-9: With `gh` missing or logged out, the plan list, detail, `bfc show` and `bfc sync` behave as today: no merge shown, no error, no `done`; under `on_merge: auto`, `bfc doctor` warns.
- AC-10: A config file with `done.on_merge` other than `offer` or `auto`, or with a `done` section under version 5, is refused with an error naming the key; an older `bfc` stops on version 6 with "update bfc".
- AC-11: An older `bfc` reads a `done` Event with `merged_prs` as an ordinary `done`, and the `bfc` with this change reads `done` Events without it as before.
- AC-12: `bfc` runs no `gh` command other than `gh auth status` and `gh pr list` for these features; tests run against the fake `gh` with no network.
