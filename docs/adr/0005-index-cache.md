# ADR 0005: The SQLite index as a cache of the plans ref

Date: 2026-11-17. Status: accepted. Made for issue #15 (index with full-text search).

## Decision

**Location.** `<git common dir>/beforecode/index.db` (`git rev-parse --path-format=absolute --git-common-dir`), so all worktrees of a clone share one index and it is never in the working tree. One file, rollback journal (no WAL), opened as a `file:` URI with an escaped path so that `?` or `#` in the path is safe.

**Behind the reading interface.** `index.Open(ctx, store)` gives `Plans`, `Plan` and `Search`; each first calls `Update`, so the index never answers from an older state than the plans ref. `bfc list`, `bfc show`, the review commands and the TUI all read through `Plans`; nothing outside `internal/index` reads plans from the ref for display. `Plans` and `Search` return only header data; `Plan` also returns the documents, so a listing never copies every `intent.md` and `plan.md`.

**What is stored.** One row per plan: the git tree ID of its directory, the header (Short ID, title, labels, author), the derived state, approvals, last activity, and the text of `intent.md` and `plan.md` (TEXT, NULL for a missing file, `''` for an empty one). An FTS5 table `plan_text` shares the plan's rowid and holds the title, the body of `intent.md` and `plan.md`, without front matter and without HTML comments: the templates' `<!-- -->` hints are the same in every plan and would match everywhere. The `meta` row `ref_commit` is the plans ref commit the index was built from.

**Updating.** When the tip differs from `ref_commit`:

- If `ref_commit` is an ancestor of the tip, plans whose directory tree ID changed are read again, new ones are added and missing ones removed. Last activity comes from `git log ref_commit..tip`, taking the newest time per plan, and is merged with the stored one by `max`. This gives the same answer as a full read.
- Otherwise (first build, or a history that does not contain `ref_commit`) plans are still compared by tree ID, so only changed ones are read again, and last activity is computed from the whole history. A `ref_commit` that no longer exists (a replaced ref after `git gc`) counts as not an ancestor.

All changed plans are read together, with a number of git starts that does not grow with their number: one `git ls-tree -r -t` lists everything beneath `plans/`, trees included, which gives the tree ID of every plan directory and the blob IDs of its `intent.md`, `plan.md` and `events/<ULID>.yaml` files; one `git cat-file --batch`, with the blob IDs on stdin, reads those files for all changed plans; each plan is then parsed without git. No argument list grows with the number of plans, so a Windows command line never reaches its limit (plan bfc-qpjw). Plan directories are matched by ULID, ignoring case, as `ulid.ParseStrict` does; the row key is the canonical ULID.

`git log` runs with `--full-history`, so a change on a merged side counts even when the merge kept the other side; then the times for `ref_commit..tip` combined with those up to `ref_commit` are exactly the times up to `tip`. Readers first compare the tip with `ref_commit` without a transaction, and the schema check on open only reads; only creating the schema or a moved ref takes the write lock.

The update runs in one `BEGIN IMMEDIATE` transaction with a busy timeout, so two `bfc` processes wait for each other, and the tip is read after the lock is taken, so a process that waited never sets the index back to an older tip.

**Last activity is the newest commit time,** not the time of the first commit `git log` lists. They differ only with clock skew between machines; with `max` the incremental and the full update agree.

**Discard and rebuild.** `PRAGMA user_version` holds the schema version. A database of any other version, one without the tables of this version, or one SQLite reports as `SQLITE_CORRUPT` or `SQLITE_NOTADB` (on open or on any later query), is deleted with its journal files and rebuilt, without a message. When the file cannot be deleted (on Windows, while another `bfc` has it open), its tables are dropped in place instead. Any change to the schema or to the meaning of a column bumps the version, and so does any change that reads the same files differently (`core.Derive`, `core.ParseIntent`, what search indexes): plans whose directory did not change are not read again. ADR 0049 changed `core.Derive` without a bump, so an index of an older `bfc` kept finished plans in review (issue #352); since version 8 a test in `internal/index` fails when a fixed set of Events gives another Status under the same version. It covers Events only, not `core.ParseIntent` or what search indexes. There are no migrations.

**Search.** Each word of the query is quoted as an FTS5 phrase, so the user's text is never FTS5 syntax; all words must match. Ranking is `bm25`, then newest activity. The snippet marks matches with `[` `]` and is folded to one line.

## Considered

- Tracking changes by `git diff --name-only` between commits: tree IDs are simpler and also catch a plan that changed and changed back.
- `mattn/go-sqlite3`: needs CGO; ruled out by the design (one static binary). FTS5 support of `modernc.org/sqlite` is in `docs/design.md` §5.
