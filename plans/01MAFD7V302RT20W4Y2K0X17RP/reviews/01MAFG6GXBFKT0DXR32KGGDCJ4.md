---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:28:41Z
agent: claude-code
round: 1
verdict: blocking
head_sha: 13f812321dfd7b222bfc8050afe0a96b1e59f6b0
base_sha: 2d332899d4445ed5b1bd530a144a5bcfd75b5a06
plan_blob: 44f69f3eea090a2aa8bfabd067714734fcff8c78
findings:
  - severity: blocking
    file: desktop/frontend/src/App.svelte
    line: 192
    text: '`openPlan` was reachable only from the Inbox and the plan list, where no plan is open. The Tasks pane (line 313) now calls it while plan A is open, and it only replaces `current`. `PlanView` (line 272) is not keyed by plan, so its component state survives: an unsent comment in `Composer`, `selectedRef`, `askTarget` and the note in `ApproveBox` stay in the boxes and are sent to plan B, where Messages and Approvals are append-only. `openPlan` also skips what `back()` does (line 182): it neither calls `Service.StopAnswer` for A nor clears `turn`. A''s turn keeps running although leaving the plan view must stop it, and B says "Claude is answering another Question on this plan" with asking disabled. A''s `answered` or `stopped` event is then ignored because `e.plan !== current.short_id`, so B stays blocked until the person goes back or a turn event of B arrives. Leave the old plan as `back()` does and key `PlanView` by the plan''s ID.'
  - severity: blocking
    file: desktop/frontend/src/App.test.ts
    text: No test opens a second plan from the pane while another plan is open. AC-8 puts the pane beside an open plan and has a click open a plan, but "shows the Tasks pane beside every view" clicks a plan only from the Inbox. A test should open plan A, type a comment, start a Claude turn, click plan B in the pane, and check that the turn of A is stopped and that no text or turn state of A is left on B.
  - severity: advice
    file: desktop/frontend/src/App.svelte
    line: 295
    text: When opening a plan from the pane fails while another plan is open, `openPlan` sets `error`, but `ErrorMessage` is rendered only in the branch without an open plan. The click then seems to do nothing, and the error appears only after going back.
  - severity: advice
    file: internal/core/phase.go
    line: 282
    text: A `state.json` left at `running` by a dead runner gives `stopped` with "The run was interrupted before it finished the plan" however many Task Events are newer. When a person completes the remaining Tasks by hand and no pull request exists, the phase stays `stopped` instead of the `no-pull-request` of AC-4, and with an unreadable `gh` the message does not say that the pull request could not be read. AC-5 can be read to allow this and the command is the same, but the plan's Context names exactly this stale state. Consider applying the check for newer Events here too, or state the choice in docs/design.md.
---

`bfc work`, `core.PhaseOf`, the runner's `step` and the refresh loop do what the acceptance criteria say, and their tests cover them. The Tasks pane adds a direct switch from one open plan to another, which the app never had, and that switch skips the clean-up of leaving a plan. Unsent text and the Claude turn of the first plan carry over to the second, so a comment or an Approval note can be recorded on the wrong plan.
