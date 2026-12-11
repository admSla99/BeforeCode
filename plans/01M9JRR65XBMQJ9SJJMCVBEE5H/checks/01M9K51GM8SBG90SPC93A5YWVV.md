---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T18:14:58Z
agent: claude-code
plan: 01M9JRR65XBMQJ9SJJMCVBEE5H
pr: 194
head_sha: 5806029cfe352f4cecf8ae952518ac78606cb538
base_sha: 35128df0ba9b3d852aff157f84407a597f56f69d
plan_blob: 01ea3e77846546c20bcae74aa98206aa040cc87a
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: cannot-verify
  AC-6: met
  AC-7: cannot-verify
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: not-met
  AC-15: met
  AC-16: met
  AC-17: met
  AC-18: cannot-verify
  AC-19: cannot-verify
  AC-20: met
out_of_scope: []
---

14 met, 1 not met, 5 cannot verify.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `find` takes the bfc next to the executable over the PATH one, and the one beside `bfc-desktop.app` on darwin (TestFindNextToTheExecutable, TestFindBesideTheAppBundle). |
| AC-2 | met | Falls back to lookPath; with neither, ErrNotFound names the dirs and PATH, and the service shows that text (TestFindNowhere, TestBfcStatus). |
| AC-3 | met | A directory and a non-executable file are skipped (TestFindSkipsADirectory, TestFindSkipsANonExecutableFile; the second is skipped on Windows and runs in CI). |
| AC-4 | met | pack_test checks the linux tar.gz top-level names and the bfc's SHA-256, and that a wrong version exits non-zero. |
| AC-5 | cannot-verify | Needs a pushed v* tag; the workflow uploads the 3 archives and checksums-desktop.txt via sha256sum and changes GoReleaser only by draft: true. |
| AC-6 | met | pack.sh puts bfc beside bfc-desktop.app and fails unless `bfc version` prints the tag; the release job runs it on each runner. |
| AC-7 | cannot-verify | Manual check on Windows; added to docs/release-checklist.md. |
| AC-8 | met | CI and local runs pass in root and desktop/ (Windows test job still pending); the root go.mod has no Wails. |
| AC-9 | met | desktop/README.md "Download and install" has the asset table, the bundled bfc, scripts and `bfc update --desktop`, macOS/Windows unsigned steps and GTK 4/WebKitGTK 6.0; ADR 0027 exists, and ADR 0026 and 0018 link to it. |
| AC-10 | met | TestUpdateUpdatesTheDesktopApp: both files are vB and both update lines are printed. |
| AC-11 | met | TestUpdateWithoutTheDesktopApp; TestUpdateDesktopInstallsTheApp covers current and older bfc. |
| AC-12 | met | Bad checksum of either archive and a failed app install leave both unchanged (TestUpdateDesktopChecksumFailures, TestUpdateRestoresBfcWhenTheAppFails); download failures go the same path (TestDownloadDesktopFailures). |
| AC-13 | met | linux/arm64 --desktop fails before any request, naming the platforms and desktop/; --check --json has desktop.installed and desktop.version. |
| AC-14 | not-met | The warning names the recorded bfc's path and both versions but not the running bfc's path (internal/doctor/desktop.go:83); "both paths" is required. |
| AC-15 | met | internal/install/desktop_test.go: --desktop and BFC_DESKTOP=1 install both into one dir; a bad checksum leaves only bfc and exits non-zero; without the option there are no Desktop requests. |
| AC-16 | met | TestPsInstallsTheDesktopApp with and without BFC_DESKTOP=1. |
| AC-17 | met | installDesktop tests check the move to .old, the rename into place and the restore on failure, for .exe and .app. |
| AC-18 | cannot-verify | xattr removal is only tested with a fake runner and needs macOS; the Linux library hint is tested for install.sh, but bfc update's printing is not tested at command level. |
| AC-19 | cannot-verify | Needs a failing release run; by design publish needs desktop, so a failure leaves the draft. |
| AC-20 | met | TestRecordAddsThePathOnce and TestDesktopCheckDropsMissingEntries. |

No out-of-scope changes.
