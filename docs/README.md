# Docs index

Every page under `docs/` is listed here with one line on what it owns. `go test ./internal/docscheck` (run by CI) fails when a page is missing from this list or a listed page does not exist.

## Pages

- [`ci.md`](ci.md): CI jobs, the docs check, and the local commands to build and test.
- [`design.md`](design.md): the settled design decisions and how `bfc` works now.
- [`guide.md`](guide.md): how a person uses `bfc` day to day.
- [`how-agents-work.md`](how-agents-work.md): which agent sessions `bfc` starts, what each knows and when it ends, with one plan from start to end.
- [`release-checklist.md`](release-checklist.md): the steps to cut and check a release.
- [`tui.md`](tui.md): the terminal UI's screens, keys, styles and test conventions.
- [`agents/domain.md`](agents/domain.md): how agents read the domain docs (CONTEXT.md and ADRs).
- [`agents/issue-tracker.md`](agents/issue-tracker.md): how agents use GitHub issues for this repository.
- [`agents/triage-labels.md`](agents/triage-labels.md): the triage labels and what each one means.
- [`assets/README.md`](assets/README.md): the images and logos kept in `docs/assets/`.

## Architecture decisions

- [`adr/0001-plans-in-a-hidden-git-ref.md`](adr/0001-plans-in-a-hidden-git-ref.md): plans live in a hidden git ref.
- [`adr/0002-data-format-v1.md`](adr/0002-data-format-v1.md): the first data format of the plans ref.
- [`adr/0003-config-file-v1.md`](adr/0003-config-file-v1.md): the `.beforecode/config.yaml` versions 1 to 13.
- [`adr/0004-sync-merge-and-retry.md`](adr/0004-sync-merge-and-retry.md): syncing the plans ref by merge, retry and conflicts.
- [`adr/0005-index-cache.md`](adr/0005-index-cache.md): the SQLite index as a disposable cache.
- [`adr/0006-doctor.md`](adr/0006-doctor.md): `bfc doctor` checks, severities and safe fixes.
- [`adr/0007-doctor-repairs-the-plans-ref.md`](adr/0007-doctor-repairs-the-plans-ref.md): how `bfc doctor --fix` repairs the plans ref.
- [`adr/0008-agents-use-the-cli.md`](adr/0008-agents-use-the-cli.md): agents use the CLI, not MCP, and there is no daemon (the runner of ADR 0037 ends itself and is not one).
- [`adr/0009-current-plan.md`](adr/0009-current-plan.md): the Current plan is bound to the branch by its Short ID.
- [`adr/0010-harness-setup-files-on-branches.md`](adr/0010-harness-setup-files-on-branches.md): which files `bfc setup` writes on normal branches.
- [`adr/0011-gates-for-people-and-the-edit-hook.md`](adr/0011-gates-for-people-and-the-edit-hook.md): gates are for people; the edit hook blocks edits without an approved plan.
- [`adr/0012-grill-turns-in-the-tui.md`](adr/0012-grill-turns-in-the-tui.md): the Grill's Questions and answers in the TUI.
- [`adr/0013-data-format-v2.md`](adr/0013-data-format-v2.md): data format v2 with Tasks, Claims, Handoffs and checks.
- [`adr/0014-plan-check-in-github-actions.md`](adr/0014-plan-check-in-github-actions.md): the plan check runs Claude Code headless in GitHub Actions and stores its result through `bfc`.
- [`adr/0015-plan-check-locally-on-request.md`](adr/0015-plan-check-locally-on-request.md): the plan check runs locally in Claude Code, on request.
- [`adr/0016-self-approval.md`](adr/0016-self-approval.md): self-approval with `required_approvals: 0`.
- [`adr/0017-grill-rounds.md`](adr/0017-grill-rounds.md): the Grill asks in at most three rounds.
- [`adr/0018-self-update.md`](adr/0018-self-update.md): how `bfc` updates itself from GitHub's release pages.
- [`adr/0019-skipped-grill-questions.md`](adr/0019-skipped-grill-questions.md): the author may skip a Grill Question.
- [`adr/0020-implement-from-the-tui.md`](adr/0020-implement-from-the-tui.md): implementing a plan from the TUI.
- [`adr/0021-run-opens-the-pull-request.md`](adr/0021-run-opens-the-pull-request.md): a non-interactive run opens the pull request when every Task is done.
- [`adr/0022-ai-answers-in-threads.md`](adr/0022-ai-answers-in-threads.md): the AI answers Questions in their Thread.
- [`adr/0023-event-ids-after-the-newest-event.md`](adr/0023-event-ids-after-the-newest-event.md): a new Event's ULID comes after the plan's newest Event.
- [`adr/0024-pasted-prompt-opens-the-pull-request.md`](adr/0024-pasted-prompt-opens-the-pull-request.md): the pasted implementation prompt opens the pull request too.
- [`adr/0025-agent-starts-the-plan.md`](adr/0025-agent-starts-the-plan.md): the agent runs `bfc start` when a person starts the implementation.
- [`adr/0026-merged-pull-requests-finish-plans.md`](adr/0026-merged-pull-requests-finish-plans.md): merged pull requests finish their plans.
- [`adr/0027-desktop-review-app.md`](adr/0027-desktop-review-app.md): a Desktop app for reviewing plans.
- [`adr/0028-finishing-the-grill-writes-plan-md.md`](adr/0028-finishing-the-grill-writes-plan-md.md): finishing the Grill writes or adapts `plan.md`.
- [`adr/0029-desktop-release.md`](adr/0029-desktop-release.md): the release ships the Desktop app with `bfc`.
- [`adr/0030-main-skips-a-tested-tree.md`](adr/0030-main-skips-a-tested-tree.md): a push to main skips the tests of a tree a pull request already tested.
- [`adr/0031-pasted-implementation-ends-with-a-plan-check.md`](adr/0031-pasted-implementation-ends-with-a-plan-check.md): an implementation from the pasted prompt ends with a plan check.
- [`adr/0032-tui-theme-from-the-logo.md`](adr/0032-tui-theme-from-the-logo.md): the TUI takes its colors from the logo.
- [`adr/0033-desktop-app-submits-plans.md`](adr/0033-desktop-app-submits-plans.md): the Desktop app submits plans.
- [`adr/0034-exempt-paths-of-the-edit-hook.md`](adr/0034-exempt-paths-of-the-edit-hook.md): the paths a team edits without a plan.
- [`adr/0035-required-and-automatic-plan-check.md`](adr/0035-required-and-automatic-plan-check.md): a plan check that can be required before done and run on its own.
- [`adr/0036-a-worktree-per-task.md`](adr/0036-a-worktree-per-task.md): each Task that `bfc` runs gets a worktree of its own.
- [`adr/0037-the-runner.md`](adr/0037-the-runner.md): a background runner per clone implements approved plans and ends itself.
- [`adr/0038-tasks-wait-with-after.md`](adr/0038-tasks-wait-with-after.md): a Task names the Tasks it waits for with an `after:` line.
- [`adr/0039-evidence-in-a-handoff.md`](adr/0039-evidence-in-a-handoff.md): a completing Handoff carries the Evidence of its Task.
- [`adr/0040-a-change-review-before-the-pull-request.md`](adr/0040-a-change-review-before-the-pull-request.md): one Change review of a plan before its pull request.
- [`adr/0041-a-stronger-model-for-a-blocked-task.md`](adr/0041-a-stronger-model-for-a-blocked-task.md): a person may retry a Blocked Task on the next model of `claude.models`.
- [`adr/0042-a-gate-on-shell-commands.md`](adr/0042-a-gate-on-shell-commands.md): the sessions `bfc` starts pass their shell commands through a gate that refuses a short list and asks no model.
- [`adr/0043-macos-after-the-merge.md`](adr/0043-macos-after-the-merge.md): macOS is tested after the merge, not on pull requests.
- [`adr/0044-the-first-mate.md`](adr/0044-the-first-mate.md): the First mate, one agent the developer talks to in the Desktop app.
- [`adr/0045-bfc-completes-the-task-after-the-merge.md`](adr/0045-bfc-completes-the-task-after-the-merge.md): `i` completes a Task only after its commits are merged, so a conflict can release it.
- [`adr/0046-rigor-levels.md`](adr/0046-rigor-levels.md): a plan's rigor is `quick`, `default` or `careful`; bfc knows the names, the difference is text in the skill, and `quick` skips the Change review.
- [`adr/0047-a-blocked-task-waits-for-its-answer.md`](adr/0047-a-blocked-task-waits-for-its-answer.md): a Blocked Task is a Paused Task whose Handoff names an open Question to the author; the runner skips it and `bfc reply` restarts the work.
- [`adr/0048-worktrees-outside-the-git-directory.md`](adr/0048-worktrees-outside-the-git-directory.md): the worktrees of Tasks live in `~/.beforecode/worktrees/<clone>`, outside `.git`, where Claude Code refuses to write.
- [`adr/0049-gates-in-the-developers-words.md`](adr/0049-gates-in-the-developers-words.md): an agent carries out a Gate that the developer asked for in words, which `bfc` checks; one step approves one's own draft.
- [`adr/0050-usage-stays-in-the-clone.md`](adr/0050-usage-stays-in-the-clone.md): each session `bfc` starts leaves a line with its tokens and cost in a log of the clone, never in the Plans ref.
- [`adr/0051-what-a-session-starts-with.md`](adr/0051-what-a-session-starts-with.md): the tools, effort, skills and MCP servers of each role, set by the team or by one developer.
- [`adr/0052-the-desktop-app-on-electron.md`](adr/0052-the-desktop-app-on-electron.md): the Desktop app is built on Electron with React, in place of a web view of each system.
- [`adr/0053-installers-and-updates-for-the-desktop-app.md`](adr/0053-installers-and-updates-for-the-desktop-app.md): the Desktop app is installed by packages, updates itself and shares one `bfc`.
- [`adr/0054-the-conversation-is-the-start-screen.md`](adr/0054-the-conversation-is-the-start-screen.md): the Desktop app opens on the conversation with the First mate, with each plan once at its left, and has one color for what waits.
- [`adr/0055-crewmates.md`](adr/0055-crewmates.md): the session of a Task is a Crewmate; `bfc crew` lists them and prints their work, which the Desktop app shows after a click.
- [`adr/0056-the-first-mate-wakes-when-nobody-else-goes-on.md`](adr/0056-the-first-mate-wakes-when-nobody-else-goes-on.md): an answer wakes the First mate only when no runner, Task or open Grill round goes on with it, and it repeats no open Question.
- [`adr/0057-steer-and-stop-a-crewmate.md`](adr/0057-steer-and-stop-a-crewmate.md): the developer and the First mate say something to a Crewmate while it works, and stop it with its session and work kept.
- [`adr/0058-crewmates-report.md`](adr/0058-crewmates-report.md): a Crewmate ends each turn with a report, and a stuck one is helped by the First mate once before its Task is Blocked.
- [`adr/0059-commands-behind-rtk.md`](adr/0059-commands-behind-rtk.md): in the sessions `bfc` starts, `rtk <command>` is permitted and refused as `<command>` is.
- [`adr/0060-a-question-without-a-plan-and-a-cost-limit.md`](adr/0060-a-question-without-a-plan-and-a-cost-limit.md): a Crewmate answers a question without a plan in a worktree from which nothing ships, and each Crewmate has a cost limit that only the developer lifts.
- [`adr/0061-room-and-the-limit-of-the-subscription.md`](adr/0061-room-and-the-limit-of-the-subscription.md): Crewmates start when the computer has room, and wait when the limit of the subscription is used up.
- [`adr/0062-the-runner-works-several-plans-at-once.md`](adr/0062-the-runner-works-several-plans-at-once.md): one runner works several plans at once, which take turns for room with the steps after the last Task.
