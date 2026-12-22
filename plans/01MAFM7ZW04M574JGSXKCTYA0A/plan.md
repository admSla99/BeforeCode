## Context

Issue #300, the first slice of #299. The hook `bfc hook shell` (ADR 0042) judges the Bash commands of the sessions `bfc` starts. For the First mate (`BFC_RUN=firstmate`) it calls `firstmateAllows` in `cmd/bfc/firstmate.go`: every part of the line must be `bfc` with a command of the preset, without a substitution or a redirection.

`shellgate.Parse` does not know heredocs. It skips `<<`, takes the delimiter as a word and reads the lines of the text as commands. So `bfc edit <id> --intent --stdin <<'EOF'` with an Intent is denied, always. The denial says only that the First mate runs the `bfc` commands of ADR 0044, which this is.

Checked with real Claude Code 2.1.356 in permission mode `dontAsk` with `Bash(bfc edit:*)` allowed: it runs the heredoc, also with backticks, `$`, `|` and `>` in the text, and with a second allowed command after it. So only the hook stands in the way.

The danger is the other direction. A text the gate skips is a text nobody judges. If the gate and the shell disagree on where the text ends, or if a command runs the text (`bash <<'EOF'`), an agent could hide a force push in it.

Assumed, not yet grilled:

- Commands of a Task benefit too: `bfc handoff … <<'EOF'` then takes the fast path of `gate.allow` instead of the reviewer.
- `git commit -F -` with a heredoc waits for #303.

## Approach

**Certain or as before.** `Parse` first reads the line with heredocs as data. It keeps that reading only when all of this holds; otherwise it reads the line as today and also sets `Dynamic`, so the line never takes the fast path:

- Every part of the line is a plain `bfc` command: the word `bfc` first, and no `bfc evidence run`, which runs another command.
- The delimiter, without its quotes, has only letters, digits and `_`.
- Outside the texts the line has no substitution or `$`, no group in parentheses, no `[`, no comment, no carriage return, and no newline inside quotes or after a backslash while a heredoc is open. In these the shell may take `<<` or the end of the text for something else.
- The text ends with a line that is exactly the delimiter (with `<<-`, after leading tabs). An earlier line that equals it only without its blanks makes the reading uncertain.
- With an unquoted delimiter the text has no `$`, backtick or backslash, which the shell would expand.

The words of the line leave the text out, so neither the fixed denials nor the path check read a sentence as a path or a command. Several heredocs on one line are read in their order.

**The refusal.** `firstmateAllows` also returns what does not pass. The message names the command or the part of the line, lists the commands of the preset, and shows the form for text: `bfc edit <id> --intent --stdin <<'EOF'`, the text, `EOF` alone on its line.

**The skill.** `firstmate` shows that form where it now says "with the Intent on stdin".

Rejected: skipping the text of every heredoc, because `bash <<'EOF'` runs it; and a new `bfc` command that takes the Intent as an argument, because quoting a long text in a shell fails on its first apostrophe.

## Affected areas

- `internal/shellgate/shellgate.go` and its test.
- `cmd/bfc/firstmate.go`, `cmd/bfc/hookshell.go`, `cmd/bfc/firstmate_test.go`, `cmd/bfc/hookshell_test.go`.
- The `firstmate` skill in `.beforecode/skills/`, which is also built into `bfc`.
- `docs/adr/0042-a-gate-on-shell-commands.md` and `docs/design.md`: heredocs and the refusal.

## Out of scope

- The default list of `gate.allow`, the fixed denials and the reviewer's prompt.
- Heredocs of commands other than `bfc`.
- The list of commands the First mate may run.
- What the First mate writes into an Intent.

## Tasks

- T-1: Read heredocs in the shell gate as the Approach says, make the First mate's refusal say what passes and show the heredoc form in its skill, with tests written first, and update ADR 0042 and the design. Run one real First mate turn in a test repository. Open the pull request with `Closes #300`.

## Acceptance criteria

- AC-1: In a First mate session the hook lets `bfc edit <id> --intent --stdin` pass with a text in a heredoc with a quoted delimiter, also when the text has backticks, `$`, quotes, `;`, `|`, `>`, absolute paths and lines that look like commands. A second command after the heredoc passes only when the First mate may run it.
- AC-2: With any command on the line that is not a plain `bfc` command, such as `bash <<'EOF'`, `bfc list <<'EOF' | sh` or `bfc evidence run -- sh <<'EOF'`, a force push, a Gate and a write to `refs/beforecode/` in the text are denied as before.
- AC-3: For each uncertain case that the Approach lists, a command after the point where the shell ends the text is judged: it is denied when it is a fixed denial, and the line does not take the fast path of `gate.allow`.
- AC-4: In a Task's session `bfc handoff` with its note in a quoted heredoc passes through `gate.allow` without the reviewer.
- AC-5: A refusal to the First mate names what does not pass, the commands that do and the heredoc form.
- AC-6: `bfc prime firstmate` shows the heredoc form and stays within 8 kB.
- AC-7: With real Claude Code, one message to `bfc firstmate` in a test repository creates a plan whose Intent quotes the message word for word. The pull request records the run.
