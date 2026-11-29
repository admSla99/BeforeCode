---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T17:16:40Z
agent: claude-code
plan: 01M8CPE67XMMST620AS9SY577H
pr: 149
head_sha: f9e560857f46b067786f43ea2c8079f282147e66
base_sha: ae2d315f4bd5c2433c4b2e63daa41e3d882454d1
plan_blob: da9587ab7a054e40d0fa9e27d5710a63d13c9c09
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
out_of_scope: []
---

10 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `core.StaleRef` in `internal/core/anchor.go`; `TestStaleRef` covers a removed heading (`plan.md#approach`), a removed AC (`plan.md#AC-3`), existing ones, `plan.md`, `intent.md` and `checks/<ULID>`; `TestStaleRefWithoutTheHeading` uses `plan.md#affected-areas`. |
| AC-2 | met | `DocDiscussion` after `DocTasks` in `docTabs`; the header shows `discussion (n open)` or `discussion`; `TestAppDiscussionTab`, `TestAppDiscussionTabNameWithoutOpenQuestions`, `TestAppDiscussionTabIsAfterTasks`. |
| AC-3 | met | `renderDiscussion`/`messageHead` list `core.Discussion` order, indent two spaces per depth, show author with `(through …)`, time, `to`, open/answered and `ref (stale)`; golden `TestAppDiscussionTab` at 80x24 with two Threads, replies, an open Question to a person, an answered one to `ai` and a stale ref; `TestTUIAdapterDetailCarriesTheDiscussion`. |
| AC-4 | met | An empty Discussion shows `No Discussion yet. Press n to start one.`; `TestAppDiscussionEmpty`. |
| AC-5 | met | `n`, ref picker, `to` line and text call `Plans.Ask`, which `tuiPlans.Ask` implements with `newMessage` and `writeMessage`; `TestAppDiscussionNewThreadOnAHeading`, `TestAppDiscussionNewQuestion`, `TestTUIAdapterAskWritesLikeBfcAsk` reads them back from `bfc show --json`. |
| AC-6 | met | `enter` on the selected Message calls `Plans.Reply` (`writeReply`, shared with `bfc reply`); `TestAppDiscussionReplyIsWritten`, `TestAppDiscussionReplyAnswersAfterTheReload`, `TestTUIAdapterReplyWritesLikeBfcReply` checks `reply_to` and `answered`. |
| AC-7 | met | Esc at each step and an empty text write nothing (`TestAppDiscussionCancelWritesNothing`); an invalid `to` is refused in the status line (`TestAppDiscussionShowsARefusal`, `TestTUIAdapterAskRefusesLikeBfcAsk`); on a closed plan `n`/`enter` do nothing and are not in the help line, the Discussion still shows (`TestAppDiscussionOnAFinalPlanOnlyReads`). |
| AC-8 | met | `App.Update` calls `sync.localChange()` on a successful `MessageWrittenMsg`; `TestAppDiscussionWriteSyncs`. |
| AC-9 | met | `newMessages` compares the Message IDs on reload and sets `n new Messages in the discussion.`; the open count comes from the reloaded detail; `TestAppDiscussionNoticesNewMessages` (fake adds Messages between loads), `TestAppDiscussionOwnMessageIsNoNotice`. |
| AC-10 | met | Goldens at 80x24 for the list, ref picker, `to` line, reply line and notice with the help line on the bottom row; `Reply`, `NewMessage`, `Choose`, `Cancel` in `detailKeys`; `TestAppDiscussionHelpLine` shows `enter reply` and `n new` only on the discussion tab of a writable plan; `helpLine` drops `↑↓` and then `tab` when the keys do not fit, and `TestAppDiscussionHelpLineFits` checks that a reviewer's line (approve, request changes, close) fits 80 cells uncut with the actions, `esc back` and `q quit`. |

No out-of-scope changes. The extraction of `newMessage` and `writeReply` in `cmd/bfc/ask.go` serves the plan's rule that the TUI writes with the CLI's code; the title cut in the detail header keeps the fourth tab visible at 80 columns (AC-2, AC-10); `core.Heading.Level` labels the headings in the picker.
