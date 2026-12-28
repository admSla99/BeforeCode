## Context

Opening a plan takes about 3 s in the Desktop app (click in the left bar) and is to take under 0.5 s there and in the TUI (Enter), also on the first open, on the developer's Windows computer. The time is until the text of the plan shows. Nothing below is measured yet.

From reading the code: `bfc show --json` (`cmd/bfc/show.go`) starts some 30 to 45 `git` processes. `readPlanFiles` (`cmd/bfc/check.go`) lists and reads each directory of the plan on its own, the events are read up to three times, and `store.ObjectID` costs more. For a plan `in-progress`, `showMerges` also waits for `gh`. The Desktop app does not use `merged_prs` or `counted_prs`; it takes the pull request steps from `bfc work`. The TUI reads the same files in `tuiPlans.Detail` (`cmd/bfc/tui.go`), shows the state of the pull requests (`detailMerges`, `cmd/bfc/tuicheck.go`) and offers `d` (done) from it.

Decided in the Grill:

- The app asks for a plan without its pull requests through a new flag of `bfc show`; `bfc show` without it prints what it prints today.
- Only opening a plan gets faster.
- No cache of opened plans in the app.
- When the changes below do not reach 0.5 s, the work goes on until they do, without a `bfc` process that keeps running (ADR 0008).

Assumed, not asked: the flag is `--no-prs`; the limit of the process test is 12.

## Approach

1. Measure first: a script times both opens, in the app from the click and in the TUI from Enter until the text shows, on the largest plan of this repository and on its largest plan `in-progress` (without one, a plan set up as `in-progress` with an open pull request in a test clone). Its numbers before the change go into the pull request.
2. Read the plan's directory once per command: one `ls-tree -r` and one `cat-file --batch`, both at the same tip. Messages, checks, Handoffs, events, reviews, `plan.md`'s object ID and the created time come from that one read. `bfc show` and the TUI detail use it.
3. `bfc show --no-prs` starts no `gh` and leaves `merged_prs` and `counted_prs` out for a plan `in-progress`. The Desktop app passes it.
4. In the TUI, the detail shows without waiting for `gh`; a command reads the pull requests afterwards. On the first read, `d` is not available and the screen says it is reading pull requests. On a later read (after a sync, a change of plans or 2 minutes) the last known state stays and `d` stays available. `d` still reads the merges again before it writes, as today.
5. A test counts the `git` processes of `bfc show` and of the TUI's detail, so a later change cannot bring them back.

## Affected areas

- `cmd/bfc`: `show.go`, `check.go`, `handoff.go`, `tui.go`, `tuicheck.go` and their tests.
- `internal/store`: reading a plan's directory at once, and a way for tests to count `git` processes.
- `internal/tui`: the detail's state while pull requests are read.
- `desktop/src/main/service.ts` and its tests.
- `docs/design.md` (the flag), `docs/tui.md` (the detail while it reads).

## Out of scope

- The plan list, the Inbox and opening a repository.
- A cache of opened plans in the Desktop app.
- A daemon or any `bfc` process that keeps running.
- The data format of the Plans ref.

## Tasks

- T-1: Write the measuring script and record the times before any change, for both plans in the app and the TUI.
- T-2: Read a plan's directory once in `bfc show` and the TUI detail, with the test that counts `git` processes. Tests first.
- T-3: Add `bfc show --no-prs`, pass it from the Desktop app, and document it. Tests first.
  after: T-2
- T-4: Show the TUI detail before the pull requests are read, with the `d` behaviour above. Tests first.
  after: T-2
- T-5: Measure again, speed up further until every time is under 0.5 s, and write the numbers before and after into the pull request.
  after: T-1, T-3, T-4

## Acceptance criteria

- AC-1: On the developer's Windows computer, the text of the largest plan shows in under 0.5 s after a click in the Desktop app, on the first open.
- AC-2: The same holds in the TUI after Enter.
- AC-3: AC-1 and AC-2 hold for the largest plan `in-progress`.
- AC-4: The pull request shows the times before and after, taken by the script for both plans in the app and the TUI.
- AC-5: A test fails when `bfc show` starts more than 12 `git` processes for a plan with several Messages, events, Handoffs, checks and reviews, and the count does not grow with more files.
- AC-6: A test fails in the same way for opening that plan in the TUI.
- AC-7: `bfc show` and `bfc show --json` without `--no-prs` print the same as before for the same plan.
- AC-8: `bfc show --json --no-prs` of a plan `in-progress` starts no `gh` and prints no `merged_prs` or `counted_prs`; the Desktop app opens plans with this flag.
- AC-9: In the TUI, while the pull requests of a plan `in-progress` are read for the first time, the plan's text shows, the screen says it is reading them and `d` does not offer done; after the read, `d` behaves as today.
- AC-10: While they are read again, the last known state stays on screen and `d` stays available.
