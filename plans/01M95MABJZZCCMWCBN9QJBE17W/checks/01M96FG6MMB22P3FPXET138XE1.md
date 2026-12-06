---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T20:07:37Z
agent: claude-code
plan: 01M95MABJZZCCMWCBN9QJBE17W
pr: 158
head_sha: 736001d8ac6093f420dc623ac9d141ce769f9275
base_sha: 1c106ddced0d27d50cdd423c979382b94fce9857
plan_blob: 1913a81477521d640f89ae1373ae83206a76f7cb
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: cannot-verify
  AC-8: met
out_of_scope: []
---

7 met, 0 not met, 1 cannot verify.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `inbox.go` renders the summary box (`You're clear.  Nothing needs you right now.` / `<n> things need you.`) and the four sections, each empty one says so on its header; golden files `TestInboxEverythingEmpty`, `TestInboxNothingWaits`; the adapter fills `Me` from the git author. |
| AC-2 | met | `tuiPlans.Inbox` uses `gatherWaiting`, the same code as `bfc inbox`; each line starts with `Finding`, `Review` or `Question` (`TestInboxListsWhatWaits.golden`). |
| AC-3 | met | `core.WorkOf` splits Tasks into Done, Now (every claimed Task) and Next (open, plan.md order); the screen shows Done (n), Now with state, `T-n`, highlighted ` you ` and `Peter (claude-code)`, Next joined with →; `TestWorkOf`, `TestInboxShowsTheWork.golden`. |
| AC-4 | met | `WorkOf` gives the open Tasks of approved/in-progress plans and the Paused Tasks with the first line of the latest Handoff; shown with `by <holder> · <note>`; `TestWorkOf`, `TestTUIAdapterInboxGivesTheWork`, `TestInboxClaimsATask.golden`. |
| AC-5 | met | enter sends `openPlanMsg` for any selected line; `c` is enabled only on Ready for an agent/Paused lines and calls `Plans.Claim`; the app syncs on `claimDoneMsg` and the Inbox reloads (`TestAppSyncsAfterAClaimFromTheInbox`, `TestInboxClaimsATask`); a lost Claim shows the `bfc claim` error (`TestInboxShowsTheErrorOfALostClaim`, `TestTUIAdapterClaimsLikeBfcClaim`). |
| AC-6 | met | `x` sets `hideHint` on the Inbox model, which the app keeps for the session; `TestInboxEverythingEmpty.golden` shows no hint after x. |
| AC-7 | cannot-verify | Fit at 80x24 with the help line on the bottom row is tested (`TestInboxFits80x24`, golden files), and the screen follows the conventions (keys.go, styles.go, I/O in tea.Cmd, fake adapter); but the by-eye review of the golden files and the `-race` run (CI still pending, no cgo locally) are not visible in the diff. |
| AC-8 | met | `runClaim` and `tuiPlans.Claim` both call `claimTask` in `cmd/bfc/claim.go`; no second claim write exists. |

No out-of-scope changes. Notes: an empty Your work says `nothing claimed` (plan.md names only `nothing ready`/`nothing paused`), and `tui.InboxData` carries `Me`; both are stated in the pull request.
