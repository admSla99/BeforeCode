---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:27:09Z
agent: claude-code
task: T-5
done: true
checks:
  - command: go test -count=1 ./internal/docscheck ./internal/config ./internal/agent/claude ./internal/doctor ./internal/shellgate
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.439s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.477s
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	3.194s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	2.894s
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.306s
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc ./internal/config ./internal/doctor ./internal/agent/...
    result: passed
    rejects: false
    output: ""
  - command: bash /tmp/m302/sub.sh 'Firstmate|FirstMate|TheCommandsThat|ShellHook|PrimeFirst|Skill'
    result: passed
    rejects: false
    output: |-
      55 tests of cmd/bfc match Firstmate|FirstMate|TheCommandsThat|ShellHook|PrimeFirst|Skill
      PASS
      PASS
      PASS
      PASS
  - command: bash /tmp/m302/mut.sh t5.py pass-without-allow skill-cuts-the-plan skill-finds-skills
    result: passed
    rejects: true
    output: "skill-cuts-the-plan: rejected by TestFirstmateSkillHoldsTheRulesOfADR0044 \nskill-finds-skills: rejected by TestFirstmateSkillHoldsTheRulesOfADR0044 \npass-without-allow: rejected by TestTheCommandsThatTheConfigAdds TestTheFirstMateReadsWithCommands "
not_done:
  - the pull request opens after the Change review
---

ADR 0051, the docs and the real runs; two fixes that the real runs asked for

## Changed
- New `docs/adr/0051-what-a-session-starts-with.md`; ADR 0003 (version 12), 0010, 0042, 0044, `docs/design.md`, `docs/guide.md`, `docs/README.md`, `CONTEXT.md`, `AGENTS.md`.
- `cmd/bfc/hookshell.go`: the hook allows outright what the First mate may run. A hook of the developer had rewritten `gh run view` to `rtk gh run view`, which Claude Code then refused.
- The `firstmate` skill: never cut `bfc show` or `bfc inbox` (it did, and reported a wrong state), and follow a skill only when the message of the turn lists it (with `skills: off` it had found the file by itself).

## Acceptance criteria
- AC-4: real run, the hooks of `bfc setup claude` ran in all 10 roles; `doctor` has no Bash, so only the prompt hook can.
- AC-5: real run in a clone of this repository: First mate 16,401 tokens (before 50,678), Task 14,399 (34,867); every role is in ADR 0051.
- AC-6: real run: Task completed, review passed. Task $0.0941 (#311: $0.2111), Change review $0.0518 ($0.1171), two First mate turns $0.0491 ($0.2355).
- AC-11: real run: the First mate wrote the plan, the runner implemented it, after the merge the next turn followed the skill; with `skills: off` 5 of 5 runs did not, 2 of them in a session that had used it before.
- AC-13: real run against this repository: the 11 failed tests of the last failed CI run and the cost of a plan, no plan and no file changed.

## Tests
The tests of the First mate, the shell hook, skills and the changed packages pass; the two fixes are each rejected when broken.

## Left
The pull request, after the Change review.

## Questions
none
