---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:42:37Z
agent: claude-code
task: T-2
done: true
---

index.update reads all changed plans with one recursive listing of plans/ and one Store.Blobs call

## Changed
internal/index/index.go: update lists plans/ with Store.EntriesBeneath (replacing Store.Entries there; ErrNotFound still means no plans), keeps the ULID directories whose tree is new or changed, collects their entries (git lists a directory before its contents), and reads the blobs of every plan to read with one Store.Blobs (IDs on stdin, each asked once). Rows are upserted and Reread filled in listing order, as before.
internal/index/read.go: readPlan is replaced by collectPlanFiles (picks intent.md, plan.md and events/<ULID>.yaml directly in events/, from the recursive entries) and parsePlan (builds the Plan from those files and blob contents, no I/O). Parsing rules unchanged.
internal/index/read_test.go: new tests. Commit 3a1af3c.

## Acceptance criteria
AC-1: covered by TestUpdateStartsAsManyGitProcessesForFewAndManyNewPlans (3 and 60 new plans: 5 git starts each; the old code started 20 and 305).
AC-3: covered by TestUpdateKeepsTheRowsOfOddPlansAndEntries (missing intent.md, intent.md as a directory, broken intent, broken event file, .yml / nested / non-ULID event names, non-.yaml file in events/, non-ULID directory and a file named like a ULID under plans/), which passed on the old code before the change too; all existing internal/index tests pass unchanged.
AC-4: covered by the same AC-1 test: after a change to one of 60 plans, Reread holds only that plan (and by the existing TestUpdateRecordsTheRefCommitAndRereadsOnlyChangedPlans).
AC-5: covered: the listing names only plans/, blob IDs go to git cat-file --batch on stdin.

## Tests
go build ./... ok; go vet ./internal/index ok; gofmt clean; go test -count=1 ./internal/index: 25 passed; ./internal/store: 48 passed; ./internal/doctor: passed; ./cmd/bfc -run 'TestList|TestShow|TestSearch': 38 passed. -race not run locally (no cgo here); CI runs it.

## Left
none. T-3: ADR 0005 text, timing of the two slow cmd/bfc tests and of bfc submit in the many-plans fixture, before and after.

## Questions
none
