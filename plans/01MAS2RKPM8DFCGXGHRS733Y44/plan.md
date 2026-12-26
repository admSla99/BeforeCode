## Context

Issue #323, the last open slice of #312, on top of `bfc-1716` (ADR 0060). Read in the code of `main` at 431f31e. #312 holds the maintainer's decisions and links the sources in Infinitary; the one for room is `docs/routing.md`, "Requirements and defaults", at commit `b63a2f1114`.

What is there today:

- `implementWork.run` (`cmd/bfc/implementwork.go`) starts ready Tasks while `active < su.parallel`, which is `run.parallel`, 2 by default. The runner works one plan after the other.
- A crewmate for a question is a process of its own (`bfc crew work`, `crewwork.go`). Nothing counts it.
- A session that ends on the limit of the subscription is a failed session: its crewmate is stuck, or its Task Blocked, and the First mate wakes. A Change review becomes a failed round.
- `crewmate.max_cost` is the pattern for a personal key that only the developer changes, and `stopAtLimit` for a stop that keeps everything.

What Claude Code 2.1.358 prints, seen in a real turn with haiku on a subscription, in stream-json (shortened):

`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":1798294800,"rateLimitType":"five_hour","overageStatus":"rejected","unifiedWindows":{…}}}`

`resetsAt` is in Unix seconds. The binary also names the status `rejected` and the types `seven_day`, `seven_day_opus`, `seven_day_sonnet`, `seven_day_overage_included` and `overage`. Its descriptions say that only the top-level `status` tells whether requests are refused, not that of a window. A refused turn was not seen: the output after a refusal is an assumption. `internal/agent/claude/testdata/usage-limit.jsonl` is the cost limit, not this one.

Decided in the Grill:

- A crewmate for a question waits for room too, but goes before Tasks that have not started.
- The runner stays with one plan at a time.
- At the limit of the subscription a crewmate stops, says so and waits. It goes on after a manual resume, or by auto resume when the developer turned that on. **This departs from AC-6 and AC-7 of #323 and decision 8 of #312**, where the work goes on by itself after the reset.
- Only the limits that reset by themselves (5 hours, weekly) are waited for. Used up credits and a spending cap stop the work and tell the developer.
- The Change review, its fix sessions and the session that opens the pull request wait in the same way.
- Auto resume is a personal setting, off by default, turned on in the app beside the message or with `bfc config`. It tries every 30 minutes, but not before a known reset.
- One resume is for everything in the clone that waits at the limit. The developer gives it, or the First mate when the developer asks for it.
- The limit shows with the crewmates, and without auto resume also as one item in what waits for the developer.
- Tests with a fake Claude Code are enough; `bfc` keeps the message of the first real refusal in the log.

Assumed, told to the maintainer in the Grill without an objection:

- When one crewmate meets the limit, no new one starts. `bfc` does not stop those that run.
- `bfc` never changes the model because of a limit (ADR 0041).
- Auto resume is not for credits and spending caps.
- Auto resume works while the process that waits is alive. After a restart of the computer the developer resumes by hand.

Assumed here:

- Room is read for the whole computer, but what was just started is counted per clone. Another clone's crewmates count once a reading includes them.
- `bfc run <id>` is no resume: it hands the plan over and says that it waits at the limit. Words to a crewmate at the limit are kept and read after the resume.
- After a known reset has passed, work that is newly started begins as usual. Only what already waited needs the resume.

## Approach

**One word for waiting.** A crewmate that waits for room or for the subscription is **Queued**, with its reason (`room` or `limit`), since when, and for the limit the time of the reset when it is known. Queued is not stuck, stopped or Blocked, makes no Handoff and does not wake the First mate.

**The reading.** A new package `internal/room` reads the idle logical processors over a window of about one second and the available memory: `/proc/stat` and `MemAvailable` on Linux, `GetSystemTimes` and `GlobalMemoryStatusEx` on Windows, and the system's own commands on macOS, so that `bfc` stays free of cgo. What a reading allows is a pure function, tested with numbers: 80 % of the idle processors, and the available memory less the larger of 512 MiB and 10 % of the installed memory. A crewmate needs 0.5 of a processor and 2 GiB.

**The starts.** Starts of the clone go through one ledger beside the runner's files, changed under a lock, because questions are processes of their own. A start is written there with its full need, before the session begins. It counts until a reading whose window began at least 10 seconds after the start, and goes when its process is gone. When no crewmate of the clone works, the first in line starts without looking at the reading. Questions that wait stand before Tasks, each group in the order it came. A Task is claimed only once it has room, so a queued one can still be claimed elsewhere. A question's process waits in the line itself. A crewmate that goes on after words, a stop or a resume asks for room like a new one; a further turn of a running one, such as for a merge conflict, does not.

`run.parallel` is still read and checked, but limits nothing. `bfc init` no longer writes it, `bfc doctor` says to remove it, and this repository's config loses it.

**The limit.** The adapter reads `rate_limit_event`. A turn that failed after a top-level `rejected` of `five_hour` or a type that begins with `seven_day` gets the cause `agent.ErrUsageLimit` with the reset, if there is one. `rejected` with another type is `agent.ErrSpendLimit`. A failure without such an event is handled as today. The raw event goes into the session's log.

One mark for the clone, `limit.json` in the runner's directory, says that the limit is reached, since when, until when, and what waits. While it is there, the scheduler and the questions start nothing before the reset. Claim, session, worktree, uncommitted changes and unread words of a crewmate stay. The Change review does not write a failed round, and its fix session is resumed with its changes. Without auto resume the processes end, as nothing is left to run. The mark goes when nothing waits any more.

**Resume.** `bfc crew resume` takes the mark away, hands the waiting plans to the runner and starts the waiting questions, each as room allows. When the limit is still reached, the first refusal sets the mark again. It is for people; the First mate runs it only with `--words`, checked like those of `bfc crew spawn`.

**Auto resume.** `crewmate.auto_resume` (`on` or `off`) is a personal key as `max_cost` is. With it the runner and the questions' processes stay alive and wait. After the known reset, or else 30 minutes after the refusal, exactly one of them tries with its real work. When it gets an answer, the others follow; when it is refused, the next try is 30 minutes later, or after the new reset. Turning it on while work already waits starts the waiting for that work too.

**Credits and caps.** The crewmate is stopped with everything kept, `stopped_by` is `spend`, and the message of Claude Code is its report. Words start it again, as after any stop. A step of the runner stops with the same message.

**Older versions side by side.** Queued Tasks come in a field of their own in `bfc crew status --json`, as questions did, so that an older app shows no wrong state. The new app shows nothing of this with an older `bfc`.

Rejected: a new upper limit in place of `run.parallel` (#312, decision 7), and a small test session to look whether the limit is over, because it costs tokens and says nothing that the real work does not.

## Affected areas

- New: `internal/room`; `cmd/bfc/crewroom.go` (ledger and line), `cmd/bfc/crewlimit.go` (mark, resume, auto resume).
- `internal/agent`, `internal/agent/claude`: the two causes and the event.
- `cmd/bfc`: `implement.go`, `implementwork.go`, `run.go`, `runstate.go`, `changereview.go`, `crew.go`, `crewquestion.go`, `crewwork.go`, `crewsteer.go`, `crewwake.go`, `firstmate.go`, `config.go`, `inbox.go`, `work.go`, `doctor.go`.
- `internal/config` (`run.parallel`, `auto_resume`), `internal/core` (`phase.go`, `waiting.go`), `internal/doctor`, `internal/tui`.
- `desktop/src`: `main/crew.ts`, `main/service.ts`, `shared/`, `renderer/src/lib/crew.ts`, the crew panel and sheet, the cards of what waits.
- `.beforecode/config.yaml`, `.beforecode/skills/firstmate`.
- Documents: a new ADR 0061 with notes in ADR 0037, 0055, 0058 and 0060; `CONTEXT.md` (**Queued**, **Runner**, **Crewmate**, **Inbox**); the settled line on the runner in `AGENTS.md`; `docs/design.md` with the JSON; `docs/guide.md`; `desktop/README.md`.

## Out of scope

- Several plans at once in the runner; it becomes an issue of its own.
- One line for the heavy commands of all crewmates, and stopping or slowing a running crewmate for lack of room.
- Several computers, accounts or providers, and a change of the model at a limit.
- Waiting for the reset in the Grill, the plan check started by hand, answers in a Discussion and turns of the First mate.
- A warning before the limit is reached, and showing how much of it is used.
- An interval of auto resume that can be set, and auto resume after a restart of the computer.
- The Settings screen of the app (#313): only the switch beside the message is here.

## Tasks

- T-1: Make `internal/room`: the reading on Linux, Windows and macOS, and the pure function that says how many crewmates fit. Tests first.
  after: none
- T-2: Start Tasks and questions by room: the ledger and the line of the clone, Queued with the reason `room` in `bfc crew status`, `bfc work`, `bfc run status` and the TUI, the end of `run.parallel` as a limit with `bfc doctor`, and the start of ADR 0061. Tests first.
  after: T-1
- T-3: Wait at the limit of the subscription: the causes in the adapter, the mark of the clone, Queued with the reason `limit` for Tasks, questions and the steps after the last Task, the stop at credits and caps, `bfc crew resume` for a person and the item in the Inbox. Tests first.
  after: T-2
- T-4: Add `crewmate.auto_resume` with its one try at a time, `bfc crew resume --words` for the First mate with its skill, and finish `CONTEXT.md`, `AGENTS.md`, `docs/` and the notes in the ADRs. Tests first.
  after: T-3
- T-5: Show Queued with its reason in the app, Resume and the switch for auto resume beside the message, and the item in what waits for the developer; update `desktop/README.md`. Then make the real run of AC-16. Tests first.
  after: T-4

## Acceptance criteria

- AC-1: On Linux, Windows and macOS a reading gives the idle logical processors and the available and installed memory without cgo; a CI run on each system shows plausible values. A reading that fails is told as such and never read as zero or as room.
- AC-2: With given numbers, as many crewmates fit as 80 % of the idle processors have 0.5 for, and as the available memory less the larger of 512 MiB and 10 % of the installed memory has 2 GiB for, whichever is less.
- AC-3: With room for five and five independent Tasks, five sessions run at once, also with `run.parallel: 2`. `bfc doctor` says to remove the key, a config with it stays valid, and `bfc init` does not write it.
- AC-4: Ten ready Tasks and a reading with room for three start three, not ten; more start only after a reading that began at least 10 seconds after those starts. Two processes that ask at the same moment never both get the last room.
- AC-5: With no crewmate at work, one starts whatever the reading says, also when it fails. A start whose process died does not hold its room.
- AC-6: A question that waits starts before every Task that has not started, and questions start in the order they came. No running crewmate is stopped for lack of room.
- AC-7: What waits for room shows as Queued with that reason in `bfc crew status`, `bfc work` and the TUI, has no Claim, and starts by itself. `bfc crew stop` takes a queued question out of the line.
- AC-8: A turn refused with a top-level `rejected` of `five_hour` or `seven_day…` leaves the crewmate Queued with the reason `limit`, and the reset when it is known. Its Claim, session, worktree, uncommitted changes and unread words stay. It has no Handoff, is not stuck or Blocked, and does not wake the First mate. The raw event is in its log. A window that is `rejected` under a top-level `allowed` changes nothing.
- AC-9: From then on no crewmate and no step of the runner starts before the reset. Running ones go on. `bfc run <id>` and words are accepted, start nothing and name `bfc crew resume`.
- AC-10: A Change review, a fix session or the session for the pull request that is refused waits in the same way: no failed round is stored, the changes of the fix session stay, and after the resume the plan ends in one pull request.
- AC-11: Without auto resume nothing starts after the reset until `bfc crew resume`. That starts everything in the clone that waited, in the same sessions and as room allows. When it is refused again, everything waits as before and nothing is lost.
- AC-12: With `crewmate.auto_resume on`, one session tries 30 minutes after a refusal without a known reset, or after the known reset. The others start only when it got an answer. After a new refusal the next try follows the same rule. Turned on while work waits, it counts for that work. The key is personal: a team file with it is refused.
- AC-13: The First mate can run `bfc crew resume` only with whole sentences of the message its turn answers; without them, and in a wake, it is refused. No other agent can run it, and no agent can turn on auto resume.
- AC-14: Used up credits or a spending cap stop the crewmate with everything kept and `stopped_by: spend`, with the message of Claude Code. It is not Queued, auto resume does not start it, and words do.
- AC-15: The app shows Queued with its reason, and for the limit the time of the reset in local time, Resume and the switch for auto resume, all usable with the keyboard. Without auto resume the limit is one item in what waits for the developer, in the app and in `bfc inbox`, however many crewmates wait; with it there is none. With an older `bfc` the app shows no error and nothing of this.
- AC-16: With the real Claude Code, in a throwaway repository with a local bare remote: a plan with at least three independent Tasks shows a crewmate that waits for room, starts by itself, and ends merged. With a fake Claude Code that refuses and later answers, the same plan waits at the limit, is resumed in the app and ends merged, once by hand and once by auto resume with a shortened interval. The pull request has the lines of the logs, and says that a real refusal was not seen.
