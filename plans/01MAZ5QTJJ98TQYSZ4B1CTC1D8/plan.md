## Context

Implements #352. There was no Grill: the issue holds the reproduction and the cause.

The index (`internal/index`, ADR 0005) stores the state that `core.Derive` gives and reads a plan again only when its directory changed. 6e0d788 (ADR 0049, first in v0.10.0) made `core.Derive` count an `approved` or `done` Event of an agent that has `words`, but `schemaVersion` stayed at 7, its value since v0.5.0. So a newer `bfc` accepts an index of v0.5.0 to v0.9.0 with the old states.

Reproduced with this repository's Plans ref: v0.12.0 on an index of v0.9.0 shows 18 plans in review, and none after the index is deleted.

## Approach

Set `schemaVersion` to 8. The existing code then discards an index of version 7 on the next read, and `index.Check`, which `bfc doctor` uses, reports it as written by another version.

Add a test that derives the Status of a fixed set of Events, encoded and parsed as Event files, and compares it with `internal/index/testdata/derived-<schemaVersion>.txt`. When the result differs, it fails and says to bump `schemaVersion`; after a bump it asks for the file under the new number. The Events cover each Event type and the rules for Gates taken by an agent, with and without words.

Limit: the test covers Events only. A change of `core.ParseIntent` or of what search indexes still depends on the comment at `schemaVersion`.

Rejected: rebuilding the index after every update of `bfc`. Two versions used side by side would then rebuild it on every call.

## Affected areas

- `internal/index/index.go`
- `internal/index/version_test.go` and `internal/index/testdata/` (new), `internal/index/export_test.go`
- `docs/adr/0005-index-cache.md`

## Out of scope

- What `core.Derive` returns, the Plans ref and the tables of the index.
- `bfc doctor` itself.

## Tasks

- T-1: Bump `schemaVersion` to 8, add the two tests and note the new test in ADR 0005. Tests first. Open the pull request with `Closes #352`.

## Acceptance criteria

- AC-1: An index of schema version 7 that holds a plan as `in-review`, although an agent took its Approval and done in the developer's words, is rebuilt on the next read, which shows the plan as `done`.
- AC-2: `index.Check`, and so `bfc doctor`, reports an index of schema version 7 as written by another version of `bfc`.
- AC-3: A test fails when `core.Derive` gives another Status for the fixed Events while `schemaVersion` stays the same, and its message says to bump `schemaVersion`.
