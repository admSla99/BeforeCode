---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:28:42Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=5 ./internal/config ./internal/shellgate ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/config	0.393s
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.330s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.364s
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m303/no-gatemodel -count=1 -run GateSection ./internal/config
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestParseReadsTheGateSection (0.00s)
          config_test.go:467: Allow = ["curl" "git stash"], GateModel = ""; want ["curl" "git stash"], sonnet
          config_test.go:471: Render then Parse = ["curl" "git stash"], "", <nil>; want ["curl" "git stash"], sonnet
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/config	0.361s
      FAIL
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m303/no-gatemodel -count=1 -run GateModelDoesNothing ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestDoctorSaysThatGateModelDoesNothing (0.77s)
          doctor_test.go:359: config: want status warn, got line "ok    config: .beforecode/config.yaml is valid; local mode" in:
              ok    git version: git version 2.54.0.windows.1 (needs 2.38)
              ok    repository: C:/Users/Adam/AppData/Local/Temp/TestDoctorSaysThatGateModelDoesNothing642183347/001/repo
              ok    config: .beforecode/config.yaml is valid; local mode
              ok    plans ref: refs/beforecode/plans at 065850e
              skip  fetch refspec: local mode: plans are not shared
              skip  remote: local mode: plans are not shared
              ok    objects: all present
              skip  in sync: local mode: plans are not shared
              ok    format-version: 2
              ok    index: not built yet; the next read builds it
              ok    event files: 0 valid
              ok    check files: 0 readable
              ok    handoff files: 0 readable
              ok    plans: 0 valid
              ok    worktrees: none to remove
              ok    skipped events: none
              ok    short IDs: unique
              ok    skills: .beforecode/skills: answer-thread, firstmate, grill-intent, implement-task, plan-check, write-plan
              ok    claude: claude is C:\Users\Adam\.local\bin\claude.exe
              skip  claude models: claude.models is not set in .beforecode/config.yaml; bfc names no model
              skip  gh: the plan check is neither required nor automatic, and done.on_merge is not auto (check and done in .beforecode/config.yaml)
              skip  claude hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude shell hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude Gates: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude skill: no .claude/skills/beforecode/SKILL.md; bfc setup claude writes it
              ok    old plan check workflow: none
              skip  Desktop app's bfc: no Desktop app has recorded its bfc in C:\Users\Adam\AppData\Local\Temp\bfc-test-no-config-dir\bfc\desktop.json
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.885s
      FAIL
  - command: go test -count=1 ./internal/doctor
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/doctor\t1.238s"
  - command: go test -count=3 -run 'DoctorSaysThatGateModel|ShellHook' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t13.820s"
---

gate.allow lists exceptions to the table, gate.model does nothing and bfc doctor says so, and the docs describe the gate without a model.

## Changed
internal/config: Allow is read as written, DefaultGateAllow, GateAllow and GateReviewer are gone. internal/doctor: the config check warns about gate.model. .beforecode/config.yaml: no gate section. ADR 0042, 0003, 0041, AGENTS.md, CONTEXT.md, docs/design.md, docs/guide.md, docs/README.md.

## Acceptance criteria
AC-6, AC-7: TestParseReadsTheGateSection, TestDoctorSaysThatGateModelDoesNothing. AC-8: a real run of one Task in a throwaway repository ended completed, with a passing Change review; its gate.log has 8 lines and no verdict of a model. AC-9: outside the tests 282 lines came and 333 went.

## Tests
Both tests fail on code that drops gate.model.

## Left
none

## Questions
none
