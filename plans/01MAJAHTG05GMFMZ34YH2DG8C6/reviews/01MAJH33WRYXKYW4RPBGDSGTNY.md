---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:42:01Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: ce7d3dc9b4505adf880bee23da16a7636cb0b433
base_sha: 410ab2ba50655e321e2c536399141792db60950e
plan_blob: 192b350b1b996a3602811cb2df52ec63301fe08f
findings:
  - severity: blocking
    file: desktop/src/renderer/src/lib/conversation.ts
    line: 51
    text: A wake's reply is shown twice (AC-5). An exchange counts as logged only when the turn's `at` is not before the exchange's `at`. For a wake, the main process sends no `queued` event and sends `started` only after `wakeShown` (1000 ms, service.ts), so applyFirstmate stamps `at` about 1 s after bfc was started, or at the end for a shorter wake. bfc sets the turn's `At` before it starts Claude Code (cmd/bfc/firstmate.go:247), normally well within that second. The comparison then fails, the exchange goes to `ended`, and the same reply appears once from the log and once from the app until the repository is opened again. Wakes run after answers, Approvals and changed syncs, so this is a common path. Match a wake without this lower bound, or give it the time its run began.
  - severity: blocking
    file: desktop/src/renderer/src/lib/conversation.test.ts
    line: 44
    text: 'The only test that matches a wake with its log turn gives both the same time, `at(1)`, which does not happen in the app: the exchange of a wake is stamped after the logged turn began. The wake test in talk.test.ts (line 72) keeps the log empty. A test is missing in which the log turn is some hundred milliseconds older than the wake''s exchange and the reply must show once; it would fail on the current code.'
  - severity: advice
    file: desktop/.vitest/json/output.json
    line: 1
    text: 'Commit d4ba8ed added a generated vitest report of a failed run (`success: false`), with absolute paths of the author''s machine. Nothing uses it. Remove it and add `.vitest/` to desktop/.gitignore, so that it does not come back.'
  - severity: advice
    file: desktop/src/renderer/src/views/Talk.tsx
    line: 150
    text: The oldest Question is rendered in its own slot and the others in a separate array (line 156), so a card remounts when it becomes the oldest. With all Questions shown, text typed in the second card is lost when the first is answered or skipped, also when that happens in another clone and arrives by a sync. Render all visible Questions from one keyed list.
  - severity: advice
    file: desktop/src/renderer/src/lib/app.ts
    line: 331
    text: '`thenReload` reloads the Inbox after a refusal too. When bfc refuses because the Question was already answered or skipped elsewhere, the reload can drop the Question, and its card goes with the reason and the typed text, although AC-4 says that the card stays. The test in talk.test.ts (line 208) uses exactly this refusal but keeps the Question in the mocked Inbox, so it does not show this.'
  - severity: advice
    file: desktop/src/renderer/src/views/MessageBox.tsx
    line: 84
    text: Stop and Send have different keys, so the Stop button is removed when the turn ends. Someone who pressed Stop with the keyboard loses the focus to the page (AC-14). Move the focus to the text box after Stop, as `send` does.
  - severity: advice
    file: desktop/src/renderer/src/lib/firstmate.ts
    line: 5
    text: The comment still says that the Inbox shows only the last exchange. The Desktop app has no Inbox any more, and the conversation shows all kept exchanges.
---

The list, cards, plan page, settings and documents match the plan, and the Evidence covers most criteria. However, the conversation normally shows each wake turn of the First mate twice, because a wake's exchange is timestamped after the turn that bfc logs, and the tests hide this by using equal times. A failed vitest report was also committed by accident.
