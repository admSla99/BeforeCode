## Context

`index.Update` (`internal/index/index.go`, `update`) lists `plans/` with `Store.Entries` and, for every plan whose directory tree ID is new or changed, calls `readPlan` (`internal/index/read.go`). `readPlan` costs about five git starts per plan: `Store.Entries` of the plan directory (an `ls-tree` to find the entry, then an `ls-tree` of it), the same for `events/`, and one `git cat-file --batch` through `Store.Blobs`. A git start costs about 20 ms on Windows, so 500 new plans take tens of seconds (37 s for `bfc submit`, 35 s for `bfc reply` with 600 new plans, measured in plan bfc-d9kh). The first command after a pull that brings many plans, or in a clone with many plans and no index, waits that long; so do `TestHookAnswersWithin200msWith500Plans` (`cmd/bfc/hook_test.go`) and `TestReplyFindsTheMessageAmongManyPlans` (`cmd/bfc/ask_test.go`), which stay over 60 s in the full run of `cmd/bfc`.

Constraints that stay:

- Git is a subprocess, never a Go git library (`CLAUDE.md`). The store's `git` already passes `--literal-pathspecs`.
- Arguments must not grow with the number of plans: a Windows command line ends at 32K characters (see the comment in `TestReplyFindsTheMessageAmongManyPlans`). Object IDs and paths go to git on stdin, as `Store.Blobs` and `Store.Existing` already do.
- The index keeps its meaning (ADR 0005): only plans whose directory tree ID changed are read again, plans no longer in the ref are removed, last activity comes from one `git log` (`Store.LastChanged`), and the content of every row is what `readPlan` gives today. A missing or broken `intent.md` or event file does not fail the plan (title `unreadableTitle`, event skipped); a non-ULID or non-directory entry under `plans/` is ignored; in `events/` only files named `<ULID>.yaml` count, in ULID order.
- Tests that count git starts set `GIT_TRACE` to a file and count the processes (`gitStarts` in `cmd/bfc/hook_test.go`). In `internal/index` the variable is passed to `store.Open`, not set on the process.

No Grill Questions were asked; the Intent's "how we know it worked" is taken as the target.

## Approach

Read all plans that need reading with a fixed number of git starts, whatever their number:

1. **One listing.** A new store method lists everything beneath a directory of a commit with one `git ls-tree -r -t -z <commit> -- <dir>`: each entry with its path relative to `dir`, whether it is a directory, and its object ID. `-t` includes the trees, so the tree ID of every plan directory, which the index compares with the stored one, comes from the same call. It replaces the `Store.Entries(tip, plans)` call in `update` too (two git starts today).
2. **Group by plan.** `update` groups the listing by the first path segment, keeps the ULID directories as today, and picks the plans whose tree ID is new or changed. For each it takes the blob IDs of `intent.md`, `plan.md` and the `events/<ULID>.yaml` files, in ULID order; everything else in the plan directory (messages, handoffs, checks) is ignored, as now.
3. **One blob read.** The blob IDs of all those plans go to one `Store.Blobs` call (`git cat-file --batch`, IDs on stdin). Blobs shared by several plans, such as two identical event files, are asked for once.
4. **Parse without I/O.** `readPlan` becomes a function that builds a `Plan` from the plan's entries and the blob contents, with no git call, so the same parsing code serves every plan and the content of the index is unchanged.

Why the whole `plans/` listing rather than only the changed plans: listing a few thousand entries in one process costs a few milliseconds, far less than one more git start, and the tree IDs needed for the comparison come with it. A listing per changed plan, or pathspecs per plan on the command line, would bring back starts or the command-line limit.

ADR 0005 says a changed plan is read with one `git cat-file --batch` for its events and documents; it is updated to say that all changed plans are listed with one `ls-tree -r` and read with one `cat-file --batch`.

## Affected areas

- `internal/store/tree.go`: a new method listing a directory of a commit recursively with one git call, and its tests in `internal/store/tree_test.go`. `Store.Entries` stays for its other callers.
- `internal/index/read.go`: `readPlan` without I/O, from entries and blob contents.
- `internal/index/index.go`: `update` lists `plans/` once, collects the plans to read, reads their blobs once, parses and upserts them.
- `internal/index/index_test.go`: a test that counts git starts for an update with few and with many new plans, and tests that the content stays the same for the edge cases listed in Context.
- `docs/adr/0005-index-cache.md`: the sentence on how a changed plan is read.
- `cmd/bfc/hook_test.go`, `cmd/bfc/ask_test.go`: only if the two slow tests need a change once they are fast, such as a comment that mentions the slowness.

## Out of scope

- Git calls of bfc commands outside `index.Update`, and remembering git's path in `store.Store`.
- A Go git library: git stays a subprocess.
- The format of the plans ref, and the schema of the index (no `user_version` bump: the stored content does not change).
- How `Store.LastChanged` computes last activity.
- `bfc doctor`'s checks, which read plans their own way.

## Tasks

- T-1: Add the store method that lists everything beneath a directory of a commit, trees included, with one `git ls-tree -r -t -z`: path relative to the directory, directory or file, object ID, in git's order; `ErrNotFound` when the directory is missing (the caller treats a ref without `plans/` as no plans, as today). Test it against a temporary repository: nested directories, a missing directory, names with spaces and non-ASCII characters, and one git start per call.
- T-2: Rework `index.update` and `readPlan`: one listing of `plans/` (T-1's method, replacing `Store.Entries` there), grouping by plan, one `Store.Blobs` for every plan to read, and `readPlan` as a parse of entries and contents without git calls. Keep the behaviour of ADR 0005 and the edge cases in Context. Add an `internal/index` test that counts git starts through `GIT_TRACE` passed to `store.Open`: updating an index with 3 new plans and with 60 new plans starts the same number of git processes. Add or extend tests so that a missing `intent.md`, a broken intent, a broken event file, a non-ULID entry under `plans/`, a file named like a ULID, and a non-`.yaml` file in `events/` give the same rows as before.
- T-3: Update `docs/adr/0005-index-cache.md` (how changed plans are read). Run `go test -count=1 ./cmd/bfc -run 'TestHookAnswersWithin200msWith500Plans|TestReplyFindsTheMessageAmongManyPlans' -v` and time `bfc submit` in the many-plans fixture; put the times, before and after, in the pull request. Remove any comment in those tests that explains their slowness by the per-plan reads.

## Acceptance criteria

- AC-1: Updating an empty index to a plans ref with 3 plans and updating one to a ref with 60 plans start the same number of git processes, counted through `GIT_TRACE` in an `internal/index` test.
- AC-2: The new store method lists a directory of a commit recursively, trees included, with one git process, and returns `ErrNotFound` for a missing directory; a store test checks both.
- AC-3: For every plan, the index has the same title, labels, state, events, approvals, `intent.md` and `plan.md` text, search text and last activity as before the change; the existing `internal/index` tests pass unchanged, and new tests cover a missing `intent.md`, a broken intent, a broken event file, a non-ULID entry under `plans/` and a non-`.yaml` file in `events/`.
- AC-4: An update after a ref move that changes one plan out of many rereads only that plan: `Updated.Reread` holds its ID alone.
- AC-5: No git argument list grows with the number of plans: the listing names only the directory, and blob IDs go to git on stdin.
- AC-6: `bfc submit` in the many-plans fixture (500 plans, index not built yet) takes under 5 s on the machine of plan bfc-d9kh's measurement; the time is in the pull request.
- AC-7: `TestHookAnswersWithin200msWith500Plans` and `TestReplyFindsTheMessageAmongManyPlans` each take under 60 s in the full run of `go test -count=1 ./cmd/bfc`, on that machine and in the Windows CI shards.
- AC-8: `docs/adr/0005-index-cache.md` describes the read as one recursive listing and one `cat-file --batch` for all changed plans.
