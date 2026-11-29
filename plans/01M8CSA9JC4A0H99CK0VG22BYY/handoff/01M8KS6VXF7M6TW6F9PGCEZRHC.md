---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T13:51:43Z
agent: claude-code
task: T-6
done: true
---

bfc doctor's fix for a newer format-version and the "update bfc" errors now point to bfc update

## Changed
internal/doctor/plans.go: the fix for a newer format-version is "run bfc update (a bfc built from source: go install github.com/admSla99/BeforeCode/cmd/bfc@latest)"; the unknown-event-types fix says "run bfc update". internal/doctor/doctor.go: config fix says "or run bfc update if it is newer". cmd/bfc/plans.go (error and warning), bootstrap.go, migrate.go, internal/config/config.go: "; update bfc" -> "; run bfc update". Tests in cmd/bfc and internal/config updated; no golden files held the text. ADRs 0003, 0006, 0007, 0016 still quote "update bfc" as history. Commit ed954b3.

## Acceptance criteria
AC-13: covered by TestDoctorChecksTheFormatVersion (fix names bfc update and go install), TestBootstrapRefusesANewerFormatVersion, TestANewerRefRefusesToWrite, TestNewRefusesToWriteAnotherFormatVersion, config "newer version" case.
AC-12: no command but bfc update calls internal/update (doctor makes no request).

## Tests
go build ./..., go test ./... (737 passed), golangci-lint run (0 issues).

## Left
none. Next: T-7 (docs and ADR 0018).

## Questions
none
