## Context

The runner (ADR 0037, `cmd/bfc/run.go`, `implementwork.go`) ends a plan once it has opened the pull request and run the automatic plan check (`autoCheck`). Nobody watches CI, and a finished Crewmate cannot be opened again, so a failed check waits for the developer. Infinitary reads checks without a model and wakes its Crewmate on a failure (`checkWatch.ts` of infinitary-apps).

Decided in the Grill:

- Only pull requests that the runner opened after this change are watched, until every check passes. Watching then ends.
- Every failed check starts a fix, and so does a conflict with `main` (merge `main` into the plan branch, resolve, push).
- One Crewmate does all tries of a pull request. It is shown, steered and stopped like any Crewmate, and the cost limit covers its tries together.
- A fix is reviewed before it is pushed, for a weakened test or a changed scope; under rigor `quick` it is not.
- A failure that the change did not cause may have its failed jobs run again once.
- 3 failed tries end in the Inbox. A try fails when CI fails again after its push, or when the review rejects the fix. Resolving a conflict is no try.
- A stuck fix Crewmate goes to the First mate once, then to the Inbox.
- Checks that have not finished after 2 hours end the watch, in the Inbox.
- A failed check outside GitHub Actions, whose log `gh` cannot read, goes to the Inbox without a fix.
- Someone else's push to the branch is watched too, and a fix goes on top of it.
- Running the plan again watches again with 3 new tries.
- A watch or a fix that a sleeping computer or a dead runner interrupted goes on by itself when the Desktop app or the TUI opens.
- Watching blocks no plan. A fix waits until the plan the runner works has ended, so this does not depend on `bfc-ayas`.
- The plan shows that CI is watched; it is ready to merge, and the First mate says so, only when the checks are green.
- The automatic plan check runs once, when the checks are green.
- Without any check after a few minutes the pull request is ready to merge.
- On by default; a developer turns it off in their personal config.
- The history of tries stays in the log on this computer and in the commits.

Assumed, not asked: "a few minutes" is 5; the personal key is `crewmate.ci_fix`, refused in the team file like `crewmate.auto_resume`; running failed jobs again is no try. A fix at the limit of the subscription waits as other work does (ADR 0061).

## Approach

1. After the pull request step the runner records the pull request as watched in `.git/beforecode/run/` and reads it with `gh pr view` and `gh pr checks`, without a model, every minute for 10 minutes and then every 2 minutes. The watch runs beside the queue of plans, and the runner stays alive while a watch stands. No daemon (ADR 0008).
2. On a failed check or a conflict the fix waits for the queue to have no running plan. It then works in a worktree of the plan branch with the tail of the failed log (`gh run view --log-failed`), in one kept session per pull request. It never pushes by itself and never force pushes: `bfc` runs the review of the fix and pushes.
3. The fix Crewmate reports done, stuck or decision (ADR 0058). A fix that needs a weakened test or a changed scope or criterion is reported as a decision.
4. What ends without green checks is a Blocked item of the plan in the Inbox, with the reason.
5. A new ADR amends ADR 0037 (the runner also pushes fixes and reruns failed jobs) and ADR 0035 (when the automatic plan check runs).

## Affected areas

- `cmd/bfc`: `run.go`, `runstate.go`, `implementwork.go`, a new file for the watch and the fix, the Inbox, `crew` and config commands, the shell gate's rules for the fix session.
- `internal/core` (state of a watch, the Inbox item), `internal/config` (the personal key).
- `internal/tui` and `desktop/src`: the watched state, the fix Crewmate, resuming on open.
- `AGENTS.md`, `CONTEXT.md`, `docs/design.md`, `docs/adr/`.

## Out of scope

- Comments of people and bots on the pull request.
- Pull requests opened by hand or from the pasted prompt, and those the runner opened before this change.
- Merging the pull request.
- Watching a pull request after its checks were green.
- Working several plans at once (`bfc-ayas`).
- Writing the history of tries to the plan.

## Tasks

- T-1: Watch the pull request the runner opened until its checks are green, beside the queue: record, reading times, no checks after 5 minutes, 2 hour bound, Inbox item, plan check at green, ready to merge only then, and the personal key that turns it off. Tests first, with a fake `gh`.
- T-2: Fix a failed check: one Crewmate per pull request, failed log, rerun once, 3 tries, checks outside GitHub Actions, a push by someone else, running the plan again. Tests first.
- T-3: Review a fix before its push, except under rigor `quick`, and count a rejected fix as a try. Tests first.
- T-4: Resolve a conflict with `main` the same way, without counting a try. Tests first.
- T-5: Send a stuck fix Crewmate to the First mate once and then to the Inbox. Tests first.
  after: T-2
- T-6: Resume a watch and a fix when the Desktop app or the TUI opens, and show the watched state and the fix Crewmate in both. Tests first.
  after: T-2
- T-7: Write the ADR and update `AGENTS.md`, `CONTEXT.md` and `docs/design.md`.
  after: T-3, T-4, T-5, T-6

## Acceptance criteria

- AC-1: A pull request of the runner with a failing check gets a fix pushed to its branch with no action of the developer, and the watch goes on.
- AC-2: While a pull request is watched, the plan shows that CI is watched and is not in the Inbox as ready to merge; with every check green it is, and watching ends.
- AC-3: After 3 failed tries the plan is in the Inbox as Blocked with the reason, and no fourth try starts. A review that rejects a fix counts as a try; a resolved conflict does not.
- AC-4: All tries of one pull request run in one Crewmate, which can be steered and stopped, and its cost limit counts them together.
- AC-5: A fix is pushed only after a review passed it, except under rigor `quick`. A fix that needs a weakened test or a changed scope is not pushed and goes to the developer.
- AC-6: For a failure the change did not cause, the failed jobs are run again at most once.
- AC-7: A conflict with `main` is resolved by merging `main` into the plan branch and pushing; nothing is force pushed.
- AC-8: A failed check whose log `gh` cannot read puts the plan in the Inbox and starts no fix.
- AC-9: Checks still unfinished after 2 hours put the plan in the Inbox; no check at all after 5 minutes makes the pull request ready to merge.
- AC-10: After another person's push to the branch the new head is watched, and a fix goes on top of it.
- AC-11: Running a plan that is in the Inbox for its CI watches it again with 3 new tries.
- AC-12: After the runner was killed during a watch or a fix, opening the Desktop app or the TUI goes on with it.
- AC-13: While one plan is watched, the runner works the next plan; a fix starts only when no plan is running.
- AC-14: A stuck fix Crewmate wakes the First mate once; if it stays stuck, the plan is in the Inbox.
- AC-15: With `check.run: auto` the plan check of a watched pull request runs once, after its checks are green.
- AC-16: With `crewmate.ci_fix off` in the personal config no pull request is watched and the runner behaves as before; the key in the team file is refused.
- AC-17: A pull request that the runner did not open, or opened before this change, is not watched.
