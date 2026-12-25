---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T09:30:06Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./internal/shellgate -run 'Rtk|TestFixedLooksInto'
    result: passed
    rejects: true
    output: |-
      d_test.go:168: "rtk proxy git branch -avD x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk err git branch -avD x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk git branch -av x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk proxy git branch -av x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk err git branch -av x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk git branch --sort committerdate x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk proxy git branch --sort committerdate x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk err git branch --sort committerdate x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk git branch -f --list x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk proxy git branch -f --list x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk err git branch -f --list x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk git branch --set-upstream-to=origin/x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk proxy git branch --set-upstream-to=origin/x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk err git branch --set-upstream-to=origin/x": refusal = <nil>, want "changes what the clone shares with the developer" with the entry "git branch"
          refused_test.go:168: "rtk npm publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk proxy npm publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk err npm publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk npm --prefix web publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk proxy npm --prefix web publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk err npm --prefix web publish": refusal = <nil>, want "publishes" with the entry "npm publish"
          refused_test.go:168: "rtk cargo publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk proxy cargo publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk err cargo publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk cargo +nightly publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk proxy cargo +nightly publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk err cargo +nightly publish": refusal = <nil>, want "publishes" with the entry "cargo publish"
          refused_test.go:168: "rtk docker push x": refusal = <nil>, want "publishes" with the entry "docker push"
          refused_test.go:168: "rtk proxy docker push x": refusal = <nil>, want "publishes" with the entry "docker push"
          refused_test.go:168: "rtk err docker push x": refusal = <nil>, want "publishes" with the entry "docker push"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/shellgate	0.331s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'BehindRtk|TestAgentPresetsCommandLine'
    result: passed
    rejects: true
    output: |-
      prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done, crew steer, crew stop (ADR 0044, 0057), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, bfc crew status, bfc crew log, head, tail, grep, wc, go vet, cat (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
          firstmatecommands_test.go:194: Bash(rtk go vet:*) stands 0 times in ["Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(go vet:*)" "Bash(cat:*)"]
          firstmatecommands_test.go:194: Bash(rtk cat:*) stands 0 times in ["Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(go vet:*)" "Bash(cat:*)"]
          firstmatecommands_test.go:194: Bash(rtk read:*) stands 0 times in ["Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(go vet:*)" "Bash(cat:*)"]
          firstmatecommands_test.go:194: Bash(rtk git log:*) stands 0 times in ["Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(go vet:*)" "Bash(cat:*)"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	4.475s
      FAIL
  - command: go test -count=1 ./internal/shellgate
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/shellgate\t0.364s"
  - command: go test -count=1 ./cmd/bfc -run 'Rtk|AgentPresets|ShellHook'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t14.332s"
  - command: go test -count=1 ./cmd/bfc -run 'FirstMate|Settings|CommandsThat|CheckTools|Implement|PullRequest'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t53.891s"
  - command: go test -count=1 ./docs/... ./internal/config
    result: passed
    rejects: false
    output: |-
      go: warning: "./docs/..." matched no packages
      ok  	github.com/admSla99/BeforeCode/internal/config	0.365s
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.341s"
---

The gate, the First mate's list and four roles treat rtk <command> as <command>.

## Changed
internal/shellgate/rtk.go (new) with its use in shellgate.go; firstmate.go matches behind rtk; roles.go adds the rtk forms in equip. ADR 0059, notes in ADR 0042 and 0051, design.md, guide.md, AGENTS.md.

## Acceptance criteria
AC-1, AC-2, AC-7: TestShellHookJudgesTheCommandBehindRtk, TestRefusedJudgesTheCommandBehindRtk, TestFixedLooksIntoLoopsConditionsAndWrappers. AC-3: TestTheFirstMateRunsItsCommandsBehindRtk, TestBehindRtkIsOnlyAPlainCommand. AC-4, AC-6: TestAgentPresetsCommandLine.

## Tests
Each failed before the change and passes now.

## Left
none

## Questions
none
