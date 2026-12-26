# ADR 0051: What the session of each role starts with

Date: 2026-12-23. Status: accepted. Decided by the maintainer with plan bfc-p4jw (#302). Amends decisions 3 and 7 of [ADR 0044](0044-the-first-mate.md); adds config version 12 to [ADR 0003](0003-config-file-v1.md), a file of the clone to the rule of [ADR 0010](0010-harness-setup-files-on-branches.md), and the First mate to the fixed denials of [ADR 0042](0042-a-gate-on-shell-commands.md). [ADR 0055](0055-crewmates.md) adds `bfc crew status` and `bfc crew log` to what the First mate runs to read. [ADR 0059](0059-commands-behind-rtk.md) lets four roles run their commands behind `rtk` (decision 6). [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) adds the role `crewmate`, and a mistake in the personal file stops crewmates (decision 3).

## Context

Every Claude Code session that `bfc` starts began with what the developer has in their own: all their MCP servers, about 80 skills, every built-in tool and their effort level. The first request, measured on 2026-12-23 in this repository with Claude Code 2.1.356:

| Setup | First mate | Task |
| --- | --- | --- |
| Everything of the developer | 48,070 tokens | 42,837 |
| Without MCP servers, with only the tools of the role | 13,797 | 14,378 |
| The same without the developer's settings and skills | 13,396 | 13,980 |

| Skills of the First mate | Tokens |
| --- | --- |
| None | 13,427 |
| Claude Code's own Skill tool, with 83 skills of the repository, the developer and all plugins | 24,504 |
| Two skills of the repository, listed by `bfc` in the prompt | 13,548 |

A lean start alone takes something away: a repository could give the First mate no skill, and a Task not the one MCP server it needs.

## Decision

1. **One table of defaults** (`cmd/bfc/roles.go`). The roles are those of the usage log ([ADR 0050](0050-usage-stays-in-the-clone.md)). No session loads an MCP server that its role does not name (`--strict-mcp-config`), and each is offered only the built-in tools of its role (`--tools`) at the effort of its role (`--effort`):

   | Role | Tools | Effort | Skills |
   | --- | --- | --- | --- |
   | `task`, `review-fix` | Bash, Read, Edit, Write, Grep, Glob | medium | project |
   | `review` | Bash, Read, Grep, Glob | high | off |
   | `grill`, `write-plan` | Bash, Read, Grep, Glob | high | project |
   | `firstmate`, `thread` | Bash, Read, Grep, Glob | medium | project |
   | `plan-check` | Bash, Read, Grep, Glob | medium | off |
   | `pull-request` | Bash | low | off |
   | `doctor` | none | low | off |

   Planning and the independent review think more, because a mistake there costs most later. The review and the plan check read no skills, so that they judge by the plan alone. A wake of the First mate, which no message of the developer started, runs at low. A role without an entry starts no session.
2. **The developer's settings, hooks and `CLAUDE.md` stay in force**, except for the effort. Leaving them out saves about 400 tokens and loses their login, their hooks and rules such as which git identity to use.
3. **Three layers, and the last one that has a key wins**, with its whole value:

   | Layer | Where | From when | Roles |
   | --- | --- | --- | --- |
   | Built in | the table | | all |
   | Team | `roles` in `.beforecode/config.yaml`, version 12 | once it is on the default branch | all |
   | Personal | `beforecode/config.yaml` in the common git directory of the clone, never committed | the next session | `firstmate`, `grill`, `write-plan`, `thread` |

   The First mate, the Grill, write-plan and the answers in a Thread work for one developer, so their own setting wins. The other roles make what the team relies on, and only the team sets them; their sessions do not even read the personal file. The team's section is read from the default branch's committed copy, as `gate.allow` is, and so is the `.mcp.json` whose servers it names: a branch that somebody checks out must not give their First mate more.
4. **The keys** are `effort`, `skills`, `tools`, `mcp` and, for the First mate only, `commands`. The last three add to the defaults and allow what they add, because a headless session cannot ask. A tool that writes files (Edit, Write, NotebookEdit) is refused for a role that has none, and so is one that runs commands beside the shell gate, which judges Bash (PowerShell, Monitor, and Bash itself for `doctor`).
5. **Skills are listed in the prompt.** With `project`, or a list of names, the prompt of each turn ends with the name, the description and the path of each skill in `.claude/skills` and `.agents/skills` of the directory the session works in, and the instruction to read the file first. A kept session thus knows a new skill in its next turn. The `beforecode` skill, which `bfc setup claude` writes for the developer's own sessions, and skills with `disable-model-invocation` are left out. `all` gives Claude Code's own Skill tool instead, `off` nothing. The `firstmate` skill says to follow only a skill that the message of the turn lists, because in a real run with `off` the First mate found the file by itself.
6. **The First mate runs commands that only read**: `git status`, `log`, `diff` and `show`; `gh pr view`, `list`, `checks` and `diff`; `gh run view` and `list`; `bfc usage`; and `head`, `tail`, `grep` and `wc` to cut a long output. `commands` adds prefixes, matched word by word like `gate.allow`; with `all` it runs what a Task may, and the table of ADR 0042 judges it. A substitution, a redirection to a file, a comment and a carriage return are refused unless it is `all`. The fixed denials hold in every case, except the Gates, which [ADR 0049](0049-gates-in-the-developers-words.md) lets it take in the developer's words. The hook allows outright what passes, as it does for a Task: a hook of the developer may rewrite a command (one that shortens outputs made `gh run view` into `rtk gh run view`), and Claude Code then refused what `bfc` had let pass. A Grill that the First mate starts inherits its mark but gets no such allow. A line with a Gate has only the First mate's own commands, also with `all`, because another one could hide from `bfc` that an agent takes the Gate. The words of its own `bfc` commands (`prime` to `done`) are IDs and texts, so none of them is judged as a path; neither is a file that such a command reads with `<`, which the Read tool could read too. That holds only for a line without anything that the config adds: with an added command, or a redirection under `all`, every word of the line is judged as for a Task.
7. **`bfc config`** shows every role with the layer of each value; `set` and `unset` change the personal file. They refuse to run inside an agent, so that a First mate cannot give itself more commands. The team's file is changed through a pull request. `bfc doctor` names the skills of each role and warns about a skill or a server that is not there; the session starts without it.

## Considered options

- **`--setting-sources`** to leave out the developer's settings. Rejected: decision 2.
- **Claude Code's own Skill tool** for the repository's skills. Rejected as the default: it brings every skill of the developer and their plugins, 11,000 tokens in each new session.
- **A free shell for the First mate.** Rejected as the default: it has one long conversation, so every output stays in it and is paid for again in later turns; it works in the developer's own checkout; and it cannot answer while a command runs. Its developer may choose it for themselves with `commands: all`.
- **Personal settings in a file of the working tree** beside the team's. Rejected: it needs a `.gitignore`, can be committed by mistake and is not shared by the worktrees.
- **Personal settings for every role.** Rejected: a Task or a review would depend on whose runner made it.

## Consequences

- A repository that relied on an MCP server, a plugin's skill or a tool such as WebSearch in a Task has to name it in `roles`.
- A `bfc` that does not know config version 12 stops on a file that has it; a file of an older version stays valid, so nobody has to update before the repository uses the section.
- A developer teaches the First mate a procedure with a plan whose Task adds `.agents/skills/<name>/SKILL.md`. It cannot be `.claude/skills/`: Claude Code protects that directory from a headless session.
- A skill gives knowledge, not rights: the First mate still edits no file.
- The first request of each role in this repository, before and after, on 2026-12-23 with Claude Code 2.1.356 and Sonnet 5.6. The MCP servers that had not connected yet are missing from the numbers before:

  | Role | Before | After |
  | --- | --- | --- |
  | `firstmate` | 50,678 | 16,401 |
  | `task` | 34,867 | 14,399 |
  | `review-fix` | 34,450 | 13,982 |
  | `review` | 35,018 | 13,966 |
  | `grill` | 34,903 | 13,851 |
  | `write-plan` | 34,596 | 13,544 |
  | `plan-check` | 34,570 | 13,518 |
  | `thread` | 34,553 | 13,501 |
  | `pull-request` | 34,688 | 11,284 |
  | `doctor` | 34,473 | 8,778 |
- Which commands of the First mate only read is a list by hand. An option that makes one of them do more, such as `gh pr view --web`, is not looked at, except `--output` of git.
