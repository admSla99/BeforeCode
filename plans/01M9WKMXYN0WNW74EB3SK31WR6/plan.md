## Context

Measured on 2026-12-14 from the last ten CI runs and a local run:

- `Test (windows-latest)` takes 27 to 57 minutes. In the 54-minute run of `main` (run 49363513888) the `cmd/bfc` test binary ran 19 minutes and finished at the end of the step, so for about 35 minutes no test ran. The time goes to the test cache: without `-count=1`, `go test` passes `-test.testlogfile` to the test binary and, after it exits, rechecks every logged getenv, stat and open (`computeTestInputsID` in `cmd/go/internal/test`, with `filepath.EvalSymlinks` for each path outside the module, slow on Windows). The `cmd/bfc` test log has about 1.77 million entries, mostly stats from `exec.LookPath("git")` on every git start. Locally `go test ./...` took 14 min 49 s, of which `cmd/bfc` ran 392 s and the bookkeeping after it 8 min 10 s. `internal/store` + `internal/index`: 41 s without `-count=1`, 22 s with it.
- The test cache is never used in CI: the setup-go cache key is `go.sum` only, and the jobs log "Cache hit occurred on the primary key …, not saving cache". `-count=1` (which `go test` documents as the way to turn off test caching) loses nothing.
- Without the bookkeeping, `cmd/bfc` still runs 10 to 19 minutes on the 4-core Windows runner; every other package is far shorter (`e2e` up to about 4 minutes). The repository is public, so more standard runners in parallel cost nothing.
- `Test (macos-latest)` has no `-timeout`; `cmd/bfc` under `-race` runs 6.5 to 9 minutes there, and once failed with `panic: test timed out after 10m0s` (run 49337467826, attempt 1).
- Branch protection on `main` requires the checks `Test (ubuntu-latest)`, `Test (macos-latest)` and `Lint` (not strict). The Windows check is not required, so its job names may change; the required names must not.
- Every push to `main` runs the whole CI again. `main` gets pull requests through GitHub merge commits; when `main` did not move since the pull request's last CI run, the merge commit has the same tree as the `refs/pull/<n>/merge` commit that run tested.

## Approach

Three changes to the workflows, no change to the tests or to what runs where:

1. **No test-cache bookkeeping.** Every `go test` in `.github/workflows/ci.yml` and `release.yml` gets `-count=1`, and every one in `ci.yml` an explicit `-timeout 30m` (macOS and Linux too, so a slow runner does not hit Go's 10 minutes). The documented local commands in `CLAUDE.md` and `CONTRIBUTING.md` get `-count=1` as well, with one sentence on why.
2. **Windows in parallel.** `test-windows` becomes a matrix of five jobs: `cmd/bfc` split into four shards, and one job with every other package. A script `scripts/test-shard.sh <index> <count> <package>` lists the top-level tests with `go test -list '^Test'`, takes every `count`-th name starting at `index`, and runs them with `go test -count=1 -timeout 30m -run '^(A|B|…)$'`. The script fails when the list is empty or when `go test -list` fails, so a shard can never pass by running nothing. The job runs it with `shell: bash` (Git Bash on the Windows runner). The "rest" job runs `go test -count=1 -timeout 30m` on `go list ./...` without `cmd/bfc`. Linux and macOS stay one job each; macOS also has a limit of 5 concurrent jobs per account, which shards would use up.
3. **No second run of a tested tree on `main`.**
   - On `pull_request`, a last job `tested` needs every other job of `ci.yml`, runs only when all of them succeeded, and uploads an artifact named `tested-tree-<tree>` (`git rev-parse HEAD^{tree}` of the tested merge commit), kept 30 days.
   - On `push` to `main`, a first job `already-tested` (with `actions: read`) computes the tree of `HEAD` and asks `GET /repos/{owner}/{repo}/actions/artifacts?name=tested-tree-<tree>` through `gh api`. It counts an artifact only when it has not expired and its `workflow_run.head_repository_id` equals this repository's ID, so a run from a fork can never vouch for a tree. It sets the output `skip`.
   - The test and Desktop jobs need `already-tested` and run unless `skip` is `true`. `Lint` always runs. The job summary says which pull request run tested the tree, or that none did.
   - This is a decision worth an ADR: `docs/adr/0030-main-skips-a-tested-tree.md` records it and its limits (only the identical tree, only from this repository, same workflow file because the file is part of the tree).

Each change is measured in this plan's pull request: the job times of its own CI run against the baseline above, and for the skip, a push to `main` after the merge.

## Affected areas

- `.github/workflows/ci.yml`: `-count=1` and `-timeout 30m`, the Windows matrix, the jobs `tested` and `already-tested`, `needs`/`if` on the test and Desktop jobs.
- `.github/workflows/release.yml`: `-count=1` on both `go test` runs.
- `scripts/test-shard.sh`: new.
- `CLAUDE.md` (Commands, CI paragraph, Workflow step 4) and `CONTRIBUTING.md`: `-count=1` in the commands, the new CI layout.
- `docs/adr/0030-main-skips-a-tested-tree.md`: new.

## Out of scope

- Any change to Go tests or product code (plan bfc-d9kh covers the tests).
- Dropping a test, a system, `-race` or a lint step; paid larger runners.
- Moving `TEMP` or the Go cache to the D: drive or a Dev Drive on Windows.
- Path filters that skip jobs for docs-only changes.
- `release-config.yml` and the Release workflow's jobs other than `-count=1`.
- The names of the required checks `Test (ubuntu-latest)`, `Test (macos-latest)` and `Lint`, which stay as they are.

## Tasks

- T-1: Add `-count=1` to every `go test` in `ci.yml` and `release.yml` and `-timeout 30m` to every one in `ci.yml`; update the commands and the CI description in `CLAUDE.md` and `CONTRIBUTING.md`.
- T-2: Write `scripts/test-shard.sh` and turn `test-windows` into the matrix of four `cmd/bfc` shards and one job for the other packages; check locally that the four shards together list every top-level test of `cmd/bfc` exactly once.
- T-3: Add the `tested` and `already-tested` jobs and make the test and Desktop jobs skip on `main` when the tree was tested; write ADR 0030.
- T-4: Measure: put the job times of the pull request's CI run next to the baseline in the pull request description, and after the merge note there whether the push to `main` skipped its tests and how long it took.

## Acceptance criteria

- AC-1: Every `go test` command in `ci.yml` and `release.yml` has `-count=1`; every one in `ci.yml` has `-timeout 30m`.
- AC-2: The Windows tests run as five parallel jobs: four `cmd/bfc` shards and one for every other package. Run locally, `scripts/test-shard.sh` with index 0 to 3 and count 4 lists each top-level test of `cmd/bfc` exactly once in total, and it exits non-zero when it would select no test.
- AC-3: In this plan's pull request, every Windows job finishes in at most 12 minutes and the whole CI run in at most 15 minutes, with no test or system dropped and `-race` still on Linux and macOS.
- AC-4: The required checks `Test (ubuntu-latest)`, `Test (macos-latest)` and `Lint` keep their names and still report on pull requests.
- AC-5: A push to `main` whose tree has a `tested-tree-<tree>` artifact from a successful pull request run of this repository skips the test and Desktop jobs, runs `Lint`, and finishes in at most 3 minutes; its job summary names the run that tested the tree.
- AC-6: A push to `main` with a tree no pull request run tested (for example when `main` moved before the merge), or whose only matching artifact comes from a fork or has expired, runs every job.
- AC-7: `CLAUDE.md` and `CONTRIBUTING.md` show `-count=1` in the local test commands and describe the new CI layout; `docs/adr/0030-main-skips-a-tested-tree.md` records the skip and its limits.
