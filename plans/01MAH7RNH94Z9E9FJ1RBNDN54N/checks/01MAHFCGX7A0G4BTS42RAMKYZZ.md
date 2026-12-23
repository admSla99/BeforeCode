---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:52:57Z
agent: claude-code
plan: 01MAH7RNH94Z9E9FJ1RBNDN54N
pr: 318
head_sha: 2ffbb8aa1c9bb724f9a4449d40378422d3ab21d8
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
plan_blob: a15f63bb5bb8e9fc77eaeab07bb3f86a7e9c77d7
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
out_of_scope: []
---

6 met, 0 not met, 0 could not be verified.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | With the app installed, `ErrNoDesktopDownload` sets `doDesktop` false, so only `bfc` is replaced, the note names the release page and the command succeeds; `TestUpdateWithoutADesktopDownload` (v0.2.0) has a passing reading. |
| AC-2 | met | `DownloadDesktop` returns the same error for a missing platform line; the same test covers it with v0.3.0. |
| AC-3 | met | Wrong checksum, failed download and listed but missing archive stay other errors that return before any replacement; `TestUpdateBrokenDesktopDownloadChangesNothing` has a passing reading for all four cases. |
| AC-4 | met | Without an installed app the error returns before `Replace` and names the release page; `TestUpdateDesktopWithoutADesktopDownload` covers current and older `bfc`. |
| AC-5 | met | `desktop.updated` lost `omitempty` and `note` was added; `TestUpdateJSONWithoutADesktopDownload` checks both. |
| AC-6 | met | The replacing path is unchanged, existing tests are only added to, and `go test ./cmd/bfc` and `./internal/update/...` have passing readings (the fake server's extra checksum line is a test helper change). |

No out-of-scope changes.

Notes (not findings): `desktop.updated` now also appears as false in `bfc update --check --json` and other JSON output, which `docs/design.md` records. Rolling back with `bfc update <version>` to a release older than the Desktop app also prints the note, although that release page has no new app. CI tests were still running at the time of the check. No real release without a Desktop archive was tried, only fake releases over httptest.
