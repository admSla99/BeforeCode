## Context

The tasks tab of the plan detail starts the implementation of a plan: `p` copies the Implementation prompt (`implementPrompt` in `cmd/bfc/implement.go`) and `i` runs the run prompt (`runPrompt`) with `claude -p` in the background (ADR 0020, ADR 0021). Both are offered only for the Current plan: `core.CheckImplement` (`internal/core/implement.go`) returns `core.ErrNotCurrentPlan` for any other plan, `tuiPlans.Detail` (`cmd/bfc/tui.go`) turns it into `ImplementHint` (`run bfc start <id> first`), and `tuiImplement.setup` refuses the run. The person then leaves `bfc`, runs `bfc start <id>` and comes back. This plan removes that step: the agent runs `bfc start` itself, because pressing `p` or `i` on a plan is the person's explicit request (ADR 0009 requires one).

What exists and is reused:

- `bfc start` (`runStart`, `cmd/bfc/current.go`) fetches the branches of the sync remote, then switches to the plan's branch that `planBranch` finds: a local branch with the Short ID, else the remote's, else a new `<Short ID>-<slug>` (`branchKind`: `localBranch`, `remoteBranch`, `newBranch`). For a new branch it prints `push it with git push -u <remote> <branch>`. `planBranch` itself does not fetch.
- `bfc prime implement` and the `implement-task` skill (`.beforecode/skills/implement-task/SKILL.md`, embedded by `templates.go`) already allow `bfc start <id>` "only when the user asked to work on that plan".
- `insideAgent(cmd)` (`cmd/bfc/agent.go`) tells an agent from a person. `store.Store` switches branches in `internal/store/worktree.go`.
- `implementTools` already allows `Bash(bfc:*)` and `Bash(git:*)`, so the run may call `bfc start` and `git push -u`.

Decisions from the Grill (answers recorded on the plan):

- **`p`**: offered on every `approved` or `in-progress` plan with an open or Paused Task, not only the Current plan. When the plan is not the Current plan, the prompt's first step is `bfc start <id>`. `p` copies at once, and the notice names the branch the agent will switch to.
- **`i`**: works in the person's checkout like `p`; its first step is `bfc start <id>`, which switches the branch there. The confirmation names the branch and where it comes from (local, the remote's, or new), worked out from what the clone knows, without a fetch.
- **A new branch**: the agent pushes a branch that `bfc start` just created with `git push -u` right away, so a teammate who runs `bfc start` joins it.
- **Uncommitted changes**: the agent stops before `bfc start` and says why; no switch, nothing changes. The rule lives in both places: `bfc start` refuses inside an agent, and the instructions say why.
- **A Task held on another plan**: switch anyway; the Claim stays and shows in `bfc ready` and the Inbox as today.

Assumed (not asked):

- "Uncommitted changes" are what `git status --porcelain` reports: staged, modified, deleted or untracked files; ignored files do not count. `git switch` carries all of these, so all of them would land in the plan's branch.
- The refusal applies only when `bfc start` switches the branch. When the checkout is already on the plan's branch, `bfc start` says so and succeeds, with or without changes, as today.
- The prompt states the `bfc start` step as a condition ("when `bfc prime` does not name <id> as the Current plan"), so a prompt copied on another branch still works after the person switched by hand, and the same text serves both cases.
- When `planBranch` fails (several branches carry the Short ID), `p` and `i` are not offered and the tasks tab shows that error, as `bfc start` would.

## Approach

1. **`bfc start` refuses uncommitted changes inside an agent.** A new `store.Store` method reports whether the working tree has changes (`git status --porcelain`, ignored files excluded). `runStart`, when `insideAgent` is not empty and the plan's branch is not the current branch, checks it before any switch and returns an error that names the plan and says to commit or stash the changes or ask the person, with nothing switched. Run by a person, `bfc start` is unchanged. The check runs after the fetch and `planBranch`, so the error appears only when a switch would happen.
2. **The rule in `core` no longer requires the Current plan.** `core.CheckImplement` keeps the person, state and open-Task checks and drops `current`; `ErrNotCurrentPlan` goes away with its one use in `tuiPlans.Detail`. Whether the run switches the branch is information for the screen, not a refusal.
3. **The prompts start the plan.** `promptBody` gets a first paragraph: when `bfc prime` does not name the plan as the Current plan, run `bfc start <id>`, which the person asked for by starting this; when it refuses because of uncommitted changes, stop and tell the person, changing nothing; when it says it created the branch, push it with the `git push -u` command it printed before anything else. Both `implementPrompt` and `runPrompt` inherit it. The `implement-task` skill's step 1 says the same: the Implementation prompt is the user's request to work on the plan, `bfc start` refuses uncommitted changes inside an agent and the agent then stops and tells the user, and a newly created branch is pushed at once.
4. **The adapter tells the screen which branch.** `tuiPlans.Detail`, when the plan may be implemented and is not the Current plan, calls `planBranch` with the sync remote (no fetch) and fills two new `tui.PlanDetail` fields: the branch name and its kind as text (`local`, `from <remote>`, `new`). On the Current plan both stay empty. A `planBranch` error leaves `CanImplement` false and goes to `ImplementHint`. `tuiImplement.setup` no longer needs the Current plan; `Prepare` fills the same branch name and kind in `tui.ImplementRun`.
5. **The screen.** The tasks tab offers `p` and `i` by `CanImplement` alone. With a branch set, `p`'s notice is `implementation prompt copied; the agent switches to <branch> (<kind>)`, and the confirmation of `i` gets a line `Switches to <branch> (<kind>) first.` above the command line. On the Current plan both read as today. The view still fits 80x24.
6. **Docs.** ADR 0024 records that the agent runs `bfc start` when the person started the implementation from the tasks tab, that `bfc start` refuses uncommitted changes inside an agent, and that the agent pushes a new branch at once; it supersedes ADR 0020 decision 4. ADR 0020's status line and ADR 0009 (a note that the person's request can be the `p` or `i` key) point to it. `docs/design.md` (plan detail tasks tab, the `bfc start` paragraph, the implementation flow) and `CONTEXT.md` (Implementation prompt) are updated.

This keeps one way to switch to a plan's branch, `bfc start`, and puts the refusal where every agent passes, not only the one started from the TUI.

## Affected areas

- `internal/store/worktree.go`: a method that reports uncommitted changes, with tests against a temporary repository.
- `cmd/bfc/current.go` (`runStart`): the refusal inside an agent; tests in `cmd/bfc`.
- `internal/core/implement.go`: `CheckImplement` without `current`, `ErrNotCurrentPlan` removed; its tests.
- `cmd/bfc/implement.go`: `promptBody`, `tuiImplement.setup` and `Prepare`; `cmd/bfc/tui.go` (`tuiPlans.Detail`); their tests.
- `internal/tui`: `PlanDetail` and `ImplementRun` fields (`plans.go`, `implement.go`), the tasks tab in `detail.go`, the golden files of the implement tests.
- `.beforecode/skills/implement-task/SKILL.md`.
- `docs/adr/0024-*.md` (new), `docs/adr/0020-implement-from-the-tui.md`, `docs/adr/0009-*.md`, `docs/design.md`, `CONTEXT.md`.

## Out of scope

- Starting the implementation automatically when a plan becomes `approved`, and an on/off switch for it.
- A separate worktree for the run, and any change to where the run works besides the branch switch.
- `bfc start` run by a person: its behaviour, output and refusals stay as they are.
- Committing, stashing or moving the person's uncommitted changes.
- Releasing or warning about a Claim held on the plan the checkout leaves.
- Harnesses other than Claude Code, several agents in parallel, merging the pull request or marking the plan `done`.
- Running the implementation in GitHub Actions or any other remote service (ADR 0015).

## Tasks

- T-1: `bfc start` refuses uncommitted changes inside an agent: the `store.Store` method that reports changes in the working tree (ignored files excluded), and the check in `runStart` before any switch when `insideAgent` is set and the plan's branch is not the current branch. Tests against temporary repositories: inside an agent with a modified, a staged and an untracked file it refuses and the branch stays; with only an ignored file it switches; already on the plan's branch it succeeds; run by a person it carries the changes as today.
- T-2: The prompts and the adapter start the plan: `core.CheckImplement` without `current` and without `ErrNotCurrentPlan`; the `bfc start` paragraph in `promptBody`; the `implement-task` skill's step 1; the branch name and kind in `tui.PlanDetail` (filled by `tuiPlans.Detail` through `planBranch`, no fetch) and in `tui.ImplementRun` (filled by `Prepare`); `tuiImplement.setup` without the Current plan check. Tests for the rule, the prompt text, the detail fields on the Current plan, on another plan with a local, a remote and no branch, and with several branches.
- T-3: The tasks tab offers `p` and `i` on a plan that is not the Current plan: `p`'s notice and the confirmation of `i` name the branch and its kind; `run bfc start <id> first` is gone; on the Current plan both read as today. `teatest` tests with the fake adapter and golden files, run with `-race`.
- T-4: Docs: ADR 0024 (new), the status line of ADR 0020, a note in ADR 0009, `docs/design.md` (tasks tab, `bfc start`, the implementation flow) and `CONTEXT.md` (Implementation prompt).

## Acceptance criteria

- AC-1: On an `approved` or `in-progress` plan with an open or Paused Task that is not the Current plan, a person sees `p` and `i` offered on the tasks tab, and the tab no longer says `run bfc start <id> first`.
- AC-2: `p` on such a plan copies the Implementation prompt at once and shows `implementation prompt copied; the agent switches to <branch> (<kind>)`, where `<branch>` and `<kind>` are what `bfc start` would pick from what the clone knows: an existing local branch (`local`), the remote's branch (`from <remote>`), or `<Short ID>-<slug>` (`new`). On the Current plan the notice is `implementation prompt copied` as today.
- AC-3: The confirmation of `i` on such a plan shows `Switches to <branch> (<kind>) first.` with the same branch and kind as AC-2, besides the command line, the log path and the settings line it shows today. Opening it runs no fetch and changes nothing.
- AC-4: Both prompts tell the agent: when `bfc prime` does not name the plan as the Current plan, run `bfc start <id>`; when it refuses because of uncommitted changes, stop and tell the person without changing anything; when it created the branch, push it at once with `git push -u`. A test checks these instructions in `implementPrompt` and `runPrompt`.
- AC-5: Pasting the copied prompt into a fresh Claude Code session started on another branch, with a clean working tree, makes the agent run `bfc start <id>` and claim the plan's first open Task, without any other command from the person. Checked by hand on a test repository.
- AC-6: `i` on such a plan, with a clean working tree, ends with the checkout on the plan's branch and with the Claims and Handoffs of the run recorded, without any command from the person beyond the confirmation. A new branch is on the remote before the first Claim's Handoff. Checked by hand on a test repository.
- AC-7: `bfc start <id>` inside an agent (the harness variable set), on a checkout with a modified, a staged or an untracked file and a branch other than the plan's, exits with an error that names the plan and says to commit or stash the changes or ask the person; the current branch and the working tree stay unchanged. With only ignored files, it switches.
- AC-8: `bfc start <id>` run by a person behaves as before: it carries uncommitted changes as `git switch` does or reports git's refusal; inside an agent on the plan's own branch it succeeds with or without changes.
- AC-9: When several branches carry the plan's Short ID, the tasks tab offers neither `p` nor `i` and shows the same `several branches carry <id>` error as `bfc start`.
- AC-10: The `implement-task` skill's step 1 says that the Implementation prompt is the user's request to work on the plan, that `bfc start` refuses uncommitted changes inside an agent and the agent then stops and tells the user, and that a branch `bfc start` created is pushed at once.
- AC-11: ADR 0024 exists and supersedes ADR 0020 decision 4; ADR 0020 and ADR 0009 point to it; `docs/design.md` and `CONTEXT.md` describe `p` and `i` on a plan that is not the Current plan and the refusal of `bfc start` inside an agent.
- AC-12: `go build ./...`, `CGO_ENABLED=0 go build ./...`, `go test ./...`, `go test -race ./internal/tui` and `golangci-lint run` pass.
