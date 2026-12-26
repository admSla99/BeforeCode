---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-26T10:53:47Z
agent: claude-code
plan: 01MAPMSBA31716SD6P0208SYGT
pr: 343
head_sha: 5761d81fc8a15be262e568c02b37d42e3f900051
base_sha: d8ae1edf918fc0cefdc5cee241546de449a4cb6d
plan_blob: 118137025359272e72f1c6f4bc0c327f676f3e3e
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: not-met
  AC-10: met
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: met
  AC-15: cannot-verify
  AC-16: met
out_of_scope: []
---

14 met, 1 not met, 1 could not be verified. Judged from the diff and the Task Evidence; no tests were run for this check.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `crew spawn` checks goal and words, starts a detached process and prints the ID, with no plan or Claim; tested, including the 5 seconds and the refusals. |
| AC-2 | met | The worktree is detached at the newest commit of the default or plan branch; the edit hook and the shell gate keep the session inside it; tested. |
| AC-3 | met | `shellgate.Ships` runs before the `gate.allow` table and refuses commits, pushes, branches and writing `gh` and `bfc` commands, also behind `rtk`; tested. |
| AC-4 | met | `checkAnswer` names what is missing, and a turn without a report is sent back once, then stuck; tested. |
| AC-5 | met | `show` prints all reports after `close`, `close` refuses a working one, and the 7 day cleanup removes only worktrees. |
| AC-6 | met | Words are read in the turn or resume the session in the same worktree, a closed one refuses them, and `stop` is tested within 10 seconds. |
| AC-7 | met | `checkSpawnWords` wants whole sentences of this turn's message and refuses a wake; agents cannot `spawn`, `close` or `allow`; tested. |
| AC-8 | met | Go and app wake once for `answer` and `stuck` with the whole report, also without focus; the short answer and the offer of a plan rest on the skill text and the log in the pull request. |
| AC-9 | not-met | The roles, `bfc config` and version 13 are there, but `bfc usage --by role` does not exist (`bfc usage` prints a table per role without a flag). The pull request names this departure and a Question to the plan author is on the plan. |
| AC-10 | met | Costs are summed per crewmate and each process gets only the rest; amounts are validated. Limit of this: a turn that ends without a result (killed process or dead runner) reports no cost and is not counted. |
| AC-11 | met | `stopAtLimit` keeps Claim, session, worktree, changes and words and writes the report; other Tasks go on. The one-request bound is that of Claude Code's `--max-budget-usd`. |
| AC-12 | met | Words and `bfc run` start none at the limit and name `bfc crew allow`; after `allow` or a higher limit the same session goes on; tested. |
| AC-13 | met | An unreadable personal file starts no crewmate and `run status` or `spawn` names file and mistake; tested. |
| AC-14 | met | The panel and sheet show each open question with keyboard actions, the cost and one button with the amount; nothing shows with an older `bfc`; tested. |
| AC-15 | cannot-verify | Needs the real Claude Code. The pull request has the log lines; the run with the tiny limit was on 4e313b0 with a slightly longer skill. |
| AC-16 | met | `sync` and `spawn` close answered ones older than 7 days and keep the others; `doctor` names the unfinished ones; tested. |

No out-of-scope changes.
