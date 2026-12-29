# BeforeCode guide

How to install `bfc` and work with it, step by step. The [README](../README.md) has the short version; the words used here (Intent, Grill, Gate, Current plan, Task, Claim, Handoff, Finding) are defined in [CONTEXT.md](../CONTEXT.md), and the reasons behind the design are in [design.md](design.md) and the [ADRs](adr/).

- [Install](#install)
- [Update](#update)
- [Start using BeforeCode in a repository](#start-using-beforecode-in-a-repository)
- [Join a repository that already uses it](#join-a-repository-that-already-uses-it)
- [Upgrade the plans of an older bfc](#upgrade-the-plans-of-an-older-bfc)
- [Work on an approved plan](#work-on-an-approved-plan)
- [Tasks](#tasks)
- [Implement from the TUI](#implement-from-the-tui)
- [Finish plans when their pull requests are merged](#finish-plans-when-their-pull-requests-are-merged)
- [Check pull requests against their plans](#check-pull-requests-against-their-plans)
- [With Claude Code](#with-claude-code)
- [Syncing, and where plans live](#syncing-and-where-plans-live)

## Install

You need Git 2.38 or newer.

One command installs the latest release into your user directory, with no sudo or admin rights. It checks the download against the release's `checksums.txt`.

Linux and macOS (into `~/.local/bin`; it prints the `export PATH=...` line to add when that directory is not on your `PATH`):

```
curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
```

Windows, in PowerShell (into `%LOCALAPPDATA%\Programs\bfc`, which it adds to your user `Path`):

```
irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex
```

Both scripts take environment variables: `BFC_VERSION` installs a given release (`v0.1.5`) instead of the latest, `BFC_INSTALL_DIR` puts `bfc` into another directory, and `BFC_DESKTOP=1` (or `install.sh --desktop`) also names the page to download the [Desktop app](../desktop/README.md#download-and-install) from. For example `curl -fsSL …/install.sh | BFC_VERSION=v0.1.5 sh`, or `$env:BFC_INSTALL_DIR = 'C:\tools'` before `irm … | iex`. On Windows, `BFC_SKIP_PATH=1` leaves the user `Path` as it is. Running a script again replaces the installed `bfc`. `bfc --version` (or `bfc version`) prints the installed version.

You can also download the archive for your system from the [latest release](https://github.com/admSla99/BeforeCode/releases/latest) (Linux, macOS and Windows, amd64 and arm64), unpack it and put `bfc` on your `PATH`; `checksums.txt` lets you verify the download. The `BeforeCode-*` downloads of the release are the [Desktop app](../desktop/README.md#download-and-install), for Windows x64 and Linux x64.

With Go 1.27 or newer you can instead build it yourself:

```
go install github.com/admSla99/BeforeCode/cmd/bfc@latest
```

## Update

A `bfc` installed from a release updates itself:

```
bfc update                      # install the latest release in place of this binary
bfc update --check              # only report: exit 0 latest, 1 newer release, 2 lookup failed
bfc update v0.1.5               # install exactly that release, also an older one
bfc update --desktop            # and name the download page of the Desktop app
```

`bfc update` downloads the archive for your system, checks it against `checksums.txt` and replaces the binary, on Windows too. The Desktop app updates itself and is not replaced by `bfc update`. It looks for a release only when you run it. A `bfc` built with `go install` is updated with `go install` again, and agents may run only `bfc update --check`.

## Start using BeforeCode in a repository

`bfc init` writes `.beforecode/config.yaml` and the templates, which you commit like any other change, and creates the plans ref. Nothing is pushed until you push.

```
bfc init
git add .beforecode && git commit -m "Set up BeforeCode" && git push
bfc new "Payments via Stripe"   # writes intent.md in your editor
bfc edit bfc-5v7x               # writes plan.md, with acceptance criteria AC-1, AC-2, …
bfc submit bfc-5v7x             # asks for review
bfc push                        # shares the plans ref
```

`bfc` without a command opens the TUI, where the same steps are keys: `n` writes a new plan, and the plan detail offers `e` to edit, `g` for the Grill and `s` to submit.

![The plan detail in the TUI: plan.md of an in-progress plan, with its tabs and the keys it offers](assets/screenshot-plan.png)

## Join a repository that already uses it

In your clone:

```
bfc bootstrap                   # fetches the plans ref and sets up the fetch refspec
bfc inbox                       # what waits on you: plans you may approve, Questions to you,
                                # unacknowledged Findings on your plans, plans ready to merge (tab in the TUI)
bfc list                        # newest activity first
bfc search stripe refund        # plans whose title, intent.md or plan.md contain every word
bfc show bfc-5v7x               # open Questions first, the whole discussion last
bfc ask bfc-5v7x --to jana@example.com -m "EUR only?"   # prints the Question's ULID
bfc reply <ULID> -m "Yes."      # Jana answers; an open Question blocks approval
bfc wait <ULID>                 # or ask with --wait: pulls until the answer comes, then prints it
bfc approve bfc-5v7x            # someone other than the plan author approves (the author
                                # too when approval.required_approvals is 0, ADR 0016)
bfc push
```

## Upgrade the plans of an older bfc

A plans ref written by an older `bfc` has `format-version` 1. This `bfc` reads it but writes only after one person migrates it:

```
bfc migrate                     # rewrites format-version 1 to 2 in one commit
bfc push                        # then everyone who writes plans needs this bfc or newer
```

## Work on an approved plan

`bfc start` puts everyone who works on a plan on the same branch:

```
bfc start bfc-5v7x              # switches to the plan's branch, taking it from origin if someone pushed it,
                                # or creates bfc-5v7x-payments-via-stripe from HEAD
git push -u origin bfc-5v7x-payments-via-stripe   # once, so that others' bfc start finds it
bfc show                        # without an ID: the Current plan, the one named in the branch
```

## Tasks

The work is split into the Tasks `T-1`, `T-2`, … of `plan.md`. A Task without an `after:` continuation line waits for the Task above it. Use `after: none` for independent work or `after: T-1, T-3` for the Tasks it needs, all above it. The runner waits for those Tasks to complete and merge, and starts as many sessions as the computer has room for: each needs half a processor and 2 GiB of memory. The others wait as Queued and start by themselves. `run.parallel` has no effect any more; remove it. Whoever works on a Task, a person or an agent, claims it first and leaves a Handoff when they stop, so the next one continues from the note:

```
bfc ready                       # Tasks nobody holds: open ones, then Paused ones with their last note
bfc claim bfc-5v7x T-2          # become the Task's holder; the first Claim wins in every clone
bfc evidence run -- go test ./...   # run a check; bfc records the reading for the Task you hold
bfc handoff bfc-5v7x T-2 --done -m "…"   # completed, with the readings; refused without one (--no-checks "<reason>"); without --done the Task is Paused
bfc push
bfc done bfc-5v7x               # a person marks the plan done when the work is finished; final
bfc export bfc-5v7x -o stripe.md   # one Markdown document of the plan, for a reviewer without bfc
```

A Task can have a worktree of its own, so that its work stays out of your checkout:

```
bfc worktree add bfc-5v7x T-2      # prints ~/.beforecode/worktrees/<clone>/bfc-5v7x/T-2, on the branch <plan branch>--T-2
bfc worktree list                  # the worktrees bfc made, with plan, Task and branch
bfc worktree remove bfc-5v7x T-2   # the worktree and its branch; refuses uncommitted changes
bfc worktree prune                 # those of done and closed plans
```

`bfc doctor` reports a worktree whose plan is done or closed, or whose Task is completed and already in the plan branch, and `bfc doctor --fix` removes it when it has no uncommitted changes.

## Implement from the TUI

On the tasks tab of an approved or in-progress plan, `p` copies a ready-to-paste Implementation prompt for Claude Code and `i` hands the plan to the runner after you confirm the command: a background process that works each Task in its own worktree with `claude -p`, outlives the TUI and ends itself when nothing is left (`bfc run <id>` does the same from a terminal, `bfc run status` shows it and `bfc run stop <id>` stops it); each Task's log goes to `.git/beforecode/run/<Short ID>/`. The tasks tab marks each local running Task with its elapsed time and last output line. Enter opens its updating log at the end; Esc returns without stopping it. `x` asks before stopping only that Task, releasing it with a stopped Handoff and keeping its worktree and branch. Either way the agent runs `bfc start` when the plan is not yet the Current plan, works every open or Paused Task with Claims and Handoffs, and when every Task is done opens the pull request with a line `Plan: <Short ID>` (ADR 0020, 0021, 0024, 0025). It never takes a Gate or merges.

There is one runner per clone, and it works several approved plans at once: run a second plan while the first one runs and it starts without waiting. The computer's room still decides how many sessions run. When there is not enough for all, the plans take turns, and the Change review, its fix sessions and the session that opens the pull request wait for room too. `bfc run stop <id>` stops one plan and the others go on. Two plans may change the same files; each gets its own pull request, and you solve the conflict on the second one. When the runner was interrupted or died, the next one you start, for whatever plan, also goes on with every plan it left running or queued, but with none that you stopped.

## Say something to a crewmate, or stop it

Each Task that the runner works has a crewmate: one Claude Code session in its own worktree. `bfc crew status` lists them, and `bfc crew log <Short ID>/T-<n>` prints what one did. You need not wait for its end to say something:

```
bfc crew steer bfc-5v7x/T-2 -m "Use the client we have, do not add a new one."
bfc crew stop bfc-5v7x/T-2
```

A working crewmate reads your words when the command it runs ends, and goes on in the same session. Without `-m` the text comes from stdin. The words say how to do the Task: they do not widen it or change an acceptance criterion. When you ask for that, the crewmate says so and names it in its Handoff; edit the plan instead. A blocked crewmate waits for the answer to its Question and a completed one is done, so both refuse words.

Stop ends the turn and the command it runs. The Task stays claimed, and the session and every change in the worktree stay. The other Tasks go on. Nothing but your next words starts it again, not even `bfc run <id>`; to give the Task back instead, use `bfc run stop <id>` or `x` in the TUI. In the Desktop app a crewmate's sheet has a text box and Stop, and you can ask the First mate to do either.

## Ask something that needs a longer look

"Look at why CI fails" or "can we drop this package?" needs commands, but no plan, because it changes nothing. Ask the First mate; it starts a crewmate for the question and tells you the answer and how sure it is when it has one. You can go on with something else meanwhile. Or start one yourself:

```
bfc crew spawn --goal "Find out why CI fails on main." --words "Look at why CI fails."
bfc crew show crew-7k2m        # its question, state, cost and every report whole
bfc crew steer crew-7k2m -m "Does it fail on Windows too?"
bfc crew close crew-7k2m       # removes its worktree; the reports stay
```

It works in a worktree of its own at the newest commit of the default branch, or of the branch of `--plan <id>`. That is a laboratory: it may edit, build and run there, but it cannot commit, push, comment on GitHub or write a plan, and your checkout does not change. Each answer has its evidence and what was not checked. When something should change, the First mate offers a plan.

An answered crewmate stays open so that you can ask further, and closes by itself after 7 days without activity. One that is stopped, stuck or interrupted waits for you; `bfc doctor` names it after 7 days.

## Limit what a crewmate may cost

```
bfc config set crewmate.max_cost 5
```

No crewmate of this clone then costs more than 5 dollars, but for the last request to the model, which may go a little over it. `bfc` adds up all its sessions. At the limit it stops with its Task, its session and every change, and the other Tasks go on. `bfc crew allow bfc-5v7x/T-2` allows 5 dollars more and starts it again, and `bfc crew allow bfc-5v7x/T-2 2.50` another amount. Only you can do that, not an agent. The dollars are the list prices of the API, also when you pay a subscription. The setting is yours alone and is never committed.

## When the limit of your subscription is used up

A crewmate that Claude Code refuses for the 5-hour or the weekly limit waits: its Task, its session and every change stay, and nothing new starts before the reset. The Change review and the pull request wait in the same way. The Inbox shows it once, with the time of the reset when it is known. After the reset you start everything again:

```
bfc crew resume
```

You can also ask the First mate to resume. When the limit is still used up, everything waits again and nothing is lost. To let the work go on by itself:

```
bfc config set crewmate.auto_resume on
```

One crewmate then tries after the reset, or every 30 minutes when the reset is not known, and the others follow once it got an answer. This works while the computer runs; after a restart, resume by hand. Used up credits and spending caps do not reset by themselves: such a crewmate is stopped with the message of Claude Code, and `bfc crew steer` starts it again once you solved it.

## When a crewmate cannot go on

A crewmate ends each turn with a report: done, stuck, or a decision it needs. When it forgot its commit or its report, `bfc` asks it once more. When two Tasks changed the same lines, the second crewmate gets the files, resolves them in its own worktree, runs its checks again, and the merge is tried again. Only a second conflict makes it stuck.

A stuck crewmate keeps its Task, its session and every change, and the other Tasks go on. The First mate is woken while the Desktop app is open, or when it opens next. It says to the crewmate once how to go on, when the plan or the code has the answer. When it does not, or the crewmate gets stuck again, the Task is Blocked: one item in your Inbox, with the Question when it needs a decision. Your answer starts the work again. The First mate also tells you once when a whole plan is finished. `bfc crew status`, `bfc work` and the tasks tab of the TUI say what it waits for. You can always say something to it yourself with `bfc crew steer`. In a clone where neither the Desktop app nor `bfc firstmate` ever ran, its Task is Blocked at once and waits in your Inbox.

## Choose the model Claude Code runs

By default `bfc` names no model, so every session it starts runs on Claude Code's default. `claude.models` in `.beforecode/config.yaml` (config version 8, ADR 0041) lists model names from the one that runs Tasks to stronger ones. `bfc` starts every session with `--model` set to the first one, except the Change review, which runs on the last one, and a Task that you retry on a stronger model. The list is read from the checkout where `bfc` runs.

```yaml
version: 8

claude:
  models: [sonnet, opus]
```

Select a Blocked Task in the Inbox or on the tasks tab and press `R` to retry it on the next model. The help line names that model. Only your press starts a stronger-model retry: the runner starts a new session in the same Task worktree, retaining its commits and briefing it with earlier Handoffs and their Questions. At most two steps up are allowed per Task; on the last model, without a model list, or inside an agent, no retry is offered. `bfc run retry <id> <T-n>` is the same person-only action from the CLI. Every Task session records its model in its Handoff, which `bfc show` displays.

An empty list and an empty name are refused with a message naming `claude.models`; leave the key out to name no model. The list needs config version 8, so everyone in the repository needs a `bfc` that reads it (`bfc update`). `bfc doctor` starts each listed model with the shortest headless turn, which is a real, if tiny, request to Claude Code, and fails for each model Claude Code refuses; without the list the check is skipped.

## Choose how much proof a plan needs

A plan works under one of three rigor levels (config version 10, ADR 0046): `quick` for a small change, `default` as before, and `careful` for a change that is hard to take back. The repository's default is `rigor` in `.beforecode/config.yaml`; one plan sets its own with a `rigor:` line in the front matter of its `intent.md`, which `bfc edit <id> --intent` changes even after the plan is approved.

```yaml
version: 10

rigor: careful
```

`bfc show` and the plan detail name the level in force and, in `bfc show`, where it comes from. `bfc prime implement` serves the agent the part of the `implement-task` skill for that level, which says what the level asks: `quick` runs the checks of the change and skips the Change review, `default` runs the review, and `careful` also asks for the whole gate, evidence for every acceptance criterion and a passing review before the pull request. The runner skips the Change review only at `quick`. Your own copy of the skill in `.beforecode/skills/` wins; give it a `## Rigor` section with a `### quick`, `### default` and `### careful` subsection to serve per level. The key needs config version 10 (`bfc update`).

## Gate the shell commands of the sessions bfc starts

The sessions that `bfc` starts (the runner, `i`, the fix session of the Change review, the plan check, the answers in a Discussion) have `BFC_RUN` in their environment, and `bfc setup claude` adds the hook that gates their shell commands: `bfc hook shell` on `Bash` (ADR 0042). Your own Claude Code session is not gated. A command runs unless a rule refuses it, and no model is asked. Always refused are a force push, a push to the default branch, a write to `refs/beforecode/` other than through `bfc`, a Gate and a path outside the worktree. A comment, a pattern or a route such as `/api/users` is no path, but one that starts with the name of a system directory, such as `/home`, is taken for one. Refused unless you permit it are the commands of one table:

| Group | Commands |
| --- | --- |
| Sends or loads over the network | `curl`, `wget`, `ssh`, `scp`, `sftp`, `rsync`, `nc`, `git push`; `gh`, except to view, list or show a status |
| Changes the machine | `sudo`, `powershell`, `pwsh`, `cmd`, `reg`, `setx`, `taskkill`, `pkill`, `killall`, `git config --global` and `--system`, `npm install -g` |
| Changes what the clone shares with you | `git stash`, `git clean`, `git gc`, `git update-ref`, `git worktree`, `git remote`, `git branch`, except to show or list |
| Publishes | `npm publish`, `cargo publish`, `docker push` |

The gate stops an agent's mistakes. It does not see what a script or a program starts, so review the pull request as before.

A command wrapped as `bfc evidence run -- <command>` is judged as `<command>`, and so is `rtk <command>` of [rtk](https://github.com/rtk-ai/rtk), which shortens the output of commands (ADR 0059). When you use rtk, the sessions of a Task, the fix session, the First mate and the session that opens the pull request run behind it what they run without it; there is nothing to set up. The Change review and the plan check read the whole diff, past rtk. Only a Task's session and the fix session of the Change review are told that a passed command is allowed; the sessions that answer in a Discussion, check a plan or open the pull request keep their own list of tools, which the gate can only narrow. The one that opens the pull request may run `gh pr create`.

To permit a command of the table, name the words it starts with; a refusal names the entry:

```yaml
version: 9

gate:
  allow: [git stash, "curl http://localhost:8080"]
```

`gate.allow` is read from the default branch's committed config, so a session cannot widen it; change it through a pull request. The section needs config version 9 (`bfc update`). `gate.model` does nothing any more; `bfc doctor` says to remove it. Each verdict is one line of `.git/beforecode/run/<Short ID>/gate.log`. `bfc doctor` warns when `.claude/settings.json` has no hook on `Bash`; run `bfc setup claude` and commit `.claude`.

## Set what the sessions start with

A session that `bfc` starts does not begin with everything your own Claude Code sessions have. Each role has its built-in tools, its effort and no MCP servers, and it is told of the skills of the repository (ADR 0051). Your settings, hooks and `CLAUDE.md` still count. See what is in force, and where each value comes from:

```
bfc config                      # every role; --json for scripts
```

The **team** sets any role in `.beforecode/config.yaml`, through a pull request. The section counts once it is on the default branch and needs config version 12, so everyone in the repository needs a `bfc` that reads it (`bfc update`); the role `crewmate` needs version 13:

```yaml
version: 12

roles:
  firstmate:
    effort: low             # low, medium, high, xhigh or max
    skills: project         # off, project, all, or a list of names
    tools: [WebSearch]      # beside the tools of the role
    commands: [go test]     # beside the commands of the First mate, or all
  task:
    mcp: [playwright]       # servers of the repository's .mcp.json
```

**You** set the roles that work for you, `firstmate`, `grill`, `write-plan`, `thread` and `crewmate` (a crewmate for a question), for this clone and all its worktrees. Your value replaces the team's from the next session, and nothing is committed:

```
bfc config set firstmate.skills off
bfc config set firstmate.commands "go test, go vet"
bfc config set thread.tools []          # takes away what the team added
bfc config unset firstmate.commands     # the team's value counts again
```

The other roles (`task`, `review-fix`, `review`, `plan-check`, `pull-request`, `doctor`) make what the team relies on, so only the team sets them. `tools`, `mcp` and `commands` allow what they add, because these sessions cannot ask you. A tool that writes files is refused for a role that has none. `bfc doctor` warns about a skill or a server that is not there; the session starts without it.

### Teach the First mate a procedure

A skill is a file `.agents/skills/<name>/SKILL.md` or `.claude/skills/<name>/SKILL.md`:

```markdown
---
name: release
description: How this team releases a version. Use when the developer wants to release.
---

1. …
```

Write it yourself, or tell the First mate what it should learn: it writes a plan whose Task adds the file in `.agents/skills/`. It knows the skill from its first turn after the file is in your checkout. A skill gives it knowledge, not more rights; what it may run is `commands`.

## See what the sessions cost

Every Claude Code session that `bfc` starts in your clone leaves a line in `.git/beforecode/usage.jsonl`: its role, plan and Task, and the tokens and the cost of each model (ADR 0050). A session that still runs, or that `bfc` did not outlive, has a file in `usage-open` beside it instead. Both stay in your clone and hold no prompt and no answer.

```
bfc usage                       # per plan and per role, the most expensive first
bfc usage bfc-5v7x              # one plan, per role
bfc usage bfc-5v7x --json       # and each of its sessions
```

The cost is at API list prices, as Claude Code reports it, also when you pay a subscription. A session that was stopped reports nothing; `bfc usage` says how many did. Sessions that you open yourself are not counted.

## Finish plans when their pull requests are merged

`bfc` reads a plan's pull requests through `gh`, only reading. A plan's pull requests are those whose branch carries its Short ID (as `bfc start` makes it) or whose description has a line `Plan: bfc-5v7x`; the open and merged ones count, a pull request closed without merging does not. The plan list marks an in-progress plan `merged` (or `1/2 merged`), and the plan detail and `bfc show` name the merged pull requests.

What happens when every counted pull request of a plan is merged is set by `done.on_merge` in `.beforecode/config.yaml`, which needs config version 6 (ADR 0026):

```yaml
done:
  on_merge: auto   # default: offer
```

- `offer`: `d` on the plan detail marks the plan done after one enter.
- `auto`: `bfc sync` and the TUI's background sync mark such plans done on their own, as the clone's git author, and say so: `bfc-5v7x done: pull requests #12 merged`, or `bfc-5v7x: pull requests merged, not done: <reason>` when something keeps it from done.

A plan whose pull requests are merged stays as it is when:

- it is not in progress: nobody claimed a Task, so it is still `approved`, and only an in-progress plan is marked done;
- one of its pull requests is still open;
- `check.required: true` and a pull request lacks a passing plan check; the sync line names what is missing;
- `gh` is missing or logged out (`gh auth status`);
- the sync runs inside an agent such as Claude Code: done is a Gate, so only a person's sync takes it.

There is no daemon: a plan is marked done at the next sync after the merge, in whichever clone syncs first. When two clones mark it done at once, the earlier done wins.

## Check pull requests against their plans

A pull request names its plan by the Short ID in its branch (as `bfc start` makes it) or a line `Plan: bfc-5v7x` in its description. Ask Claude Code to check a pull request against its plan ("check PR #42 against its plan"): it follows `bfc prime check` and stores the result in the plans ref. Where the pull request departs from the plan, the plan author sees the Finding in `bfc`, in the Inbox; nothing is written to the pull request. In the TUI, `v` on the plan detail starts the check, with Claude Code, of the plan's pull requests that lack a valid one (ADR 0035).

```
bfc check find --branch bfc-5v7x-payments-via-stripe   # names the plan of a pull request's branch
bfc show bfc-5v7x               # lists the checks with their Findings
bfc acknowledge <check-ULID> -m "Out of scope on purpose."   # accept the Findings, with the reason
```

A departure you accept on purpose is acknowledged (`K` in the Inbox or on the checks tab); otherwise change the code or the plan, and a clean newer check takes the Finding out of the Inbox.

## With Claude Code

### Talk to the First mate from the terminal

`bfc firstmate` runs one Claude Code turn in the repository root, on the first
model in `claude.models` when configured. It resumes the clone's kept session:

```
bfc firstmate -m "What waits on my plans?"
printf '%s' "Explain the Payments plan" | bfc firstmate --json
bfc firstmate log --json
bfc firstmate wake --json
```

With `--json`, text and tool events are JSON lines followed by the final `reply`.
The conversation and session stay in the clone's git common directory under
`beforecode/firstmate/`, never in the Plans ref. A second concurrent turn is
refused. A failed resume starts fresh only before any text or tool call.

`wake` starts a turn only on a plan you author, for a new answer, a finished
Grill round of a draft or an Approval; otherwise it prints `{"woke":false}`. An
answer that the runner, a Task or the rest of a Grill round waits for starts
none: they go on without the First mate, which hears of it in its next turn. The
first idle call establishes a baseline. The First mate reads code, and runs its `bfc`
commands and commands that only read, such as `git log`, `gh run view` and
`bfc usage`; `firstmate.commands` adds more ("Set what the sessions start with"
above). It may start the runner on an approved plan; it takes a Gate only when
you ask for it in a message, and answers to Questions addressed to you remain
yours. It is refused a Question that an agent already asks you about the same
part of a plan.


`bfc setup claude` writes `.claude/settings.json` (a hook that blocks edits unless the Current plan is approved or in progress, and permissions that let Claude Code run `bfc` but not the Gates, nor `bfc evidence run`, which runs any command: Claude Code asks before each new wrapped check, and you may allow the ones you trust, such as `Bash(bfc evidence run -- go test:*)`) and the `beforecode` skill, which sends Claude Code to `bfc prime` whenever you talk about plans. Commit `.claude` through a pull request so it reaches the whole team. Then:

```
bfc setup claude                # once per repository; commit .claude
bfc new "Payments via Stripe"   # the Intent
bfc                             # the TUI: open the plan, g, then Enter, and Claude Code grills
                                # the Intent; answer each Question, ctrl+f finishes, w has it
                                # write plan.md; submit with s, and a teammate approves with a
bfc start bfc-5v7x              # the approved plan becomes the Current plan
claude                          # "implement the current plan": it runs bfc prime and may edit now
```

Until the Current plan is approved, the hook refuses Claude Code's edits and tells it to run `bfc prime`. Files under `.beforecode/` and `.claude/` are always allowed, and so are the paths a team lists in `claude.exempt`, for small changes such as documentation that need no plan (ADR 0034). They are globs from the repository root: `*`, `?` and `[...]` within a directory, `**` across directories, and a trailing `/` for everything under a directory. The list needs config version 7, so everyone in the repository needs a `bfc` that reads it (`bfc update`); an older one stops with "update bfc", and its hook blocks edits until then. `bfc prime` tells Claude Code which paths these are, and `bfc doctor` names them:

```yaml
version: 7

claude:
  exempt:
    - docs/
    - "**/*.md"   # quote a pattern that starts with *
```

 The Gates (`submit`, `approve`, `request-changes`, `withdraw`, `close`, `done`) and `acknowledge` refuse to run inside Claude Code: they are yours, in the TUI or the CLI. Approval is by someone other than the plan author, unless `approval.required_approvals: 0` in `.beforecode/config.yaml` allows self-approval, for a developer working alone (ADR 0016). An open Question blocks approval; the plan detail says so.

## Syncing, and where plans live

`bfc pull`, `bfc push` and `bfc sync` share plans; concurrent changes are merged, never force-pushed. `bfc` alone opens the TUI, which syncs in the background. `bfc doctor` checks the setup and says how to fix what is wrong; `bfc doctor --fix` applies the safe fixes.

Plans live in the hidden ref `refs/beforecode/plans`: reading and writing plans never touches your working tree, index or branches. The one command that changes your branch is `bfc start`, because you ask it to; it switches like `git switch` does and never pushes. `bfc use <id>` names the Current plan without changing the branch.
