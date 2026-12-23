---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:51:01Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./internal/update -run TestDownloadDesktopWithoutADownload
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestDownloadDesktopWithoutADownload (0.01s)
          desktop_test.go:152: no checksums-desktop.txt: no such release: the Desktop app of bfc v0.6.0 (no http://127.0.0.1:51012/releases/download/v0.6.0/checksums-desktop.txt), want ErrNoDesktopDownload true
          desktop_test.go:152: no line for the platform: checksums-desktop.txt of bfc v0.6.0 has no line for bfc-desktop_0.6.0_linux_amd64.tar.gz, want ErrNoDesktopDownload true
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/update	0.722s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestUpdateWithoutADesktopDownload$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUpdateWithoutADesktopDownload (0.01s)
          update_desktop_test.go:166: v0.2.0: bfc update: bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51021/releases/download/v0.2.0/checksums-desktop.txt); bfc and bfc-desktop v0.1.0 are unchanged
              Error: bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51021/releases/download/v0.2.0/checksums-desktop.txt); bfc and bfc-desktop v0.1.0 are unchanged
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.130s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestUpdateDesktopWithoutADesktopDownload$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUpdateDesktopWithoutADesktopDownload (0.04s)
          update_desktop_test.go:225: v0.1.0 -> v0.2.0: err lacks "http://127.0.0.1:51023/releases/tag/v0.2.0": bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51023/releases/download/v0.2.0/checksums-desktop.txt); bfc v0.1.0 is unchanged
          update_desktop_test.go:225: v0.2.0 -> v0.2.0: err lacks "http://127.0.0.1:51023/releases/tag/v0.2.0": bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51023/releases/download/v0.2.0/checksums-desktop.txt); bfc v0.2.0 is unchanged
          update_desktop_test.go:225: v0.1.0 -> v0.3.0: err lacks "http://127.0.0.1:51023/releases/tag/v0.3.0": bfc update: checksums-desktop.txt of bfc v0.3.0 has no line for bfc-desktop_0.3.0_linux_amd64.tar.gz; bfc v0.1.0 is unchanged
          update_desktop_test.go:225: v0.3.0 -> v0.3.0: err lacks "http://127.0.0.1:51023/releases/tag/v0.3.0": bfc update: checksums-desktop.txt of bfc v0.3.0 has no line for bfc-desktop_0.3.0_linux_amd64.tar.gz; bfc v0.3.0 is unchanged
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.155s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestUpdateJSONWithoutADesktopDownload$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUpdateJSONWithoutADesktopDownload (0.02s)
          update_desktop_test.go:242: bfc update --json: bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51026/releases/download/v0.2.0/checksums-desktop.txt); bfc and bfc-desktop v0.1.0 are unchanged
              Error: bfc update: no such release: the Desktop app of bfc v0.2.0 (no http://127.0.0.1:51026/releases/download/v0.2.0/checksums-desktop.txt); bfc and bfc-desktop v0.1.0 are unchanged
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.137s
      FAIL
  - command: go test -count=1 ./internal/update/...
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/update	0.722s
      ?   	github.com/admSla99/BeforeCode/internal/update/updatetest	[no test files]
  - command: go test -count=1 ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t511.951s"
  - command: go test -count=1 ./cmd/bfc -run 'TestUpdateBrokenDesktopDownloadChangesNothing$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUpdateBrokenDesktopDownloadChangesNothing (0.00s)
          --- FAIL: TestUpdateBrokenDesktopDownloadChangesNothing/listed_archive_missing (0.05s)
              update_desktop_test.go:202: err = <nil>
                  updated bfc v0.1.0 -> v0.2.0
                  note: the Desktop app C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothinglisted_archive_mis4285869255\001\bfc-desktop is not updated any more; the new Desktop app is on the release page, http://127.0.0.1:51379/releases/tag/v0.2.0, and you may delete the old one
              update_desktop_test.go:204: C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothinglisted_archive_mis4285869255\001\bfc holds "bfc v0.2.0", want "bfc v0.1.0"
          --- FAIL: TestUpdateBrokenDesktopDownloadChangesNothing/failing_checksums-desktop.txt (0.05s)
              update_desktop_test.go:202: err = <nil>
                  updated bfc v0.1.0 -> v0.2.0
                  note: the Desktop app C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingfailing_checksums-3387532524\001\bfc-desktop is not updated any more; the new Desktop app is on the release page, http://127.0.0.1:51380/releases/tag/v0.2.0, and you may delete the old one
              update_desktop_test.go:204: C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingfailing_checksums-3387532524\001\bfc holds "bfc v0.2.0", want "bfc v0.1.0"
          --- FAIL: TestUpdateBrokenDesktopDownloadChangesNothing/failing_archive (0.05s)
              update_desktop_test.go:202: err = <nil>
                  updated bfc v0.1.0 -> v0.2.0
                  note: the Desktop app C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingfailing_archive2894184131\001\bfc-desktop is not updated any more; the new Desktop app is on the release page, http://127.0.0.1:51381/releases/tag/v0.2.0, and you may delete the old one
              update_desktop_test.go:204: C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingfailing_archive2894184131\001\bfc holds "bfc v0.2.0", want "bfc v0.1.0"
          --- FAIL: TestUpdateBrokenDesktopDownloadChangesNothing/wrong_checksum (0.05s)
              update_desktop_test.go:202: err = <nil>
                  updated bfc v0.1.0 -> v0.2.0
                  note: the Desktop app C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingwrong_checksum689722991\001\bfc-desktop is not updated any more; the new Desktop app is on the release page, http://127.0.0.1:51378/releases/tag/v0.2.0, and you may delete the old one
              update_desktop_test.go:204: C:\Users\Adam\AppData\Local\Temp\TestUpdateBrokenDesktopDownloadChangesNothingwrong_checksum689722991\001\bfc holds "bfc v0.2.0", want "bfc v0.1.0"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.221s
      FAIL
  - command: go test -count=5 ./cmd/bfc -run TestUpdate
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t2.052s"
  - command: go test -count=5 ./internal/update/...
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/update	1.306s
      ?   	github.com/admSla99/BeforeCode/internal/update/updatetest	[no test files]
  - command: go test -count=1 ./internal/install
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/install\t6.423s"
  - command: a real release without a Desktop archive; only fake releases over httptest were used
    result: unchecked
    rejects: false
    output: ""
---

bfc update updates bfc alone when a release has no Desktop download

## Changed
- internal/update/desktop.go: ErrNoDesktopDownload, returned when checksums-desktop.txt is missing or has no line for the platform (the missing file no longer wraps ErrNoRelease).
- cmd/bfc/update.go: with the app installed, bfc is replaced alone with a note (text and the --json field note); --desktop without an app fails before anything is replaced and names the release page. desktop.updated is always in the JSON now, also in --check --json.
- internal/update/updatetest: NoDesktopLine and Failing (assets answered with 500).
- ADR 0029, docs/design.md, one sentence in docs/guide.md. Commit 2ffbb8a.

## Acceptance criteria
- AC-1, AC-2: covered by TestUpdateWithoutADesktopDownload, TestDownloadDesktopWithoutADownload
- AC-3: covered by TestUpdateBrokenDesktopDownloadChangesNothing, TestDownloadDesktopWithoutADownload
- AC-4: covered by TestUpdateDesktopWithoutADesktopDownload
- AC-5: covered by TestUpdateJSONWithoutADesktopDownload
- AC-6: covered by the existing tests, unchanged

## Tests
go test -count=1 of cmd/bfc, internal/update and internal/install passed; every new test failed against code it should reject, and passed 5 times in a row.

## Left
none

## Questions
none
