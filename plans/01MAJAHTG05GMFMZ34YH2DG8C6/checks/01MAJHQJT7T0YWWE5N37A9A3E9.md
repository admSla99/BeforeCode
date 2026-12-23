---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:53:11Z
agent: claude-code
plan: 01MAJAHTG05GMFMZ34YH2DG8C6
pr: 332
head_sha: 40c76d4f66f4c9be5618c724e4ab8d9fe68d2ed5
base_sha: f26410a008652db9d16b79d457d9dfec24cd6159
plan_blob: 192b350b1b996a3602811cb2df52ec63301fe08f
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
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: not-met
  AC-15: met
  AC-16: met
out_of_scope:
  - desktop/src/main/window.ts opens the window at 1200x780 instead of 1100x720 and sets a minimum height of 560, which the plan does not call for.
  - desktop/src/renderer/src/views/PlanView.tsx turns the Short ID of the plan into a new button that copies it, while the plan asks for Copy on the command only.
---

**15 met, 1 not met, 0 could not be verified.**

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | App.tsx opens on Talk beside the Sidebar, the tab, table and pane views are deleted, and planGroups puts each plan in one group. |
| AC-2 | met | plans.test.ts covers the 11 Plan phases, the 6 kinds of Inbox item and a draft with and without an open Question. |
| AC-3 | met | Questions, merges and Findings are cards in the conversation (a further Question is one click more), and reviews, submits and Blocked Tasks are one click away under Waits for you. |
| AC-4 | met | Cards.tsx sends the option or typed text unchanged, shows Skip for a Grill only and keeps a refused card with its text; talk.test.ts covers it. |
| AC-5 | met | conversation() keeps the order of the log and shows running and queued messages, the text is sent untrimmed, and talk.test.ts covers Stop and the queue. |
| AC-6 | met | Talk.tsx draws the last 50 turns and keeps the distance from the end; e2e/app.spec.ts checks it with 500 turns. |
| AC-7 | met | searchPlans searches every plan of bfc list by title or Short ID, and Enter, Tab and Escape work. |
| AC-8 | met | RepositoryMenu lists 5, reopen keeps the open repository when one is gone, and settings.ts reads the old settings. |
| AC-9 | met | RepositoryMenu shows Not synced, the reason and Sync now, and nothing is disabled by a failed sync. |
| AC-10 | met | PlanWork.tsx shows the phase, Copy and each Task with state, holder and since when; e2e/app.spec.ts sees a claim within 10 s. |
| AC-11 | met | The tests of ApproveBox, Discussion and Ask Claude are unchanged, PlanView.test.ts changes one button name, and the Ubuntu Desktop app check of CI passed. |
| AC-12 | met | Each of the four states says what to do with its one action (App.test.ts, talk.test.ts). |
| AC-13 | met | look.test.ts checks 4.5:1 in both looks, and the warning colour is used only for what waits or failed. |
| AC-14 | not-met | After an answer or Skip, Talk.tsx moves the focus to a region with outline-none, so no focus is visible (and the region is hidden once no card is left); Ask Claude on selected text is offered on mouseup only (PlanView.tsx, as before this pull request), so the keyboard cannot reach it. The menu gives the focus back and reduced motion stops all animation. |
| AC-15 | met | The page uses wrapping and truncation, and e2e/app.spec.ts finds nothing too wide at 900 px on the conversation and a plan. |
| AC-16 | met | The table in the pull request gives a new place for every function of the old desktop/README.md. |

**Out-of-scope changes**

- desktop/src/main/window.ts opens the window at 1200x780 instead of 1100x720 and sets a minimum height of 560, which the plan does not call for.
- desktop/src/renderer/src/views/PlanView.tsx turns the Short ID of the plan into a new button that copies it, while the plan asks for Copy on the command only.
