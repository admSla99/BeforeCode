---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T21:01:35Z
agent: claude-code
task: T-5
done: true
---

Verified README.md and CLAUDE.md end to end; nothing further to fix

## Changed
none: the check found no mismatch after T-1..T-4.

## Acceptance criteria
AC-1: every bfc command in README.md (acknowledge, approve, ask, bootstrap, check find, claim, doctor --fix, done, edit, export -o, handoff --done -m, inbox, init, list, migrate, new, prime, pull, push, ready, reply, search, setup claude, show, start, submit, sync, update --check, use, version/--version, wait, ask --wait) checked against bfc --help; TUI keys tab, g, Enter, f/ctrl+f, w, s, a, p, i, v, K checked against internal/tui/keys.go.
AC-5: CLAUDE.md layout = ls internal/ (agent config core doctor index install store tui update), cmd/bfc, e2e.
AC-6, AC-7: no bare "ADR 0023"; each cited ADR's Decision matches its line. AC-8: 108 lines. AC-9: git diff main touches README.md, CLAUDE.md and one line of docs/design.md.

## Tests
go build ./... ok; go test ./internal/core ./cmd/bfc -run 'Skill|Import|Readme|Claude' ok (27 passed). No test reads README/CLAUDE/design.md.

## Left
none

## Questions
none
