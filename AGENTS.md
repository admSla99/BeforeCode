# BeforeCode

`bfc` is a Go TUI/CLI for managing plans for AI coding agents. Use the terms in `CONTEXT.md` exactly in code, issues and docs.

This repository is developed through Infinitary tasks; the edit hook is for people who use `bfc` directly in Claude Code.

## Decisions that are settled

Do not reopen these without the maintainer asking. Details and reasons are in `docs/design.md`.

- Go with Bubble Tea; one static binary named `bfc` (`docs/design.md` §2).
- The Desktop app is Electron with React in `desktop/` (ADR 0052, 0053), start screen the conversation (0054).
- Plans are stored in the hidden git ref `refs/beforecode/plans`; no Dolt, no server; SQLite is a disposable cache (ADR 0001, 0005).
- Only `.beforecode/config.yaml`, `.beforecode/skills/`, `.beforecode/templates/` and the files `bfc setup <harness>` writes live on normal branches (ADR 0010).
- Git runs through the system `git` binary as a subprocess, never a Go git library (`docs/design.md` §5).
- GitHub only, one repository per plan; no GitLab, no multi-repo plans (`docs/design.md` §2).
- Two documents per plan: a short `intent.md` and an agent-facing `plan.md` with acceptance criteria `AC-1`, `AC-2`, … (`docs/design.md` §3).
- Agents use the `bfc` CLI with `--json`; no MCP server, no daemon (ADR 0008). A runner that `bfc run <id> --background` starts and that ends itself when it has nothing to run is not a daemon (ADR 0037).
- The Current plan is bound to the branch by its Short ID (`bfc start`), fallback `bfc use` (ADR 0009).
- Gates and `acknowledge` are for people. Inside an agent a Gate runs only with the developer's own words that ask for it (`--words`), which `bfc` checks against its record of their messages (ADR 0049); `acknowledge` never does. A hook blocks edits unless the Current plan is approved or in progress (ADR 0011, 0034).
- Data format v2: Tasks `T-1`, `T-2`, … and append-only events, Handoffs and check results (ADR 0013).
- The plan check runs locally on request, and `bfc` writes nothing to GitHub (ADR 0015, `docs/adr/0035-required-and-automatic-plan-check.md`).
- The Grill is stored as Messages; the repository's copy of a skill wins over the one built into `bfc` (ADR 0002).
- An agent never decides an Approval; approval is by someone other than the author, or self-approval at `required_approvals: 0` (ADR 0016).
- The Grill asks in at most 3 rounds, and a person may skip a Question (ADR 0017, 0019).
- An approved plan is implemented from the TUI; the pasted prompt's agent runs `bfc start` itself and opens the pull request after the last Task and a passing Change review, never a Gate (ADR 0020, 0021, 0024, 0025, 0040). `i` runs it in the background as the runner, which outlives the TUI; ADR 0037 amends ADR 0020 for `i`.
- Runs that `bfc` starts (`i` on the tasks tab, and the runner) work in a worktree per Task, never in the developer's checkout (ADR 0036). The pasted Implementation prompt (`p`) stays in the developer's checkout (ADR 0025).
- The runner (ADR 0037) is one per clone and runs at most `run.parallel` (2) Crewmates (ADR 0055, 0057) at once. It runs only the Claims it made, never takes a Gate, and writes to GitHub only the pull request. It starts only on an approved plan, and a `bfc run <id>` while it is alive hands it the plan.
- The sessions `bfc` starts (marked `BFC_RUN`) run their shell commands through the shell gate, which refuses fixed denials (force push, push to the default branch, writes to `refs/beforecode/` outside `bfc`, Gates, paths outside the worktree) and the table of ADR 0042, except what `gate.allow` lists, and asks no model. A developer's own Claude Code session keeps its permission settings (ADR 0042).
- A Blocked Task is retried on a stronger model only by a person's press, at most two steps up the `claude.models` list in the config, never by the runner (ADR 0041).
- Questions to `ai` in a Discussion are answered by a Claude Code turn that writes only its reply (ADR 0022).
- The developer talks to one agent, the First mate, in the Desktop app: each message is one turn of `bfc firstmate` on one kept Claude Code session per clone, which runs only `bfc`, reading and configured commands (ADR 0051), and reads code. It starts the runner once its developer's plan is approved, and helps a stuck Crewmate once (ADR 0058). When its developer asks something that needs commands, it starts a Crewmate for the question, only in their words (ADR 0060). It takes a Gate only when a message of its developer asks (ADR 0049). The Desktop app offers only submit and approve as Gates (ADR 0027, 0033, 0044).
- A Crewmate for a question (`bfc crew spawn`, ADR 0060) needs no plan because it changes nothing: its worktree has no branch, and nothing leaves it, whatever `gate.allow` lists. A change still needs an approved plan. An answered one closes by itself after 7 days, which removes only its worktree.
- Each Crewmate has the cost limit `crewmate.max_cost`, a personal setting. Only the developer allows more (`bfc crew allow`), no agent.
- Identity is the git commit author; no signing yet (`docs/design.md` §2).
- Apache-2.0 (`docs/design.md` §2).

## Rules no check enforces

- Work only on a GitHub issue: one thin vertical slice with acceptance criteria. If the issue is unclear, grill the maintainer before writing code.
- One issue, one branch, one small pull request that says `Closes #<n>`.
- Test first. Storage and sync code is tested against temporary git repositories, with a local bare repository as the remote. No network in unit tests. Starting git is slow on Windows, so tests run in parallel (`t.Parallel()`) and never change process state: in `cmd/bfc` run commands with `bfcIn` (the directory goes in the command's context, see `cmd/bfc/workdir.go`), set variables with `setEnv`, not `t.Setenv` or `t.Chdir`, and start from a fixture (`newLocalRepo`, `newClone`, `twoClones`, `sharedProject`, `joinedClones`; `copyFixture` makes a new one). The plan-state helpers (`draftWithPlan`, `approvedTwoTasks`, `claimedPlan`, `approvedPlan`) start from fixtures too, built in `fixture_test.go` without running bfc in each test. In `internal/store` and `internal/index`, pass variables to `store.Open`. A test that must change process state, such as `PATH`, stays serial and says why.
- A test the change adds or edits is never called a flake: its failure is the change's to fix. Before the pull request, run each such test once against code it should reject (the change reverted, or the guarded behavior broken), see it fail, and put that failure in the pull request's Verified section. Weakening, skipping or deleting an existing test needs the maintainer's approval.
- Locally run `go build ./...` and the tests of the packages you changed (`go test -count=1 ./internal/tui -run Grill`), then review the diff against the issue's acceptance criteria. Do not run the full `go test ./...` or `golangci-lint run` locally: CI runs both on every pull request. Check its result and fix what fails (`docs/ci.md`).
- If the implementation departs from the issue or `docs/design.md`, say so in the pull request and update the document in the same pull request. Record a non-obvious decision as an ADR in `docs/adr/`.
- Suggested skills (mattpocock/skills): `grilling` for unclear issues, `prototype` for TUI and state-model questions, `tdd` for implementation, `code-review` before a pull request, `domain-modeling` when touching `CONTEXT.md` or ADRs. They come from the `mattpocock-skills` plugin (`CONTRIBUTING.md`). If missing, say so instead of guessing their content.
- Never touch the user's working tree, index or current branch when reading or writing plans. Use `hash-object`, a temporary index (`GIT_INDEX_FILE`), `write-tree`, `commit-tree` and `update-ref`. `bfc start` changes the branch only when the user asks, and never touches the ref (ADR 0009).
- Events, messages, handoffs and checks are append-only: one new file per item, named by ULID. Never rewrite them. Plan state is derived from `events/`, never stored.
- `docs/` says how BeforeCode works now; a record of what happened, such as a manual run or a report, goes in an issue or pull request comment, never in `docs/`.
- Never force-push the ref. On a rejected push, fetch, merge in memory with `git merge-tree --write-tree`, and retry.
- Never change `STRATEGY.md` unless the maintainer explicitly asks for it.

## When the work touches X, read Y first

| When the work touches | Read first |
| --- | --- |
| A design-affecting change, or a settled decision | `docs/design.md`, then the ADR it cites |
| Vocabulary in code, issues or docs | `CONTEXT.md` |
| Plan data, events or the hidden ref | `docs/adr/0002-data-format-v1.md`, `docs/adr/0013-data-format-v2.md`, `docs/design.md` §4 |
| Plan commands, `bfc prime` or the agent skills in `.beforecode/skills/` | `docs/design.md` §3, "Agents and the Current plan" |
| Gates, the edit hook or `claude.exempt` | `docs/adr/0011-gates-for-people-and-the-edit-hook.md`, `docs/adr/0034-exempt-paths-of-the-edit-hook.md`, `docs/adr/0049-gates-in-the-developers-words.md` |
| Shell commands of the sessions `bfc` starts | `docs/adr/0042-a-gate-on-shell-commands.md`, `docs/adr/0059-commands-behind-rtk.md` |
| A Crewmate: its states, words, reports, questions or cost | `docs/adr/0055-crewmates.md`, `docs/adr/0057-steer-and-stop-a-crewmate.md`, `docs/adr/0058-crewmates-report.md`, `docs/adr/0060-a-question-without-a-plan-and-a-cost-limit.md` |
| A TUI screen, key, style or test | `docs/tui.md` |
| Tests, CI, lint, releases or local commands | `docs/ci.md` |
| The package layout or a new package | `docs/design.md` §6 |
| The Desktop app | `desktop/README.md`, `docs/adr/0027-desktop-review-app.md`, `docs/adr/0044-the-first-mate.md`, `docs/adr/0054-the-conversation-is-the-start-screen.md` |
| Contribution workflow | `CONTRIBUTING.md` |
| Issues, triage labels or domain docs | `docs/agents/` |

## Maintaining this file

A line belongs here only if it is a principle, a pointer, or a rule no check catches. What a check enforces belongs in the check's error message, not here. When a feature's behaviour changes, update the page that owns it and leave a pointer here, not the detail. `CLAUDE.md` only imports this file; edit `AGENTS.md`.
