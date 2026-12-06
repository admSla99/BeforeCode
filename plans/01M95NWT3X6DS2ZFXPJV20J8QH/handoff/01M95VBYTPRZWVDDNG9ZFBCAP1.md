---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:15:47Z
agent: claude-code
task: T-3
done: true
---

gh lookup of a plan's pull requests (read only), with a fake gh for tests

## Changed
cmd/bfc/pullrequests.go: gh (path, dir, env), ghFromEnv(env, s) finds BFC_GH or gh on PATH (errGhMissing otherwise), loggedIn (gh auth status; error says run gh auth login), list (gh pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body), planPullRequests(ctx, g, s, v, plans): --search <Short ID> plus --head <b> for each local or sync-remote branch with the Short ID, deduplicated, kept by core.PullRequestPlan, sorted by number. cmd/bfc/testdata/fakegh: fake gh (FAKEGH_PRS, FAKEGH_LOG, FAKEGH_AUTH=fail). Commit 72ba9b6.

## Acceptance criteria
AC-3/AC-6 lookup part and AC-14 for these calls: TestPlanPullRequestsFollowTheRuleOfCheckFind. AC-7 lookup part: TestPlanPullRequestsWithoutGh. bfc done uses it in T-4.

## Tests
go test -run 'TestPlanPullRequests|TestCheckFind' ./cmd/bfc ok; golangci-lint ./cmd/bfc 0 issues.

## Left
none. For a command, call ghFromEnv(extraEnv(cmd), s).

## Questions
none
