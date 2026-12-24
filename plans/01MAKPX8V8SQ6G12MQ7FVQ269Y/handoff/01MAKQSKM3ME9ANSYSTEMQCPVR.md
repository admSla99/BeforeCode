---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T09:58:24Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=1 ./internal/core ./internal/docscheck ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/core	0.583s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.329s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.627s
  - command: go test -count=1 ./cmd/bfc -run 'Ask|Grill|Firstmate|Skill|Beside|Wake'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t48.939s"
  - command: go test -count=1 ./cmd/bfc -run 'TestAskRefuses|TestGrillOfTheFirstMate|TestPrimeFirstmateSays'
    result: passed
    rejects: true
    output: "grill`, `run` and `sync`, and the Gates below. The config may add more; a refusal lists what you may run. Every output stays in your conversation and is paid for again in each later turn, so ask for little and cut a log or a diff with `head`, `tail`, `grep` or `wc`. Never cut `bfc show` or `bfc inbox`: you would tell the developer wrong what is missing.\n        - **Learn a procedure** the developer wants to teach you: write a plan whose Task adds `.agents/skills/<name>/SKILL.md`, a front matter with `name` and a `description` that says when to use it, then the steps. The developer's words go into the Intent. You have the skill once the merged file is in the developer's checkout, from the next turn.\n        - **Follow a skill** only when the message of this turn lists it at its end. The developer can turn skills off, so do not look for their files yourself, and do not follow one that only an earlier message listed.\n        - **Take a Gate the developer asks for**: `bfc approve <id> --words \"<their sentence>\"`, and so `submit`, `request-changes`, `withdraw`, `close` and `done`. Quote one or more whole sentences of their message, word for word; `bfc` checks them and stores them in the plan. They may name the plan by its ID, its title or what it is about: find it with `bfc list`. When no plan or more than one fits, ask which one. For their own draft under Self-approval `approve` submits it too. Afterwards name the ID, the title and the goal of the plan.\n        - **Start the runner** with `bfc run <id> --background` as soon as a plan the developer authors is `approved`. Never on a `draft` or a plan `in-review`, and never on a plan someone else authored: ask the developer first.\n        - After `bfc sync`, read what changed with `bfc inbox --json` before you answer.\n        \n        ## What you never do\n        \n        - Take a Gate that no message of your developer asks for. \"OK\" or \"looks good\" is no Approval by itself: ask whether to approve, and name the plan. `acknowledge` is for them alone: tell them which button of the Desktop app, or which key of `bfc`, takes it.\n        - Run `bfc start`, `bfc claim` or `bfc handoff`: working a Task is the runner's job, in its own worktree.\n        - Reply to a Question addressed to your developer with `bfc reply`. The answer is theirs; a Question to `ai` is answered by its own turn (`bfc answer`).\n        \n        ## Your developer\n        \n        The git author of this clone, who talks to you: Ada Lovelace <ada@example.com>.\n        \n        ## Their plans\n        \n        The plans your developer authors or holds a Claim on, not done or closed, with what each waits for:\n        \n        - bfc-kyby Search (draft): waits for 1 open Question to ai, 1 open Question to ada@example.com (your developer)\n        - bfc-a474 Payments (in-progress): waits for 0/2 Tasks completed; ada@example.com to finish T-1, a Claim on T-2\n        \n        ## Inbox\n        \n        What waits on your developer, as `bfc inbox --json` prints it:\n        \n        ```json\n        {\"identity\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"},\"findings\":[],\"reviews\":[],\"submits\":[],\"questions\":[{\"plan\":\"01MAKQQPFZKYBYE42YFRV8NQW6\",\"short_id\":\"bfc-kyby\",\"title\":\"Search\",\"id\":\"01MAKQQSXRQ7E65CH5BNXT6GZY\",\"author\":{\"name\":\"Jana Nováková\",\"email\":\"jana@example.com\"},\"at\":\"2026-12-24T09:57:25Z\",\"to\":[\"ada@example.com\"],\"body\":\"Which currency?\",\"blocks\":[],\"options\":[],\"grill\":false}],\"merges\":[],\"blocked\":[],\"work\":{\"yours\":[{\"plan\":\"01MAKQQHVHA474YTHY1SPVJS63\",\"short_id\":\"bfc-a474\",\"title\":\"Payments\",\"labels\":[],\"state\":\"in-progress\",\"done\":[],\"now\":[{\"id\":\"T-1\",\"text\":\"Add the client.\",\"state\":\"claimed\",\"holder\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"}}],\"next\":[{\"id\":\"T-2\",\"text\":\"Wire the flag,\\nbehind the setting.\",\"state\":\"open\"}]}],\"ready\":[{\"plan\":\"01MAKQQHVHA474YTHY1SPVJS63\",\"short_id\":\"bfc-a474\",\"title\":\"Payments\",\"task\":{\"id\":\"T-2\",\"text\":\"Wire the flag,\\nbehind the setting.\",\"state\":\"open\"}}],\"paused\":[],\"alone\":false}}\n        ```\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t10.700s\nFAIL"
  - command: go test -count=1 ./cmd/bfc -run TestGrillOfTheFirstMate
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestGrillOfTheFirstMateAsksAWholeRound (5.68s)
          askbeside_test.go:99: claude exited with status 2: Error: not asked: an agent already asks this on bfc-brj4, and it is open:
              Error: claude exited with status 2: Error: not asked: an agent already asks this on bfc-brj4, and it is open:
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	5.817s
      FAIL
  - command: go test -count=1 ./internal/core -run TestAskedAlready
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAskedAlready (0.00s)
          --- FAIL: TestAskedAlready/the_new_one_is_about_all_of_plan.md (0.00s)
              openasked_test.go:44: AskedAlready = [], want the Question: true
          --- FAIL: TestAskedAlready/the_new_one_names_no_part (0.00s)
              openasked_test.go:44: AskedAlready = [], want the Question: true
          --- FAIL: TestAskedAlready/another_document (0.00s)
              openasked_test.go:44: AskedAlready = [{ID:01JEKQ0000000000000000AAAA Author:{Name: Email:} At:0001-01-01 00:00:00 +0000 UTC Agent:claude-code To:[ana@example.com] ReplyTo: Ref:intent.md Options:[] Recommended: Skipped:false Body:Which format?}], want the Question: false
          --- FAIL: TestAskedAlready/another_criterion (0.00s)
              openasked_test.go:44: AskedAlready = [{ID:01JEKQ0000000000000000AAAA Author:{Name: Email:} At:0001-01-01 00:00:00 +0000 UTC Agent:claude-code To:[ana@example.com] ReplyTo: Ref:plan.md#AC-1 Options:[] Recommended: Skipped:false Body:Which format?}], want the Question: false
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.524s
      FAIL
  - command: go test -count=3 ./cmd/bfc -run 'TestAskRefuses|TestGrillOfTheFirstMate|TestPrimeFirstmateSays'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t21.117s"
  - command: go test -count=3 ./internal/core -run 'TestAskedAlready|TestAnswerTakenUp'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.747s"
---

The First mate cannot repeat a Question that an agent already asks the same person about the same part of a plan.

## Changed
core.AskedAlready (internal/core/message.go), checkBeside and --beside in cmd/bfc/ask.go, the firstmate skill (the built-in one is embedded from the same file), ADR 0055 decision 4, ADR 0044, docs/design.md, docs/guide.md, docs/README.md. Commit 818cfb8.

## Acceptance criteria
- AC-7: covered, TestAskRefusesTheFirstMateAnOpenQuestion, TestAskedAlready.
- AC-8: covered, TestAskRefusesNothingElse, TestGrillOfTheFirstMateAsksAWholeRound.
- AC-9: covered, TestPrimeFirstmateSaysNotToRepeatAnOpenQuestion.

## Tests
go test of internal/core, internal/docscheck, internal/doctor and cmd/bfc -run 'Ask|Grill|Firstmate|Skill|Beside|Wake' pass; each new test failed against code it should reject and passed 3 times in a row.

## Left
none in the Task. After it: the Change review, then the pull request.

## Questions
none
