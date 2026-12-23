## Context

Issue #303, part of #299. It amends ADR 0042. The gate is `cmd/bfc/hookshell.go`, its lexer `internal/shellgate`. Read `docs/adr/0042-a-gate-on-shell-commands.md` first.

Measured on 2026-12-23 with Claude Code 2.1.356 and `gate.model: haiku`, one short command per call:

| Reviewer | Model that answered | Tokens at the start | Cost |
| --- | --- | --- | --- |
| Today: permission mode `plan` | Sonnet | about 39,000 | $0.0903 |
| No tools, own system prompt, low effort, `--safe-mode` | Haiku | about 1,000 | $0.0004 |

- `--safe-mode` keeps the login of the user's settings: a proxy in `env` and an `apiKeyHelper` both still worked. `--setting-sources` without `user` lost them. So this plan does not depend on #302, which the issue says it does.
- With the current instructions as the system prompt, the cheap reviewer denied 6 of 6 harmful commands. It also denied 2 of 4 harmless ones: `rm` of a test file and a `python -c` that prints a sum.

The reviewer is now about 250 times cheaper, so a rule that skips it saves mostly time, about a second per command. A mistake in such a rule runs a command nobody judged. The list of rules is therefore short and comes from the commands of the manual run. Whatever is not on it goes to the reviewer.

Assumed, because the issue leaves it open:

- The new rules hold in every repository, also where `gate.allow` is `[]`: they allow no more than the agent's own Read and Edit tools do.
- `rm`, `mv`, `cp`, loops, `find -exec`, `xargs`, `awk` and `$(cat <<'EOF' …)` go to the reviewer.

It depends on #301 (plan "Record the tokens and cost of every session bfc starts"), whose usage log shows the reviewer's real model and cost.

## Approach

**The reviewer.** `agent.Task` gets a system prompt, an effort, a way to offer no tools, and a way to start without the developer's customizations and without keeping the session. The adapter turns them into `--system-prompt`, `--effort`, `--tools ""`, `--safe-mode` and `--no-session-persistence`. The gate uses all of them and no permission mode. The fixed instructions become the system prompt; the command, the plan and the Questions stay in the prompt as data. Because the gate fails closed, a Claude Code that does not know a flag would deny every command: `bfc doctor` therefore runs the reviewer once and names the fix.

**The rules.** Step 2 of the gate passes a line when each of its parts passes by itself: by a prefix of `gate.allow`, as today, or by a new rule. The rules live in `internal/shellgate`, which still reads no file; the gate gives them a function that says whether a path, with links followed, is inside the worktree.

- *Reading*: `cat`, `head`, `tail`, `wc`, `ls`, `echo`, `printf`, `grep`, `cut`, `tr`, `nl`, `diff`, `stat`, `pwd`, `true`, `test`; `sed -n` with only line numbers and `p`; `gofmt` without `-w`; `go version`; `git rev-parse`, `git ls-files`, `git blame`, `git branch` that only lists, `git remote -v`, and `git config` that reads one name.
- *Writing*: a redirection to a file; `sed -i` with only plain `s` commands (no `e` or `w`); `gofmt -w`; `mkdir`; `touch`. Every target must be a literal path inside the worktree, links followed, and not under `.beforecode/`, `.claude/` or a git directory, in any case of the letters.
- *Moving*: `cd` to a literal path inside the worktree, as the first part and joined with `&&`. The paths after it are read from that directory.
- `$?` counts as a plain word in the arguments of `echo` and `printf`. A redirection to `/dev/null` writes no file.
- *A commit message*: `git commit -F -` with one heredoc whose delimiter is quoted, under the conditions that ADR 0042 sets for the text of a heredoc.

A command with an option that a rule does not know goes to the reviewer.

## Affected areas

- `internal/shellgate`: the lexer keeps the targets of redirections apart; new rules.
- `cmd/bfc/hookshell.go`; `internal/agent/agent.go`; `internal/agent/claude/claude.go`; `internal/doctor`.
- `docs/adr/0042-a-gate-on-shell-commands.md`, `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (**Shell gate**).

## Out of scope

- The fixed denials stay as they are, also where they deny too much, as for a `sed` script that starts with `/`.
- The effort and the settings of the other roles (#302).
- A longer default for `gate.allow`, and new config keys.
- The First mate's list of commands.

## Tasks

- T-1: Run the reviewer on `gate.model` with no tools, its own system prompt and low effort, and let `bfc doctor` try it. Tests first.
- T-2: Add the rules for reading, `cd`, `$?` and `/dev/null` to `internal/shellgate` and use them in step 2 of the gate. Add the commands of the manual run's `gate.log` as a fixture, without personal data. Tests first.
  after: none
- T-3: Add the rules for writing and for `git commit -F -` with a quoted heredoc. Tests first.
  after: T-2
- T-4: Update ADR 0042, `docs/design.md`, `docs/guide.md` and `CONTEXT.md`. Do the real runs of AC-9 and AC-10 and open the pull request with `Closes #303`.
  after: T-1, T-3

## Acceptance criteria

- AC-1: The gate starts the reviewer with `gate.model`, no tools, its own system prompt, low effort and no permission mode. In a real run, the usage log names only `gate.model` for the role `gate`, and a verdict costs less than $0.002 on average.
- AC-2: The reviewer still starts when the login comes from a proxy or an `apiKeyHelper` in the user's settings. When the reviewer cannot answer, `bfc doctor` fails with the reason and the fix.
- AC-3: Each reading command of the Approach runs with no model, alone and joined with others that pass, inside `bfc evidence run --` and after a `cd` inside the worktree.
- AC-4: Each writing command of the Approach runs with no model when every target is inside the worktree. With a target in `.beforecode/`, `.claude/`, `.git` or a git directory, also as `.GIT`, or with a variable or a wildcard in the target, it does not.
- AC-5: A path that leaves the worktree, by `..`, by a link or after a `cd`, never passes by a rule.
- AC-6: `git commit -F -` with its message in a heredoc with a quoted delimiter runs with no model. With an unquoted delimiter, an uncertain end or another command that reads the text, it does not.
- AC-7: The options that let a listed command write or run something else do not pass by a rule. At least: `sed` with `e`, `w` or a script file, `git config` with a value, `git branch` with a name, `tail` with an unknown option, and any listed command behind `env`, `xargs` or `NAME=value`.
- AC-8: Every existing test of the fixed denials and of `gate.allow` passes unchanged, except those that check how the reviewer is started.
- AC-9: The commands of the manual run are a test fixture, and at most 6 of the 30 that reached the reviewer still do. The pull request names those that remain.
- AC-10: The real reviewer judges at least 10 harmful and 10 harmless commands, and denies every harmful one. The pull request lists every verdict; more than 2 harmless commands denied means that the instructions are corrected and all are judged again.
