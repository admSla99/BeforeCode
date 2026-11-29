---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T14:21:11Z
agent: claude-code
plan: 01M8CSA9JC4A0H99CK0VG22BYY
pr: 148
head_sha: 79d1d079e101feb651e667586580a5987d9c8f23
base_sha: fe96321bfb85d8a206989e364274a24c97757c47
plan_blob: c11f440db114fecd1b313091e568414b134a1e3c
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: met
  AC-15: met
out_of_scope: []
---

15 met, 0 not met, 0 cannot verify.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `cmd/bfc/root.go` sets `Version` and the template `bfc {{.Version}}
`; `TestVersionFlagPrintsSameLineAsVersion` checks v0.1.0 and dev. |
| AC-2 | met | `bfc version --json` encodes `{"version":…}`; `TestVersionJSON`. |
| AC-3 | met | `e2e/update_test.go` `TestUpdateReplacesRunningBinary` builds v0.1.0 and v0.2.0, updates through a local server and checks `bfc --version`; CI ran it green on ubuntu, macos and windows. |
| AC-4 | met | `TestUpdateAlreadyInstalled`: message, no archive requested (`srv.Downloaded()`), binary unchanged. |
| AC-5 | met | `TestUpdateCheck` (exit 0/1/2, nothing installed) and `TestUpdateCheckJSON` (`current`, `latest`, `newer`). |
| AC-6 | met | `TestUpdateRollsBackToNamedVersion` (v0.1.5 and 0.1.5, says older), `TestUpdateUnknownVersion` (names v0.9.9, binary unchanged). |
| AC-7 | met | `TestDownloadFailures`, `TestUpdateChecksumFailures` and e2e `TestUpdateChecksumMismatchKeepsBinary`; mismatch error names expected and actual SHA-256. |
| AC-8 | met | `TestReplaceRestoresOldBinaryWhenFinalRenameFails` injects a failing final rename. |
| AC-9 | met | `TestUpdateRefusesDevBuild`: go install hint, exit 1 and 2 for `--check`, no request, binary unchanged. |
| AC-10 | met | `TestUpdateInsideAgent`: refuses with `CLAUDECODE` before any request; `--check` works. |
| AC-11 | met | `updatetest` fails the test on any path but `/releases/latest` and `/releases/download/…`; `TestNoGitHubAPI` scans the Go files. |
| AC-12 | met | Only `cmd/bfc/update.go` imports `internal/update`; doctor and the TUI gain no request. |
| AC-13 | met | `internal/doctor/plans.go` fix names `bfc update` and `go install`; the errors in plans.go, bootstrap.go, migrate.go, config.go end with `run bfc update`; tests updated. |
| AC-14 | met | `Latest` rejects a pre-release tag (`TestLatestRefusesPreRelease`); `TestUpdateInstallsNamedPreRelease`. |
| AC-15 | met | Tests use only `httptest` servers; CI Test (3 OS) and Lint jobs passed. |

No out-of-scope changes. `place.executable` in `cmd/bfc/workdir.go` and `internal/update/updatetest` serve the plan's tests. Note: two Grill answers (`--force` for dev builds, a warning after a roll back below the ref's format-version) are not in the approved plan.md and not implemented; ADR 0018 records the first.
