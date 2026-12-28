---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T12:39:02Z
agent: claude-code
model: sonnet
task: T-2
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run FewGitProcesses
    result: passed
    rejects: true
    output: |2-
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/messages
              git --literal-pathspecs ls-tree -z c089be573a90d731848c9c23bb27c76d83c174cc
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/checks
              git --literal-pathspecs ls-tree -z fe0c1ef69f7a5bf6e4c76e5eaccc1cd7d20a0bbe
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/plan.md
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs for-each-ref --format=%(refname) %(refname:short) refs/heads/
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/messages
              git --literal-pathspecs ls-tree -z c089be573a90d731848c9c23bb27c76d83c174cc
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/checks
              git --literal-pathspecs ls-tree -z fe0c1ef69f7a5bf6e4c76e5eaccc1cd7d20a0bbe
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/plan.md
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs symbolic-ref --quiet --short HEAD
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs for-each-ref --format=%(refname) %(refname:short) refs/heads/
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/messages
              git --literal-pathspecs ls-tree -z c089be573a90d731848c9c23bb27c76d83c174cc
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/checks
              git --literal-pathspecs ls-tree -z fe0c1ef69f7a5bf6e4c76e5eaccc1cd7d20a0bbe
              git --literal-pathspecs cat-file --batch
              git --literal-pathspecs rev-parse --verify --quiet refs/beforecode/plans^{commit}
              git --literal-pathspecs ls-tree -z 551bba37925a328f8e45e4e8afa71ae096907b87 -- plans/01MAYAFN9TVVND3F5KRJRH4PND/plan.md
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	12.207s
      FAIL
  - command: go test -count=1 ./internal/store -run 'ReadFileAnswers|BranchesLists'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestReadFileAnswersAsReadDoes (0.24s)
          planread_test.go:18: ReadFile without the ref: store: path not found in refs/beforecode/plans, want ErrNotInitialised
      --- FAIL: TestBranchesListsLocalAndRemoteTrackingBranches (0.36s)
          planread_test.go:49: Branches(origin) = ["main" "topic/one"], ["HEAD" "main" "topic/two"], <nil>
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/store	0.731s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc ./internal/store
    result: passed
    rejects: false
    output: ""
  - command: go test -count=5 ./cmd/bfc -run FewGitProcesses
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t24.578s"
  - command: go test -count=5 ./internal/store -run 'ReadFileAnswers|BranchesLists'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/store\t3.247s"
  - command: go test -count=1 ./internal/store ./internal/index ./internal/tui
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/store	21.356s
      ok  	github.com/admSla99/BeforeCode/internal/index	16.691s
      ok  	github.com/admSla99/BeforeCode/internal/tui	19.652s
---

T-2 is done and committed (`d878e87b`): `bfc show` and the TUI detail now read a plan's directory once, and a test holds both at 12 or fewer `git` processes (AC-5, AC-6).

## Changed
- **One read per plan:** Messages, events, Handoffs, checks, reviews and `plan.md`'s ID come from one `ls-tree -r` and one `cat-file --batch` at the same tip (new `cmd/bfc/planread.go`).
- **Other repeated calls:** the index update, repository paths, branch list, author and `format-version` are now each read once.
- **Store:** `Branches` replaces `LocalBranches` and `RemoteBranches`, and `ReadFile` is new.
- **Before:** for the test's `in-progress` plan, `show` started 46 `git` processes, `show --json` 51 and the TUI detail 71.

## Checked
- **Passing:** `go build ./...`, `go vet` on `cmd/bfc` and `internal/store`, the `store`, `index` and `tui` tests, and the new tests five times in a row.
- **Reject runs:** without the single read, the count tests saw 39, 44 and 60 processes and failed. The two new store tests failed against broken `ReadFile` and `Branches`.
- **Output unchanged (AC-7):** `show` and `show --json` gave byte-identical output from the old and new binaries for all 3 plans in this repository.
- **Timing of the command alone, one run each:**

| Plan | Before | After |
| --- | --- | --- |
| `bfc-8dfc` (done) | 0.81 s | 0.23 s |
| `bfc-pn5b` (`in-progress`, still waits for `gh`) | 2.85 s | 2.39 s |

## Not proven
- **Local test failures:** 141 `cmd/bfc` tests fail in this session, and untouched `HEAD` fails the same names. Most are Gate or crewmate refusals caused by running inside an agent. CI has to confirm them, since a failure there could hide a regression.
- **Stale index:** the count tests run with the index up to date. Right after the Plans ref changes, updating it costs about 5 more processes (from reading the code), which would exceed 12.
- **How processes are counted:** the test uses git's own trace (`GIT_TRACE2_EVENT`), so `internal/store` needed no counting code, although the plan listed it there.

The shell gate refused two of my commands because it read a `/` in one script and a `../` path in another as outside the worktree. Neither ran, and I did the work with paths inside the worktree.
