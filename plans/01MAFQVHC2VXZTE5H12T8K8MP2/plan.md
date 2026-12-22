## Context

Issue #306, part of #299. The maintainer reopened ADR 0011, 0016 and 0044 on 2026-12-22 and decided:

- The developer may name the plan by its Short ID, its title or in their own words. The agent finds the plan, and asks when none or more than one fits.
- `submit`, `approve`, `withdraw` and `request-changes` work in words. `close` and `done` do too, after one confirmation. `acknowledge` does not.
- No setting for teams.

How it works today:

- `guardGates` in `cmd/bfc/agent.go` refuses every command of `gateCommands` when `CLAUDECODE` is set, before it runs. `planActions` hides the Gates in the TUI through the same check.
- `core.Derive` skips an `approved` or `done` Event that has `agent`. A `submitted`, `withdrawn`, `changes-requested` or `closed` Event with `agent` counts.
- `bfc setup claude` writes `permissions.deny` for each Gate. `claude.MergeSettings` only adds rules, it removes none.
- The First mate runs only `firstmateCommands` (`cmd/bfc/firstmate.go`), which has no Gate. The sessions of the runner, the Grill, a thread, a check and a review carry `BFC_RUN=<Short ID>/<what>`, and the shell gate denies them every Gate.
- Submit and approve are two Events and two steps. The Desktop app shows Submit, then Approve in the same Inbox item.

Checked with Claude Code 2.1.356:

- A `UserPromptSubmit` hook gets the developer's text as `prompt`, unchanged and with diacritics, and the `session_id`, also for `claude -p` and after `--resume`.
- A command that the agent runs in Bash has the same ID in `CLAUDE_CODE_SESSION_ID`. So `bfc` can find the messages of the session that calls it without trusting the agent for them.
- What such a hook prints goes into the agent's context, so it must print nothing.

Limits, as in ADR 0011: this guards against mistakes, not against a hostile agent. An agent that writes to the git directory, or starts another `claude` with a prompt of its own, gets past it. A tool around Claude Code that sends text as the developer counts as the developer.

Assumed, not yet grilled:

- Only the sentences the agent quotes are stored in the plan, never the whole message. The Plans ref can be public.
- The words must be whole sentences of the message, so that "do not approve it" cannot be quoted as "approve it".
- "OK" alone is handled by the instructions to the agent and not by code, because code that reads what words mean fails in the next language.
- Approving a draft in words needs Self-approval and the author, as the one step does everywhere.

## Approach

**What code decides and what the agent decides.** Code checks closed facts: the developer wrote these sentences, in this session, and the plan has not changed since. The agent decides what they mean and which plan they are about.

**The record of messages.** A new hook, `bfc hook prompt` on `UserPromptSubmit`, appends the message to `beforecode/words/<session>.jsonl` in the clone's common git directory: the text, the time and the tip of the Plans ref. It keeps the last 20 messages of a session and removes files older than 7 days. It prints nothing and exits 0 also on an error, because it must never hold up a prompt. It records nothing where `BFC_RUN` is set. `bfc firstmate` writes the same record itself for the message it was given, under the name `firstmate`; `bfc firstmate wake` writes a mark instead.

**The Gate.** Inside an agent each Gate but `acknowledge` takes `--words "<sentence>"`. `bfc` refuses unless all of this holds:

1. The session is the First mate's, or has no `BFC_RUN`. The newest record of the First mate is not a wake.
2. The words are one or more whole sentences of one recorded message of this session. White space does not count.
3. `plan.md` is the same as at the tip recorded with that message, and the plan has no Gate Event since. So a message counts once for a Gate, and a plan that the agent wrote after the message is not approved by it.
4. The checks every person's Gate passes: author, state, `required_approvals`, open Questions.

A refusal says which of these failed and what passes: the command with `--words`, or that the agent has to ask the developer. Without `--words` the refusal of today stays, with that form added. A person outside an agent needs no `--words`, and one who gives it is refused.

**Close and done.** The first call with `--words` writes nothing to the plan. It notes the time in the record and prints the question to ask, with the Short ID and the title. The second call adds `--confirm "<sentence>"`, which must be from a message after that note. `bfc done` prints its warnings with the question.

**The Event.** It gets `agent` and a new field `words`, the quoted sentences. `core.Derive` counts an `approved` or `done` Event with `agent` only when it has `words`. The reason of `request-changes` is the words, stored as the developer's Message. An older `bfc` skips such an Approval, so a clone with an older binary shows the plan in review; ADR 0016 accepted the same.

**One step for one's own draft.** `bfc approve` on a draft whose author runs it under `required_approvals: 0` writes `submitted` and `approved` in one commit, after the checks of both. Without Self-approval, or for someone else's draft, it is refused as today. In the TUI `a` does it on such a draft; `s` still only submits. In the Desktop app the Inbox item of such a draft and its plan view show Approve instead of Submit. `bfc inbox --json` and the actions of `bfc show --json` say when it is allowed, so the app keeps no rule of its own.

**The First mate.** Its preset gets the six Gates. Its skill, and the `beforecode` skill and `bfc prime` for the developer's own session, say: take a Gate only when the developer's message asks for it; "OK" or "looks good" is no Approval by itself; ask when no plan or more than one fits; name the Short ID, the title and the goal afterwards. An Approval that the First mate carried out does not wake it.

**Setup.** `bfc setup claude` adds the new hook, moves the six Gates from `permissions.deny` to `permissions.allow` and keeps `acknowledge` denied. It removes only the exact rules it wrote itself. `bfc doctor` warns when the hook is missing or a rule of `bfc` still denies a Gate, and names `bfc setup claude`.

**Where it shows.** `bfc show` prints who approved, through which harness and the words. The Desktop app shows the same in the plan view.

Rejected: letting the agent say what the developer said without a record, because then a mistake of the agent is enough; storing the whole message, because it may hold what does not belong in a shared plan; a list of words that mean "approve", because it is a language parser; and approving at submit, which ADR 0016 rejected and which stays rejected: here it is the Approval that submits.

## Affected areas

- `internal/core`: `event.go` (`words`), `state.go`, `review.go`.
- `cmd/bfc`: a new file for the record and its check, `agent.go`, `review.go`, `done.go`, `hook*.go`, `firstmate.go`, `firstmatesnapshot.go`, `actions.go`, `inbox.go`, `show.go`, `prime.go`, `setup.go`.
- `internal/tui`: the actions on a draft. `docs/tui.md`.
- `internal/agent/claude`: the hook and removing rules in `setup.go`, `SKILL.md`. `internal/doctor`.
- `desktop/`: the Inbox item, the plan view, the service types.
- `.beforecode/skills/firstmate/SKILL.md`.
- A new ADR 0049; notes in ADR 0011, 0016 and 0044; `docs/design.md`, `CONTEXT.md` (Gate, Approval) and the lines on Gates in `AGENTS.md`.

## Out of scope

- `acknowledge` inside an agent.
- Gates in the sessions that work unattended, and the shell gate's fixed denials for them.
- What wakes the First mate, except by its own Approval (#304).
- Harnesses other than Claude Code.
- This repository's own `.claude/settings.json`: it changes after a release, because the installed `bfc` does not know the new hook.

## Tasks

- T-1: Write ADR 0049 with the notes in ADR 0011, 0016 and 0044, and update `CONTEXT.md` and `AGENTS.md`. Add `words` to the Event and let `core.Derive` count an `approved` or `done` Event with `agent` only when it has `words`. Tests first.
- T-2: Keep the record of messages (`bfc hook prompt`, `bfc firstmate`, the mark of a wake) and let the six Gates take `--words` with the checks of the Approach, `close` and `done` with `--confirm`. Tests first.
- T-3: Let `bfc approve` submit and approve the author's own draft in one step under Self-approval, in the CLI and the TUI, and say so in `bfc inbox --json` and `bfc show --json`. Tests first.
- T-4: Give the First mate the Gates in its preset, stop its own Approval from waking it, and change the skills, `bfc prime`, `bfc setup claude` and `bfc doctor`. Tests first.
  after: T-2, T-3
- T-5: Show Approve in one step in the Desktop app, and show the words of an Approval in `bfc show` and the plan view. Tests first.
  after: T-3
- T-6: Update `docs/design.md` and `docs/tui.md`. Run the real turns of AC-12 in a test repository. Open the pull request with `Closes #306`.
  after: T-4, T-5

## Acceptance criteria

- AC-1: In a Claude Code session without `BFC_RUN`, `bfc approve <id> --words "<sentence>"` approves the plan when a recorded message of that session has the sentence, whatever the message calls the plan. In a First mate turn the same holds for the message given to `bfc firstmate`.
- AC-2: It is refused, and nothing is written, without `--words`, when no recorded message of the session has the words, when they are only a part of a sentence, and when only another session's message has them. The refusal says what passes.
- AC-3: It is refused when `plan.md` changed, the plan was created or a Gate was taken on it after the message was sent.
- AC-4: With `BFC_RUN` set to anything but the First mate's mark, every Gate is refused also with correct words, and so is every Gate in a wake.
- AC-5: The rules on the author, `required_approvals`, the state and open Questions refuse a Gate in words as they refuse a person's.
- AC-6: `submit`, `withdraw` and `request-changes` work by the same rules. The Message of `request-changes` is the quoted words, with the developer as its author and no `agent`.
- AC-7: `close` and `done` with `--words` alone change nothing and print the question with the Short ID and the title. They are carried out only with `--confirm` from a message sent after that. `acknowledge` is refused as before.
- AC-8: The Event names the developer, the harness and the words, and no other part of the message is in the Plans ref. An `approved` or `done` Event with `agent` and no `words` does not count.
- AC-9: Under `required_approvals: 0` one `bfc approve`, one `a` in the TUI and one Approve in the Desktop app take the author's own valid draft to `approved`, in one commit. With `required_approvals: 1`, for another author's draft, with an invalid `plan.md` or with an open Question it is refused and the plan stays a draft.
- AC-10: `bfc hook prompt` prints nothing and exits 0, also outside a repository, without a Plans ref and with input it cannot read. It keeps at most 20 messages of a session, and files older than 7 days are gone after its next run.
- AC-11: `bfc setup claude` on the settings of an earlier `bfc` adds the hook, moves the six Gates to `permissions.allow`, keeps `acknowledge` denied and leaves every other rule and hook as it was. A second run changes nothing. `bfc doctor` warns before it and not after.
- AC-12: With real Claude Code in a test repository: a message that describes one of two plans in the developer's own words approves that plan, through `bfc firstmate` and in a session of its own; one that fits both gets a question and approves nothing; and "looks good" approves nothing. The pull request records the runs.
- AC-13: `bfc show` and the plan view of the Desktop app show an Approval in words with the words and the harness, and one a person pressed as before.
