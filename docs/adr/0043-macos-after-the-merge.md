# ADR 0043: macOS is tested after the merge, not on pull requests

Date: 2026-12-17. Status: accepted. Decided by the maintainer. Amended by [ADR 0053](0053-installers-and-updates-for-the-desktop-app.md): decision 5, a release has no macOS app. Amends [ADR 0030](0030-main-skips-a-tested-tree.md): its test and Desktop jobs no longer include macOS, and the tree a pull request run records was not tested on macOS.

## Context

`ci.yml` ran `go test -race` and the Desktop app build on `macos-latest` on every pull request, and branch protection on `main` required `Test (ubuntu-latest)`, `Test (macos-latest)` and `Lint`. GitHub's macOS arm64 runners are short of capacity; GitHub marks such jobs with "Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times." In the pull request runs of 15 to 17 December 2026, at least one macOS job of 11 out of 14 runs was cancelled with "The job was not acquired by Runner of type hosted even after multiple attempts" after 15 to 24 minutes of waiting, so the run had to be started again. Every other job, Linux, the five Windows jobs, the Desktop app on Linux and Windows, and Lint, finished within about six minutes. Once a macOS job started, it ran four to five minutes: waiting for a runner was the whole delay, so faster tests cannot remove it.

The code that behaves differently on macOS is small: the case-insensitive file system in the edit hook (`cmd/bfc/hook.go`), the `bfc` found beside `bfc-desktop.app` (`desktop/internal/bfccli`) and the Desktop update for `darwin/arm64` (`internal/update`). Most of it takes the operating system as a parameter and is tested on Linux too. The commits that name macOS fixed tests, mostly their timing, not `bfc`.

## Decision

1. **No macOS on pull requests.** The `test` job of `ci.yml` runs on `ubuntu-latest` only, still named `Test (ubuntu-latest)`; the `desktop` job runs on `ubuntu-latest` and `windows-latest`.
2. **A workflow of its own.** `.github/workflows/macos.yml` runs the same steps on `macos-latest` in the jobs `Test (macos-latest)` and `Desktop app (macos-latest)`: on every push to `main`, every day at 03:17 UTC, and on request for any branch (`workflow_dispatch`, `gh workflow run macos.yml --ref <branch>`). It is separate so that its wait for a runner never holds the `ci.yml` run of `main`, whose concurrency group would otherwise keep the next push waiting.
3. **One run waiting at most.** Its concurrency group is the branch, without `cancel-in-progress`: a started run finishes, and a newer push replaces a run that has not started yet.
4. **Required checks.** Branch protection on `main` requires `Test (ubuntu-latest)` and `Lint`. `Test (macos-latest)` is no longer required, since no pull request run reports it.
5. **Releases unchanged.** `release.yml` still builds and tests the Desktop app on macOS for every tag (ADR 0029), so a release never ships a macOS build that failed.

## Limits

- **After the merge.** A change that breaks only macOS reaches `main` and is seen in the `macOS` run of that push, which GitHub reports to whoever pushed. The fix is a new pull request. Before the merge, run the workflow on the branch by hand when a change touches macOS-specific code.
- **Still the same queue.** The `macOS` runs wait for the same runners. A run that GitHub cancels unstarted tests nothing; the next push or the daily run tries again.
- **The daily run stops after 60 days without activity.** GitHub turns off scheduled workflows of a public repository that has no activity for 60 days.

## Considered options

- **macOS on pull requests as a check that is not required.** Rejected: the run still ends red when GitHub cancels the job, the `Tested` job of ADR 0030 needs every job, and a person or tool that waits for all checks still waits for macOS.
- **The Intel runner `macos-15-intel` on pull requests.** Rejected: GitHub names the arm64 runners as short, but it was not shown that the Intel ones start faster; the Desktop app ships for `darwin/arm64` only, and GitHub plans to retire its Intel macOS runners in 2027.
- **A paid macOS runner.** Rejected for now for its cost. GitHub's larger runners need an organization on a paid plan. A self-hosted runner on a public repository would run code from anyone's pull request on that machine.
