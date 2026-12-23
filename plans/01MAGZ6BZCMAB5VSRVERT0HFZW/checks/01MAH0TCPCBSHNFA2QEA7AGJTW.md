---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:38:23Z
agent: claude-code
plan: 01MAGZ6BZCMAB5VSRVERT0HFZW
pr: 310
head_sha: 9ce78bec07d079b0bc663fe5e0e7aa9d064d4fce
base_sha: 2657671ce772420fe9249dc0e8658261cb120245
plan_blob: 074a4ee70b35b36a8d52e1229c9121684704315b
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: cannot-verify
  AC-9: met
out_of_scope:
  - 'internal/shellgate/shellgate.go: step 1 now also refuses commands in a loop, a condition or a group and behind stacked wrappers, although the plan excludes any change to what step 1 refuses (asked in 01MAH0HB787YPJNWH6BDQF6YAE, not yet answered).'
  - 'internal/shellgate/shellgate.go: program names are compared in lower case, so step 1 now also refuses forms such as `GIT push -f`, which the plan excludes and the open Question does not mention.'
---

**8 met, 0 not met, 1 could not verify.**

| AC | Status | Reason |
| --- | --- | --- |
| AC-1 | met | The reviewer and its use of the Claude Code adapter are gone from `cmd/bfc/hookshell.go`; the hook tests assert that Claude Code is never started. |
| AC-2 | met | `refused_test.go` covers every command of the table alone, joined, behind `env` and `NAME=value`, in `bash -c` and in `bfc evidence run --`; the refusal names the command, group and `gate.allow` entry. |
| AC-3 | met | `git branch`, `remote`, `stash`, `worktree`, `clean` and `gh` pass in their show and list forms, with tests. `git config --global` is refused also when it only reads, as the plan's table says. |
| AC-4 | met | The fixture has 43 commands without personal data; the test expects only the `sed` script with an outside path to be denied, and T-1 recorded it passing. |
| AC-5 | met | The cases of the fixed denials, outside paths and other sessions are unchanged apart from a helper that replaces `AllowedBy` in the heredoc tests; the removed tests belong to the reviewer and the old allow list. The Ubuntu test job passes. |
| AC-6 | met | Step 1 runs before `gate.allow` is read, and the config comes from the default branch; a test widens the worktree's config without effect. |
| AC-7 | met | `gate.model` still parses, `bfc doctor` warns, and only the pull-request session is permitted `gh pr create`; all tested. |
| AC-8 | cannot-verify | The pull request reports a real run with 8 `gate.log` lines and no verdict of a model, but the diff cannot show it and no Evidence records it. |
| AC-9 | met | Go code outside tests: 300 lines came and 337 went, as the pull request says. |

**Out-of-scope changes**

- `internal/shellgate/shellgate.go`: step 1 now also refuses commands in a loop, a condition or a group and behind stacked wrappers, although the plan excludes any change to step 1 (Question 01MAH0HB787YPJNWH6BDQF6YAE is open).
- `internal/shellgate/shellgate.go`: program names are compared in lower case, so step 1 now also refuses forms such as `GIT push -f`; the open Question does not mention this.
