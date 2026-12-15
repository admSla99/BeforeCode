---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T10:54:37Z
agent: claude-code
task: T-2
done: true
---

scripts/test-shard.sh and a five-job Windows matrix: cmd/bfc in four shards, the other packages in one

## Changed
- scripts/test-shard.sh (new, executable): `[--list] <index> <count> <package>`; lists top-level tests with `go test -count=1 -list '^Test'`, takes every count-th from index, runs `go test -count=1 -timeout 30m -run '^(A|B|…)$'`; fails when go test -list fails or the shard is empty, exit 2 on bad arguments.
- .github/workflows/ci.yml: test-windows is a matrix `Test (windows-latest, <part>)` with parts `cmd/bfc 1/4` … `cmd/bfc 4/4` and `other packages` (go list ./... without cmd/bfc), shell bash. Steps keyed on matrix.part, not matrix.shard, because GitHub expressions coerce '' to 0. Lint runs `shellcheck scripts/test-shard.sh`.
- CLAUDE.md CI paragraph and CONTRIBUTING.md describe the Windows layout.
- Commit 09991a7.

## Acceptance criteria
- AC-2: covered locally: `--list` 0..3 of 4 on ./cmd/bfc gives 106 each, 424 together, no duplicates, equal to `go test -list '^Test'`; shard 999 of 1000 exits 1 ("selects no test"); a missing package exits 1; index 4 of 4 exits 2. A real run of shard 1 of 2 on ./internal/config ran 7 of 15 tests.
- AC-4: the required names Test (ubuntu-latest), Test (macos-latest), Lint are unchanged; only the non-required Windows name changed.
- AC-3: measured in T-4.
- AC-7: partly: CI layout for Windows described; the tested-tree skip and ADR 0030 come with T-3.

## Tests
- The local shard checks above. No shellcheck or actionlint locally; CI's Lint runs shellcheck on the script.

## Left
none

## Questions
none
