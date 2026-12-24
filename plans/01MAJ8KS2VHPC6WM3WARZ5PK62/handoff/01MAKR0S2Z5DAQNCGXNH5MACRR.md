---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T10:02:19Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./cmd/bfc ./internal/tui -run 'FirstmateRunsBfcCrew|SaysCrewmate|FirstMateReads|RolePreset|AgentPreset|TaskRunsAreCrewmates'
    result: passed
    rejects: true
    output: |-
      "work":{"yours":[{"plan":"01MAKQV60MWBZFKYPDN8FFVQ8D","short_id":"bfc-wbzf","title":"Payments","labels":[],"state":"in-progress","done":[],"now":[{"id":"T-1","text":"Add the client.","state":"claimed","holder":{"name":"Ada Lovelace","email":"ada@example.com"}}],"next":[{"id":"T-2","text":"Wire the flag,\nbehind the setting.","state":"open"}]}],"ready":[{"plan":"01MAKQV60MWBZFKYPDN8FFVQ8D","short_id":"bfc-wbzf","title":"Payments","task":{"id":"T-2","text":"Wire the flag,\nbehind the setting.","state":"open"}}],"paused":[],"alone":true}}
              ```
          crewwords_test.go:47: the skill names status at -1 and log at -1, want status first
      --- FAIL: TestTheFirstMateReadsWithCommands (5.16s)
          firstmatecommands_test.go:86: "bfc crew status": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done (ADR 0044), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
          firstmatecommands_test.go:86: "bfc crew log": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done (ADR 0044), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
          firstmatecommands_test.go:86: "bfc crew log x | bfc crew log y": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done (ADR 0044), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
          firstmatecommands_test.go:86: "bfc crew status x | bfc crew status y": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done (ADR 0044), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	5.311s
      --- FAIL: TestTaskRunsAreCrewmates (0.01s)
          runview_test.go:120: the screen tasks lacks "    crewmate: Running payment tests"
          runview_test.go:120: the screen log lacks "T-2 · run log of its crewmate · running 1m05s"
          runview_test.go:120: the screen stop lacks "Stop T-2's run? Its crewmate ends, and its Task is released with a Handoff."
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/tui	0.088s
      FAIL
  - command: go test -count=2 ./cmd/bfc -run 'Firstmate|FirstMate|Crew|Preset|Role|Config'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t107.111s"
  - command: go test -count=1 ./internal/tui ./internal/docscheck .
    result: failed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/tui	15.912s
      --- FAIL: TestRealRepositoryPasses (0.00s)
          docscheck_test.go:56: the repository fails its own docs check:
              AGENTS.md has 1549 words, more than 1,500: move the excess to the page under docs/ that owns it (the table in AGENTS.md says which) and keep AGENTS.md short
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/docscheck	0.274s
      ?   	github.com/admSla99/BeforeCode	[no test files]
      FAIL
  - command: go test -count=1 ./internal/tui ./internal/docscheck
    result: failed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/tui	15.849s
      --- FAIL: TestRealRepositoryPasses (0.01s)
          docscheck_test.go:56: the repository fails its own docs check:
              AGENTS.md has 1514 words, more than 1,500: move the excess to the page under docs/ that owns it (the table in AGENTS.md says which) and keep AGENTS.md short
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/docscheck	0.296s
      FAIL
  - command: go test -count=1 ./internal/tui ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/tui	15.849s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.285s
---

The TUI, the First mate's skill and `bfc prime firstmate` say crewmate, and ADR 0055 defines it.

## Changed
`internal/tui` (tasks tab, log, stop question, 4 goldens), `cmd/bfc/firstmate.go` (may run `bfc crew status` and `bfc crew log`, no other `bfc crew` command), `primefirstmate.go`, the built-in `firstmate` skill (which is the repository's copy), `docs/adr/0055-crewmates.md`, `CONTEXT.md`, `AGENTS.md`, `docs/tui.md`, `docs/design.md`, notes in ADR 0044 and 0051.

## Acceptance criteria
AC-12: covered for the TUI and `bfc` by `TestTaskRunsAreCrewmates`, `TestFirstmateRunsBfcCrew`, `TestPrimeFirstmateSaysCrewmate`; the Desktop app follows in T-4.

## Tests
`go test ./internal/tui ./internal/docscheck` and the First mate, crew, preset, role and config tests of `cmd/bfc` pass; the new and edited ones failed on the code before.

## Left
none

## Questions
none
