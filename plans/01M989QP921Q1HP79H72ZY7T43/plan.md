## Context

`README.md` and `CLAUDE.md` lag behind the binary. This plan is documentation only: no code, `bfc prime` texts, skills or templates change.

What the current `bfc` has, and the docs must reflect:

- Commands (`bfc --help`): `acknowledge`, `approve`, `ask`, `bootstrap`, `check`, `claim`, `close`, `doctor`, `done`, `edit`, `export`, `handoff`, `hook`, `inbox`, `init`, `list`, `migrate`, `new`, `prime`, `pull`, `push`, `ready`, `reply`, `request-changes`, `search`, `setup`, `show`, `start`, `submit`, `sync`, `tui`, `update`, `use`, `version`, `wait`, `withdraw`.
- `docs/design.md` section 7: phase 3 contains data format v2, the plan check, the Inbox, Tasks with `ready`/`claim`/`handoff`/`done`, the Discussion, AI in Threads, `bfc ask --wait` and `bfc export`; the text after the table says the plan check part is implemented.
- ADRs after 0015 that shape daily work: 0016 self-approval with `approval.required_approvals: 0`, 0017 Grill rounds, 0019 skipped Grill Questions, 0020 implementing from the TUI (ready-to-paste prompt or background `claude -p`), 0021 and 0024 the run or pasted prompt opens the pull request, 0022 AI answers in Threads, 0025 the agent runs `bfc start` from the tasks tab.
- `docs/adr/` has two files numbered 0023: `0023-event-ids-after-the-newest-event.md` and `0023-required-and-automatic-plan-check.md`. `CLAUDE.md` cites "ADR 0023" for the required plan check, which is ambiguous.
- `internal/install/` exists (tests of `install.sh` and `install.ps1` against a fake release) and is missing from the package layout in `CLAUDE.md` and `docs/design.md` section 6.

Assumed: the README stays one page and keeps its current shape (status, Getting started walk-throughs, How we work, License); new commands go into the walk-through where a user meets them, not into a full command reference, since `bfc <command> --help` is that reference.

Assumed: each command, key and flag named in the README is verified against `bfc <command> --help` and the TUI key maps in `internal/tui/keys.go` before it is written, not from the ADRs alone.

## Approach

Edit the two files by hand, one area per Task, verifying every claim against the binary (`go run ./cmd/bfc <command> --help`) and the code. Keep `CLAUDE.md` short: add one line per settled decision with the ADR number as a pointer, and leave the detail in the ADRs. Cite the duplicate 0023 ADRs by file name so the reference is unambiguous without renumbering. Where `docs/design.md` repeats the same package layout, apply the matching one-line correction there too.

## Affected areas

- `README.md`: status line, Getting started walk-throughs, Gates paragraph, approval wording.
- `CLAUDE.md`: settled decisions, package layout.
- `docs/design.md` section 6 package layout: one line for `internal/install/`.

## Out of scope

- Code, `bfc prime` texts, skills, templates.
- Rewriting `docs/design.md`, `CONTEXT.md`, `CONTRIBUTING.md` or ADRs beyond a one-line matching correction.
- Renumbering the duplicate ADR 0023.
- Screenshots, a docs website, translations.

## Tasks

- T-1: Update the README status line to agree with `docs/design.md` section 7: phase 2 done, phase 3 implemented in the parts the design records (plan check, Inbox, Tasks, Claims, Handoffs, `done`), with the ADRs that decide it.
- T-2: Fix the README's approval and Gates wording: approval by someone other than the author unless `approval.required_approvals: 0` allows self-approval (ADR 0016); the list of Gates includes `done`, and `acknowledge` is named as refusing to run inside an agent too.
- T-3: Extend the README walk-throughs with the daily commands: `bfc inbox` when joining a repository; a walk-through of working on an approved plan with Tasks (`bfc ready`, `bfc claim`, `bfc handoff`, `bfc done`); `bfc check` and `bfc acknowledge` in the plan check section; `bfc export`, `bfc search` and `bfc ask --wait`/`bfc wait` where they fit; implementing an approved plan from the TUI with `p` (ready-to-paste prompt) and `i` (background run), which opens the pull request (ADR 0020, 0021, 0024, 0025). Verify each command, flag and key against `--help` and `internal/tui/keys.go`.
- T-4: Update `CLAUDE.md`: add `internal/install/` to the package layout (and the matching line in `docs/design.md` section 6); add short settled-decision lines pointing to ADR 0016 (self-approval), 0017 and 0019 (Grill rounds and skipped Questions), 0020/0021/0024/0025 (implementing from the TUI) and 0022 (AI answers in Threads); cite the required plan check as `docs/adr/0023-required-and-automatic-plan-check.md`.
- T-5: Verify both files end to end: every command, key and flag in `README.md` exists in `bfc` and behaves as written; every directory under `internal/`, `cmd/` and `e2e/` is in the `CLAUDE.md` layout and nothing listed is missing; every ADR cited in `CLAUDE.md` says what `CLAUDE.md` says. Fix what the check finds.

## Acceptance criteria

- AC-1: Every `bfc` command, flag and TUI key named in `README.md` exists in the current binary (`bfc <command> --help`, `internal/tui/keys.go`) and is described consistently with it.
- AC-2: Each of `inbox`, `ready`, `claim`, `handoff`, `done`, `acknowledge`, `check`, `export` appears in `README.md` with what it does in the normal flow, and implementing an approved plan from the TUI with `p` and `i` is described.
- AC-3: The README status line names the same phase state as `docs/design.md` section 7: phase 2 done and the implemented parts of phase 3, with no "under way" claim that contradicts it.
- AC-4: The README says approval is by someone other than the author unless `approval.required_approvals: 0` allows self-approval (ADR 0016), and its list of Gates contains `submit`, `approve`, `request-changes`, `withdraw`, `close` and `done`, with `acknowledge` also named as refusing to run inside an agent.
- AC-5: The package layout in `CLAUDE.md` lists exactly the directories under `internal/`, `cmd/` and `e2e/` (including `internal/install/`), and `docs/design.md` section 6 lists `internal/install/` too.
- AC-6: `CLAUDE.md` refers to the required plan check by the file `docs/adr/0023-required-and-automatic-plan-check.md`, and contains no bare "ADR 0023" reference.
- AC-7: `CLAUDE.md` has a settled-decision line citing each of ADR 0016, 0017, 0020 and 0022, and each cited ADR says what the line says.
- AC-8: `CLAUDE.md` stays a short instruction file: no more than 120 lines, and each new decision line is one bullet that points to its ADR.
- AC-9: The diff touches only `README.md`, `CLAUDE.md` and at most one line of `docs/design.md`; no code, prime texts, skills or templates change.
