---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T20:48:23Z
agent: claude-code
task: T-2
done: true
---

Config version 6 with done.on_merge (offer | auto, default offer), its validation errors, and the bfc doctor gh warning under auto.

## Changed
- internal/config/config.go: Version 6; constants DoneOffer, DoneAuto; Config.OnMerge, DoneOnMerge() (default offer), AutoDone(); done section parsed with known fields; errors "the done section needs version 6" and "done.on_merge must be offer or auto, not %q"; Render writes the done section only when OnMerge is set.
- internal/doctor/doctor.go: checkGh also runs when done.on_merge is auto; the skip and not-found messages name the done section.
- cmd/bfc/merged_test.go: helper configDone(t, dir, onMerge) for later Tasks.

## Acceptance criteria
- AC-10: TestParseRejectsInvalidFilesNamingTheProblem (done in version 5, unknown on_merge, unknown done key; version 7 says run bfc update), TestTheDoneSectionDefaultsToOffer, TestParseReadsAutomaticDone, TestRenderWritesTheDoneSectionOnlyWhenSet, round trip.
- AC-9 (doctor part): TestDoctorChecksGhForAutomaticDone.

## Tests
go build ./..., go test ./... (all pass), golangci-lint run (no issues).

## Left
none. ADR 0003 notes for version 6 are part of T-6.

## Questions
none
