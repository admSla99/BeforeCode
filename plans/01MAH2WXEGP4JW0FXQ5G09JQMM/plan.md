## Context

Issue #302, part of #299. Each role's `agent.Task` is filled by one function beside its owner in `cmd/bfc` (ADR 0044, decision 7); `internal/agent/claude/claude.go` turns it into the command line. Only the First mate sets `Tools`. `TestAgentPresetsCommandLine` owns the command line of every role. The names of the roles are those of the usage log (`cmd/bfc/usagelog.go`).

Measured on 2026-12-23 in this repository with Claude Code 2.1.356: the tokens of the first request.

| Setup | First mate | Task |
| --- | --- | --- |
| Today | 48,070 | 42,837 |
| Without MCP servers (`--strict-mcp-config`), with only the tools of the role (`--tools`) | 13,797 | 14,378 |
| The same without the developer's settings and skills | 13,396 | 13,980 |

| Skills, First mate | Tokens |
| --- | --- |
| None | 13,427 |
| Claude Code's own Skill tool: the repository's, the developer's and all plugins' (83) | 24,504 |
| Two skills of the repository, listed by `bfc` in the prompt | 13,548 |

- With the list in the prompt, the First mate read the file of the skill that fits and followed it, in English and in Slovak, and read none when none fitted.
- `--tools` limits only the built-in tools. The tools of MCP servers came in beside them, also for the First mate.
- Leaving out the developer's settings saves only about 400 tokens more. It would lose their login (a proxy or an `apiKeyHelper`), their `CLAUDE_CODE_GIT_BASH_PATH`, their hooks and the rules of their own `CLAUDE.md`, such as which git identity to use. So this plan keeps the settings, which the issue wanted to leave out (its AC-2, AC-3).
- A headless session with `acceptEdits` may not write to `.claude/skills/`, also with a permission for it: Claude Code protects the directory. It may write to `.agents/skills/`, which several agents read.
- `--mcp-config` with one server of two loads only that one.
- Infinitary finds the skills of a project in the same two directories, `.claude/skills` and `.agents/skills`, and runs its First mate at low effort except when the developer speaks.

Decided by the maintainer on 2026-12-23: these things can be set in the config; the First mate reads the standard places for skills, and that can be turned off; it gets commands that only read, and the config can add more.

Assumed; approving this plan decides it:

- A setting belongs to the team or to one developer, and the role decides who has the last word. The First mate, the Grill, write-plan and the answers in a Thread work for one developer: their personal setting wins over the team's. Tasks, review fixes, the Change review, the plan check and the pull request make what the team relies on: only the team sets them.
- A team setting counts once it is merged; a personal one counts at once.
- The First mate still edits no file (ADR 0044). A skill gives it knowledge and a way to work, not more rights.
- It gets no free shell by default. It has one long conversation, so the output of every command stays in it and is paid for again in later turns; it works in the developer's own checkout; and it cannot answer while a command runs. The First mate of Infinitary has no shell for the same kind of reasons and gives such work to a crewmate, which is an issue of its own here.

## Approach

**Lean defaults.** `agent.Task` gets an `Effort`, passed as `--effort`, and the adapter always passes `--strict-mcp-config`. Every role has its defaults in one table in `cmd/bfc`:

| Role | Tools | Effort | Skills |
| --- | --- | --- | --- |
| `task`, `review-fix` | Bash, Read, Edit, Write, Grep, Glob | medium | project |
| `review` | Bash, Read, Grep, Glob | high | off |
| `grill`, `write-plan` | Bash, Read, Grep, Glob | high | project |
| `firstmate`, `thread` | Bash, Read, Grep, Glob | medium | project |
| `plan-check` | Bash, Read, Grep, Glob | medium | off |
| `pull-request` | Bash | low | off |
| `doctor` | none | low | off |

Planning and the independent review think more, because a mistake there costs most later. The review and the plan check read no skills, so that they judge by the plan alone. A wake of the First mate, which no message of the developer started, runs at low.

**Team and personal.** There are three layers, and for each key of a role the last one that has it counts:

| Layer | Where | Who changes it | From when | Roles |
| --- | --- | --- | --- | --- |
| Built in | the table above | | | all |
| Team | `roles` in `.beforecode/config.yaml` | a pull request | once it is on the default branch | all |
| Personal | `.git/beforecode/config.yaml` of the clone, never committed | the developer | the next session | `firstmate`, `grill`, `write-plan`, `thread` |

The team's section is read from the default branch's committed copy, as `gate.allow` is. Otherwise a branch that somebody checks out could give their First mate more commands. The personal file has only the section `roles`; the common git directory shares it between the worktrees, needs no `.gitignore` and cannot be committed by mistake. A key replaces the whole key of the layer before, lists too, so a developer can also take away what the team added.

`bfc config [--json]` prints each role with its settings and the layer each one comes from. `bfc config set <role>.<key> <value>` and `bfc config unset <role>.<key>` change the personal file. They refuse a role that only the team sets, and say where to change it. They refuse inside an agent, so that a First mate cannot give itself more commands.

**The keys.** Config version 12 has the section `roles`. Every key is optional, and the personal file has the same form without the version:

```yaml
version: 12

roles:
  firstmate:
    effort: low
    skills: project         # off, project, all, or a list of names
    tools: [WebSearch]      # beside the tools of the role
    commands: [go test]     # beside the commands of the First mate, or all
  task:
    mcp: [playwright]       # servers of the repository's .mcp.json
```

`tools`, `mcp` and `commands` add to the defaults of the role and allow what they add, because a headless session cannot ask. A tool that writes files (Edit, Write, NotebookEdit) can be added to no role that lacks it. A file of an older version stays valid, so nobody must update `bfc` before they use the section.

**Commands of the First mate.** Beside its `bfc` commands and Gates, it may run what only reads: `git status`, `git log`, `git diff`, `git show`; `gh pr view`, `list`, `checks`, `diff` and `gh run view`, `list`; `bfc usage`; and `head`, `tail`, `grep` and `wc`, so that it can cut a long output before it stays in its conversation. A line with a substitution or a redirection to a file is refused, as today. `commands` adds prefixes, matched word by word like `gate.allow`, and is a key of `firstmate` only. With `all` it may run every command that a Task may: only the shell gate judges it. The fixed denials of ADR 0042 hold for the First mate in every case, except the Gates, which ADR 0049 lets it take. The `firstmate` skill says when to run a command and to keep outputs short.

**Skills.** With `project`, or a list of names, `bfc` finds the skills in `.claude/skills/<name>/SKILL.md` and `.agents/skills/<name>/SKILL.md` of the directory the session works in. It ends the prompt with one line for each: the name, the description and the path, and the instruction to read the file before doing what the skill is for. It leaves out the `beforecode` skill, which `bfc setup claude` writes for the developer's own sessions, and those with `disable-model-invocation`. The list stands in every turn, so a kept session of the First mate knows a new skill at once. With `all`, the session gets Claude Code's own Skill tool instead, with the developer's and all plugins' skills. `off` gives none.

**Creating a skill.** The `firstmate` skill says what to do when the developer wants to teach it something: write a plan whose Task adds `.agents/skills/<name>/SKILL.md`, with the developer's words in the Intent. A developer may also write the file by hand or in their own session, in either directory.

`bfc doctor` checks both files, names the skills each role gets, and warns about a name in the config that no file or no server of `.mcp.json` has, and about a `SKILL.md` without a name or a description.

New ADR 0051 holds the table, the measurements and the reasons.

## Affected areas

- `internal/agent/agent.go`, `internal/agent/claude/claude.go`, `internal/config`, `internal/doctor`, new `cmd/bfc/config.go`.
- `cmd/bfc`: a new file with the table and the skills, the functions that fill the Tasks, and the rules of the First mate's commands (`firstmate.go`).
- `.beforecode/skills/firstmate/SKILL.md`, the built-in copy and the repository's.
- New `docs/adr/0051-…`, notes in ADR 0003, 0010, 0042 and 0044, `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (**Role**, **Team setting**, **Personal setting**).

## Out of scope

- The developer's settings, hooks, plugins and `CLAUDE.md` stay in force, except for the effort.
- Work of the First mate through a session of its own (a crewmate), which has its own issue.
- Any change to what the shell gate refuses.
- Settings in the Desktop app, which have their own issue, and `bfc config set` for the team's file.
- A personal setting for all repositories of a developer.
- Personal settings of any other part of the config.
- The model of each role, and removing tools of a role.
- This repository's own config stays at version 11.

## Tasks

- T-1: Add `Effort` to `agent.Task`, pass `--effort` and `--strict-mcp-config`, and give every role its tools and effort from one table. Tests first.
- T-2: Add config version 12 with `roles` (`effort`, `skills`, `tools`, `mcp`, `commands`), the personal file, the three layers and `bfc config`, and use `effort`, `tools` and `mcp` in every role. Let `bfc doctor` check them. Tests first.
- T-3: Give the First mate its reading commands and the key `commands`, hold it to the fixed denials, and say so in the `firstmate` skill. Tests first.
- T-4: List the skills of a role in its prompt, with `off`, `project`, `all` and names, let `bfc doctor` name them, and teach the `firstmate` skill how a new skill comes to be. Tests first.
- T-5: Write ADR 0051 and update the docs. Do the real runs of AC-5, AC-6, AC-11 and AC-13 and open the pull request with `Closes #302`.

## Acceptance criteria

- AC-1: Without a `roles` section, the command line of every role has `--strict-mcp-config` and its tools and effort of the table, also when it resumes a session. `TestAgentPresetsCommandLine` checks each role.
- AC-2: A test fails when a role of the usage log has no entry in the table.
- AC-3: Without a `roles` section, the permission mode, the model and `AllowedTools` of every role are the same as before, except for the reading commands of the First mate.
- AC-4: The hooks that `bfc setup claude` writes still run in every role.
- AC-5: In this repository the first request of the First mate and of a Task has at most 17,000 tokens. The pull request has the numbers of every role before and after.
- AC-6: A real run of one Task, its Change review and two turns of the First mate ends with a completed Task and a passing review. The pull request compares `bfc usage` with the run of #311 ($0.2111, $0.1171 and $0.2355). The First mate costs at most half.
- AC-7: In a version 12 config, `effort` replaces the effort of the role, and `tools` and `mcp` add to it and are allowed. Only the named servers of `.mcp.json` are loaded. An unknown role, effort or value of `skills`, a writing tool for a role that has none, and the section in an older version are errors that name the key.
- AC-8: With `skills: project`, the prompt of each turn ends with the name, the description and the path of every skill in `.claude/skills` and `.agents/skills`, without `beforecode`; with a list, of those named. A skill added between two turns stands in the next one. Without any skill the prompt is the same as before.
- AC-9: With `skills: off` the prompt has no list, and the Skill tool is not offered. With `all` the Skill tool is offered and allowed.
- AC-10: `bfc doctor` names the skills of each role that has some, and warns about a missing skill or server and about a broken `SKILL.md`. A session starts without what is missing.
- AC-11: In a real run, the developer asks the First mate to learn a procedure; it writes a plan for `.agents/skills/<name>/SKILL.md`, the runner implements it, and after the merge the First mate follows the skill in its next turn. With the personal setting `skills: off` it does not.
- AC-12: Without a `roles` section, the First mate can run each reading command of the Approach, alone and joined with `|`, `&&` or `;`. Every other command, a redirection to a file and a substitution are refused with the commands it may run. `commands: [go test]` adds `go test ./...` and not `go vet`; `commands: all` lets it run what a Task may. A force push, a push to the default branch and a write to `refs/beforecode/` are refused in all three cases. The key is an error for another role.
- AC-13: In a real run in a repository on GitHub, the First mate answers what failed in the last CI run and what a plan cost, without a plan and without editing a file.
- AC-14: A turn that a message of the developer started runs at the effort of the role; a wake runs at low.
- AC-15: For each key of the First mate, the Grill, write-plan and a Thread, the personal value wins over the team's and the team's over the built-in one; without a personal key the team's counts. A personal section for any other role is an error that says it is a team setting, and that role runs with the team's.
- AC-16: A team setting counts only from the default branch's committed copy: a `roles` section on another branch or not committed changes no session. A personal setting counts from the next session, in the checkout and in every worktree of the clone, and `git status` stays clean.
- AC-17: `bfc config` names every role with its values and the layer of each, also as JSON. `set` and `unset` change only the personal file, refuse an invalid value and a role of the team, and refuse inside an agent.
