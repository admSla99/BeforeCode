# ADR 0042: A gate on the shell commands of the sessions bfc starts

Date: 2026-12-17. Status: accepted. Decided by the maintainer after a Grill of the questions in #255. Amends the PreToolUse hook of [ADR 0011](0011-gates-for-people-and-the-edit-hook.md). Changed by the maintainer on 2026-12-23 (#303): a short table replaces the allow list and the reviewer model; and again on that day (#314): only a word that can lead somewhere is a path. Since [ADR 0051](0051-what-a-session-starts-with.md) of the same day the fixed denials hold for the First mate too, except the Gates it takes in its developer's words, and with `commands: all` so does the table. Amended on 2026-12-23 (#327): the fix session of the Change review is marked and allowed like a Task's. Amended by [ADR 0059](0059-commands-behind-rtk.md) on 2026-12-25: a command behind `rtk` is judged as that command. Amended by [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) on that day: the session of a crewmate for a question is marked `crew/<ID>` and allowed like a Task's, with a harder rule that `gate.allow` cannot lift.

## Context

The edit hook blocks `Edit`, `Write`, `MultiEdit` and `NotebookEdit`; Bash is not blocked (`docs/design.md`). An agent that nobody watches ([ADR 0037](0037-the-runner.md)) can force-push, write to `refs/beforecode/`, change files outside its worktree or push code, and nobody sees it until later. A worktree per Task ([ADR 0036](0036-a-worktree-per-task.md)) limits what an edit reaches, not what a command reaches.

The first version let a list of prefixes run and asked a model about every other command. In a manual run (#299) it asked 30 times for 43 commands. That cost about $2.44, against $1.09 for the Tasks it guarded. None of the 30 was dangerous: of 4 refusals, 2 were mistakes about `bfc push` and 2 were about code written before the plan's author had answered, which the Change review judges.

## Decision

- `bfc setup claude` adds a second PreToolUse hook, on `Bash`: `bfc hook shell`. It applies only to the sessions `bfc` starts, which `bfc` marks with `BFC_RUN` in their environment. A developer's own Claude Code session follows its own permission settings.
- **A command runs unless a rule refuses it.** The gate asks no model and uses no tokens.
  1. **Always refused**, whatever the config says: force pushes, pushes to the default branch, writes to `refs/beforecode/` other than through `bfc`, Gates (already refused inside an agent by ADR 0011), and commands that name paths outside the session's worktree.
  2. **Refused unless `gate.allow` lists it**:

     | Group | Commands |
     | --- | --- |
     | Sends or loads over the network | `curl`, `wget`, `ssh`, `scp`, `sftp`, `rsync`, `nc`; every other `git push`; `gh`, except to view, list or show a status |
     | Changes the machine | `sudo`, `powershell`, `pwsh`, `cmd`, `reg`, `setx`, `taskkill`, `pkill`, `killall`; `git config` with `--global` or `--system`; an install with `npm` and `-g` |
     | Changes what the clone shares with the developer | `git stash`, `git clean`, `git gc`, `git update-ref`, `git worktree`, `git remote` and `git branch`, except to show or list |
     | Publishes | `npm publish`, `cargo publish`, `docker push` |

- **Which words name a path** (#314). The gate sees words, not what a program does with them, so a comment, a pattern or a route can look like a path. A word, or the value of a `--flag=value`, is a path when
  - it has a drive (`C:/x`) or a `..` segment;
  - it is `~`, `~/…`, `~name` or `~name/…`; `~5 files` is text;
  - it is `/` alone, or it starts with a slash and its first part, after any number of slashes, is one of these: a system directory of Linux, macOS or the shell of Git for Windows (a fixed list, such as `/etc`, `/home`, `/tmp`, `/usr`, `/Users`, `/mingw64`); on Linux and macOS, a name that exists in `/`; on Windows, a drive that exists (`/c/x`), or a server or device (`//server/share`);
  - its first part is a pattern of the shell (`*`, `?`, `[a-z]`, `{a,b}`) that matches such a name, as in `rm -rf /*` or `/e*`, or the root itself, as `/.`, `/.*` and the `/:/mnt` of a mount. A word with a backslash is no such pattern: `'/\*'` is one for `grep`;
  - its first part holds a variable or a command that the shell replaces, as in `rm -rf "/$DIR"` or `/$(ls)/x`: when it is empty, the path is the root.

  A backslash counts like a slash, but names no drive: `\d` and `\b` are patterns. The `/*` or `/**` that opens a comment is no path either: it is the first word of its command, as a line of a heredoc is read, and a later word closes it with `*/`. As the argument of a command it always is one. Every other word is text: `//`, `/api/users`, `/func main/`. The list is fixed because on Windows Go does not see the `/etc` and `/tmp` of the shell of Git. A path is refused when it leads outside the worktree, links followed, whether the file exists or not.
- The session that opens the pull request may also run `gh pr create`.
- **A command that passes is allowed explicitly only in the session of a Task and in the fix session of the Change review** (`BFC_RUN=<Short ID>/review-fix`, [ADR 0040](0040-a-change-review-before-the-pull-request.md), #327): both change and commit code, and nobody is there to approve a command. In every other session it gets no decision, because an allow would override the session's own list of tools.
- Each command of a line is judged, by both rules: split at `;`, `&`, `&&`, `||`, `|` and newlines, in a loop or a condition, behind `env` or `NAME=value`, in `bash -c "…"`, behind `bfc evidence run --` and behind `rtk` (ADR 0059). A `#` may start a comment or be text, as in `${line%% #*}`: the line after each one is judged as if it started afresh, so a quote in a comment hides no command.
- `gate.allow` in `.beforecode/config.yaml` lists exceptions to the table by the words a command starts with; it is empty by default. The gate reads it from the default branch's committed copy, which the session cannot change. `gate.model` does nothing; the key stays valid so that no new config version is needed, and `bfc doctor` says to remove it.
- **The text of a heredoc** (#300) is data, and no part of the command, only when every part of the line is a plain `bfc` command (not `bfc evidence run`) and it is certain where the shell ends the text: a delimiter of letters, digits and `_`; an end line that is exactly the delimiter, with no line before it that differs only in blanks; no substitution, variable, group, `[`, comment or carriage return on the line; no line break in quotes or after a backslash once the heredoc is open; and, with an unquoted delimiter, no `$`, backtick or backslash in the text. In every other case its lines are judged as commands, because a shell may run them (`bash <<'EOF'`).
- **A refusal to the First mate** (#300) names what does not pass, the commands of its preset ([ADR 0044](0044-the-first-mate.md)) and the heredoc form for a text, so that one corrected call passes.
- A refusal names the command, its group and the entry of `gate.allow` that would permit it, with the instruction not to reach the same effect another way. The Crewmate of a Task that cannot go on without it reports `stuck` with the command and the reason ([ADR 0058](0058-crewmates-report.md), #356); when the First mate does not help, the Task is Blocked in the Inbox with that report. The other sessions have no Task: they say in their last answer which command was refused and why, and the fix session leaves the finding.
- Every verdict is logged in `.git/beforecode/run/<Short ID>/gate.log`: the command, the step that decided, the verdict and its reason.

## Considered options

- **Fixed denials, an allow list, then a reviewer model that fails closed.** The first version. It costs a call and waits for almost every line of a real agent, and it refused nothing dangerous.
- **The same with a cheaper reviewer.** Without tools and with its own system prompt one verdict cost $0.0004 instead of $0.09, and it refused 6 of 6 harmful commands, but also 2 of 4 harmless ones. It keeps the prompt, the time limit and a call that can fail and stop the run.
- **More rules for what may run without the model.** Rejected: each rule for a program and its options is a place for a mistake, and the list never ends.
- **Ask a person.** Nobody watches an unattended run.
- **A short table of refusals (chosen).** One can read it in a glance, and it costs nothing.

## Consequences

- A harmful command that is not in the table runs. So does one that the gate does not see: started by a script or a program such as `xargs`, `timeout` or `python`, behind an option of `time` or `command`, or in backticks or a substitution inside double quotes. An agent can already write any code in its worktree and run it with `go test`, so a model that reads the command line guarded little more. The gate stops an agent's mistakes, not one that tries to get around it. What is left against that is the worktree, the Change review and the pull request that a person merges.
- The rule for paths does not see, and so runs: a new file directly in the root (`/x`); on Windows, an unusual directory or file in the root of Git for Windows, a directory in the root of a drive without the drive (`\Windows`), and a known name in another case (`/ETC`, `\users`); the root written as `//`, which is also an empty comment, and on Windows as the mount `/.:/mnt`; the forms `~-`, `~+` and `~1` of the shell; a pattern with a character class (`/[[:alpha:]]*`), with braces inside a name, with a range, with an empty part or with a longer path in them (`/e{tc,x}`, `/{c..d}`, `/{,x}`, `/{x/y,etc/z}`) or of the extended kind (`/@(etc)`); a substitution without quotes behind the start of a name (`/e$(x)`); a variable at the start of the word, as in `"$DIR"/x`, which was never seen; and a `/*` behind a substitution when a later word ends with `*/` (`rm -rf $(x) /*; ls */`).
- Harmless text that reads like a path is still refused, because the gate cannot tell it from one: a pattern or a route that starts with the name of a system directory (`/home`), a pattern whose start matches one (`/[a-z]*/`, `/./`), a text such as `/${id}`, a comment that stands behind other words of its line, is one word (`/**/`) or has an apostrophe, and, on Windows, what starts with the letter of a drive (`/c/d`) or reads like a share (`//path/to`).
- A line of text that starts with a command of the table is refused when it stands in the heredoc of a command other than `bfc`. The agent writes such a file with the Write tool.
- A repository that needs a command of the table, such as `curl` against its own server, lists it in `gate.allow` through a pull request.
- `gate.allow` and `gate.model` came with config version 9.
