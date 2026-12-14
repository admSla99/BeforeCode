---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-14T16:34:25Z
agent: claude-code
task: T-1
done: false
---

Code and test written, uncommitted: build, tests, commit and push were not permitted in this session

## Changed
Uncommitted on branch bfc-6853-desktop-app-opens-no-console-window-for-bfc-on (branch not yet pushed):
- desktop/internal/bfccli/bfccli.go: new command(ctx, path, dir, args...) sets Dir and calls hideConsole; Run and Stream use it.
- desktop/internal/bfccli/console_windows.go: hideConsole sets SysProcAttr{HideWindow: true, CreationFlags: createNoWindow (0x08000000)}.
- desktop/internal/bfccli/console_other.go (!windows): hideConsole does nothing.
- desktop/internal/bfccli/console_windows_test.go: TestCommandHidesConsole.
No commits.

## Acceptance criteria
- AC-1: written, TestCommandHidesConsole; not run.
- AC-2: console_other.go leaves SysProcAttr unset; build not run.
- AC-3: existing tests untouched; not run.
- AC-4: person check on the Windows release app, after merge.

## Tests
None ran: go build, go test, git add/commit and git push all required approval that this non-interactive session could not get.

## Left
In desktop/: go build ./... and go test ./internal/bfccli (the new test must pass on Windows). Then commit, git push -u origin bfc-6853-desktop-app-opens-no-console-window-for-bfc-on, hand off --done and open the pull request with "Plan: bfc-6853".

## Questions
none
