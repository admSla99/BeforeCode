---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-26T10:49:07Z
agent: claude-code
ref: plan.md#AC-14
---

Answer to Change review round 1, after the Handoffs were written.

Blocking, tests of 404db8d against code they should reject: with the app code of 81ca587 (before 404db8d) and the tests as they are now,
- `npx vitest run src/main/crew.test.ts src/main/clones.test.ts src/renderer/src/crew.test.ts src/renderer/src/lib/crew.test.ts`: 4 files failed, 12 tests failed, 49 passed. Among the failures: "sends the questions, and wakes the First mate once for an answer and for a stuck one" (expected { …(2) } to deeply equal { …(3) }), "reads the crewmates of its clone and a session" (timed out), "reads the reports of a question, allows more and closes it" (service.CrewReports is not a function), and the 8 of the renderer for the line, the sheet, the closing and the limit.
- `xvfb-run npx playwright test -g "crewmates of two plans"`: failed, list "Questions" expected 2 items, received 0.
With the code as committed all of them pass (473 of vitest without update.test.ts, 6 of playwright).

Advice:
- git checkout with `--`: fixed in internal/shellgate/ships.go; TestShips failed on 6 new cases before.
- The pointer in the refusal: TestTheFirstMateSpawnsOnlyInTheDevelopersWords checks it; it failed with firstmate.go of 404db8d.
- Cost of a stopped session: confirmed and fixed in usagelog.go. TestAStopLosesNoResultOfAnEarlierTurn failed before: the caller got ["stopped"], want both results.
- AC-15 with the committed skill, whole flow in the app: crew-rqx2 answered (sure: high, $0.0030), the woken First mate told the answer, "Fix it." offered a plan, no crewmate, checkout clean, no branch.
- AC-9: Question 01MARYTJSVM00JJP3R1FTMKMAJ waits for the plan author; the pull request names it.
