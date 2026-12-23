## Context

Issue #302, part of #299. Each role's `agent.Task` is filled by one function beside its owner in `cmd/bfc` (ADR 0044, decision 7); `internal/agent/claude/claude.go` turns it into the command line. Only the First mate sets `Tools`. `TestAgentPresetsCommandLine` owns the command line of every role.

Measured on 2026-12-23 in this repository, with Claude Code 2.1.356, Haiku and the prompt "Reply with exactly: ok". The numbers are the tokens of the first request.

| Setup | First mate | Task |
| --- | --- | --- |
| Today | 48,070 | 42,837 |
| Without MCP servers (`--strict-mcp-config`) | 13,797 | 45,302 |
| Without MCP servers, with only the tools of the role (`--tools`) | 13,797 | 14,378 |
| The same without the developer's settings and skills | 13,396 | 13,980 |

- `--tools` limits only the built-in tools. The tools of MCP servers came in beside them, also for the First mate.
- Leaving out the developer's settings saves only about 400 tokens more. It would lose their login (a proxy or an `apiKeyHelper`), their `CLAUDE_CODE_GIT_BASH_PATH`, their hooks and the rules of their own `CLAUDE.md`, such as which git identity to use. So this plan keeps the settings, which the issue wanted to leave out (its AC-2), and the login needs no work of its own (its AC-3).
- The effort comes from the developer's settings today. `--effort` sets it for one session.

Assumed for the two questions that the issue leaves open; approving this plan decides them:

- A repository does not set the effort in its config. The defaults stand in the code, and a key can come when somebody needs one.
- A session gets no MCP server at all, also not one from the repository's `.mcp.json`. Today a headless session could see such tools but not use them without a permission. A Task that needs one gets its own issue.

## Approach

`agent.Task` gets an `Effort`, which the adapter passes as `--effort`, and the adapter always passes `--strict-mcp-config`. Every role names its built-in tools and its effort in one table in `cmd/bfc`, which the functions that fill the Tasks read:

| Role | Tools | Effort |
| --- | --- | --- |
| Task, review fix | Bash, Read, Edit, Write, Grep, Glob | medium |
| Change review | Bash, Read, Grep, Glob | high |
| Grill, write-plan | Bash, Read, Grep, Glob | high |
| Plan check, Thread, First mate | Bash, Read, Grep, Glob | medium |
| Pull request | Bash | low |
| Model probe of `bfc doctor` | none | low |

The two roles where a mistake costs most later, planning and the independent review, think more. `AllowedTools` and the permission modes stay as they are, so no role may do more than today. A Task loses the tools it could only see or not use alone: the web, notebooks and subagents. Subagents of a Task would spend tokens that nobody planned.

The table and its reasons go into a new ADR 0051.

## Affected areas

- `internal/agent/agent.go`, `internal/agent/claude/claude.go`, `internal/doctor/models.go`.
- `cmd/bfc`: a new file with the table, and the functions that fill the Tasks.
- New `docs/adr/0051-…`, `docs/design.md`, `docs/guide.md`.

## Out of scope

- The developer's settings, hooks, plugins and `CLAUDE.md` stay in force, except for the effort.
- A config key for the effort or the tools, and MCP servers for a Task.
- The model of each role.
- Shorter texts of `bfc prime` and the skills.

## Tasks

- T-1: Add `Effort` to `agent.Task`, pass `--effort` and `--strict-mcp-config`, and give every role its tools and effort from one table. Tests first.
- T-2: Write ADR 0051 and update `docs/design.md` and `docs/guide.md`. Do the real run of AC-5 and AC-6 and open the pull request with `Closes #302`.

## Acceptance criteria

- AC-1: The command line of every role has `--strict-mcp-config`, its tools and its effort from the table, also when it resumes a session. `TestAgentPresetsCommandLine` checks them for each role.
- AC-2: A role that is not in the table cannot start: a test fails when a role of the usage log has no tools or no effort.
- AC-3: `AllowedTools`, the permission mode and the model of every role are the same as before.
- AC-4: The hooks that `bfc setup claude` writes still run: in the real run the gate log has the commands of the Task, and an edit outside the worktree is refused by the test that covers it today.
- AC-5: In this repository the first request of the First mate and of a Task has at most 17,000 tokens. The pull request has a table of every role before and after.
- AC-6: A real run of the plan of #301's test (one Task, its Change review, two turns of the First mate) ends with a completed Task and a passing review. The pull request compares `bfc usage` with the run of #311: $0.2111 for the Task, $0.1171 for the review and $0.2355 for the First mate. The First mate costs at most half.
