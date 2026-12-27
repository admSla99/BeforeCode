---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T21:37:53Z
agent: claude-code
task: T-5
done: true
checks:
  - command: npx vitest run src/main/crew.test.ts -t 'sends what is Queued'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |main| src/main/crew.test.ts (23 tests | 1 failed | 22 skipped) 5101ms
         × sends what is Queued and the limit, and wakes nobody for the limit or a spending cap 5094ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/crew.test.ts > sends what is Queued and the limit, and wakes nobody for the limit or a spending cap
      TestTimeoutError: Test timed out in 5000ms.
      If this is a long-running test, pass a timeout value as the last argument or configure it globally with "testTimeout".
       ❯ src/main/crew.test.ts:344:1



      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 22 skipped (23)
         Start at  21:28:44
         Duration  5.67s (tests 94%, transform 4%, import 2%)
  - command: npx vitest run src/main/crew.test.ts -t 'sends what is Queued'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |main| src/main/crew.test.ts (23 tests | 1 failed | 22 skipped) 714ms
         × sends what is Queued and the limit, and wakes nobody for the limit or a spending cap 709ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/crew.test.ts > sends what is Queued and the limit, and wakes nobody for the limit or a spending cap
      AssertionError: expected 2 to be 1 // Object.is equality

      - Expected
      + Received

      - 1
      + 2

       ❯ src/main/crew.test.ts:351:23

          349|   write(repo, answer([reported(1, "stopped", "spend"), reported(2, "pa…
          350|   await looks(repo, 3);
          351|   expect(woken(repo)).toBe(1);
             |                       ^
          352| });
          353|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 22 skipped (23)
         Start at  21:28:51
         Duration  1.14s (tests 79%, transform 15%, import 5%, worker 1%)
  - command: npx vitest run src/main/crew.test.ts -t 'looks often without the focus while (one|auto)'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |main| src/main/crew.test.ts (23 tests | 2 failed | 21 skipped) 10029ms
         × looks often without the focus while one waits for room 5022ms
         × looks often without the focus while auto resume is on 5004ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 2 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/crew.test.ts > looks often without the focus while one waits for room
       FAIL  |main| src/main/crew.test.ts > looks often without the focus while auto resume is on
      TestTimeoutError: Test timed out in 5000ms.
      If this is a long-running test, pass a timeout value as the last argument or configure it globally with "testTimeout".
       ❯ src/main/crew.test.ts:361:3
          359|   ["seldom", "all waits for a resume", queued({ wait: wait("limit") },…
          360|   ["seldom", "a step waits for a resume", review],
          361| ])("looks %s without the focus while %s", async (how, _, files) => {
             |   ^
          362|   const { repo, service } = await opened([], { away: 50, idle: 3_600_0…
          363|   write(repo, files);

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  2 failed | 21 skipped (23)
         Start at  21:28:53
         Duration  10.45s (tests 98%, transform 1%, import 1%)
  - command: npx vitest run src/main/crew.test.ts -t 'looks seldom without'
    result: passed
    rejects: true
    output: |-
      - Expected
      + Received

      - 5
      + 17

       ❯ src/main/crew.test.ts:370:23
          368|   const before = asked(repo);
          369|   await new Promise((r) => setTimeout(r, 600));
          370|   expect(asked(repo)).toBe(before);
             |                       ^
          371| });
          372|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/2]⎯

       FAIL  |main| src/main/crew.test.ts > looks seldom without the focus while a step waits for a resume
      AssertionError: expected 18 to be 5 // Object.is equality

      - Expected
      + Received

      - 5
      + 18

       ❯ src/main/crew.test.ts:370:23
          368|   const before = asked(repo);
          369|   await new Promise((r) => setTimeout(r, 600));
          370|   expect(asked(repo)).toBe(before);
             |                       ^
          371| });
          372|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[2/2]⎯


       Test Files  1 failed (1)
            Tests  2 failed | 21 skipped (23)
         Start at  21:29:05
         Duration  2.79s (tests 92%, transform 6%, import 2%)
  - command: npx vitest run src/main/crew.test.ts -t 'resumes, and turns'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |main| src/main/crew.test.ts (23 tests | 1 failed | 22 skipped) 95ms
         × resumes, and turns auto resume on and off, and hears at once what goes on 91ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/crew.test.ts > resumes, and turns auto resume on and off, and hears at once what goes on
      AssertionError: expected [ 'crew resume --json', …(5) ] to deeply equal [ 'crew resume --json', …(5) ]

      - Expected
      + Received

        [
          "crew resume --json",
          "crew status --json",
          "config set crewmate.auto_resume on",
          "crew status --json",
      -   "config set crewmate.auto_resume off",
      +   "config set crewmate.auto_resume on",
          "crew status --json",
        ]

       ❯ src/main/crew.test.ts:389:16
          387|     expect(sent.crew.length).toBe(before + 1);
          388|   }
          389|   expect(runs).toEqual(["crew resume --json", "crew status --json", "c…
             |                ^
          390| });
          391|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 22 skipped (23)
         Start at  21:29:09
         Duration  556ms (transform 51%, tests 30%, import 17%, worker 2%)
  - command: npx vitest run src/main/ipc.test.ts
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |main| src/main/ipc.test.ts (20 tests | 1 failed) 41ms
         × runs nothing for SetAutoResume with ["repo","on"] 12ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |main| src/main/ipc.test.ts > runs nothing for SetAutoResume with ["repo","on"]
      AssertionError: expected { ok: true, value: undefined } to match object { ok: false, …(1) }
      (1 matching property omitted from actual)

      - Expected
      + Received

        {
      -   "error": StringContaining "SetAutoResume takes (",
      -   "ok": false,
      +   "ok": true,
        }

       ❯ src/main/ipc.test.ts:54:62
           52| ])("runs nothing for %s with %j", async (name, args) => {
           53|   const run = vi.fn();
           54|   expect(await handled({ [name]: run }).call(name, ...args)).toMatchOb…
             |                                                              ^
           55|   expect(run).not.toHaveBeenCalled();
           56| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 19 passed (20)
         Start at  21:29:11
         Duration  419ms (transform 55%, tests 23%, import 19%, worker 3%)
  - command: npx vitest run src/renderer/src/lib/crew.test.ts -t 'what is Queued says why'
    result: failed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop


       Test Files  1 skipped (1)
            Tests  11 skipped (11)
         Start at  21:29:12
         Duration  1.38s (environment 70%, transform 13%, setup 12%, import 3%, worker 1%)
  - command: npx vitest run src/renderer/src/lib/crew.test.ts -t 'what is Queued'
    result: passed
    rejects: true
    output: |2-

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 2 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/lib/crew.test.ts > what is Queued > names the reset in the time of this computer
      AssertionError: expected 'Crewmate on T-1. Queued at the limit …' to be 'Crewmate on T-1. Queued at the limit …' // Object.is equality

      Expected: "Crewmate on T-1. Queued at the limit of the Claude subscription, which resets at 6:00 PM. Its work is kept."
      Received: "Crewmate on T-1. Queued at the limit of the Claude subscription, which resets at 2026-12-24T18:00:00.000Z. Its work is kept."

       ❯ src/renderer/src/lib/crew.test.ts:142:50
          140|     expect(words(room)).toBe("Crewmate on T-1. Queued. It waits for ro…
          141|     expect(words(limited())).toBe("Crewmate on T-1. Queued at the limi…
          142|     expect(words(limited({ reset: at(18, 0) }))).toBe(`Crewmate on T-1…
             |                                                  ^
          143|     expect(words({ state: "stopped", stopped_by: "spend" })).toBe("Cre…
          144|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/2]⎯

       FAIL  |renderer| src/renderer/src/lib/crew.test.ts > what is Queued > says what comes next after the limit
      AssertionError: expected 'At the limit of the Claude subscripti…' to be 'At the limit of the Claude subscripti…' // Object.is equality

      Expected: "At the limit of the Claude subscription, which resets at 6:00 PM. 2 wait until you resume."
      Received: "At the limit of the Claude subscription, which resets at 2026-12-24T18:00:00.000Z. 2 wait until you resume."

       ❯ src/renderer/src/lib/crew.test.ts:152:60

          150|     };
          151|     expect(say({})).toBe("At the limit of the Claude subscription. 1 w…
          152|     expect(say({ reset: at(18, 0), waiting: ["a", "b"] })).toBe(`At th…
             |                                                            ^
          153|     expect(say({ reset: at(9, 0) })).toContain(`which reset at ${clock…
          154|     expect(say({ auto_resume: true, next: at(15, 0) })).toBe(`At the l…

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[2/2]⎯

       Test Files  1 failed (1)
            Tests  2 failed | 1 passed | 8 skipped (11)
         Start at  21:29:15
         Duration  1.46s (environment 68%, setup 12%, transform 12%, tests 4%, import 3%)
  - command: npx vitest run src/renderer/src/lib/crew.test.ts -t 'what is Queued says what comes next'
    result: failed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop


       Test Files  1 skipped (1)
            Tests  11 skipped (11)
         Start at  21:29:18
         Duration  2.29s (environment 72%, setup 14%, transform 11%, import 3%, worker 1%)
  - command: npx vitest run src/renderer/src/lib/plans.test.ts -t 'at the limit'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/lib/plans.test.ts (26 tests | 1 failed | 25 skipped) 39ms
         ❯ planGroups (25)
           × does not put the plans that wait at the limit before the developer, but one with a Question 32ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/lib/plans.test.ts > planGroups > does not put the plans that wait at the limit before the developer, but one with a Question
      AssertionError: expected { a: 'you Queued', b: 'you 1' } to deeply equal { a: 'working Queued', b: 'you 1' }

      - Expected
      + Received

        {
      -   "a": "working Queued",
      +   "a": "you Queued",
          "b": "you 1",
        }

       ❯ src/renderer/src/lib/plans.test.ts:43:91
           41|   it("does not put the plans that wait at the limit before the develop…
           42|     const plans = work({ short_id: "a", state: "in-progress", phase: p…
           43|     expect(groupsOf({ work: plans, plans: [], inbox: inbox({ questions…
             |                                                                                           ^
           44|   });
           45|


      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 25 skipped (26)
         Start at  21:29:22
         Duration  2.80s (environment 75%, setup 13%, transform 8%, import 2%, tests 2%)
  - command: npx vitest run src/renderer/src/lib/work.test.ts -t Queued
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/lib/work.test.ts (6 tests | 1 failed | 5 skipped) 31ms
         × says of a Queued Task why it waits 27ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/lib/work.test.ts > says of a Queued Task why it waits
      AssertionError: expected [ 'Open', 'Working' ] to deeply equal [ 'Queued for room', …(1) ]

      - Expected
      + Received

        [
      -   "Queued for room",
      -   "Queued at the limit",
      +   "Open",
      +   "Working",
        ]

       ❯ src/renderer/src/lib/work.test.ts:31:79
           29| it("says of a Queued Task why it waits", () => {
           30|   const { tasks } = decode.work({ plans: [{ tasks: [{ id: "T-1", state…
           31|   expect(tasks.map((t) => taskWords(t, { name: "", email: "" }, new Da…
             |                                                                               ^
           32| });
           33|

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 5 skipped (6)
         Start at  21:29:27
         Duration  2.51s (environment 75%, setup 13%, transform 8%, import 2%, tests 1%, worker 1%)
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'is one card'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/crew.test.ts (35 tests | 1 failed | 34 skipped) 780ms
         ❯ queued crewmates (6)
           × is one card for all that wait at the limit, and one line with the crewmates also when they are folded 778ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/crew.test.ts > queued crewmates > is one card for all that wait at the limit, and one line with the crewmates also when they are folded
      AssertionError: expected [ <div role="group" …(2)>…(1)</div> ] to have a length of +0 but got 1

      - Expected
      + Received

      - 0
      + 1

       ❯ src/renderer/src/crew.test.ts:627:21
          625|     // With auto resume nothing waits for the developer.
          626|     await say({ queued: { crewmates: [queued(2, "limit")], questions: …
          627|     expect(cards()).toHaveLength(0);
             |                     ^
          628|     expect(auto().checked).toBe(true);
          629|     expect(line()!.textContent).toContain(`Tries again at ${clock(rese…


      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 34 skipped (35)
         Start at  21:29:32
         Duration  3.60s (environment 50%, tests 25%, transform 9%, setup 9%, import 7%)
  - command: npx vitest run src/renderer/src/lib/conversation.test.ts -t 'is empty before'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/lib/conversation.test.ts (13 tests | 1 failed | 12 skipped) 41ms
         ❯ cardsOf (2)
           × is empty before the Inbox is read 35ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/lib/conversation.test.ts > cardsOf > is empty before the Inbox is read
      AssertionError: expected { questions: [], merges: [], …(3) } to deeply equal { questions: [], merges: [], …(3) }

      - Expected
      + Received

        {
      -   "count": 0,
      +   "count": 1,
          "findings": [],
          "limit": null,
          "merges": [],
          "questions": [],
        }

       ❯ src/renderer/src/lib/conversation.test.ts:85:27
           83|   });
           84|   it("is empty before the Inbox is read", () => {
           85|     expect(cardsOf(null)).toEqual({ questions: [], merges: [], finding…
             |                           ^
           86|   });
           87| });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 12 skipped (13)
         Start at  21:29:38
         Duration  2.54s (environment 73%, setup 14%, transform 8%, import 2%, tests 2%, worker 1%)
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'waits for room'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/crew.test.ts (35 tests | 1 failed | 34 skipped) 1008ms
         ❯ queued crewmates (6)
           × shows one that waits for room, which needs nothing of the developer 1000ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/crew.test.ts > queued crewmates > shows one that waits for room, which needs nothing of the developer
      AssertionError: expected <div role="alert" …(1)></div> to be null

      - Expected:
      null

      + Received:
      <div
        class="rounded-lg bg-warning-background px-3 py-2 whitespace-pre-wrap text-warning mx-5 mb-4"
        role="alert"
      >
        The log of this session is gone.
      </div>

       ❯ src/renderer/src/crew.test.ts:609:51
          607|     expect(sheet()!.textContent).toContain("Queued. It waits for room …
          608|     expect(session().textContent).toBe("Nothing said yet.");
          609|     expect(within(sheet()!).queryByRole("alert")).toBeNull();
             |                                                   ^
          610|     expect(within(sheet()!).queryByRole("button", { name: "Stop" })).t…
          611|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 34 skipped (35)
         Start at  21:29:43
         Duration  4.27s (environment 44%, tests 26%, setup 13%, transform 10%, import 6%)
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'is one card'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/crew.test.ts (35 tests | 1 failed | 34 skipped) 409ms
         ❯ queued crewmates (6)
           × is one card for all that wait at the limit, and one line with the crewmates also when they are folded 405ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/crew.test.ts > queued crewmates > is one card for all that wait at the limit, and one line with the crewmates also when they are folded
      AssertionError: expected null not to be null
       ❯ src/renderer/src/crew.test.ts:624:24
          622|     expect(line()!.textContent).toContain("2 wait until you resume.");
          623|     await click(fold());
          624|     expect(line()).not.toBeNull();
             |                        ^
          625|     // With auto resume nothing waits for the developer.
          626|     await say({ queued: { crewmates: [queued(2, "limit")], questions: …


      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 34 skipped (35)
         Start at  21:29:49
         Duration  2.53s (environment 54%, tests 18%, setup 11%, transform 10%, import 5%, worker 1%)
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'resumes from the line'
    result: passed
    rejects: true
    output: "You seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\nstderr | src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nYou seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\nstderr | src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nYou seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\nstderr | src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nYou seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\nstderr | src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nYou seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\nstderr | src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nYou seem to have overlapping act() calls, this is not supported. Be sure to await previous act() calls before making a new one. \n\n ❯ |renderer| src/renderer/src/crew.test.ts (35 tests | 1 failed | 34 skipped) 630ms\n   ❯ queued crewmates (6)\n     × resumes from the line and from the card, and keeps the focus 626ms\n\n⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯\n\n FAIL  |renderer| src/renderer/src/crew.test.ts > queued crewmates > resumes from the line and from the card, and keeps the focus\nAssertionError: expected <body><div>…(1)</div></body> not to be <body><div>…(1)</div></body> // Object.is equality\n ❯ src/renderer/src/crew.test.ts:643:42\n    641|       await settle();\n    642|       expect([line(), cards().length]).toEqual([null, 0]);\n    643|       expect(document.activeElement).not.toBe(document.body);\n       |                                          ^\n    644|     }\n    645|     expect(calls.ResumeCrew.mock.calls).toEqual([[\"C:/work/shop\"], [\"C…\n\n⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯\n\n\n Test Files  1 failed (1)\n      Tests  1 failed | 34 skipped (35)\n   Start at  21:29:54\n   Duration  2.53s (environment 44%, tests 27%, transform 12%, setup 9%, import 8%)"
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'resume failed|switches auto'
    result: passed
    rejects: true
    output: "    \e[36m</p>\e[39m\n    \e[36m<label\e[39m\n      \e[33mclass\e[39m=\e[32m\"flex shrink-0 items-center gap-1.5\"\e[39m\n      \e[33mtitle\e[39m=\e[32m\"Goes on by itself after the limit, in every repository\"\e[39m\n    \e[36m>\e[39m\n      \e[36m<input\e[39m\n        \e[33mclass\e[39m=\e[32m\"size-3.5 accent-primary\"\e[39m\n        \e[33mrole\e[39m=\e[32m\"switch\"\e[39m\n        \e[33mtype\e[39m=\e[32m\"checkbox\"\e[39m\n      \e[36m/>\e[39m\n      \e[0mAuto resume\e[0m\n    \e[36m</label>\e[39m\n    \e[36m<button\e[39m\n      \e[33mclass\e[39m=\e[32m\"inline-flex shrink-0 items-center justify-center gap-2 font-medium whitespace-nowrap transition-colors disabled:opacity-50 bg-muted enabled:hover:bg-[image:linear-gradient(var(--accent),var(--accent))] h-6 rounded-md px-2 text-xs\"\e[39m\n      \e[33mdata-slot\e[39m=\e[32m\"button\"\e[39m\n      \e[33mtype\e[39m=\e[32m\"button\"\e[39m\n    \e[36m>\e[39m\n      \e[0mResume\e[0m\n    \e[36m</button>\e[39m\n  \e[36m</div>\e[39m\n\e[36m</div>\e[39m\n ❯ Object.getElementError node_modules/@testing-library/dom/dist/config.js:37:19\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:76:38\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:52:17\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:95:19\n ❯ src/renderer/src/crew.test.ts:666:28\n    664|     await act(async () => end(new Error(\"the config is locked\")));\n    665|     expect(auto().checked).toBe(false);\n    666|     expect(within(line()!).getByRole(\"alert\").textContent).toContain(\"…\n       |                            ^\n    667|     await say({ limit: limit({ auto_resume: true }) });\n    668|     await click(auto());\n\n⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[2/2]⎯\n\n\n Test Files  1 failed (1)\n      Tests  2 failed | 33 skipped (35)\n   Start at  21:29:58\n   Duration  2.39s (environment 47%, tests 31%, transform 10%, setup 7%, import 5%)"
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'older bfc'
    result: passed
    rejects: true
    output: |-
      +         </span>
      +       </p>
      +       <label
      +         class="flex shrink-0 items-center gap-1.5"
      +         title="Goes on by itself after the limit, in every repository"
      +       >
      +         <input
      +           class="size-3.5 accent-primary"
      +           role="switch"
      +           type="checkbox"
      +         />
      +         Auto resume
      +       </label>
      +       <button
      +         class="inline-flex shrink-0 items-center justify-center gap-2 font-medium whitespace-nowrap transition-colors disabled:opacity-50 bg-muted enabled:hover:bg-[image:linear-gradient(var(--accent),var(--accent))] h-6 rounded-md px-2 text-xs"
      +         data-slot="button"
      +         type="button"
      +       >
      +         Resume
      +       </button>
      +     </div>
      +   </div>,
      +   1,
        ]

       ❯ src/renderer/src/crew.test.ts:677:38
          675|     await crew(crewmate(2));
          676|     expect(fold().textContent).toContain("1 crewmate at work");
          677|     expect([line(), cards().length]).toEqual([null, 0]);
             |                                      ^
          678|     expect(screen.queryByText(/queued|limit/i)).toBeNull();
          679|   });

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 1 passed | 33 skipped (35)
         Start at  21:30:03
         Duration  2.83s (environment 35%, tests 23%, transform 22%, import 11%, setup 8%)
  - command: npx vitest run src/renderer/src/lib/crew.test.ts -t 'small when it has not begun'
    result: passed
    rejects: true
    output: |-
      - Expected
      + Received

        [
          [
      -     "waits",
      +     "needs",
            "Queued for room",
      -     true,
      +     false,
          ],
          [
      -     "stopped",
      +     "needs",
            "Queued for room",
            false,
          ],
          [
      -     "stopped",
      +     "needs",
            "Queued at the limit",
            false,
          ],
        ]

       ❯ src/renderer/src/lib/crew.test.ts:131:63
          129|     const [plan] = crewPlans(null, crew, now);
          130|     expect(plan.queued).toBe(3);
          131|     expect(plan.tasks.map((t) => [t.mark, t.state, t.waits])).toEqual(…
             |                                                               ^
          132|     const question = decode.crew({ questions: [{ id: "crew-ab12", goal…
          133|     expect(questionLine(question, now)).toMatchObject({ mark: "waits",…

      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯


       Test Files  1 failed (1)
            Tests  1 failed | 10 skipped (11)
         Start at  21:31:03
         Duration  1.31s (environment 78%, setup 14%, import 3%, transform 3%, tests 2%)
  - command: npx vitest run src/renderer/src/lib/crew.test.ts -t 'says what comes next'
    result: passed
    rejects: true
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop

       ❯ |renderer| src/renderer/src/lib/crew.test.ts (11 tests | 1 failed | 10 skipped) 49ms
         ❯ what is Queued (3)
           × says what comes next after the limit 41ms

      ⎯⎯⎯⎯⎯⎯⎯ Failed Tests 1 ⎯⎯⎯⎯⎯⎯⎯

       FAIL  |renderer| src/renderer/src/lib/crew.test.ts > what is Queued > says what comes next after the limit
      AssertionError: expected 'At the limit of the Claude subscripti…' to be 'At the limit of the Claude subscripti…' // Object.is equality

      Expected: "At the limit of the Claude subscription. Tries again at 3:00 PM."
      Received: "At the limit of the Claude subscription. 1 waits until you resume."

       ❯ src/renderer/src/lib/crew.test.ts:154:57
          152|     expect(say({ reset: at(18, 0), waiting: ["a", "b"] })).toBe(`At th…
          153|     expect(say({ reset: at(9, 0) })).toContain(`which reset at ${clock…
          154|     expect(say({ auto_resume: true, next: at(15, 0) })).toBe(`At the l…
             |                                                         ^
          155|     expect(say({ auto_resume: true })).toContain("Tries again now.");
          156|   });


      ⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯

       Test Files  1 failed (1)
            Tests  1 failed | 10 skipped (11)
         Start at  21:31:06
         Duration  1.34s (environment 78%, setup 13%, tests 4%, import 3%, transform 1%)
  - command: npx vitest run src/renderer/src/crew.test.ts -t 'switches auto'
    result: passed
    rejects: true
    output: "    \e[36m</p>\e[39m\n    \e[36m<label\e[39m\n      \e[33mclass\e[39m=\e[32m\"flex shrink-0 items-center gap-1.5\"\e[39m\n      \e[33mtitle\e[39m=\e[32m\"Goes on by itself after the limit, in every repository\"\e[39m\n    \e[36m>\e[39m\n      \e[36m<input\e[39m\n        \e[33mclass\e[39m=\e[32m\"size-3.5 accent-primary\"\e[39m\n        \e[33mrole\e[39m=\e[32m\"switch\"\e[39m\n        \e[33mtype\e[39m=\e[32m\"checkbox\"\e[39m\n      \e[36m/>\e[39m\n      \e[0mAuto resume\e[0m\n    \e[36m</label>\e[39m\n    \e[36m<button\e[39m\n      \e[33mclass\e[39m=\e[32m\"inline-flex shrink-0 items-center justify-center gap-2 font-medium whitespace-nowrap transition-colors disabled:opacity-50 bg-muted enabled:hover:bg-[image:linear-gradient(var(--accent),var(--accent))] h-6 rounded-md px-2 text-xs\"\e[39m\n      \e[33mdata-slot\e[39m=\e[32m\"button\"\e[39m\n      \e[33mtype\e[39m=\e[32m\"button\"\e[39m\n    \e[36m>\e[39m\n      \e[0mResume\e[0m\n    \e[36m</button>\e[39m\n  \e[36m</div>\e[39m\n\e[36m</div>\e[39m\n ❯ Object.getElementError node_modules/@testing-library/dom/dist/config.js:37:19\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:76:38\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:52:17\n ❯ node_modules/@testing-library/dom/dist/query-helpers.js:95:19\n ❯ src/renderer/src/crew.test.ts:666:28\n    664|     await act(async () => end(new Error(\"the config is locked\")));\n    665|     expect(auto().checked).toBe(false);\n    666|     expect(within(line()!).getByRole(\"alert\").textContent).toContain(\"…\n       |                            ^\n    667|     await say({ limit: limit({ auto_resume: true }) });\n    668|     await click(auto());\n\n\n⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯⎯[1/1]⎯\n\n Test Files  1 failed (1)\n      Tests  1 failed | 34 skipped (35)\n   Start at  21:31:08\n   Duration  1.76s (environment 53%, tests 22%, setup 10%, transform 8%, import 7%)"
  - command: npm run check
    result: passed
    rejects: false
    output: |2-

      > bfc-desktop-app@0.0.0 check
      > tsc -p tsconfig.node.json && tsc -p tsconfig.web.json && tsc -p tsconfig.e2e.json
  - command: npx vitest run --project main src/main/crew.test.ts src/main/ipc.test.ts src/main/service.test.ts src/shared
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop


       Test Files  4 passed (4)
            Tests  69 passed (69)
         Start at  21:33:03
         Duration  37.40s (tests 98%, transform 1%, import 1%)
  - command: npx vitest run --project renderer
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop


       Test Files  21 passed (21)
            Tests  267 passed (267)
         Start at  21:33:03
         Duration  62.35s (tests 44%, environment 44%, setup 8%, import 3%, transform 1%)

      Environment  |renderer| jsdom was created 21 times · 24.50s total, 44% of tracked time
                   create it once per worker with pool: 'vmThreads' (keeps per-file isolation) or isolate: false (shares it across files)
                   learn more: https://vitest.dev/guide/improving-performance#test-environments
  - command: xvfb-run -a npx playwright test app.spec.ts -g 'crewmates of two plans|typed calls'
    result: passed
    rejects: false
    output: |2-

      Running 2 tests using 1 worker

        ✓  1 e2e/app.spec.ts:51:1 › the window has the typed calls and nothing of Node or Electron (2.6s)
        ✓  2 e2e/app.spec.ts:276:1 › shows the crewmates of two plans and follows a session (31.0s)

        2 passed (36.4s)
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.009s"
  - command: xvfb-run -a npx playwright test app.spec.ts -g 'crewmates of two plans'
    result: passed
    rejects: true
    output: |2-

      Running 1 test using 1 worker

        ✘  1 e2e/app.spec.ts:276:1 › shows the crewmates of two plans and follows a session (39.2s)


        1) e2e/app.spec.ts:276:1 › shows the crewmates of two plans and follows a session ────────────────

          Error: expect(locator).toHaveCount(expected) failed

          Locator:  getByRole('region', { name: 'For you to decide' }).getByRole('group', { name: 'Limit of the Claude subscription' })
          Expected: 0
          Received: 1
          Timeout:  15000ms

          Call log:
            - Expect "toHaveCount" getByRole('region', { name: 'For you to decide' }).getByRole('group', { name: 'Limit of the Claude subscription' }) with timeout 15000ms
            - waiting for getByRole('region', { name: 'For you to decide' }).getByRole('group', { name: 'Limit of the Claude subscription' })
              34 × locator resolved to 1 element
                 - unexpected value "1"


            403 |     await auto.focus();
            404 |     await page.keyboard.press("Space");
          > 405 |     await expect(card).toHaveCount(0);
                |                        ^
            406 |     await expect(auto).toBeChecked();
            407 |     await expect(auto).toBeFocused();
            408 |     await expect(limit).toContainText(`Tries again at ${time}`);
              at /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop/e2e/app.spec.ts:405:24

          Error Context: test-results/app-shows-the-crewmates-of-two-plans-and-follows-a-session/error-context.md

          Error Context: test-results/app-shows-the-crewmates-of-two-plans-and-follows-a-session/error-context.md

        1 failed
          e2e/app.spec.ts:276:1 › shows the crewmates of two plans and follows a session ─────────────────
  - command: npx vitest run --project main src/main/clones.test.ts
    result: passed
    rejects: false
    output: |2-

       RUN  v5.1.2 /home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/desktop


       Test Files  1 passed (1)
            Tests  7 passed (7)
         Start at  21:37:27
         Duration  20.12s (tests 99%, transform 1%)
---

Changed:
- The panel and the session of a crewmate show Queued with its reason. While work waits at the limit, a line at the foot of the panel (also folded) has the reset in local time, what comes next, Resume and the switch Auto resume; without auto resume there is one card in the conversation, however many crewmates and plans wait.
- A plan that waits at the limit is under Working with the word Queued, so that the card is the only item. The limit and a spending cap wake nobody. An older bfc shows nothing of it.
- desktop/README.md.

Acceptance criteria: AC-15, AC-16.

Tests: vitest of the window and of the main process, the Playwright test of the crewmates with the keyboard alone; each new or edited test was seen to fail once. Two rejects readings say failed because the name filter matched no test; they passed when repeated.
AC-16, in throwaway repositories with a local bare remote and a stand-in for gh, on 1 logical processor:
- real Claude Code: T-1 worked while T-2 and T-3 waited for room; each started by itself; all merged, Change review passed, one pull request.
- fake Claude Code that refuses: all three waited at the limit; Resume in the app; merged. With auto resume switched on in the app and the interval cut to 20 seconds: one refused try, then an answer, then merged. Uncommitted changes and the session were kept.
A real refusal was not seen.

Left: src/main/update.test.ts has 9 tests that fail on this arm64 computer, which has no update channel; the change does not touch it, and CI runs it on x64.

Questions: none.
