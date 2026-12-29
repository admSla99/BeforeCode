# How BeforeCode uses agents

This page explains which agent sessions `bfc` starts, who starts them, what they know and when they end. Read it to follow one plan from a sentence to a merged pull request. The commands are in [`guide.md`](guide.md), the exact rules in [`design.md`](design.md#agents-and-the-current-plan), the words in [`CONTEXT.md`](../CONTEXT.md).

## The idea in one minute

- `bfc` is a program, not an agent. When it needs a model it starts Claude Code headless (`claude -p`), reads its output and waits for it to end.
- A **session** is one Claude Code conversation. It is made of turns: one `claude -p` process is one turn, and `--resume <session>` adds a turn to the same conversation.
- You talk to one agent, the **First mate**. It writes plans and answers you, and never edits code.
- The **Runner** is a background process of `bfc`. It is not an agent and asks no model anything. It decides which Task is next, starts sessions, merges and pushes.
- A **Crewmate** is the agent that does one piece of work, in one kept session and one worktree. Each Task has its own.
- Sessions do not see each other. What one must know from another goes through plans, Handoffs, code or a prompt that `bfc` writes.

```mermaid
flowchart TB
    dev(["👤 Developer"])
    subgraph ai ["🤖 AI agents: each box is a Claude Code session (claude -p)"]
        fm["🤖 First mate<br/>Claude Code<br/>one kept session per clone"]
        subgraph crew [Crewmates]
            t1["🤖 Task T-1<br/>Claude Code<br/>own session, own worktree"]
            t2["🤖 Task T-2<br/>Claude Code<br/>own session, own worktree"]
            q["🤖 Question crew-7k2m<br/>Claude Code<br/>own session, own worktree"]
        end
        steps["🤖 Change review, review fix,<br/>pull request, plan check<br/>Claude Code, a session for each"]
    end
    subgraph prog ["⚙️ bfc: a program, no AI"]
        runner["⚙️ Runner<br/>background process"]
        ref[("Plans ref<br/>plans, Events, Handoffs")]
    end
    dev <-->|messages, Gates| fm
    fm -->|bfc run --background| runner
    fm -->|bfc crew spawn| q
    fm -.->|bfc crew steer, once when stuck| t1
    runner -->|starts claude -p, resumes, merges| t1
    runner -->|starts claude -p| t2
    runner -->|starts claude -p| steps
    fm <-->|bfc| ref
    runner <-->|bfc| ref
    classDef agent fill:#d97757,stroke:#8f4327,color:#1a1a1a
    classDef program fill:#9cc4e4,stroke:#2f5d80,color:#1a1a1a
    class fm,t1,t2,q,steps agent
    class runner,ref program
```

Orange boxes are Claude Code, the AI. Blue boxes are `bfc` and its data, which only start it, record and merge. The Grill and an answer in a Thread are Claude Code sessions too; the diagram leaves them out.

## The Runner

`bfc run <id>` works an `approved` or `in-progress` plan. In a terminal it stays in the foreground; with `--background` it is detached and outlives what started it.

**Who starts it.** You with `bfc run <id>` or `i` in the TUI; the First mate once a plan its developer authors is approved; and commands that need it to go on, such as `bfc run retry`, `bfc crew steer`, or `bfc reply` when the answer frees a Blocked Task. Other agents are refused.

**One per clone.** A lock in `.git/beforecode/run/lock` is touched every 2 seconds. A second `bfc run <id>` puts its plan into `queue/` and exits, and the live runner takes it within a moment.

| The runner does | The runner does not |
| --- | --- |
| Claims Tasks whose `after:` Tasks are completed and merged | Write or judge code |
| Makes worktrees, starts and resumes sessions | Take a Gate or decide an Approval |
| Merges a finished Task into the plan branch and writes its Handoff | Touch a Claim it did not make |
| Starts the Change review, its fixes, the pull request session and, under `check.run: auto`, the plan check | Merge the pull request |
| Pushes the plan branch and the Plans ref | Retry a Task on a stronger model |

**Several plans at once.** Each plan has its own run inside the one process. Claims, worktrees, merges and pushes happen one at a time over all plans; sessions overlap. When room is short, the plan with the fewest sessions at work is next. Two plans may change the same file: each gets its own pull request, and you solve the conflict on the second.

**When it ends.** When no plan has anything it can run and the queue is empty. A Task that is stuck, stopped or Blocked does not keep it alive; your words or answer start it again. With auto resume it stays while work waits at the subscription's limit.

What an ending leaves behind:

| What happened | Claim, session, worktree | Who goes on |
| --- | --- | --- |
| The process dies or the machine restarts | All kept | Nothing restarts by itself. The next runner, for whatever plan, takes over a lock untouched for 20 seconds and resumes every plan left running |
| Ctrl-C in a foreground run | All kept, the plans marked interrupted | The next runner, for whatever plan, in the same way |
| `bfc run stop <id>` | The Claim is released with a Handoff, so the Task is Paused. Worktree and branch stay; the session is not resumed | Only a new `bfc run <id>`, with a new session briefed by the Handoff. Other plans go on meanwhile |
| `bfc crew stop <Short ID>/T-n` | All kept | Only words: `bfc crew steer` |

`bfc run stop` is for people. It also works when no runner is alive.

Details: [ADR 0037](adr/0037-the-runner.md), [ADR 0062](adr/0062-the-runner-works-several-plans-at-once.md).

## Crewmates

| | For a Task | For a question |
| --- | --- | --- |
| ID | `<Short ID>/T-<n>` | `crew-<4 characters>` |
| Started by | The runner | `bfc crew spawn`, by you or the First mate |
| Needs | An approved plan and a Claim | Only your words |
| Process above it | The runner | A detached `bfc crew work`, one per question |
| Worktree | `<Short ID>/T-<n>` on the branch `<plan branch>--T-<n>` | `crew/<ID>`, on no branch |
| Result | Commits, merged into the plan branch | A report; nothing leaves the worktree |
| Ends | After the merge, and the worktree and branch are removed | `bfc crew close`, or 7 days after its answer without activity |

Worktrees are under `~/.beforecode/worktrees/<clone>/`, never in your checkout.

A Task's Crewmate ends each turn with `bfc crew report`: `done`, `stuck` or `decision`. That report, not the text of its answer, tells the runner what to do:

```mermaid
stateDiagram-v2
    [*] --> queued: no room
    [*] --> working: room
    queued --> working: room
    working --> completed: done, committed and merged
    working --> stuck: stuck, decision, error or a second conflict
    stuck --> working: words
    stuck --> blocked: the First mate had no answer
    blocked --> working: your answer or retry, new session
    working --> stopped: bfc crew stop or cost limit
    stopped --> working: words, or bfc crew allow
    working --> queued: subscription limit
    working --> interrupted: the runner is gone
    interrupted --> working: next runner
    completed --> [*]
```

- **Not quite done.** A session that ends without its report or commit gets one more turn that says what is missing. After a first merge conflict the same session merges the plan branch into its own, runs its checks again, and `bfc` retries the merge.
- **Room.** A session needs half a processor and 2 GiB of memory beside what the computer keeps free. One always starts when none is working. Questions go first. The Change review, its fixes and the pull request session wait for room too; the Grill, answers and the plan check do not. ([ADR 0061](adr/0061-room-and-the-limit-of-the-subscription.md))
- **Subscription limit.** At the 5-hour or weekly limit the Crewmate waits with its Claim, session and worktree. `bfc crew resume` starts everything again; with `crewmate.auto_resume: on` one session tries after the reset and the rest follow. Used-up credits stop a Crewmate instead, because they do not reset.
- **Cost limit.** At `crewmate.max_cost` it is stopped. Only a person may allow more.
- **Stuck.** Its report wakes the First mate, which may say once per Claim how to go on, from the plan or the code. If it says nothing, or the Crewmate is stuck again, `bfc` releases the Task: it is Blocked in your Inbox, with a Question when it needs a decision. In a clone where the First mate never ran, the Task is Blocked at once. A question's Crewmate has no Task to block and stays stuck.
- **Waking.** The Desktop app does it, so nothing wakes the First mate while the app is closed. It catches up when the app opens.
- **Words.** `bfc crew steer` reaches a working Crewmate when its current command ends, and gives a stopped or stuck one a new turn. Words say how to do the Task; they do not change the plan.

## Every session bfc starts

All go through one adapter, [`internal/agent/claude`](../internal/agent/claude/claude.go), and leave a line in the usage log (`bfc usage`).

| Session | Trigger | New or resumed | Works in | It may |
| --- | --- | --- | --- | --- |
| **First mate** | Your message in the Desktop app or `bfc firstmate`; a wake | One kept session per clone, resumed | Your checkout | Read code; run a list of `bfc` commands, and `git` and `gh` commands that only read; Gates only in your words |
| **Grill** | `bfc grill` (the First mate runs it), `g` in the TUI | New in round 1, then resumed | Your checkout | Read; `bfc prime`, `show`, `ask` |
| **write-plan** | The end of the Grill | Resumes the Grill's session | Your checkout | Read; `bfc prime`, `show`, `edit` |
| **Answer in a Thread** | A Question to `ai`: the TUI, or `bfc answer` (the Desktop app runs it) | New | Your checkout | Read; `bfc prime`, `show`, `reply` |
| **Task** | The runner | New, then resumed under the same Claim | The Task's worktree | Edit, and run commands that pass the shell gate |
| **Question** | `bfc crew spawn` | New, then resumed by words | Its own worktree | Edit and build there; anything that would leave the worktree is refused |
| **Change review** | The runner after the last Task, unless rigor is `quick`; `bfc review` | New in every round | The review worktree | Only read |
| **Review fix** | Blocking Review findings, at most 3 rounds | New in every round; resumed only after a subscription limit | The review worktree | As a Task |
| **Pull request** | The runner, after the review passes and it pushed the plan branch | New | Your checkout | Read `git`, view and create a pull request |
| **Plan check** | `bfc check run`, the TUI, `bfc done` when you agree to one, or the runner under `check.run: auto` | New | Your checkout | Read, and record its result |
| **doctor** | `bfc doctor`, one short probe per listed model | New | Your checkout | Nothing |

"New" for a kept session also happens when Claude Code cannot resume it: `bfc` then starts a new one with a full prompt, provided the failed turn did nothing yet.

The Implementation prompt that `p` copies starts nothing. You paste it into your own Claude Code session, which has your permissions and works in your checkout.

**What limits a session.** Three things, from outside in:

1. The *tool list* above. No one is there to answer a permission question, so what the list and your Claude Code settings do not allow is refused.
2. The *shell gate* (`bfc hook shell`) judges commands in the sessions marked with `BFC_RUN`: the First mate, Crewmates, review fixes, the pull request, answers and the plan check. For Tasks, questions and review fixes a command that passes is also allowed. The Change review, and a Grill started from the TUI or your terminal, have no mark and rely on their tool list. ([ADR 0042](adr/0042-a-gate-on-shell-commands.md))
3. The *edit hook* (`bfc hook pre-tool-use`) refuses edits without an approved plan, except in a question's worktree and on exempt paths.

The two hooks work only where `bfc setup claude` wrote them into `.claude/settings.json`.

## Which model runs

```yaml
claude:
  models: [sonnet, opus]   # everyday work first, stronger ones after it
```

| Session | Model |
| --- | --- |
| Change review | The last in the list |
| `doctor` | Each in turn |
| A Task retried with `R` or `bfc run retry` | The next in the list, at most two steps up |
| Everything else, review fixes too | The first |

- Without the list `bfc` passes no `--model`, and Claude Code uses your default.
- **There is no model setting per role.** `roles` sets effort, tools, skills and MCP servers, not a model. The built-in effort is high for the Grill, write-plan and the Change review, low for the pull request, `doctor` and a wake of the First mate, and medium for the rest. ([ADR 0051](adr/0051-what-a-session-starts-with.md))
- **Who can change it.** The list is read from `.beforecode/config.yaml` in the checkout where `bfc` runs, so a local edit counts at once for you; for the team it goes through a pull request. A retry is a person's press: neither the runner nor an agent moves up a model. A plan or a Task cannot name one.
- The runner reads the list when it takes up a plan. A Task keeps its model when its session is resumed.

## What a session knows

The *context window* is everything the model sees in a conversation: instructions, prompts, files it read and output of its commands. A **clean** session starts with an empty conversation; a **resumed** one has all of its earlier turns.

Every session also gets what Claude Code loads itself, such as your settings, hooks and `CLAUDE.md`. `bfc` adds no MCP server unless a role names one. The rest is what `bfc` puts in the prompt:

| Session | Starts with | A later turn gets |
| --- | --- | --- |
| First mate | `bfc prime firstmate`: its skill, your plans with their state, the runner, the Inbox; then your message | What changed since its last turn, then your message |
| Grill | `bfc prime grill`: the skill, the Intent, all Questions and answers | The answers to the last round |
| write-plan | The Grill's conversation and `bfc prime plan` | – |
| Task | A short prompt that points to `bfc prime implement`: the skill, the Task, its criteria, `plan.md`, and earlier Handoffs of this Task with answers to their Questions | "Continue", words, or what is missing or conflicts |
| Question | The goal, your words and how to report | Your further words |
| Change review | The two commits to compare; it reads `bfc show` and the diff itself | Each round is clean; the prompt lists the last blocking Review findings |
| Review fix | The blocking Review findings | – |
| Pull request | The plan branch and what the pull request must say | – |
| Answer in a Thread | The Question and `bfc prime thread` | – |
| Plan check | The plan and the pull request | – |

`bfc prime implement` prints at most 8 kB. When `plan.md` is longer it is cut there, and the agent is told to read the whole with `bfc show`.

**What passes between sessions:**

| Carrier | From → to |
| --- | --- |
| `plan.md` and `intent.md` | Grill → every Task, the Change review, the plan check |
| Messages (Questions and answers) | Grill and you → later sessions |
| Handoff | An earlier Claim of a Task → its next session. *Other* Tasks see it only in `bfc show` |
| Evidence in the Handoff | Task → Change review and plan check |
| Commits on the plan branch | A merged Task → every worktree made after it |
| Report | Crewmate → runner and First mate |
| Skills in `.beforecode/skills/` | The team → the role that uses them |

No conversation passes: the First mate does not see a Crewmate's session, and T-2 does not know what T-1 thought, only its merged code. This keeps a Task's context small and makes the reviewer independent of the author. The price is that a decision that must reach other Tasks has to be in the plan or the code.

**When the context fills up.** `bfc` does not handle this. It does not measure how full a session is, set a limit, or start a new session because an old one got long.

| | Who does it |
| --- | --- |
| What a session starts with; when to resume and when to start clean | `bfc` |
| One session per Task, so that no conversation spans a whole plan | `bfc` |
| Keeping plans, Handoffs and Evidence outside any conversation | `bfc` |
| Noticing that the window is filling up and compacting the conversation | Claude Code |
| What the summary keeps, and when it happens | Claude Code and your settings for it |

Claude Code [compacts by itself](https://code.claude.com/docs/en/how-claude-code-works#when-context-fills-up): it replaces the older conversation with a summary, and details from early on can be lost. A session can read a plan again with `bfc show`, but nothing tells it to after a compaction. This matters most for the First mate, whose one session goes on for as long as it can be resumed. There is no command to reset it; deleting `.git/beforecode/firstmate/session` while no turn runs makes the next message start clean from `bfc prime firstmate`. Your plans are not affected, because the conversation is not where they are kept.

## One plan from start to end

The plan is `bfc-5v7x`, "Payments via Stripe", with two Tasks where T-2 waits for T-1. Yellow notes are the places where a person decides.

```mermaid
sequenceDiagram
    actor D as 👤 Developer
    box rgba(217, 119, 87, 0.25) 🤖 AI agents: Claude Code sessions
        participant F as 🤖 First mate<br/>Claude Code
        participant G as 🤖 Grill<br/>Claude Code
        participant C as 🤖 Crewmates<br/>Claude Code
        participant S as 🤖 Review, PR, check<br/>Claude Code
    end
    box rgba(80, 150, 210, 0.25) ⚙️ bfc and git: no AI
        participant R as ⚙️ Runner<br/>bfc process
        participant P as Plans ref
        participant B as Plan branch
    end
    participant H as GitHub

    D->>F: "We need card payments"
    F->>P: bfc new, bfc edit --intent (created)
    F->>G: bfc grill starts claude -p, up to 3 rounds
    G->>P: Questions
    Note over D: Answers the Questions
    D->>P: answers
    G->>P: write-plan, same session, saves plan.md
    Note over D: GATE submit and approve
    D->>P: submitted, approved
    F->>R: bfc run --background
    R->>P: Claim T-1 (claimed)
    R->>C: starts claude -p in the worktree of T-1
    Note over C: Claude Code writes code,<br/>runs checks, commits
    C->>R: bfc crew report done
    R->>B: merge T-1
    R->>P: Handoff with Evidence (completed)
    R->>C: starts a new claude -p for T-2
    C-->>F: stuck: helped once, else Blocked
    Note over D: Only if Blocked: answers or retries
    C->>R: bfc crew report done
    R->>B: merge T-2
    R->>P: Handoff with Evidence (completed)
    R->>S: starts a clean claude -p for the Change review
    S->>R: verdict and Review findings
    R->>P: result of the round
    R->>H: push the plan branch
    R->>S: starts claude -p for the pull request
    S->>H: gh pr create
    R->>S: starts claude -p for the plan check, if check.run is auto
    S->>P: check result
    Note over D: Reviews and merges the pull request
    D->>H: merge
    Note over D: GATE done, or done.on_merge auto
    D->>P: done
```

Everything in the orange area is Claude Code: each column is another session or group of sessions, and none sees the conversation of another. The blue area is `bfc` and git, which run no model.

| Step | Process and session | Files and git | Written to the Plans ref | A person decides |
| --- | --- | --- | --- | --- |
| 1. The message | Desktop app → `bfc firstmate` → First mate session | `.git/beforecode/firstmate/` keeps the session ID and conversation | – | What is wanted |
| 2. The plan | `bfc new`, `bfc edit --intent` in the First mate's turn | – | `intent.md`, Event `created`: a draft | – |
| 3. The Grill | `bfc grill` → a new Grill session, resumed each round | `.git/beforecode/grill/<ULID>.session` | Questions and answers as Messages | Every answer; may skip a Question |
| 4. write-plan | The same session, one more turn | The session file is removed | `plan.md` | – |
| 5. Submit and approve | The Desktop app, the TUI, or the First mate with your quoted words | – | Events `submitted`, `approved` | **Gates**: whether this gets built |
| 6. The runner starts | The Approval wakes the First mate → `bfc run --background` → a detached runner | `.git/beforecode/run/`: lock, state, logs | – | – |
| 7. T-1 | Runner → a new Crewmate session | Worktree `bfc-5v7x/T-1`, branch `bfc-5v7x-payments-via-stripe--T-1`; the plan branch too when there is none, from the `HEAD` of your checkout | Event `claimed`: the plan is in progress | Only when it is Blocked |
| 8. The merge | Runner, no session | The Task's branch merged into the plan branch without a checkout; worktree and branch removed | Handoff with Evidence, Event `completed` | – |
| 9. T-2 | A new Crewmate session, which sees T-1 as code | As T-1, made from the plan branch | As T-1 | As T-1 |
| 10. Change review | A clean session; for blocking Review findings a fix session, then a clean review again | Worktree `bfc-5v7x/review`; fixes merged into the plan branch | One review record per round | Only when findings are left after 3 fix rounds |
| 11. Pull request | Runner pushes; a new session runs `gh pr create` | The plan branch on `origin` | – | – |
| 12. Plan check | A new session, under `check.run: auto` | – | A check result with its Findings | The author fixes or acknowledges Findings |
| 13. Merge | None of `bfc`'s | The default branch on GitHub | – | **The merge**, always |
| 14. Done | `bfc done`, or `bfc sync` under `done.on_merge: auto` | – | Event `done` | **Gate**, unless the team chose auto |

Under Self-approval (`required_approvals: 0`) the author's `approve` also submits. Otherwise step 5 waits for a colleague, whose Approval arrives with a sync.

The Plans ref is `refs/beforecode/plans`, not a branch: nothing in it shows up in your checkout ([ADR 0001](adr/0001-plans-in-a-hidden-git-ref.md)). Everything under `.git/beforecode/` is local to one clone. That is why another clone sees that T-1 is claimed, but not its Crewmate, log or session.

## Where to look

| Question | Command |
| --- | --- |
| What runs now? | `bfc run status`, `bfc crew status` |
| What did a Crewmate do? | `bfc crew log <Short ID>/T-<n>` |
| What waits on me? | `bfc inbox` |
| What did it cost? | `bfc usage` |
| What does each role start with? | `bfc config` |
| What would an agent read? | `bfc prime implement <id> T-<n>` |
| Why was a command refused? | `.git/beforecode/run/<Short ID>/gate.log` |
