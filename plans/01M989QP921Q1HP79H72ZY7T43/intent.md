---
title: "Bring README.md and CLAUDE.md up to date with the implementation"
labels: [docs]
---

## Problem

`README.md` and `CLAUDE.md` describe `bfc` as it was some phases ago. The implementation has moved on, so a newcomer reading the README and an agent reading `CLAUDE.md` get a picture that no longer matches the binary. Examples found so far:

- The README status line says phase 2 is done and phase 3 "is under way", while `docs/design.md` section 7 records the plan check part of phase 3 as implemented, and Tasks, Claims and Handoffs (`bfc ready`, `bfc claim`, `bfc handoff`) are in the binary.
- The README's walk-throughs do not mention commands that people and agents use daily: `bfc inbox`, `bfc ready`, `bfc claim`, `bfc handoff`, `bfc done`, `bfc acknowledge`, `bfc check`, `bfc export`, and implementing an approved plan from the TUI with `p` and `i` (ADR 0020, 0021).
- The README says "someone other than the plan author approves", while ADR 0016 allows self-approval with `approval.required_approvals: 0`.
- The README's list of Gates leaves out `done` and `acknowledge`.
- The "Package layout (target)" in `CLAUDE.md` has no entry for `internal/install/`, which exists, and the settled decisions do not mention ADRs after 0015 that shape daily work (self-approval 0016, Grill rounds 0017, AI answers in Threads 0022).
- `docs/adr/` has two ADRs numbered 0023, and `CLAUDE.md` refers to "ADR 0023" for the required plan check.

## Who it is for

- People who find BeforeCode on GitHub and decide from the README whether and how to use it.
- Contributors and coding agents working on this repository, who follow `CLAUDE.md` as their instructions.

## How we know it worked

- Every command, key and flag that `README.md` names exists in the current `bfc` and behaves as described; every user-facing command of `bfc --help` that people use in the normal flow is introduced in the README.
- The README status line agrees with `docs/design.md` section 7.
- The package layout in `CLAUDE.md` matches the directories under `internal/`, `cmd/` and `e2e/`, and every ADR it cites says what `CLAUDE.md` says it does.
- `CLAUDE.md` stays a short instruction file: details stay in `docs/design.md` and the ADRs, and `CLAUDE.md` points to them.

## Out of scope

- Changes to code, `bfc prime` texts, skills or templates.
- Rewriting `docs/design.md`, `CONTEXT.md`, `CONTRIBUTING.md` or the ADRs, except where a fix in `README.md` or `CLAUDE.md` needs a matching one-line correction there.
- Renumbering the duplicate ADR 0023; the plan only makes `CLAUDE.md` cite the right file. Renumbering can be its own plan.
- Screenshots, a docs website, or translations.
