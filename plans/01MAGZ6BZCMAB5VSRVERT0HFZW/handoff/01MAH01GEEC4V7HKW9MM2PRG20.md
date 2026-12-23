---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:24:48Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=5 ./internal/shellgate
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/shellgate\t0.332s"
  - command: go vet ./cmd/bfc ./internal/shellgate
    result: passed
    rejects: false
    output: ""
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m303/none-refused -count=1 ./internal/shellgate
    result: passed
    rejects: true
    output: |2-
       "cargo publish"
          refused_test.go:92: "bfc evidence run -- bfc evidence run -- cargo publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run --task T-1 --rejects -- cargo publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "ls && cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "ls; cargo +nightly publish | cat": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "ls\ncargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "(cargo +nightly publish)": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "for i in 1 2; do cargo +nightly publish; done": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "if ! cargo +nightly publish; then ls; fi": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "env A=b cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "A=b cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bash -c 'cargo +nightly publish'": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run -- cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run --other -- cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run -- bfc evidence run -- cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "bfc evidence run --task T-1 --rejects -- cargo +nightly publish": refusal = <nil>, want "publishes" and the entry "cargo publish"
          refused_test.go:92: "docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "ls && docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "ls; docker push x | cat": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "ls\ndocker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "(docker push x)": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "for i in 1 2; do docker push x; done": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "if ! docker push x; then ls; fi": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "env A=b docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "A=b docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bash -c 'docker push x'": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bfc evidence run -- docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bfc evidence run docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bfc evidence run --other -- docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bfc evidence run -- bfc evidence run -- docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
          refused_test.go:92: "bfc evidence run --task T-1 --rejects -- docker push x": refusal = <nil>, want "publishes" and the entry "docker push"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/shellgate	0.325s
      FAIL
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m303/no-table -count=1 -run 'ShellHookLogs|ShellHookDeniesTheCommandsOfTheTable|ShellHookReadsGateAllow' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookLogsEveryVerdict (3.41s)
          hookshell_test.go:324: line 2 = {Command:./deploy.sh
              ssh host Step:allow Verdict:allow Reason:no rule refuses it Session:bfc-agyd/T-1}, want {command:./deploy.sh
              ssh host step:table verdict:deny reason:sends or loads}
      --- FAIL: TestShellHookReadsGateAllowFromTheDefaultBranch (3.71s)
          hookshell_test.go:289: "curl http://localhost:8080": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want "gate.allow permits it"
          hookshell_test.go:289: "git push origin bfc-x && curl x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want "gate.allow permits it"
          hookshell_test.go:289: "ssh host": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want "sends or loads over the network"
          hookshell_test.go:289: "curl x; git stash": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want "changes what the clone shares"
      --- FAIL: TestShellHookDeniesTheCommandsOfTheTable (3.77s)
          hookshell_test.go:248: "ls && curl -s https://example.com/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "sends or loads over the network" and "curl"
          hookshell_test.go:248: "git push origin bfc-x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "sends or loads over the network" and "git push"
          hookshell_test.go:248: "gh pr create --fill": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "sends or loads over the network" and "gh pr create"
          hookshell_test.go:248: "git config --global user.name x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "changes the machine" and "git config --global"
          hookshell_test.go:248: "bash -c 'git stash'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "changes what the clone shares with the developer" and "git stash"
          hookshell_test.go:248: "bfc evidence run -- npm publish": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial with "publishes" and "npm publish"
          hookshell_test.go:254: gh pr create of T-2: decision = "allow", reason = "bfc hook shell: no rule refuses it"; want "deny"
          hookshell_test.go:257: gh pr merge of T-2: decision = "allow", want deny
          hookshell_test.go:257: gh pr merge of pull-request: decision = "", want deny
          hookshell_test.go:254: gh pr create of check: decision = "", reason = ""; want "deny"
          hookshell_test.go:257: gh pr merge of check: decision = "", want deny
          hookshell_test.go:254: gh pr create of thread: decision = "", reason = ""; want "deny"
          hookshell_test.go:257: gh pr merge of thread: decision = "", want deny
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	3.904s
      FAIL
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m303/no-path-check -count=1 -run 'ShellHookRunsTheCommandsOfARealRun|ShellHookDoesNotPass' ./cmd/bfc
    result: passed
    rejects: true
    output: "--- FAIL: TestShellHookDoesNotPassWhatTheShellWouldSpellAnotherWay (3.43s)\n    hookshell_test.go:443: \"git commit -F - <~/.ssh/id_rsa\": decision = \"allow\", reason = \"bfc hook shell: no rule refuses it\"; want a denial naming \"no path outside the worktree\"\n    hookshell_test.go:443: \"git commit -F - </etc/passwd\": decision = \"allow\", reason = \"bfc hook shell: no rule refuses it\"; want a denial naming \"no path outside the worktree\"\n--- FAIL: TestShellHookRunsTheCommandsOfARealRunAtOnce (4.56s)\n    hookshell_test.go:224: denied:\n        \n        want only the sed script that reads as a path\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t4.685s\nFAIL"
  - command: go test -count=3 -run ShellHook ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t13.665s"
---

The shell gate asks no model: it refuses the fixed denials and the commands of one table, and runs everything else.

## Changed
internal/shellgate/refused.go (new): the table and Refused. internal/shellgate/shellgate.go: AllowedBy is gone, Effective is simpler. cmd/bfc/hookshell.go: step 2 is the table, the reviewer with its prompt, timeout and Questions is gone; the config is read only for a command of the table. cmd/bfc/testdata/manual-run-commands.jsonl: the 43 commands of the manual run without personal data.

## Acceptance criteria
AC-1, AC-4: TestShellHookRunsTheCommandsOfARealRunAtOnce. AC-2: TestRefusedNamesTheGroupAndTheEntryOfTheTable, TestShellHookDeniesTheCommandsOfTheTable. AC-3: TestRefusedLeavesEverythingElseAlone. AC-5: the tests of the fixed denials, outside paths and other sessions are unchanged. AC-6: TestRefusedKeepsTheExceptionsOfGateAllow, TestShellHookReadsGateAllowFromTheDefaultBranch. AC-7: gh pr create, TestShellHookDeniesTheCommandsOfTheTable.

## Tests
13 broken copies of the code; each new and each edited test fails on at least one of them.

## Left
none

## Questions
none
