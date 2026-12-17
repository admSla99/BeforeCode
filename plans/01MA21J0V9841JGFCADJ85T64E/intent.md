---
title: 'CI: check the agent memory, the docs index and ADR numbers'
labels: []
---

## Problem

Rules about the repository's own documents are held by agents remembering them, not by a check. Nothing stops AGENTS.md from growing past its short size, two ADRs from sharing a number, or a page under docs/ from missing the docs index. The number 0023 is already used twice: by the event-ID ADR and by the required-and-automatic plan check ADR.

## Who it is for

Maintainers and agents who change docs/ or AGENTS.md. They get the failure in CI with the file name and the fix, instead of finding it in review.

## How we know it worked

- A Go test that CI already runs (`go test ./...`) fails on an AGENTS.md over 1,500 words, on two ADR files with one number, and on a docs page the index misses or one that does not exist. Each failure names the file and what makes it pass.
- The repository passes it, with ADR 0023 fixed as the plan says.

## Out of scope

- Checking the vocabulary of CONTEXT.md in code.
- Any change to `.github/workflows/ci.yml`: the test job already runs the new test.
