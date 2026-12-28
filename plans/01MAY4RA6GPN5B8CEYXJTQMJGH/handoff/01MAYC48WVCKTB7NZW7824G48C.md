---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T13:06:09Z
agent: claude-code
model: sonnet
task: T-5
done: true
checks:
  - command: node desktop/scripts/measure-open.mjs --tip 0ce6f52ab8360925562f02944f7debcec295631e
    result: passed
    rejects: false
    output: |-
      Code at 4e65442f, Plans ref at 0ce6f52ab8360925562f02944f7debcec295631e, 5 first opens each, in seconds.

      | Plan | Open | Median | Fastest | Slowest | All runs |
      | --- | --- | --- | --- | --- | --- |
      | bfc-8dfc (done, 145 KiB) | Desktop app, click | 0.28 | 0.27 | 0.28 | 0.27, 0.28, 0.27, 0.28, 0.28 |
      | bfc-8dfc (done, 145 KiB) | TUI, Enter | 0.19 | 0.17 | 0.19 | 0.19, 0.19, 0.17, 0.17, 0.19 |
      | bfc-pn5b (in-progress, 17 KiB) | Desktop app, click | 0.30 | 0.30 | 0.30 | 0.30, 0.30, 0.30, 0.30, 0.30 |
      | bfc-pn5b (in-progress, 17 KiB) | TUI, Enter | 0.19 | 0.19 | 0.20 | 0.20, 0.19, 0.19, 0.19, 0.19 |
  - command: node desktop/scripts/measure-open.mjs
    result: passed
    rejects: false
    output: |-
      Code at 4e65442f, Plans ref at 41489fbe594f1d489c4b2b93dce31a902e288caf, 5 first opens each, in seconds.

      | Plan | Open | Median | Fastest | Slowest | All runs |
      | --- | --- | --- | --- | --- | --- |
      | bfc-8dfc (done, 145 KiB) | Desktop app, click | 0.28 | 0.27 | 0.29 | 0.28, 0.29, 0.29, 0.27, 0.28 |
      | bfc-8dfc (done, 145 KiB) | TUI, Enter | 0.19 | 0.19 | 0.21 | 0.19, 0.21, 0.19, 0.19, 0.19 |
      | bfc-pn5b (in-progress, 54 KiB) | Desktop app, click | 0.35 | 0.34 | 0.39 | 0.38, 0.34, 0.35, 0.34, 0.39 |
      | bfc-pn5b (in-progress, 54 KiB) | TUI, Enter | 0.19 | 0.19 | 0.19 | 0.19, 0.19, 0.19, 0.19, 0.19 |
---

T-5 is done: every plan now opens in under 0.5 s, so I changed no code. The pull request description needs to include the two tables below (AC-4). I also recorded them in empty commit `14d3b92e`.

Each figure is the median of 5 first opens in seconds, with the slowest in brackets.

**Same data before and after** (Plans ref `0ce6f52a`; "before" is T-1's run at `a4ca3aab` plus the script, "after" is `4e65442f`):

| Plan | Open | Before | After |
| --- | --- | --- | --- |
| `bfc-8dfc` (largest, done, 145 KiB) | Desktop app, click | 0.76 (0.77) | 0.28 (0.28) |
| `bfc-8dfc` | TUI, Enter | 0.54 (0.57) | 0.19 (0.19) |
| `bfc-pn5b` (`in-progress`, 17 KiB) | Desktop app, click | 2.30 (2.48) | 0.30 (0.30) |
| `bfc-pn5b` | TUI, Enter | 2.49 (2.52) | 0.19 (0.20) |

**Current data, after only** (Plans ref `41489fbe`, where `bfc-pn5b` has grown):

| Plan | Open | After |
| --- | --- | --- |
| `bfc-8dfc` (done, 145 KiB) | Desktop app, click | 0.28 (0.29) |
| `bfc-8dfc` | TUI, Enter | 0.19 (0.21) |
| `bfc-pn5b` (`in-progress`, 54 KiB) | Desktop app, click | 0.35 (0.39) |
| `bfc-pn5b` | TUI, Enter | 0.19 (0.19) |

**Checked**
- I ran `node desktop/scripts/measure-open.mjs` twice through `bfc evidence run`, once with `--tip 0ce6f52ab8360925562f02944f7debcec295631e` and once without. Both passed.
- This covers AC-1 to AC-3 on this computer. The pull request still has to show the numbers for AC-4.
- T-5 adds or edits no tests, and I did not rerun the test suites.

**Not measured**
- **Right after a sync:** T-2 noted, from reading the code, that the first open after the Plans ref changes starts about 5 more `git` processes. The script doesn't time that case.
- **Open pull request:** `bfc-pn5b` has none. Opening a plan no longer waits for `gh` in either the app or the TUI.
- **Daily use:** the script runs in a throwaway clone with syncing off.

The shell gate refused two of my commands: one used `cd ..`, and one was a `git push --dry-run`. I did not push.
