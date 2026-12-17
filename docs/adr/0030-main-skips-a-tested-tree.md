# ADR 0030: A push to main skips the tests of a tree a pull request already tested

Date: 2026-12-15. Status: accepted. Decided by the maintainer in plan bfc-0wnw. Amended by [ADR 0043](0043-macos-after-the-merge.md) on 2026-12-17: the test and Desktop jobs of `ci.yml` no longer run on macOS, `.github/workflows/macos.yml` tests macOS on every push to `main` whether or not the tree was tested, and branch protection requires `Test (ubuntu-latest)` and `Lint` only.

## Context

Every push to `main` ran the whole CI again: the tests on Linux, macOS and Windows and the Desktop app on all three, up to an hour on Windows. `main` gets its changes through pull requests merged by GitHub. When `main` did not move between a pull request's last CI run and its merge, the merge commit has the same tree as the `refs/pull/<n>/merge` commit that run tested, so the second run tests the same files with the same workflow again.

Branch protection on `main` requires `Test (ubuntu-latest)`, `Test (macos-latest)` and `Lint` on pull requests (not strict, so `main` may move before a merge). It says nothing about runs on `main` itself.

## Decision

1. **A pull request run records its tree.** In `.github/workflows/ci.yml` the last job, `Tested`, needs every other job and runs only on `pull_request` when all of them succeeded. It uploads an artifact named `tested-tree-<tree>`, where `<tree>` is `git rev-parse HEAD^{tree}` of the tested merge commit, kept 30 days.
2. **A push to `main` looks for it.** The first job, `Already tested`, runs only on `push`. It computes the tree of `HEAD` and lists the artifacts named `tested-tree-<tree>` through `gh api` (`GET /repos/{owner}/{repo}/actions/artifacts?name=…`, with `actions: read`). It counts an artifact only when it has not expired and its `workflow_run.head_repository_id` is this repository's ID. It sets the output `skip` and writes the job summary: the run that tested the tree and its branch, or that none did.
3. **What skips.** The test jobs (Linux, macOS, the Windows shards) and the Desktop app jobs need `Already tested` and run unless `skip` is `true`. `Lint` always runs. On pull requests `Already tested` is skipped and every job runs as before.
4. **When in doubt, test.** When the API call fails, `skip` is `false` and every job runs.

## Limits

- **Only the identical tree.** A different tree, for example when `main` moved before the merge or the pull request was merged without a fresh run, runs every job. Nothing is skipped for a tree that is only "close".
- **Only from this repository.** A run of a pull request from a fork can upload artifacts too; its `head_repository_id` is the fork's, so it never vouches for a tree. A branch of this repository can only be pushed by someone with write access.
- **Same workflow.** `.github/workflows/ci.yml` is part of the tree, so the run that tested the tree ran the same jobs that `main` would run. A pull request that changes the workflow is tested by its own version, which is then the version on `main`.
- **30 days.** An expired artifact does not count; a tree tested longer ago runs every job.
- **No other workflows.** `release.yml` and `release-config.yml` are unchanged; a release still tests its tag.

## Considered options

- **Test every push to `main` again.** The previous behaviour; rejected for its cost, since the run repeats what passed minutes before.
- **Skip by commit SHA.** Rejected: the merge commit on `main` is a new commit, never the tested `refs/pull/<n>/merge` commit, so it would never match. The tree is what was tested.
- **A merge queue.** Rejected for now: it would test the merge before it lands and make the push run redundant, but needs settings outside the repository and slows every merge.
- **Accept artifacts from forks.** Rejected: anyone can open a pull request from a fork and run a modified workflow there.

## Consequences

- A push to `main` with a tested tree runs `Already tested` and `Lint` only, a few minutes instead of up to an hour.
- A failure that shows up only on `main`, such as a flaky test, is no longer seen on such a push; it was seen, or not, on the pull request with the same tree.
- Each successful pull request run keeps one tiny artifact for 30 days.
