# BeforeCode design

Last updated: 2026-11-19. Decisions marked **confirmed** were made by the maintainer and are not open for redesign.

BeforeCode (`bfc`) is an open source TUI where a team writes, challenges ("grills"), approves and shares plans for AI coding agents. Agents implement only against an approved plan. It packages an AI-native software development lifecycle into one tool that works with nothing but Git.

## 1. Background

### Anthropic: The AI-native SDLC playbook

Source: <https://claude.com/resources/articles/the-ai-native-sdlc-playbook> (21 Aug 2026).

- Development is a loop of six stages (Plan, Design, Build, Test, Deploy, Maintain). Each stage ends by committing an artifact to version control: `intent.md`, `spec.md`, `plan.md`, the diff with tests, the pull request, the incident record.
- "Nothing is implemented without an accepted plan." The approved plan is committed and pull request review checks the diff against it.
- When implementation departs from the plan, the plan is updated in the same change.
- Humans decide at the gates. The agent that wrote the code cannot approve it.
- A skill is an advisory control; a hook is the deterministic one. Rules that must always hold need a hook or a check at pull request time.
- The chain of commits is the audit trail.

### until.dev

Source: <https://until.dev>, <https://github.com/until-dev/plugins>. Closed source apart from an MIT plugin; early access.

- Loop: Brainstorm, Plan, Submit, Run, Check. Rule: "No code until the Plan is agreed."
- A plan check, asked for in Claude Code, checks a pull request and reports what is missing, changed, or out of scope. A difference is fixed in code, fixed in the plan, or acknowledged by a person.
- Approval is by another person; the author cannot approve their own plan and an agent cannot replace a human reviewer. A developer working alone can turn on self-approval (`required_approvals: 0`, ADR 0016): the author then approves their own plan at the same Gate.
- Enforcement through hooks in several harnesses (Claude Code, Codex, Cursor, OpenCode and others).

BeforeCode shares the idea and differs by being fully open source, Git-only, and by adding grilling and team discussion on the plan.

### Beads

Source: <https://github.com/gastownhall/beads>. An issue tracker for agents that stores its data in the git ref `refs/dolt/data` on the same remote as the code and never commits to code branches. We adopt its ref-based sync pattern and several commands (see section 4) but store plain Markdown instead of a Dolt database.

### Other related tools

Plannotator (plan review UI with annotations fed back to the agent), GitHub Spec Kit and OpenSpec (specs as Markdown in the repo), Task Master (PRD to tasks), Kiro (specs as agent input).

## 2. Confirmed decisions

| Area | Decision |
| --- | --- |
| Language and TUI | Go with Bubble Tea |
| License | Apache-2.0 |
| Command | `bfc` |
| Storage | Hidden git ref `refs/beforecode/plans`, Beads-style, without Dolt |
| Normal branches | Only `.beforecode/config.yaml`, `.beforecode/skills/`, `.beforecode/templates/` and the files written by `bfc setup <harness>` (for Claude Code `.claude/settings.json` and `.claude/skills/beforecode/SKILL.md`), changed through pull requests (ADR 0010) |
| Hosting | GitHub only. The hidden ref is verified on real GitHub (ADR 0001) |
| Scope | One repository. No plans spanning repositories |
| Plan format | Two documents: a short `intent.md` and a `plan.md` for agents with acceptance criteria |
| Approval | Configurable; one approver by default, or self-approval for a developer working alone (`required_approvals: 0`, ADR 0016) |
| Identity | Git commit author. No signing or further rules yet |
| Plan check | Claude Code in a developer's clone, when they ask for it ("check PR #42 against its plan"); `bfc check record` stores the result in the plans ref. A Finding appears in `bfc` (`bfc show`, the plan author's Inbox), not on the pull request (ADR 0015). The `check` section of the config can require a passing check before `done` and start checks on its own; `bfc` then reads the plan's pull requests through `gh`, never writing to GitHub (ADR 0023) |
| Agent interface | Agents use the `bfc` CLI with `--json`, like people and scripts; instructions come from the binary (`bfc prime`). No MCP server, no daemon (ADR 0008) |
| Current plan | Bound to the branch by its Short ID (`bfc start`), fallback `bfc use` (ADR 0009) |
| Gates | `submit`, `approve`, `request-changes`, `withdraw`, `close` and `done` are for people and refuse to run inside an agent, like `acknowledge`. A Claude Code hook blocks edits unless the Current plan is approved or in progress (ADR 0011) |
| AI usage | Everyone uses their own local Claude Code or API key, including for the AI in discussions and the plan check. There is no shared key |
| Users | Developers with read and write access to the repository. Clients also use the TUI, or the Desktop app to review a plan (ADR 0026) |
| Notifications | In the TUI (Inbox, the start screen) only. Email later |
| Sensitive data | Plans are readable by everyone with repository access. Acceptable for internal use |

## 3. Product

### Concepts

See `CONTEXT.md` for the full vocabulary. In short: a **Plan** has an **Intent** and a **Plan document**, moves through states derived from **Events**, collects **Questions** and **Threads**, is challenged in a **Grill**, needs an **Approval**, is split into **Tasks** that agents **Claim**, and its pull request is verified by a **Plan check**.

### Two documents

- `intent.md` is very short, a few sentences to half a page, written by a human: the problem, who it is for, how we know it worked, what we are not solving. It is for first ideas and discussion.
- `plan.md` is for agents. It is produced from the intent after grilling and contains context, approach, affected files and modules, out of scope, tasks, and acceptance criteria.
- Acceptance criteria have stable IDs (`AC-1`, `AC-2`, …) and are written to be verifiable, for example "AC-2: With an invalid card the API returns 402 and the order stays in state awaiting-payment."
- `plan.md` is what gets approved. Changing it after approval requires a new approval.

### Plan lifecycle

```mermaid
stateDiagram-v2
    [*] --> draft: bfc new (intent.md)
    draft --> draft: grill, edit, questions
    draft --> in_review: submit
    in_review --> draft: changes requested, withdraw
    in_review --> approved: approve (not the author, unless self-approval)
    approved --> in_review: plan.md edited
    approved --> draft: changes requested, withdraw
    approved --> in_progress: task claimed
    in_progress --> in_progress: plan check finding
    in_progress --> in_review: plan.md edited
    in_progress --> done: bfc done (a person)
    done --> [*]
    closed --> [*]
```

A plan can be closed from any state; `closed` and `done` are final. A plan is `in-progress` once it is approved and a Task has been claimed; editing `plan.md` returns it to `in-review` and its Claims count again once the new version is approved. `done` is a Gate: `bfc done` warns when Tasks are not completed or Findings are open, but does not refuse, unless `check.required` asks for a passing plan check (ADR 0023, see Plan check). The exact file formats and the state derivation rules are in `docs/adr/0002-data-format-v1.md` and, for format v2 (Tasks, Claims, Handoffs, checks, `done`), `docs/adr/0013-data-format-v2.md`.

### TUI screens

1. **Inbox** (phase 3, issues #106 and #82, plan bfc-zccm): the start screen of `bfc`, for the git author of the clone; Tab switches to the Plan list and back. The layout is variant B of the prototype in #113, the stages tree. On top a summary box says `<n> things need you.` with the counts by kind, or `You're clear.  Nothing needs you right now.` Four sections follow, each header a rule with the name and a count, or what an empty section says (`nothing ready`, `nothing claimed`, `nothing paused`):
   - **Ready for you**: what waits on them, with the same rule as `bfc inbox` and Prime's Waiting on you (`core.WaitingOn`): Findings on their plans (the newest check of each pull request, not acknowledged), plans in review they may approve now, and open Questions addressed to them, in one list, each line with its kind (`Finding`, `Review`, `Question`), the Short ID and the text.
   - **Your work**: each approved or in-progress plan where they hold a Claim, on one line (title, Short ID, labels as plain text, state), then a tree derived from the Task states, never stored: **Done (n)** on one line with the first completed Task, **▾ Now** with every claimed Task of the plan (`◐`, text, `claimed`, `T-n`, holder: ` you ` highlighted for their own, a name with the harness for an agent's, such as `Peter (claude-code)`), and **Next (n)** with the open Tasks in `plan.md` order joined with →. A part with no Tasks is left out.
   - **Ready for an agent**: the open Tasks of approved and in-progress plans (Short ID, `T-n`, text). An open Task of a plan in Your work is in its Next line too.
   - **Paused**: the Paused Tasks (Short ID, `T-n`, text, `by <holder>` and the first line of the latest Handoff note).

   The work part is computed by `core.WorkOf`. The cursor moves over the lines that act: the items of Ready for you, the plan lines and Now Tasks of Your work, and the lines of Ready for an agent and Paused. Enter opens the plan of the selected line. `c` on a line of Ready for an agent or Paused claims the Task with the code of `bfc claim` (`claimTask`, shared by the CLI and the TUI): the app syncs after it and the Task moves under Now; a Claim that loses shows the error of `bfc claim` above the help line. `K` on a Finding line asks on one line above the help line, `Acknowledge the check of PR #<n> on <id>? Reason:`, with `(covers <m> Findings)` when its check has more than one, and writes the Acknowledgement of that check with the code of `bfc acknowledge` (`writeAcknowledgement`); Esc or an empty reason cancels. Every Finding of the check leaves the Inbox together, the app syncs after it, and an error shows above the help line. Only the plan author sees Finding lines, so `K` needs no further rule there (plan bfc-1jnh). When no plan that can still have work has an author or Claim holder other than them, the footer says `Working alone`; `x` hides it until the TUI is closed. Esc on the detail returns to the screen it was opened from, and every sync that brings changes reloads it. The output of `bfc inbox` stays the three lists of Ready for you.
2. **Plan list**: filter by state, author, label; full-text search. Tab switches to it from the Inbox and back. Plans are grouped by state (in-review, approved, draft, then closed and invalid), two lines each: the title, then Short ID, author and last activity; an `in-progress` plan whose pull requests are merged shows `merged` after its Short ID, or `1/2 merged` when only some counted ones are (ADR 0026). The `s` key cycles the state filter, starting at "open", which hides closed plans; `/` searches title, Short ID and author; `n` asks for a title and runs `bfc new`. The layout was chosen with a prototype; see issue #16.
3. **Plan detail**: Enter on the list opens it. One header line holds the Short ID, the title (cut so the tabs fit) and the tabs (Tab switches). The document is rendered with Glamour in a scrollable viewport. A status bar shows state, Approvals, author and the sync status, with the help line below it. `e` edits the shown document through `bfc edit` (not on a closed or done plan). `s`, `a`, `r` and `c` submit, approve, request changes and close with the CLI's checks, and appear only when the current user may take the action; a refusal is shown as a message. When the plan author has open Grill Questions and the Grill is available, a line says "Approval waits on n open Questions; g opens the Grill to answer or skip them". Otherwise, when open Questions alone keep the current user from approving, a line says how many and who answers them: "the author answers or skips them in the Grill" when all of them are Grill Questions, which only the author may skip, else "tab to the discussion to answer them" (issue #92, ADR 0019). A plan with skipped Grill Questions shows "n Grill Questions skipped". `r` asks for the reason on one line; `c` asks for confirmation on one line, with an optional reason (issue #49). Esc returns to the list. A `discussion` tab after `tasks`, named `discussion (n open)` while Questions are open, lists the Discussion as `bfc show` orders it: Threads in the order of their first Message, replies indented two spaces per depth, each Message with author (and harness), time, `to`, open, answered or `skipped by <name>` and its `ref`, marked `(stale)` when plan.md no longer has that heading or criterion (`core.StaleRef`). ↑↓ select a Message; on a plan that is not closed or done, Enter types a one-line reply to it and `n` starts a new Message: a picker of the whole plan, `intent.md`, the headings and the ACs of plan.md, a `to` line (emails or `ai`; empty for a Thread without a Question) and a one-line text, written with the code of `bfc ask` / `bfc reply`; Esc cancels at every step, and the app syncs after a write. When a reload brings Messages the detail did not have, a line says how many are new (#115, plan bfc-mmst). Longer Messages still go through `bfc ask` / `bfc reply`. Sending a Question to `ai` starts one headless Claude Code turn for it right away (#116, ADR 0022): a new session prompted with "Answer Question <ULID> on plan <id>: run `bfc prime thread <ULID>` and follow it", allowed `Bash(bfc prime:*)`, `Bash(bfc show:*)`, `Bash(bfc reply:*)`, `Read`, `Grep` and `Glob`, run in the clone. Its text streams under the Thread (`AI · answering…`) and a line above the status bar shows the command it runs. Esc stops it and nothing is written; a failure shows its first line, and a turn that ends without a reply says so; then Enter asks again and Esc dismisses it. `A` (shown only then) starts a turn on a selected open Question to `ai` that came from the CLI or another clone. Enter on a Message the AI wrote types a "Question to ai", a reply with `to: [ai]`, and starts a turn for it. The agent answers with `bfc reply` in this clone, so its reply carries the git author and `agent: claude-code`; after such a turn the app syncs and the detail reloads. One turn runs at a time, owned by the plan detail: leaving it stops the turn. A `tasks` tab lists the Tasks with state, holder (my own Claim marked `(you)`) and the first line of the latest Handoff; ↑↓ select a Task, Enter shows its Handoffs and Esc returns to the Tasks. On a plan that is `approved` or `in-progress` with an open or Paused Task, when a person runs `bfc`, `p` copies the Implementation prompt to the clipboard (OSC 52) and `i` starts Claude Code non-interactively on its run prompt (`claude -p --permission-mode acceptEdits --allowedTools 'Bash(bfc:*)' 'Bash(git:*)' 'Bash(gh pr create:*)' 'Bash(gh pr view:*)'`) after a confirmation that shows the command line and the log path, warns that besides those tools the run may use only the commands allowed in the repository's `.claude/settings.json` (its full path, with `(not found)` when the file is missing; plan bfc-rw5r), and says that the run opens a pull request when every Task is done, with no choice (plan bfc-k4m7, ADR 0021). On a plan that is not the Current plan the agent runs `bfc start <id>` first: `p`'s notice reads `implementation prompt copied; the agent switches to <branch> (<kind>)` and the confirmation of `i` adds `Switches to <branch> (<kind>) first.`, with the branch `bfc start` would pick from what the clone knows, without a fetch, and its kind `local`, `from <remote>` or `new`; when several branches carry the Short ID, the tab shows `bfc start`'s error and offers neither key (plan bfc-cvxz, ADR 0025). The run goes in the background, one at a time: the detail shows that it runs, then the last line of its result (the agent's final word) or the first line of its error, and reloads; its whole output goes to `.git/beforecode/implement/<plan ULID>-<ULID>.log`, and `q` during a run asks, then stops the run and quits only once the `claude` process has ended (`ctrl+c` while it stops quits at once) (plan bfc-k11a, ADR 0020). A `checks` tab after `discussion` lists the newest plan check of each pull request as the Checks section of `bfc show` does: pull request, ULID, the stale marker and time, then its Acknowledgement (author and first line of the reason), its Findings and the criteria it could not verify, or "No plan checks yet."; ↑↓ select a check. `K` ("acknowledge", not `k`, which is up, or `a`, which approves) is shown and accepted only when a person runs `bfc` and `core.CheckAcknowledge` allows it: the current user is the plan author, the plan is not closed or done, and the check has Findings or unverified criteria and no Acknowledgement. It asks for the reason on one line and writes the Acknowledgement as the Inbox does; Esc or an empty reason cancels, and after the write the app syncs and the check shows its Acknowledgement (plan bfc-1jnh). Tab cycles `plan.md`, `intent.md`, `tasks`, `discussion`, `checks`, the order of the header; with more Tasks than lines the selection stays in view; the status bar of an `in-progress` plan counts its completed Tasks (`1/3 tasks`) (#112), and `d` marks an `in-progress` plan done after a one-line confirmation with an optional note, above which the same warnings as `bfc done` stand, offered only when `core.CheckDone` allows it. Under `check.required`, when the plan check keeps the plan from done, `d` lists the problems instead and asks for the reason to skip the check ("Mark <id> done without a plan check? Reason:"); an empty reason cancels, a given one is `bfc done --skip-check`. Under `check.run: auto`, `v` ("check PR", not `k`, which is up on the tabs) starts the plan check of the pull requests that lack a valid one, shown only then; the app also checks them when a run ends without an error with every Task completed, one at a time, shows the last line of each result and syncs after each (ADR 0023). The detail reads `gh` for this at most every two minutes per tip of the Plans ref. The status bar names the merged pull requests of an `in-progress` plan (`#12 merged`, `#12 merged (1/2)`) and of a plan finished by them (`finished: #12, #14 merged`); when every counted pull request is merged and no required check holds the plan back, `d` asks "Mark <id> done: pull requests #… merged? (enter: done, esc: cancel)" without a note, and the `done` Event names them in `merged_prs`. After a sync that took the automatic `done`, a line under the screen names it (ADR 0026). The plan list shows done plans in the closed group, as `CLOSED OR DONE`, under the `closed` filter. The layout was chosen with a prototype; see issue #17.
4. **Grill** (issue #66): `g` on the plan detail of a plan that is not closed opens it; the author grills the Intent with Claude Code; every Question and answer is saved as a Message. The layout and the state model were chosen with a prototype; see issue #62 and ADR 0012. Since plan bfc-121s the Grill asks in **Grill rounds**, at most 3, each Question with options and a **Recommended answer** (ADR 0017). Since plan bfc-jzrd the author can skip a Grill Question, and finishing never leaves an open Grill Question that blocks the plan (ADR 0019).
   - **Layout**: one Question at a time. Under the header line (Short ID, title, state, `round <r>/3` and `Q<i>/<n>`, the place of the Question in its round) the open Question stands large, or the agent's text while it streams; below it the answered Questions, one line each with the answer under it, newest at the bottom, and Messages from others that sync brought. Then a notice line when there is news (sync, an error), the answer line while an answer is awaited, the status bar (turn state with a spinner, author, sync status) and the help line. It fits 80x24 and cuts lines like every screen. The Question's heading counts the open ones, "Question n of m open", and the open Questions come oldest first. A Question with options shows them as a list under it: the recommended option marked `(recommended)` and selected when the Question opens, then "Write my own answer" and, last, "Skip this Question". ↑↓ select; Enter on an option stores its text as the answer; Enter on "Write my own answer" opens the answer line, and Esc there returns to the list without storing anything; Enter on "Skip this Question" skips it. In the answer line `ctrl+x` skips the Question. A skipped Question is not shown again in the Grill (ADR 0019). A long option is cut, the mark after the recommended one kept. A Question without options shows the answer line alone.
   - **Turns**: Enter starts or continues the Grill. Each turn runs Claude Code headless through the agent adapter, allowed to read the plan (`bfc prime`, `bfc show`) and to record its Question (`bfc ask`); the first turn of a session is prompted with `bfc prime grill <id>`, later ones resume the session with `--resume`. A turn asks one Grill round (ADR 0017): the agent records every Question whose prerequisites are settled with `bfc ask`, with `--option` and `--recommend` when a Question has likely answers, and the prompt names the round and the limit of 3. When the turn ends, the screen takes the open Questions of the round one by one, oldest first; each answer is stored at once and the next Question follows without a turn. When the round has no open Question left, the next turn starts with all its answers in the prompt, a skipped Question marked as skipped so the agent does not ask it again; after round 3 it starts none: the screen says the round limit is reached and offers `f`. A turn that ends without a Question means the agent has nothing left to ask, which it says in its text: the screen shows the text, `f` finishes the Grill and Enter asks for another round (issue #92). A failed turn is an error, and Enter retries it, a failed summary or write-plan turn too. A turn that fails after the agent recorded its Question still waits for the answer. While the answer is stored, the answer line is locked, so it is stored once. The answer the author types or picks is stored with the same code as `bfc reply --verbatim`; a picked option is stored as its text, so it reads like a typed answer.
   - **States**: idle, agent thinking (its text streams, and the command it runs now is shown under the heading, so a long turn without text still shows progress), waiting for the answer, nothing left to ask, error (with the reason; Enter retries), Grill finished, writing `plan.md`. Esc during a turn stops the claude process: if the agent had already recorded its Question the screen waits for the answer, otherwise it is idle. Esc in any other state returns to the plan detail; the Grill pauses, the session and any open Question stay. Ctrl+C quits `bfc`, stopping a running turn first and waiting for it to end.
   - **Finishing** (`f`, or `ctrl+f` in the answer line) while Grill Questions are open first lists every open Grill Question of the plan. Enter skips them all with the code of `bfc reply --skip`, then the summary turn runs; Esc returns to the Question without writing anything (ADR 0019).
   - **Session**: the Claude session id is kept in `.git/beforecode/grill/<plan ULID>.session`, a disposable local file like the Index. When it is missing or `--resume` fails, the next turn starts a new session from `bfc prime grill <id>`, which holds every Question and answer, so nothing is lost. The file is removed once `plan.md` was really stored, which the adapter checks in the Plans ref rather than trusting the agent. A resume that fails before the agent did anything starts the new session; once it has run a command, the failure is shown instead, so a Question is never asked twice.
   - **Sync** keeps running during a Grill. Messages from others appear below the Question with a notice. When the open Question is answered elsewhere (the CLI, another clone), it drops out of the round and the next open one follows; when none is left, the answer line closes and Enter continues with the next turn. Leaving the Grill in the middle of a round keeps the stored answers; opening it again shows the round's remaining Questions. Messages are append-only, so sync never conflicts with a Grill.
   - **Finishing**: `f` asks the agent for its summary (`ctrl+f` while an answer is being typed, where letters are text); an open Question stays open and is listed in it. Then `w` writes `plan.md` in one more turn, prompted with `bfc prime plan <id>` and allowed `Bash(bfc edit:*)`, through `bfc edit --stdin`. When `plan.md` is already written, the screen asks the author first; their yes is what allows the agent `--force`. After the save the app returns to the plan detail on `plan.md` and syncs.
5. **Build**: pick a harness, start an agent on a claimed Task in a worktree, live output. The tasks tab's non-interactive run (ADR 0020) is a first step: one agent, Claude Code only, on the current branch, without a live view. Moved to phase 4 by the phase 3 grilling (#99): picking a harness makes sense only with more than one.

Changes made outside the TUI on the same clone (an agent running `bfc ask`, `bfc edit`, `bfc claim` or `bfc handoff`, the CLI in another terminal) show on the open screen within a few seconds, in local mode too: the app reads the tip of the local Plans ref every 2 seconds and reloads the screens only when it moved. The selected plan or Inbox item, the open tab, the scroll position and an answer being typed stay (plan bfc-z3wd).

### Reading plans from the command line

`bfc list` prints one line per plan: Short ID, state, title, author email and last activity, newest activity first. Last activity is the commit time of the newest change to any file of the plan, so an edit of `plan.md` counts. `--state <state>` filters by derived state. Closed and done plans are left out unless asked for with `--state closed`, `--state done` or `--all`, in the `--json` output too (issues #49, #111).

`bfc list --json` is the stable shape for scripts and agents: an array, newest activity first, of

```json
{
  "id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D",
  "short_id": "bfc-5v7x",
  "state": "in-review",
  "title": "Payments via Stripe",
  "labels": ["payments"],
  "author": {"name": "Jana Nováková", "email": "jana@example.com"},
  "last_activity": "2026-11-16T21:30:00Z",
  "approvals": 1,
  "required_approvals": 2,
  "tasks": [{"id": "T-1", "text": "Add the Stripe client.", "state": "claimed", "holder": {"name": "Peter Horváth", "email": "peter@example.com"}, "agent": "claude-code"}, {"id": "T-2", "text": "Wire the flag.", "state": "open"}]
}
```

`approvals` counts the valid Approvals of the open review round, and `required_approvals` is 0 outside a round. `tasks` lists the Tasks of `plan.md` in its order, each with its `state` (`open`, `claimed`, `paused` or `completed`) and, once claimed, its `holder` (the last one while `paused` or `completed`) and the `agent` that claimed it if any; `[]` without Tasks (issue #108). An invalid plan (no valid `created` event) is listed with state `invalid` and a Short ID computed from its ULID; a plan whose `intent.md` cannot be read has the title `(unreadable intent.md)`.

`bfc search <text>` finds the plans whose title, `intent.md` or `plan.md` contain every word of the text, ignoring case and diacritics, best match first. Front matter and HTML comments (the templates' hints) are not searched. Each plan prints two lines: Short ID, state and title, then an indented snippet with the matches in `[brackets]`. Without a match it prints `no plans match "<text>"` to standard error and exits 0.

All of these read from the index (section 4), which brings itself up to date with the plans ref first.

`bfc doctor` checks the setup, one line per check: `ok`, `warn`, `FAIL` or `skip`. The checks are git version, inside a repository, `config.yaml` valid, local plans ref present, fetch refspec, remote reachable and has the plans ref, every object of the plans ref present, local plans ref not behind or diverged, `format-version` supported, index readable, every event file valid, every check file and Handoff file readable (a warning: readers skip such a file), every plan with a valid `created` event, skipped events, duplicate Short IDs, whether `.beforecode/skills/` exists and has every skill built into `bfc` (`grill-intent`, `write-plan`, `plan-check`; a warning when one is missing, because the built-in one stands in), whether `claude.command` is found, whether `.claude/settings.json` runs the `bfc` hook with a `bfc` that is found, whether the `beforecode` skill is this binary's version of it, and whether a `.github/workflows/bfc-plan-check.yml` from before ADR 0015 is left over (a warning to delete it, issue #139). A failure prints the command that fixes it, and the exit code is 1 when any check fails; skipped events and duplicate Short IDs are warnings, because concurrent work produces them by design, and a missing Claude Code is a warning, because `bfc` works without it; so is a Claude Code setup without the hook or with a stale skill, which `bfc setup claude` fixes. `bfc doctor --fix` adds the refspec, fetches missing objects again from the remote, pulls when the plans ref is behind or diverged, adds a missing `format-version` in a new commit, and rebuilds an unreadable index; it never pushes, never migrates (a `format-version` 1 ref fails with `bfc migrate` as the fix, ADR 0013) and never rewrites the ref. Broken event files and invalid plans are only reported. Details in `docs/adr/0006-doctor.md` and `docs/adr/0007-doctor-repairs-the-plans-ref.md`.

`bfc show <id>` prints a header (Short ID and title, ULID, state, author, approvals, last activity, labels), then the open Questions (one line each: ULID, addressees, `ref` if any, the first line of the text), because they block approval, then `intent.md` and, if present, `plan.md` as plain text. After them a **Discussion** section presents the whole discussion as one document (ADR 0002 section 7, issue #88): every Thread in the order of its first Message, each reply indented under the Message it replies to; each Message has a line with its ULID, author (with `(through <harness>)` when `agent` is set) and time, a line with `to`, `ref` and, for a Question, whether it is open, answered or skipped (`Question, skipped by <name>`, ADR 0019), and then its full text. A plan without Messages has no Discussion section. Without an ID it prints the Current plan, and says how to set one (`bfc start`, `bfc use`) when there is none.

`bfc show <id> --json` prints one object for scripts and agents: the fields of `bfc list --json`, then the plan's contents (issue #60):

```json
{
  "id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D",
  "short_id": "bfc-5v7x",
  "state": "in-review",
  "title": "Payments via Stripe",
  "labels": ["payments"],
  "author": {"name": "Jana Nováková", "email": "jana@example.com"},
  "last_activity": "2026-11-16T21:30:00Z",
  "approvals": 1,
  "required_approvals": 2,
  "approvers": ["peter@example.com"],
  "intent": "---\ntitle: Payments via Stripe\n...",
  "plan": "## Context\n...",
  "acceptance_criteria": ["AC-1", "AC-2"],
  "tasks": [{"id": "T-1", "text": "Add the Stripe client behind the `payments.Provider` interface.", "state": "open"}],
  "checks": [{"id": "01JD3M0000000000000000CHK1", "plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", "short_id": "bfc-5v7x", "author": {"name": "github-actions[bot]", "email": "41898282+github-actions[bot]@users.noreply.github.com"}, "at": "2026-11-22T11:00:00Z", "agent": "claude-code", "pr": 42, "head_sha": "9f2c…", "base_sha": "1a7e…", "plan_blob": "3b18e5…", "criteria": [{"id": "AC-1", "status": "met"}, {"id": "AC-2", "status": "not-met"}], "out_of_scope": [], "summary": "…", "stale": false, "acknowledged": null}],
  "findings": [{"pr": 42, "check": "01JD3M0000000000000000CHK1", "criterion": "AC-2", "acknowledged": false}],
  "open_questions": [{"id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4E", "plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", "short_id": "bfc-5v7x", "author": {"name": "Peter Horváth", "email": "peter@example.com"}, "at": "2026-11-16T21:42:00Z", "to": ["jana@example.com"], "ref": "plan.md#AC-2", "body": "Does it retry?"}],
  "messages": [{"id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4E", "plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", "short_id": "bfc-5v7x", "author": {"name": "Peter Horváth", "email": "peter@example.com"}, "at": "2026-11-16T21:42:00Z", "to": ["jana@example.com"], "ref": "plan.md#AC-2", "body": "Does it retry?", "answered": false}],
  "refs": [{"label": "intent.md", "ref": "intent.md"}, {"label": "## Context", "ref": "plan.md#context"}, {"label": "AC-2: It retries.", "ref": "plan.md#AC-2"}],
  "viewer": {"name": "Jana Nováková", "email": "jana@example.com"},
  "created": "2026-11-16T21:30:00Z",
  "actions": [{"name": "submit", "allowed": false, "reason": "…"}, {"name": "approve", "allowed": true}, {"name": "request-changes", "allowed": true}, {"name": "close", "allowed": true}, {"name": "done", "allowed": false, "reason": "…"}, {"name": "comment", "allowed": true}]
}
```

`intent` and `plan` are the documents as stored, front matter included; `plan` is `null` while there is no `plan.md`. `acceptance_criteria` lists the IDs of the well-formed criteria in the order of `plan.md`. `tasks` lists the well-formed Tasks of `## Tasks` in the order of `plan.md`, each with its `id` and its `text`, continuation lines joined by newlines (ADR 0013 section 3, issue #100), and its `state`, `holder` and `agent` as in `bfc list --json` (issue #108). `checks` holds, for each pull request with a Plan check, the newest one by ULID, ordered by pull request number, in the shape of `bfc check record --json` plus `stale` (`true` when it checked another `plan.md` than the current one; it still counts). `findings` lists the Findings of those checks: each `not-met` criterion as `criterion`, each out-of-scope change as `out_of_scope`; `cannot-verify` is not a Finding (ADR 0013 section 6, issue #101). Each check has `acknowledged`: `null`, or its first Acknowledgement as `{"id", "author", "at", "reason"}`; each Finding has `acknowledged` (`true` when its check is acknowledged), so the Findings that wait on the plan author are those with `false` (issue #105). The human form prints a **Checks** section before the Discussion, one line per pull request with its newest check and the stale marker, then its Findings and the criteria it could not verify. `open_questions` are Messages in the shape of `bfc ask --json`. `messages` holds every Message of the plan, oldest first, in the same shape, with `reply_to` when set and `answered` (`true` or `false`) for a Question (issue #88); a skipped Question has `skipped_by`, the author of the skip, and the skip itself `"skipped": true` (ADR 0019). `refs` lists what a Message may point at, as the TUI's ref picker offers it (plan bfc-xvv2): `intent.md`, each heading of `plan.md` as `plan.md#<anchor>` from `core.Headings` with the label `## <heading>`, and each acceptance criterion as `plan.md#AC-<n>` with the label `AC-<n>: <first line>`; every one is accepted by `bfc ask --ref` and `bfc comment --ref`, so a client never computes an anchor itself. `created` is the RFC 3339 time of the plan's `created` Event, `null` for an invalid plan (plan bfc-9gfj). `viewer` is the current git author, so a client can mark "You". `actions` lists, for the viewer and the plan now, `submit`, `approve`, `request-changes`, `close`, `done` and `comment`, each with `allowed` and, when it is `false`, the `reason`: the error of its `core.Check*` rule, for `approve` also of `core.CheckOpenQuestions`, and for `comment` of `core.CheckWritable`. One function (`planActions` in `cmd/bfc/actions.go`) decides them for `bfc show --json` and the keys of the TUI's plan detail, so they cannot drift; inside an agent only `comment` is listed, because the Gates are for people (ADR 0011, plan bfc-e7ma). The lists are `[]` when empty, never `null`.

`bfc inbox [--json]` (issue #106) prints what waits on the git author of the clone, the same lists as the TUI's Inbox and Prime's Waiting on you, all computed by `core.WaitingOn`: the Findings of the newest check of each pull request on plans they wrote that are not acknowledged, the plans in review they may approve now (no open Question), and the open Questions addressed to them. Nothing waits on a plan that is final (`closed`, `done`) or invalid, and a plan whose files cannot be read is left out (`bfc doctor` reports it), so `bfc prime` still prints the rest. Without `--json` it prints each list with a heading and a count, or `Nothing waits on you.`; with `--json`:

```json
{
  "identity": {"name": "Jana Nováková", "email": "jana@example.com"},
  "findings": [{"plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", "short_id": "bfc-5v7x", "title": "Payments via Stripe", "pr": 42, "check": "01JD3M0000000000000000CHK1", "criterion": "AC-2"}],
  "reviews": [{"plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4F", "short_id": "bfc-k2m9", "title": "Rate-limit the public API"}],
  "questions": [{"plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D", "short_id": "bfc-5v7x", "title": "Payments via Stripe", "id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4E", "author": {"name": "Peter Horváth", "email": "peter@example.com"}, "at": "2026-11-16T21:42:00Z", "to": ["jana@example.com"], "ref": "plan.md#AC-2", "body": "Does it retry?"}]
}
```

A Finding has `criterion` (the acceptance criterion that is not met) or `out_of_scope` (the change). The lists are `[]` when empty, never `null`.

### Editing plans

`bfc edit <id>` opens `plan.md` (from the template when missing), `--intent` opens `intent.md`. The file is edited in a temporary file outside the repository, in the editor git itself would use (`git var GIT_EDITOR`: `GIT_EDITOR`, `core.editor`, `VISUAL`, `EDITOR`, then `vi`), started through a POSIX shell like git does so that `code --wait` and quoted paths work; on Windows that shell is the `sh.exe` of Git for Windows. An unchanged file makes no commit; an emptied one, or an `intent.md` without a title, is refused and the text kept. If the document changed in the plans ref while the editor was open, nothing is committed and the user's text stays in the temporary file, whose path is printed. `bfc edit <id> --stdin [--intent]` (issue #65) reads the document from stdin instead, for agents, with the same rules; no file is kept, because the caller still has its text. It replaces a `plan.md` only while that is missing or still the template (compared without line endings and surrounding blank space); a written `plan.md` needs `--force`, which applies only to `plan.md`. `--stdin --check` prints the problems of the document and commits nothing, so an agent stores `plan.md` once, after its warnings are fixed, and needs `--force` only to replace a `plan.md` that someone already wrote.

Editing `plan.md` writes no event. Approvals name the `plan_blob` they approve (ADR 0002 section 4), so after an edit they are stale and an approved plan is `in-review` again; `bfc edit` says so. Problems in `plan.md` (ADR 0002 section 6) are printed as warnings; `bfc submit` treats the same checks as errors. `bfc submit` fixes the Approval policy from `config.yaml` in the `submitted` event; `bfc request-changes -m` stores the reason as a Message. `bfc withdraw` lets the plan author end the review round; its Approvals no longer count. `bfc close` closes a plan for good: anyone may close a plan in any lifecycle state, `-m` stores an optional reason as a Message, and every other command then refuses the plan. An invalid plan cannot be closed: without a valid `created` event it would stay invalid, so `bfc doctor` reports it instead.

### Agents and the Current plan

Agents use the same `bfc` commands as people, with `--json` where they read (ADR 0008). The flow in phase 2:

1. `bfc start <id>` creates or switches to the branch `<Short ID>-<slug>`, for example `bfc-a1b2-payments-via-stripe`; the Short ID in the branch name makes the plan the **Current plan** (ADR 0009). The slug is the title in lower-case ASCII letters and digits, diacritics removed, words joined by `-`, at most 48 characters. Everyone who works on a plan works on one branch: `bfc start` first fetches the branches of the sync remote, then takes the local branch that carries the Short ID (such as `feat/bfc-a1b2`), else the plan's branch of the remote, which it checks out tracking it, else it creates a new one and says how to push it. It says when the local branch is behind its upstream. It never pushes; without the network it warns and uses what the clone knows. Several matching branches are listed and none is chosen. Inside an agent, `bfc start` refuses to switch a working tree with staged, modified, deleted or untracked files (ignored files do not count), names the plan and says to commit or stash them or ask the person; on the plan's own branch it succeeds as for a person (ADR 0025). `bfc use <id>` sets the Current plan without a branch, in `beforecode/current` of the worktree's own git directory (`.git/beforecode/current` in a plain clone); `bfc use --clear` removes it. The first Short ID in the branch name counts and is resolved like any plan ID, so a longer prefix settles an ambiguous one.
2. The user does not run the CLI; the agent does, and people use the TUI, where the Gates are. Claude Code gets its instructions from **Prime**: the `beforecode` skill, which Claude Code loads whenever the user talks about plans, intents, grilling, what to work on or what waits on them, only tells it to run `bfc prime` and follow it. There is no `SessionStart` hook, so unrelated sessions do not get the plan in their context (ADR 0008).

   `bfc prime [id]` prints Markdown for the agent, at most 8 kB (issue #60): the instructions (the commands an agent may use, that the user works in the TUI, that Gates and `acknowledge` are for people and taken in the TUI, `acknowledge` with `K` on the Finding in the Inbox or on the check on the plan's `checks` tab, that edits need an approved plan, how to record a deviation with `bfc ask --ref plan.md#AC-n`); **Waiting on you** for the git author of the clone (plans in review they may approve now, with "open `bfc` and press `a`", and open Questions addressed to them; from phase 3 also unacknowledged Findings on their plans, the same rule as the Inbox, with what the user does about them: fix the code, update the plan, or acknowledge in `bfc` with `K`); then the Current plan or the given one, with its state, Approvals, open Questions, its open Questions to the AI under "Questions to the AI", each with its ULID, its first line and `bfc prime thread <ULID>` (ADR 0022), and `plan.md` (or `intent.md` while there is none) in a fenced block. Each list stops after ten items with a note on where to see the rest, and a `plan.md` that does not fit is cut at a line with a note to run `bfc show <id>`. A plan with an open Question is not listed for review, because it cannot be approved. Without a plan it lists the approved plans and says how to start one. `bfc prime` reads only the local plans ref and always exits 0: a missing plans ref, an unknown ID or a branch that names a missing plan is printed as a note. `bfc prime <topic> [id]` prints the instructions for one task; with two arguments an unknown topic is an error that lists the known ones. `bfc prime grill [id]` (issue #64) prints the `grill-intent` skill (the repository's copy in `.beforecode/skills/`, else the one built into `bfc`, without its front matter), then the plan with its author and the two commands that record a Grill round (`bfc ask` with `--option` and `--recommend`, and `bfc reply --verbatim`), its `intent.md`, and the Grill so far grouped by round (`#### Round <r> of 3`), each Question with its options, the recommended one marked, and its replies, marked open, answered or "skipped by the author; do not ask it again" (a skip reads `Skip <ULID> by`), then which round is next or that the limit of 3 is reached, then the other Questions, so a Grill can continue in a new session. Without an ID it uses the Current plan; like `bfc prime` it never fails over plans. `bfc prime plan [id]` (issue #65) prints the `write-plan` skill the same way, then the plan with the command that stores `plan.md` (`bfc edit <id> --stdin`), the `plan.md` template (the repository's copy wins), `intent.md`, the Grill's Questions and answers, the skipped Grill Questions under "Not decided in the Grill" (ADR 0019), and `plan.md` itself when it is already written. `bfc prime check [id]` (issue #102) prints the `plan-check` skill the same way, then the plan with its state, its acceptance criteria with their text, its `## Out of scope` (without HTML comments), the whole `plan.md` (cut at a line with a note when the output would pass 8 kB; when even the text before it does not fit, that text is cut and `plan.md` left out) and, last, the exact result JSON for `bfc check record` with every criterion of the plan; it is the prompt of the plan check (ADR 0014). `bfc prime implement [id] [T-n]` (bfc-nxpr) prints the `implement-task` skill the same way: numbered steps with "Done when" from the Current plan through `bfc pull`, `bfc claim`, reading, tests first, implementing, the repository's checks from `CLAUDE.md` / `CONTRIBUTING.md`, commit and push of the code branch, `bfc handoff` and `bfc push` to stopping after one Task; a Handoff note that starts with a one-line summary followed by `## Changed`, `## Acceptance criteria`, `## Tests`, `## Left` and `## Questions` (a convention, `bfc handoff` does not enforce it); a Handoff without `--done` and `bfc ask` to the author when a check fails or a decision is missing; and, after the last Task, a pull request offered to the user, created with `gh pr create` only on their yes and with a `Plan: <Short ID>` line, or opened without asking again when the request already asked for it, as a non-interactive run's prompt does (after `gh pr view` finds none) (ADR 0021). Then it prints the plan with its state, the Task to work on (the one named, else the one the git author holds, else the one `bfc claim` without a Task would take, saying which rule chose it) with its text, state and holder, the commands for it, every acceptance criterion with its text, `plan.md` and, last, every Handoff of that Task in full, oldest first. `bfc prime implement T-n` names a Task of the Current plan. Instead of a Task it prints a note when the plan is not `approved` or `in-progress`, names an unknown Task (listing the Tasks), has no Tasks or has all of them completed. Only `plan.md` is cut to stay within 8 kB. It claims nothing; the agent runs `bfc claim` itself. `bfc prime thread <message-ULID>` (#116, ADR 0022) prints the `answer-thread` skill (read the Thread, gather the facts from the plan and, with `Read`/`Grep`/`Glob`, the code, reply once with `bfc reply <ULID>`, say in the reply what is missing instead of guessing, change nothing else), then the plan's Short ID, title, state and author, the text the Question's `ref` points to (its own ref, else that of the Thread's first Message: the criterion, the heading's section, `intent.md`, the check, or the whole `plan.md` for `plan.md` and no ref), every Message of the Thread oldest first with its author (and harness), what it replies to and whether it is an open or answered Question, and the command `bfc reply <ULID> -m "<answer>"`. Within 8 kB each Message is cut at 1200 bytes, the Thread at 4 kB (the oldest replies between its first Message and the Question go first), then the ref's text. A ULID that is not an open Question to `ai` (another Message, an answered Question, no Message, not a ULID) prints the skill and a note and exits 0.
3. The `PreToolUse` hook (`bfc hook pre-tool-use`) blocks `Edit`, `Write`, `MultiEdit` and `NotebookEdit` unless the Current plan is `approved` or `in-progress` (from phase 3, whoever holds a Claim), and its block message tells the agent to run `bfc prime`. Files under `.beforecode/` and `.claude/` and files outside the repository are exempt; Bash is not blocked. `claude.enforce: false` turns it off. It remembers an approved Current plan in `.git/beforecode/hook-approved`, so an edit while nothing changed costs one git start (ADR 0011).
4. The **Gates** (`submit`, `approve`, `request-changes`, `withdraw`, `close`, and from phase 3 `done`, plus `acknowledge`) refuse to run inside an agent, detected through `CLAUDECODE`, and `bfc setup claude` denies them in `.claude/settings.json`. This guards against mistakes, not against an agent that unsets the variable (ADR 0011).
5. A person starts the implementation of a plan from the tasks tab of the TUI: the **Implementation prompt** names the plan, tells the agent to run `bfc start <id>` when `bfc prime` does not name it as the Current plan (to stop and tell the person when `bfc start` refuses uncommitted changes, and to push a branch it created at once with `git push -u`), and to follow `bfc prime implement <id>` through every open or Paused Task, one at a time, stopping at a Paused one and leaving the Gates to people. It is pasted into Claude Code (`p`) or run with `claude -p` in the background (`i`). Both prompts open one pull request with `gh pr create` and a `Plan: <Short ID>` line when every Task is done, after `gh pr view` finds none, never after a Paused Task; the run's prompt also ends with a line that is the pull request's URL (ADR 0020, ADR 0021, ADR 0024, ADR 0025).
6. `bfc setup claude` writes the `PreToolUse` hook and the permissions into `.claude/settings.json` and the `beforecode` skill into `.claude/skills/beforecode/SKILL.md`, which are committed through a pull request (ADR 0010). The skill's text ships in the binary (`internal/agent/claude/SKILL.md`) and is rewritten on every run, so it matches the installed `bfc` (issue #63). The settings are merged: other keys, hooks and permissions keep their place, a `PreToolUse` entry that already runs `bfc hook pre-tool-use` (also through a path to `bfc`) is the hook, and gets the full matcher when it leaves out an edit tool, and invalid JSON is refused before anything is written. There are no slash commands.

**The Grill is stored as Messages** (ADR 0002 section 7), with no format change; Grill rounds are derived from the order of its Questions and answers, and a Grill Question may carry `options` and `recommended` (ADR 0017). A Question by the AI has `agent` set and `to` the plan author. The human's answer, which the agent records word for word, has no `agent` and is a direct reply from the plan author, so it answers the Question. `bfc ask` and `bfc reply` write them.

`bfc ask <id> --to <email|ai>... [--ref <ref>] [--option <text>... [--recommend <text>]] -m <text>` writes a Question; `bfc reply <message-ULID> [--to <email|ai>...] -m <text>` writes a reply in the plan that holds that Message, found by its ULID alone; with `--to`, checked like `bfc ask --to`, the reply is also a Question in the same Thread, open until one of its addressees answers it (ADR 0022). Without `-m` the text is read from stdin; a terminal on stdin is refused rather than waited on. Both print the ULID of the new Message, one new file in one commit (issue #58). `--ref` must have one of the forms of ADR 0002 section 7; whether the heading or criterion exists is not checked, so a stale ref is kept. `--to` takes bare email addresses (no display name) and the word `ai` in any case, repeated or separated by commas; anything else is refused, because no reply could ever answer it. Inside an agent (`CLAUDECODE` set) the Message gets `agent: claude-code`; `bfc reply --verbatim` leaves it out for an answer the agent records word for word for the person running it. `--option` gives a likely answer, repeated for 2 to 5 options, never split on commas; each is trimmed and must be non-empty, one line and unique. `--recommend` names one of them. Without `--to`, with a wrong count, or with a recommendation that is no option, `bfc ask` writes nothing (ADR 0017). A closed plan takes no new Messages. `bfc approve` refuses while the plan has an open Question and lists them. `bfc approve <id> [-m <note>] [--json]` stores a non-empty note as a Message of the plan in the same commit, named by the `message` of the `approved` Event, as `bfc close -m` stores its reason; without `-m` it writes only the Event. With `--json` it prints the plan afterwards: the fields of `bfc list --json` (`short_id`, `state`, `approvals`, `required_approvals`, …) and `approvers` (plan bfc-e7ma). `bfc reply --skip <question-ULID> [-m <reason>]` skips an open Grill Question addressed to the current user: a reply with `skipped: true` and no `agent`, its body the reason or "Skipped in the Grill." It refuses inside an agent, `--verbatim`, a Question that is not a Grill Question, an answered one and anyone it is not addressed to, and then writes nothing (ADR 0019). `bfc comment <id> [--ref <ref>] [-m <text>] [--json]` writes a Message that addresses nobody, on the whole plan or on the part `--ref` names, checked like `bfc ask --ref`: it is never open, never blocks `bfc approve`, and `bfc reply` answers it in its Thread; a closed or done plan takes none (plan bfc-xvv2, #174). Messages are read straight from the plans ref, not from the index. With `--json` `bfc ask`, `bfc reply` and `bfc comment` print the Message:

```json
{
  "id": "01JD3K8Q2W5V7X9Y0Z1A2B3C4E",
  "plan": "01JD3K8Q2W5V7X9Y0Z1A2B3C4D",
  "short_id": "bfc-5v7x",
  "author": {"name": "Peter Horváth", "email": "peter@example.com"},
  "at": "2026-11-16T21:42:00Z",
  "agent": "claude-code",
  "to": ["jana@example.com"],
  "reply_to": "01JD3K8Q2W5V7X9Y0Z1A2B3C4C",
  "ref": "plan.md#AC-2",
  "options": [],
  "recommended": null,
  "body": "Does \"exactly one\" also apply when the customer retries the payment?"
}
```

`agent`, `to`, `reply_to` and `ref` are left out when empty, and `skipped` unless it is `true`. `options` is always a list, `[]` when the Message has none, and `recommended` the recommended option or `null`; the same holds in `bfc show --json` and `bfc wait --json`. The human form of `bfc show` lists the options under the Question in the Discussion, the recommended one marked `(recommended)`.

**Tasks, Claims and Handoffs** (phase 3, ADR 0013). `bfc ready [id] [--json]` lists the open, then the Paused Tasks of `approved` and `in-progress` plans in plan order. `bfc claim [id] [T-n] [--json]` takes the given Task, or the first free one of the Current plan: it pulls, writes a `claimed` Event, pushes and derives again, and says who holds the Task when another Claim won (the earlier ULID wins). `bfc handoff [id] T-n -m <note> [--done]` is how the holder stops: it writes the Handoff and `completed` (with `--done`) or `released` (the Task is Paused) in one commit. Agents may claim and hand off; Prime shows the Current plan's Tasks with state, holder and the latest Handoff. `bfc done <id> [-m <note>] [--yes]` marks an `in-progress` plan done (issue #111): a Gate, so it refuses inside an agent and `bfc setup claude` denies it; the note is a Message. It warns, without refusing, about Tasks that are not `completed` and about pull requests whose newest check has Findings nobody acknowledged, and on a terminal it asks before writing (`--yes` does not). Under `check.required` it refuses a plan whose pull requests have no passing plan check, and `--skip-check "<reason>"` marks it done anyway (ADR 0023, see Plan check). The `done` Event records the `plan_blob` of the `plan.md` it finished, counts only when the plan was `in-progress` with that version approved, and never from an agent, so a `plan.md` changed in another clone before the `done` arrived does not undo it; `done` is final like `closed`, so every command that writes refuses the plan, `bfc close` included.

`bfc ready [id] [--json]` and `bfc claim [<plan-id>] [T-n] [--json]` (issue #108): `ready` lists the Tasks nobody holds of the `approved` and `in-progress` plans, newest plan activity first and each plan's Tasks in the order of its `plan.md`, one line each (`<Short ID>  <T-n>  <first line>  (<title>)`), or as JSON `[{"plan", "short_id", "title", "task", "text"}]`, `[]` when there is none. `claim` takes the given Task, or the first open one; without a plan ID, of the Current plan. It refuses unless the plan is `approved` or `in-progress`, the Task is in the current `plan.md` and nobody holds it. Outside Local mode it pulls first and pushes after writing the `claimed` Event, then derives the plan again: when an earlier Claim on the Task won, it says who holds the Task and exits 1, and the later Claim stays in the ref as a skipped Event that `bfc doctor` lists. It prints `claimed  T-n of <Short ID>: <first line>`, or with `--json` `{"plan", "short_id", "task", "text", "holder", "agent", "event", "state"}`, where `event` is the ULID of the Claim and `state` the plan's state after it.

`bfc handoff [<plan-id>] T-n [-m <note>] [--done] [--json]` (issue #109) is how the holder of a Task stops: it writes `handoff/<ULID>.md` and, in the same commit, `completed` (with `--done`) or `released` (the Task is Paused), whose `handoff` field names the Handoff. The note comes from `-m` or stdin. Only the holder may hand off (others are told who holds the Task); agents may. A Task is `open`, `claimed`, `paused` or `completed`; `bfc claim` takes a Paused Task again (without a Task it takes the first open one, then the first Paused one) but never a completed one. `bfc ready` lists each plan's Paused Tasks after its open ones, with the first line of the latest Handoff (`state`, `handoff` and `note` in `--json`). `bfc show` prints a **Tasks** section with each Task's state, holder and the first line of its latest Handoff (issue #112), and its Handoffs under it, and a Handoff without its Event as a note that changes nothing; `--json` has `handoffs`: `[{"id", "plan", "short_id", "task", "author", "at", "agent", "done", "note", "event"}]`, where `event` is the ULID of its `released` or `completed` Event, `""` without one. `bfc prime` lists the Current plan's Tasks with state and holder, and the latest Handoff of a claimed or Paused Task in full, and tells the agent to hand off and push before it stops. `bfc doctor` warns about a Handoff file it cannot read.

**Waiting for an answer** (phase 3). `bfc ask … --wait [--timeout 9m]` writes the Question, pushes it, and pulls every `sync.interval` seconds until it is answered, then prints the answer. On timeout it exits 2 with the Question's ULID; `bfc wait <ULID>` keeps waiting. The default stays under Claude Code's ten-minute Bash limit, and Prime tells the agent to call Bash with `timeout: 600000`. With `--json` it prints the answering Message in the shape of `bfc ask --json`; any other error exits 1. An answer is the first direct reply by an addressee (by an agent for `ai`), the rule of open Questions. `bfc wait` on an answered Question returns at once. A skip (ADR 0019) is printed as `Skipped <ULID> by <email>: not decided; …` with the reason, never as an answer; with `--json` it has `"skipped": true`. In Local mode it reads only the local ref, so an answer written in the same clone (the TUI) ends the wait. `bfc setup claude` allows agents to run `bfc wait` (issue #114).

**AI in Threads** (phase 3, #116, ADR 0022). Nothing runs in the background: a Message `to: ai` is answered by a headless turn the TUI starts when the Question is sent from the Discussion (or on `A`), or by an agent in the terminal, because `bfc prime` lists the plan's open Questions to the AI. Both follow `bfc prime thread <ULID>` and answer with `bfc reply <ULID>`, which marks the reply with `agent`, so it answers the Question. When the AI cannot answer, it says in its reply what it needs; the person replies, which with `bfc reply --to ai` or Enter on the AI's Message in the Discussion asks it again. The AI writes nothing else. `bfc answer <question-ULID> [--json]` starts the same turn from any client (plan bfc-xvv2, #174): the TUI's thread turn and `bfc answer` start Claude Code through one function (`startThreadTurn`), with `threadPrompt` and `threadTools`. It first refuses a ULID that is no Message, a Message that is no Question, a Question not addressed to `ai` and an answered one, then runs the turn to its end, streaming the agent's text and tool calls to stderr, and prints the reply the agent wrote: its ULID, or with `--json` the Message in the shape of `bfc ask --json`. A turn that fails, ends without a reply, or cannot start because the `claude` command is missing exits non-zero with the reason. It is not listed in `bfc prime`: an agent answers Questions itself; a person or a client such as the Desktop app starts `bfc answer`.

**Skills ship in the binary** like the templates. `bfc init` writes them to `.beforecode/skills/`, and a Skill file in the repository wins over the built-in one.

### Plan check

Details and the rejected alternatives in `docs/adr/0015-plan-check-locally-on-request.md`, which replaced the GitHub Actions workflow of ADR 0014; the workflow, its template and `bfc setup github` were removed in #139.

1. A developer asks Claude Code to check a pull request against its plan, in their own words. The `beforecode` skill and `bfc prime` point the agent to `bfc prime check`, which without an ID prints the `plan-check` Skill and asks for the plan rather than taking the Current plan: a pull request is checked against its own plan (issue #138).
2. The agent reads the pull request with `gh pr view` (head branch and commit, base branch and commit, description), fetches its commits with `git fetch origin <base> pull/<n>/head`, runs `bfc pull` (`bfc bootstrap` in a clone without plans), and finds the plan with `bfc check find --branch <head ref> --body-file -` (the description on stdin): the Short ID in the branch name (ADR 0009), else a `Plan: bfc-a1b2` line in the description (issue #103). It prints the Short ID, or with `--json` `{"found": false}` or the plan's `id`, `short_id`, `title` and `state`; a Short ID that names no plan is an error. Without a plan the agent tells the user and stops. It never comments on or labels the pull request.
3. `bfc prime check <id>` prints the Skill and the plan: its acceptance criteria, its `## Out of scope` and `plan.md`, then the result JSON and the `bfc check record` command to pipe it into. The agent judges the diff `<base>...<head>`: each acceptance criterion met, not met, or cannot verify, plus the out-of-scope changes, and a Markdown summary.
4. `bfc check record <id> --pr <n> --head <sha> --base <sha> [--json]` reads the result on stdin, as the JSON object itself or as a reply whose last `json` fence holds it (`{"criteria": {"AC-1": "met", …}, "out_of_scope": ["…"], "summary": "<markdown>"}`), refuses it with every problem when it leaves out an acceptance criterion of the current `plan.md`, names one that is not there, or uses a status other than `met`, `not-met` and `cannot-verify`, and otherwise writes `checks/<ulid>.md` with the `plan_blob` of the current `plan.md` in one commit (ADR 0013). Its author is the git author of the clone, with `agent` set. It prints the ULID, or with `--json` the stored check (the shape of `checks` in `bfc show --json`, without `stale`). A closed plan takes no checks. The agent passes it in a here-document, runs `bfc push` and reports the summary and the ULID to the user. `bfc setup claude` allows agents `bfc check` and `bfc pull`. A repository set up before ADR 0015 keeps the old `plan-check` Skill in `.beforecode/skills/`, which wins over the built-in one; `bfc doctor` warns when that copy never runs `bfc check record`, and deleting it brings back the built-in one.
5. After the next sync the plan author sees the Finding in the Inbox. They fix the code (and ask for a new check), update the plan, or acknowledge the difference: in the TUI with `K` on the Finding in the Inbox or on the check on the plan's `checks` tab, where only the plan author may (plan bfc-1jnh), or with `bfc acknowledge <check-ULID> [-m <reason>]` (the reason from stdin without `-m`), which any person may run. Both write the same Acknowledgement with the same code: a Message with `ref: checks/<ULID>` in the plan that holds the check, found by the ULID alone, which stays in the Discussion. Its Findings no longer wait on anyone; a newer check of the same pull request needs its own Acknowledgement. Like the Gates, both refuse inside an agent, and `bfc setup claude` denies `bfc acknowledge` (issue #105). `bfc ask --ref checks/<ULID>` asks about a check.
6. The check warns; it does not block the pull request.
7. **Required and automatic check** (ADR 0023, plan bfc-6ds2). The optional `check` section of `.beforecode/config.yaml` (version 5) has `required` (default `false`) and `run` (`manual`, the default, or `auto`). With either set, `bfc` reads the plan's pull requests through `gh`, started like `git` and only reading: `gh auth status`, `gh pr list --state all --search <Short ID>` and `--head <branch>` for each local or sync-remote branch with the Short ID, kept by the rule of `bfc check find`; open and merged pull requests count, one closed without merging does not (`BFC_GH` names another `gh`). Under `required: true`, `bfc done` refuses unless each counted pull request has a newest check of the current `plan.md` and of its current head, with no Findings and no `cannot-verify` criteria that nobody acknowledged (`core.CheckRequirement`; one `bfc acknowledge` of the check covers both). A plan without such pull requests is not held back, and `gh` missing or logged out is a refusal. `bfc done --skip-check "<reason>"` (not with `-m`) marks the plan done without `gh`: the `done` Event gets `skip_check: true`, the reason is its Message, and `bfc show` prints "done without a plan check: <reason>" (`skipped_check` in `--json`). Under `run: auto`, `bfc done` on a terminal without `--yes` asks for each pull request without a valid check whether to run its check now, and evaluates the rule again afterwards; the TUI checks after a run and on `v`. A check turn is a new headless Claude Code session prompted with "Check pull request #<n> against plan <id>: run `bfc prime check <id>` and follow it", allowed `Bash(gh pr view:*)`, `Bash(git fetch|diff|log|show|cat-file:*)`, `Bash(bfc prime|pull|bootstrap|check|push:*)`, `Read`, `Grep` and `Glob` in the default permission mode, with its output in `.git/beforecode/check/<plan ULID>-<ULID>.log`. `bfc doctor` warns when the check is required or automatic and `gh` is missing or logged out.
8. **Merged pull requests finish their plans** (ADR 0026, plan bfc-1qqj). `bfc` shows which counted pull requests of an `in-progress` plan are merged: the plan list reads them with one repository-wide `gh pr list --state all --limit 100` per refresh, only when a plan is `in-progress`, matched by the rule of `bfc check find` and kept two minutes per tip of the Plans ref; the detail and `bfc show` use the per-plan lookup above. `bfc show` prints `Merged:     #12` (`merged_prs` and `counted_prs` in `--json`). A `done` taken for merged pull requests has `merged_prs: [12, 14]`, which the index keeps, and `bfc show` prints `Done:       finished because pull requests #12, #14 were merged`. The optional `done` section of `.beforecode/config.yaml` (version 6) has `on_merge`: `offer` (the default) lets a person confirm `done` with `d` in the detail; `auto` makes `bfc sync` and the TUI's background sync, after a successful sync, mark done every `in-progress` plan whose counted pull requests are all merged and that passes a required check, authored by the clone's git author, then push; `bfc sync` prints `<id> done: pull requests #12 merged` or `<id>: pull requests merged, not done: <problem>`. Inside an agent, and without `gh` or with it logged out, nothing is offered or taken; `bfc doctor` warns about `gh` under `on_merge: auto`.

### Installing bfc

Plan bfc-7eck. `install.sh` (Linux, macOS; POSIX `sh`) and `install.ps1` (Windows PowerShell 5.1 and PowerShell 7) at the repository root install a release with one command, `curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh` or `irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex`. They follow the steps of `bfc update`: the OS and architecture (amd64, arm64), the tag from `BFC_VERSION` or the `/releases/latest` redirect (never a pre-release, no GitHub API), `checksums.txt` and the archive into a temporary directory, the SHA-256 check before anything is installed, then only `bfc` or `bfc.exe` into a user directory without sudo or admin rights: `~/.local/bin` or `%LOCALAPPDATA%\Programs\bfc`, or `BFC_INSTALL_DIR`. A `bfc` installed this way updates itself with `bfc update`. `install.sh` never edits a shell profile; it prints the `export PATH=...` line when the directory is not on `PATH` (`--version` and `--dir` work when it runs as a file). `install.ps1` adds the directory to the user `Path` in `HKCU\Environment`, keeping the value's kind, unless `BFC_SKIP_PATH=1`. `BFC_BASE_URL` points both at another server; the tests in `internal/install` use it with a fake release on `httptest`, and `shellcheck` checks `install.sh` in CI. The run against the real release is a manual step in `docs/release-checklist.md`.

### Updating bfc

Details in `docs/adr/0018-self-update.md`. `bfc --version` prints the same line as `bfc version` (`bfc v0.2.0`, `bfc dev` for a local build), and `bfc version --json` prints `{"version":"v0.2.0"}`.

`bfc update [<version>] [--check] [--json]` (`cmd/bfc/update.go`, `internal/update`) installs the latest release of admSla99/BeforeCode, or the named one, in place of the running binary:

1. A `dev` build (from source or `go install`; GoReleaser is the only build that sets the version) is not replaced: `bfc update` prints `go install github.com/admSla99/BeforeCode/cmd/bfc@latest` and fails, and `--check` exits 2.
2. Installing refuses inside an agent, like a Gate, before any request; `--check` works for agents and scripts.
3. The target is `<version>` (with or without `v`; also an older release or a pre-release), else the tag that `<base>/releases/latest` redirects to (`/releases/tag/<tag>`), never a pre-release. `<base>` is `https://github.com/admSla99/BeforeCode`, or the variable `BFC_RELEASES_URL`. No GitHub API.
4. `--check` prints the installed and the latest version (`--json`: `{"current", "latest", "newer"}`) and exits 0 when this binary is the latest, 1 when a newer release exists, 2 when the lookup fails.
5. Installing does nothing when the target is the running version (`bfc v0.2.0 is already installed`). Otherwise it downloads `checksums.txt` and `bfc_<version>_<os>_<arch>.tar.gz` (`.zip` on Windows) from `<base>/releases/download/<tag>/`, checks the archive's SHA-256, extracts `bfc` or `bfc.exe` and replaces the binary: it moves it aside to `<binary>.old` and renames the new one into its place in the same directory, with the old file mode, and puts the old one back when a step fails. It prints `updated bfc v0.1.0 -> v0.2.0`, and says when the target is older (roll back). `--json` prints `{"current", "latest", "newer", "installed"}`. A failed download or a checksum mismatch leaves the binary unchanged.
6. The Desktop app (ADR 0027, plan bfc-bmqj). When `bfc-desktop` (`bfc-desktop.exe`, `bfc-desktop.app`) is next to the binary, or with `--desktop`, it also downloads `checksums-desktop.txt` and `bfc-desktop_<version>_<os>_<arch>` (windows/amd64 and darwin/arm64 `.zip`, linux/amd64 `.tar.gz`), checks both archives before replacing anything, replaces `bfc`, then the app (moved aside to `.old` like the binary, the `.app` directory too), and puts `bfc` back when the app cannot be replaced. It prints `updated bfc-desktop vA -> vB` (restart the app) or `installed bfc-desktop vB at <path>`, then removes the quarantine attribute on macOS and names missing GTK 4 or WebKitGTK 6.0 on Linux. `--desktop` installs the app also when `bfc` is current, and fails before any request on a platform without a Desktop download, naming the supported ones. `--check` and `--json` add `desktop` (`installed`, `version`, the version of the `bfc` beside it).

No other command looks for a release, the TUI and `bfc doctor` neither. `bfc doctor` reports a plans ref with a newer `format-version` without the network and names `bfc update` as the fix. Its check "Desktop app's bfc" compares the version of each `bfc` the Desktop app recorded in `bfc/desktop.json` of the user config directory with its own and names the update command when they differ (ADR 0027).

## 4. Storage: Git is the database

The source of truth is plain text files in Git. SQLite is only a local index for search and the Inbox; it can be deleted and rebuilt from Git at any time.

The index is `.git/beforecode/index.db`. It records the plans ref commit it was built from; when the ref has moved it reads again only the plans whose directory changed. A missing, corrupt or outdated database is rebuilt without a message. Details in `docs/adr/0005-index-cache.md`.

### Layout

```
# On normal branches (changed through pull requests)
.beforecode/
  config.yaml                 # approval policy, sync (ADR 0003); claude.command, claude.enforce in version 3; self-approval in version 4 (ADR 0003, 0016)
  skills/                     # defaults embedded in bfc; the repository's copy wins
    grill-intent/SKILL.md       # phase 2
    grill-architecture/SKILL.md
    plan-review/SKILL.md
    plan-check/SKILL.md         # phase 3
  templates/
    intent.md
    plan.md
.claude/                      # written by bfc setup claude (ADR 0010)
  settings.json               # PreToolUse hook, permissions
  skills/beforecode/SKILL.md  # points the agent to bfc prime

# In the hidden ref refs/beforecode/plans (managed only by bfc)
format-version                  # 2 from phase 3 (ADR 0013); bfc migrate upgrades 1
plans/
  01JD3K8Q2W5V7X9Y0Z1A2B3C4D/   # plan ULID; short ID for people: bfc-5v7x
    intent.md
    plan.md
    events/01JD3M….yaml         # created, submitted, withdrawn, approved, changes-requested, closed; v2: claimed, released, completed, done
    messages/01JD3N….md         # one message per file; questions, answers and threads
    handoff/01JD3Q….md          # v2: the holder's note when a Task is released or completed
    checks/01JD3R….md           # v2: plan check result (bfc check record)
```

### Why this shape

- **No merge conflicts in discussion.** Every message, question and event is a new file named by ULID. Two people writing at once produce two new files and Git merges them.
- **State is derived, not stored.** Plan state is computed from `events/` (append-only), so concurrent edits cannot corrupt it and the approval history is auditable.
- **A new Event sorts last.** Its ULID comes after the plan's newest Event even when the writer's clock runs behind, and a command whose own Event does not count fails with `run bfc doctor` instead of reporting success (ADR 0023).
- **Conflicts can only happen in `intent.md` and `plan.md`.** Those are resolved with a normal three-way merge, shown in the TUI as a diff.
- **Agents need no integration.** `bfc prime`, `bfc show --json` and `bfc export` hand a plan to any harness that can run a shell command.

### How the hidden ref works

See `docs/adr/0001-plans-in-a-hidden-git-ref.md` for what was verified and the consequences.

- **Write** without touching the working tree: `git hash-object -w`, a temporary index via `GIT_INDEX_FILE`, `git write-tree`, `git commit-tree`, `git update-ref refs/beforecode/plans <new> <old>` (the old value makes a concurrent local writer fail instead of losing a commit).
- **Minimum git: 2.38**, because of `git merge-tree --write-tree`; every other plumbing command is much older. `store.Open` refuses an older git with an error that names the minimum. Sources in `docs/research/minimum-git-version.md`.
- **Share**: `git push origin refs/beforecode/plans`. Fetch with the refspec `+refs/beforecode/*:refs/beforecode-remote/*`, which `bfc init` and `bfc bootstrap` write to `.git/config`.
- **Concurrent writes**: a rejected push (GitHub reports `fetch first`) triggers fetch, an in-memory merge with `git merge-tree --write-tree`, a merge commit, and a retry, at most 5 attempts. Never force-push. A real conflict in `intent.md` or `plan.md` commits nothing and lists both versions; `bfc pull --keep local|remote` resolves it file by file. Details in `docs/adr/0004-sync-merge-and-retry.md`.
- **Sync cadence**: every change is a commit to the ref. While the TUI is open it syncs in the background every `sync.interval` seconds (default 15) and after every local change; one sync runs at a time, and offline or conflict never block local work. The status is synced, syncing, offline (with git's message) or conflict (with the `bfc pull --keep` hint). The state model was settled with a prototype; see issue #17. `bfc push`, `bfc pull` and `bfc sync` (pull, then push; under `done.on_merge: auto` it then takes the automatic `done` of ADR 0026) exist for scripts and agents. All of them use `sync.remote` from the config, or `origin` without a config file.

### What we take from Beads

| Beads pattern | BeforeCode |
| --- | --- |
| Data in a ref, only small config on branches | Plans in `refs/beforecode/plans`; `config.yaml`, `skills/`, `templates/` and the harness files of `bfc setup` on branches so rule changes go through pull requests |
| `bd bootstrap` finds the ref after a clone and fetches the data | `bfc bootstrap` does the same and sets the refspec; it refuses a `format-version` newer than the binary, and in a clone already set up it pulls. `bfc init` creates the ref in a new project. Any other command in a clone without the local ref asks the sync remote (`git ls-remote`, only then, at most 10 seconds) and suggests `bfc bootstrap` or `bfc init`; without an answer it suggests both |
| Every write is a commit; push and pull are explicit commands | Same, plus automatic sync in the TUI |
| Hash IDs (`bd-a1b2`) that grow in length and never collide across machines | Internal ID is a ULID; the short ID `bfc-a1b2` is derived from it. No counter |
| `bd ready`, `bd update --claim` | `bfc ready` lists Tasks from approved plans; `bfc claim` pulls, writes an event, pushes at once and derives again. When two Claims meet, the earlier ULID wins in every clone (ADR 0013) |
| `bd setup claude`, `bd prime`, instructions in `AGENTS.md` | `bfc setup claude` (later other harnesses); `bfc prime` prints the rules and the Current plan, from the binary, so they match the installed version |
| Push at session end before it is safe to stop | `bfc handoff` writes the note and its event in one commit; Prime tells the agent to hand off and sync before it stops. A Stop hook that enforces it is not planned yet |
| `issues.jsonl` export for viewers | `bfc export <id> [-o <file>]` renders a plan to one Markdown document with one `#` title: a header (IDs, state, author, Approvals, labels, last activity), `intent.md` and `plan.md` without front matter and with their headings one level down, the Tasks with their Handoffs, the newest check of each pull request with its Findings and Acknowledgement, and the Discussion. Times are in UTC, so the same ref gives the same text; it reads only the local ref and works for closed and done plans (issue #117) |
| `bd init --stealth`, `--contributor` | `bfc init --local` for solo use without sharing; configurable `sync.remote` |
| `bd doctor --fix`, schema version guard | `bfc doctor` checks git, the config, the plans ref, refspec, remote, `format-version`, the index and every event file; `--fix` adds the refspec, fetches missing objects, pulls, adds a missing `format-version` and rebuilds the index (ADR 0006, 0007). `format-version` lives in the ref; an older binary refuses to write a newer format |

## 5. Technology stack

| Area | Choice | Why |
| --- | --- | --- |
| Language | Go | One static binary for macOS, Linux and Windows; simple distribution; low barrier for contributors |
| TUI | Bubble Tea, Bubbles, Lip Gloss | Elm architecture, testable, ready-made components |
| Markdown in the TUI | Glamour | Render the plan in the terminal |
| Forms | Huh | Interactive wizards when they come; `bfc init` takes flags only (issue #8, ADR 0003) |
| Plan editing | `$EDITOR` | Developers write in their own editor; the TUI textarea is for short messages |
| Git | System `git` through a subprocess | Respects SSH keys, credential helpers, commit signing and user hooks |
| Data format | Markdown + YAML front matter, ULID IDs | Readable by people and agents; ULIDs sort by time |
| Index | SQLite (`modernc.org/sqlite`, no CGO) with FTS5 | Full-text search and Inbox without a C toolchain |
| Agents | Claude Code headless (`claude -p --output-format stream-json`) as a subprocess | Uses the user's own subscription and settings; the same pattern fits other harnesses |
| Agent interface | The `bfc` CLI with `--json`; `bfc prime` for instructions | One interface for people, scripts and agents; any harness with a shell can use it. No MCP server and no daemon (ADR 0008) |
| Claude Code integration | The `beforecode` skill, a hook and permissions written by `bfc setup claude` into `.claude/` | The skill loads when the user talks about plans and points to `bfc prime`; a `PreToolUse` hook blocks code edits without an approved plan (ADR 0008, 0011) |
| Tests | `teatest` for the TUI, golden files, integration tests on temporary git repositories | Two "team members" can be simulated without a network |
| Release | GoReleaser, Homebrew tap, `go install` | Binaries for all platforms |

## 6. Architecture

`bfc` is one binary with three layers: interfaces (TUI, the CLI that people, scripts and agents use, and agent adapters that start a harness), a core that owns the plan lifecycle rules, and adapters for Git, the index and skills. The core does not know which harness is running.

```mermaid
flowchart TB
    dev["Developer<br/>writes intent, answers the grill,<br/>starts agents"]
    rev["Colleague / reviewer<br/>comments, asks, approves"]
    agents["AI agents<br/>Claude Code, Codex, …<br/>implement against the plan"]

    subgraph bfc["bfc: one Go binary"]
        tui["TUI + CLI (Bubble Tea)<br/>plans, editor, questions, threads, inbox"]
        agentif["Agent adapters<br/>start a harness headless<br/>(Claude Code first)"]
        core["Core: plan lifecycle<br/>intent → grill → review → approved → build → plan check<br/>questions · threads · approval policy · no code without a plan"]
        store["Git store<br/>plans as Markdown + YAML<br/>hidden ref via git plumbing"]
        index["Index (SQLite)<br/>search and inbox<br/>cache, rebuilt from Git"]
        skills["Skills and templates<br/>grill, review, plan check<br/>SKILL.md in the repo"]
    end

    remote[("GitHub remote<br/>refs/beforecode/plans<br/>source of truth for the team")]

    dev --> tui
    rev --> tui
    agentif -->|"starts (TUI Grill)"| agents
    agents -->|"bfc commands with --json · bfc prime · hooks"| tui
    tui --> core
    agentif --> core
    core --> store
    core --> index
    core --> skills
    store <-->|"push · fetch"| remote
    agents -.->|"reads (plan check on request)"| pr["Pull request"]
```

Everything inside the `bfc` box runs locally for each team member; team members meet only through the GitHub remote. The Desktop app (ADR 0026) is a separate binary that reviews plans by running `bfc … --json`, like an agent; a sync server can be added later without changing the core.

### Main flows

1. **New plan**: the developer creates a plan in the TUI; the core writes `intent.md` and a `created` event to the plans ref and syncs.
2. **Grill**: in the TUI the core loads a Skill and starts Claude Code headless through the agent adapter; in Claude Code the developer asks for a grill and the agent follows `bfc prime grill <id>`. Either way each Question and answer is stored as a Message with `bfc ask` and `bfc reply`. The agent then writes `plan.md` through `bfc edit --stdin`, following `bfc prime plan <id>`.
3. **Review**: after sync a colleague sees the plan, comments, asks questions, and approves. The approval is an event carrying their name. Gates are taken by people only.
4. **Build**: the developer runs `bfc start <id>` and Claude Code in that branch. The agent runs `bfc prime` when the user talks about the plan and reads it with `bfc show --json`, and a hook blocks edits unless the Current plan is `approved` or `in-progress` (issue #110): the agent claims a Task with `bfc claim`, which makes the plan `in-progress`, and the agent leaves a Handoff with `bfc handoff`. The Build screen, which starts agents on claimed Tasks in worktrees, comes in phase 4.
5. **Check**: asked in Claude Code, the agent compares the pull request with the plan (`bfc prime check`), stores the result in the plans ref with `bfc check record`, and the plan author sees the Findings in the Inbox after sync (ADR 0015).

### Agent adapter interface

Every harness implements the same small interface, so a new harness is a new package, not a change to the core.

```go
type Agent interface {
    Name() string
    Capabilities() Caps                                    // hooks, resume, headless
    Run(ctx context.Context, t Task) (<-chan Event, error) // stream of messages, questions and the result
}
```

Here `Task` and `Event` are the adapter's own types, not the Tasks of `plan.md` or the Events of the Plans ref: an `agent.Task` is one turn of the harness (the prompt, an optional harness session to resume, the allowed tools and the working directory), and an `agent.Event` is one item of its output: text, a tool use, the result (which carries the session id for the next turn) or an error. A failed or cancelled run ends with an error, never a panic or a hang. The Claude Code adapter (`internal/agent/claude`, #59) runs `<claude.command> -p --output-format stream-json --verbose [--resume <session>] [--allowedTools …] -- <prompt>` and reads the `assistant` and `result` lines, ignoring lines of every other type whatever their fields (issue #93); its tests replay output recorded from a real Claude Code 2.1.328 through a fake binary.

### Package layout

```
templates.go      default templates embedded from .beforecode/templates (ADR 0003)
cmd/bfc/          entry point
internal/config/  .beforecode/config.yaml parsing and validation (ADR 0003, no I/O)
internal/core/    plan lifecycle, events, approval policy (no I/O)
internal/store/   hidden-ref storage through git plumbing
internal/index/   SQLite cache rebuilt from the ref
internal/doctor/  bfc doctor: setup checks and safe fixes (ADR 0006, 0007)
internal/update/  bfc update: find, download and install a release (ADR 0018)
internal/install/ tests of install.sh and install.ps1 against a fake release
internal/agent/   Agent interface and harness adapters
internal/tui/     Bubble Tea screens
e2e/              end-to-end test: the bfc binary in two clones of one bare remote
```

## 7. Implementation phases

Each phase ends in a usable version with a clear exit criterion. Phases 0 to 2 are broken into GitHub issues; later phases are one tracking issue each until they come up. From phase 2 on, plan BeforeCode in BeforeCode.

| Phase | Content | Done when |
| --- | --- | --- |
| **0. Foundations and GitHub verification** | Go module, package layout, CI, license, contribution docs, skills in the repo. Spike: hidden ref on real GitHub (push, fetch, concurrent write, read and write from Actions). ADR for data format v1 | CI is green and the spike confirms the hidden ref works on GitHub |
| **1. Plans in the hidden ref, no AI (MVP)** | `bfc init`, `bootstrap`, `new`, `list`, `show`, `edit`, `submit`, `approve`, `push`, `pull`, `doctor`. `intent.md` and `plan.md`, state from events, short IDs, SQLite index, TUI list and detail | Two people on two machines create, edit and approve a plan through GitHub without conflicts |
| **2. Claude Code integration** | Decisions in ADR 0008 to 0012. The Current plan (`bfc start`, `bfc use`), Gates for people, `bfc ask` and `bfc reply`, the agent adapter for Claude Code headless, `bfc prime` and `bfc show --json`, `bfc hook pre-tool-use`, `bfc setup claude`, the `beforecode` skill, skills in the binary with `bfc prime grill`, `bfc edit --stdin` with `bfc prime plan`, the TUI Grill screen | A developer goes from an Intent through a Grill in the TUI to an approved plan, and Claude Code set up with `bfc setup claude` implements it while the hook blocks edits without an approved plan |
| **3. Team collaboration and plan check** | Decisions in ADR 0013, 0014 and 0015 (#99, #138). Data format v2 and `bfc migrate`. The plan check: `bfc check record`, the `plan-check` Skill, run locally in Claude Code on request (ADR 0015), `bfc acknowledge`, the Inbox. Tasks, `bfc ready`, `bfc claim`, `bfc handoff`, `bfc done`, the hook in `in-progress`. The Discussion in the plan detail, AI in Threads, `bfc ask --wait`, `bfc export`. Questions with addressees and configurable approval were done in phase 2 | A pull request outside the plan, checked in Claude Code on request, gives a Finding that the plan author sees in the Inbox |
| **4. Harness independence** | Adapters for Codex, OpenCode, Gemini CLI and a generic adapter over ACP. Export of rules to `AGENTS.md`. The Build screen and worktrees (moved from phase 3) | The same plan is implemented by at least one other harness without changing the plan |
| **5. Notifications and learning from the loop** | Email notifications. Archive of finished plans, metrics, proposed skill changes from recurring findings | A reviewer gets an email and a plan retro proposes a skill change |
| **6. Desktop app** | Decisions in ADR 0026 (#83, #164). The Desktop app for review in `desktop/` (Wails v3, Svelte + TypeScript), reaching plans only through `bfc … --json`: the Intent and Plan document, the Discussion, Questions to `ai` about a part of the plan, and approve, the only Gate in the app. `bfc comment`, `bfc answer`, `viewer` and `actions` in `bfc show --json`, `bfc approve -m`. The sync server, realtime chat, stricter identity, GitLab and multiple repositories stay later (#24) | A developer reviews a plan in the Desktop app, discusses it with another developer, asks Claude Code about a part of it and approves it |

The plan check part of phase 3 is implemented: `bfc check record`, `bfc prime check` with the `plan-check` Skill, `bfc acknowledge` and the Inbox (#100 to #106); since ADR 0015 (#138) the check runs locally in Claude Code on request. `e2e/plancheck_test.go` shows its exit criterion without the network: a check recorded in one clone puts a Finding in the plan author's Inbox in another, and an Acknowledgement or a clean newer check takes it out (#107). The manual run with Claude Code and a real pull request is #121.

## 8. Open points

- **Forks.** Whether a GitHub fork carries the plans ref is not verified, and on pull requests from forks `GITHUB_TOKEN` is read-only, which matters for writing to the plans ref from a fork. Not needed while all users have write access; the plan check runs in a clone with write access, so forks do not affect it (ADR 0015). Revisit before accepting outside contributions through `bfc`. See ADR 0001 and #29.
- **Exact `plan.md` template.** The v1 template is in `.beforecode/templates/` (ADR 0002); refined on the first real plan.
- **MCP.** Dropped as the agent interface (ADR 0008). Revisit in phase 4 only if a harness cannot run shell commands.
- **Task dependencies.** Tasks are an ordered list without dependencies (ADR 0013). Revisit if real plans need parallel tracks.
