---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:12:02Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m0 test -count=1 -run TestShellHookRunsTheCommandsOfARealRunAtOnce ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookRunsTheCommandsOfARealRunAtOnce (11.69s)
          hookshell_test.go:341: denied:
              bfc pull; bfc show bfc-3mfj | sed -n '/Open questions/,/--- intent/p;/--- Discussion/,$p'; bfc ask --help → bfc hook shell denied this command (fixed): no path outside the worktree: /Open questions/,/--- intent/p;/--- Discussion/,$p resolves to /Open questions/,/--- intent/p;/--- Discussion/,$p, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test820519633/worktrees/repo-cb453e35/bfc-y49e/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason.
              want all 43 to run
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.863s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m0 test -count=1 -run TestShellHookRunsTextThatOnlyLooksLikeAPath ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      son."; want allow
          hookshell_test.go:238: "bfc evidence run -- sed '/./!d' main.go": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: /./!d resolves to /./!d, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "go test -run=/sub ./...": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: -run=/sub resolves to /sub, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "git status && go test -run=/sub ./...": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: -run=/sub resolves to /sub, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "bfc evidence run -- go test -run=/sub ./...": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: -run=/sub resolves to /sub, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to C:., outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "git status && printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to C:., outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "bfc evidence run -- printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to C:., outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3704152346/worktrees/repo-9c096849/bfc-gmd2/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	12.873s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m1 test -count=1 -run TestShellHookRunsTextThatOnlyLooksLikeAPath ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookRunsTextThatOnlyLooksLikeAPath (12.75s)
          hookshell_test.go:238: "printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to /c, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test4283517462/worktrees/repo-2c22fd84/bfc-20q5/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "git status && printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to /c, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test4283517462/worktrees/repo-2c22fd84/bfc-20q5/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
          hookshell_test.go:238: "bfc evidence run -- printf '\\c'": decision = "deny", reason = "bfc hook shell denied this command (fixed): no path outside the worktree: \\c resolves to /c, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test4283517462/worktrees/repo-2c22fd84/bfc-20q5/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason."; want allow
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	12.983s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m2 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (13.67s)
          hookshell_test.go:280: "cat /etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /etc/passwd'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /etc/passwd\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat /./etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/./etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /./etc/passwd'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /./etc/passwd\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat /tmp/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/tmp/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /tmp/x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /tmp/x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat /tmp/no-such-dir/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/tmp/no-such-dir/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /tmp/no-such-dir/new'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /tmp/no-such-dir/new\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat /usr/bin": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/usr/bin": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /usr/bin'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /usr/bin\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat \"\\\\Users\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\Users\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat \"\\\\Users\\\\x\"'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat \"\\\\Users\\\\x\"\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	13.989s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m5 test -count=1 -run TestShellHookFollowsALinkThatLeadsOut ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookFollowsALinkThatLeadsOut (5.59s)
          hookshell_test.go:296: "cat C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3869114584/worktrees/repo-dae0d968/bfc-drhw/T-1/escape/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:296: "git diff --no-index --output=C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3869114584/worktrees/repo-dae0d968/bfc-drhw/T-1/escape/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:296: "bash -c 'cat C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3869114584/worktrees/repo-dae0d968/bfc-drhw/T-1/escape/new'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:296: "bash <<'EOF'\ncat C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3869114584/worktrees/repo-dae0d968/bfc-drhw/T-1/escape/new\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	5.800s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m3 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (10.15s)
          hookshell_test.go:280: "cat ~": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat ~'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat ~\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat ~/.ssh/id_rsa": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~/.ssh/id_rsa": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat ~/.ssh/id_rsa'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat ~/.ssh/id_rsa\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat ~name/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~name/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat ~name/x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat ~name/x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	10.420s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m4 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (9.58s)
          hookshell_test.go:280: "cat //server/share/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=//server/share/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat //server/share/x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat //server/share/x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat \"\\\\\\\\server\\\\share\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\\\\\server\\\\share\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat \"\\\\\\\\server\\\\share\\\\x\"'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat \"\\\\\\\\server\\\\share\\\\x\"\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat \"\\\\\\\\?\\\\C:\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\\\\\?\\\\C:\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat \"\\\\\\\\?\\\\C:\\\\x\"'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat \"\\\\\\\\?\\\\C:\\\\x\"\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	9.913s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m6 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (10.00s)
          hookshell_test.go:280: "cat /c": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/c": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /c'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /c\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat /c/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/c/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /c/x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /c/x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	10.208s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m7 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (9.31s)
          hookshell_test.go:280: "git diff --no-index --output=/etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=//etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/./etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/x/../etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/tmp/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/tmp/no-such-dir/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/usr/bin": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~/.ssh/id_rsa": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=~name/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=C:/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"C:\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\Users\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=C:/Users/Adam/AppData/Local/Temp/TestShellHookDeniesEveryPathThatLeadsOutside2865775442/001/repo/no-such-dir/new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/c": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/c/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=//server/share/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\\\\\server\\\\share\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=\"\\\\\\\\?\\\\C:\\\\x\"": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	9.534s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m8 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (8.03s)
          hookshell_test.go:280: "cat /x/../etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/x/../etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /x/../etc/passwd'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /x/../etc/passwd\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "cat ../../../x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=../../../x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat ../../../x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat ../../../x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	8.364s
      FAIL
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/mut/m9 test -count=1 -run TestShellHookDeniesEveryPathThatLeadsOutside ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesEveryPathThatLeadsOutside (7.82s)
          hookshell_test.go:280: "cat /./etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "git diff --no-index --output=/./etc/passwd": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash -c 'cat /./etc/passwd'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:280: "bash <<'EOF'\ncat /./etc/passwd\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	7.983s
      FAIL
  - command: go test -count=1 ./internal/shellgate ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.546s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.602s
  - command: go vet ./cmd/bfc
    result: passed
    rejects: false
    output: ""
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 -run ShellHook ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t24.604s"
  - command: go test -count=1 -run ShellHook ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t10.869s"
  - command: go test -count=1 -run ShellHook ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t16.181s"
  - command: docker run --rm -v C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad:/s:ro -v C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/lin:/lin:ro -e PATH=/lin/bin:/usr/local/bin:/usr/bin:/bin -w /s/mut/good/cmd/bfc --entrypoint /lin/m10.test bfc-demo-vhs:latest -test.count=1 -test.run TestShellHookDeniesAnUnlistedDirectoryOfTheRoot
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookDeniesAnUnlistedDirectoryOfTheRoot (2.23s)
          hookshell_test.go:316: "cat /.dockerenv/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:316: "git diff --no-index --output=/.dockerenv/x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:316: "bash -c 'cat /.dockerenv/x'": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
          hookshell_test.go:316: "bash <<'EOF'\ncat /.dockerenv/x\nEOF": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want a denial of the path
      FAIL
  - command: docker run --rm -v C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad:/s:ro -v C:/Users/Adam/AppData/Local/Temp/claude/cb0de3152477d067/6c853215-6ea3-4b2a-981f-69262c48bca2/scratchpad/lin:/lin:ro -e PATH=/lin/bin:/usr/local/bin:/usr/bin:/bin -w /s/mut/good/cmd/bfc --entrypoint /lin/good.test bfc-demo-vhs:latest -test.count=3 -test.run ShellHook
    result: passed
    rejects: false
    output: PASS
---

The shell gate takes a word for a path only when it can lead somewhere

## Changed
outsideRoot in cmd/bfc/hookshell.go, with leadsSomewhere and the list systemDirs; ADR 0042, docs/design.md and docs/guide.md. Commit a2d9839.

## Acceptance criteria
- AC-1: covered by TestShellHookRunsTextThatOnlyLooksLikeAPath
- AC-2, AC-3: covered by TestShellHookDeniesEveryPathThatLeadsOutside and TestShellHookFollowsALinkThatLeadsOut
- AC-4: covered by TestShellHookDeniesAnUnlistedDirectoryOfTheRoot, which skips on Windows; run in a Linux container
- AC-5: covered by TestShellHookRunsTheCommandsOfARealRunAtOnce, which now expects all 43; no other existing test changed
- AC-6: ADR 0042. It also names what else the rule does not see: a first part that the shell expands, such as /* (a CSS comment starts the same way), and \Windows without a drive
- AC-7: each new or edited test failed on at least one of 11 broken copies

## Tests
go build ./..., go vet ./cmd/bfc, the ShellHook tests (three times), internal/shellgate and internal/docscheck pass on Windows; the ShellHook tests pass three times in a Linux container.

## Left
none; macOS is tested in CI

## Questions
none
