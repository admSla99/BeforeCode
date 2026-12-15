---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T21:30:01Z
agent: claude-code
plan: 01M9XS44F7HCTM1BJSKS4EF2TR
pr: 203
head_sha: 94a0c871d063e815a52832a80c707ceabe28ac88
base_sha: b0265fa6d108ce6c160f9e307d42b2fcd09a99f8
plan_blob: f8546c0043da82086e9b765fc12678087793b932
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
out_of_scope: []
---

6 met, 0 not met, 0 cannot verify.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `ApproveBox.svelte` shows Submit for an allowed draft, `App.svelte` calls `Service.Submit` and reloads the plan; `TestSubmitInTwoClones` submits with the real `bfc` under `required_approvals: 0` from the config and the author may approve next; vitest "submits a draft". |
| AC-2 | met | When `submit` is not allowed and the viewer is the author, the box shows `bfc`'s reason (from `core.CheckSubmit` via `planActions`) and no button; vitest "shows the author why a draft cannot be submitted" and `TestSubmitRefusal`. |
| AC-3 | met | `viewerIsAuthor` hides the submit part from other viewers; vitest "shows nothing to a viewer who is not the author of a draft"; `TestSubmitInTwoClones` refuses ben. |
| AC-4 | met | `bfc submit --json` uses the new `runReviewJSON` shared with approve; `TestSubmitJSON` checks `short_id`, `state`, `approvals`, `required_approvals`, `approvers` and the unchanged plain output. |
| AC-5 | met | `docs/adr/0033-desktop-app-submits-plans.md` added; ADR 0027's status line names it; `docs/design.md`, `CLAUDE.md` and `desktop/README.md` list submit among the Desktop app's Gates. |
| AC-6 | met | The Desktop frontend and service have no withdraw, close or done; vitest "offers no withdraw, close or done" shows only Approve even when `bfc` allows them. |

No out-of-scope changes. (The rename of the service type `Approved` to `GateResult` and the regenerated bindings serve the new `Submit`.)
