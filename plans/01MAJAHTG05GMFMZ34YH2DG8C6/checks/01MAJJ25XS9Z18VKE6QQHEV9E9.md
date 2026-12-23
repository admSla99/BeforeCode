---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:58:59Z
agent: claude-code
plan: 01MAJAHTG05GMFMZ34YH2DG8C6
pr: 332
head_sha: 41f41bb3e18d80d84b8aa7a53d994fb0896d8457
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
  AC-14: met
  AC-15: met
  AC-16: met
out_of_scope:
  - desktop/src/renderer/src/views/PlanView.tsx turns the plan's Short ID into a new button that copies it, while the plan asks for Copy on the command only.
---

**16 met, 0 not met, 0 cannot verify** (head 41f41bb). The Desktop app and Go test jobs of CI were still running at the time of this check; only Lint had passed.

| AC | Status | Reason |
| --- | --- | --- |
| AC-1 | met | Tabs, plan table and Tasks pane are removed; `planGroups` puts each plan in one group. |
| AC-2 | met | `plans.test.ts` covers all 11 Plan phases, the 6 Inbox kinds and a draft with and without a Question. |
| AC-3 | met | Questions and merges are cards, Findings lead to the plan, the other items put the plan under Waits for you; at most two clicks. |
| AC-4 | met | The option or typed text is passed on unchanged, Skip is on Grill Questions only, a refused card is held with its text. |
| AC-5 | met | `conversation.ts` keeps log order and matches a turn to the run that began before it; the message is sent as typed. |
| AC-6 | met | 50 turns drawn and the place kept; the end-to-end test measures it with 500 turns. |
| AC-7 | met | Search over all plans of `bfc list` by title or Short ID; Enter, Tab and Escape work. |
| AC-8 | met | Last 5 in the menu, a gone folder says so, the old `repository` setting is still read. |
| AC-9 | met | "Not synced" beside the name, reason and Sync now in the menu; the write paths are unchanged. |
| AC-10 | met | Phase line, Copy and Task list from `bfc work`; the end-to-end test sees a claim within 10 s. A done plan older than 7 days has no list, as `bfc work` does not have it. |
| AC-11 | met | ApproveBox, Discussion and AskClaude tests are unchanged; `PlanView.test.ts` changed only a button name. |
| AC-12 | met | A page for each state with its one action; without plans it is the text box. |
| AC-13 | met | `look.test.ts` checks the token contrast in both looks; warning is used only for what waits or failed. |
| AC-14 | met | The focus and keyboard-selection gaps of the earlier check are fixed in 41f41bb; visible focus and reduced motion are in place. A full walk by keyboard is still on the manual checklist. |
| AC-15 | met | Minimum width 900; the end-to-end test finds nothing cut off on the conversation and a plan's page at 900 px. |
| AC-16 | met | The pull request's table places each function of the window; the unchanged install and shared `bfc` behaviour, including the offer to remove the old app, is not in it and stays in the README. |

**Out of scope:** `PlanView.tsx` adds a button that copies the plan's Short ID (the pull request says it follows rule 6 of #330).
