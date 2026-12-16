---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-16T18:57:21Z
agent: claude-code
task: T-3
done: true
---

bfc prime and the claude hook line of bfc doctor name the claude.exempt paths.

## Changed
- cmd/bfc/prime.go: primeView.Exempt, read from the config when the hook is on; writeExempt adds a bullet after the instructions: "Files that match `claude.exempt` in `.beforecode/config.yaml` are edited without a plan, whatever the state of the Current plan: `docs/`, `**/*.md`.", at most primeListLimit entries, then "and N more in `.beforecode/config.yaml`".
- internal/doctor/doctor.go: checkClaudeHook passes with "; edits without a plan: docs/, **/*.md" when claude.exempt is set and enforce is on.
- New golden cmd/bfc/testdata/TestPrimeNamesTheExemptPaths.golden; the existing goldens did not change under -update.

## Acceptance criteria
- AC-8: TestPrimeNamesTheExemptPaths (golden), TestPrimeCommandReadsTheExemptPaths, TestPrimeCapsTheExemptPaths.
- AC-9: TestDoctorNamesTheExemptPaths.
- AC-5 (doctor part): TestDoctorRefusesAnInvalidExemptEntry.
- AC-6 (prime and doctor part): the existing prime goldens are unchanged, TestPrimeCommandReadsTheExemptPaths and TestDoctorNamesTheExemptPaths check the output without the key.

## Tests
go vet; go test -count=1 ./cmd/bfc -run 'TestPrime|TestDoctor'; go test -count=1 ./internal/doctor: pass.

## Left
none

## Questions
none
