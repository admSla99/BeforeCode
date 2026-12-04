## Context

GitHub issue #116, `docs/design.md` section 3 ("AI in Threads"), ADR 0008 (agents use the CLI, no daemon), ADR 0012 (Grill turns in the TUI), ADR 0002 section 7 (Messages).

What exists:
- A Question is a Message with `to`; `ai` is an addressee (`core.AI`, `internal/core/message.go`). `core.OpenQuestions` and `answers` already count a reply with `agent` set as the answer to a Question to `ai`.
- `bfc ask <id> --to ai` and the Discussion in the plan detail (`pressCompose`, `write` in `internal/tui/detail.go`, #115) write Questions to `ai`. Nothing answers them, and `bfc prime` does not list them.
- `bfc reply` (`newReplyCmd`, `writeReply` in `cmd/bfc/ask.go`) marks a reply written inside an agent with `agent`. It has no `--to`. The data format already allows a Message with both `to` and `reply_to` (ADR 0002, the fields are independent).
- The TUI Grill runs Claude Code headless through `agent.Agent` (`internal/agent`, adapter `internal/agent/claude`) in `cmd/bfc/tuigrill.go`, with an allow list such as `grillTools`. Its screen streams the agent's text, Esc stops a turn, a failure is shown with Enter to retry. Tests use a fake agent adapter.
- `bfc prime <topic>` prints a skill from `.beforecode/skills/<name>/SKILL.md` (the repository's copy wins over the one embedded by `templates.go`), then the plan.

Decisions from the author (Questions on this plan, `ref: intent.md`):
- Start: the turn starts right after a Question to `ai` is sent from the Discussion. The text streams under the Thread, Esc stops it, Enter retries after a failure. A key also starts it on a selected open Question to `ai` that came from the CLI or another clone.
- Follow-up: a reply (`r`) in the Discussion to a Message written by the AI becomes a Question to `ai` in the same Thread (a reply with `to: [ai]`), and the AI answers again. When the AI cannot answer, it says in its reply what it needs; the person answers by replying, which asks the AI again. This needs `bfc reply --to`.
- Tools: `Bash(bfc prime:*)`, `Bash(bfc show:*)`, `Bash(bfc reply:*)` and the read-only `Read`, `Grep`, `Glob` over the repository. The AI writes nothing but its reply.

Assumed (not asked):
- One turn at a time per plan detail, owned by the detail screen like the Grill's turn, not by the app like the implementation run: leaving the plan detail stops it. A turn is short, and its text belongs under the Thread on screen.
- Every turn starts a new Claude Code session. The Thread on the plan is the memory; `bfc prime thread` prints all of it.
- The AI's reply goes to the Question with `bfc reply <Question-ULID>`. The TUI never records a reply from the agent's text (the rule of ADR 0012). A turn that ends without a reply is shown as such, with Enter to ask again.
- The reply is written by the person's clone, so its author is the git author, with `agent: claude-code`.
- The answer to a Question is the first direct reply from an addressee, as today, so a Question to `ai` that the AI answers is no longer open and no longer blocks approval.
- The desktop app (#83) will reuse `bfc prime thread`; nothing for it is built here.

## Approach

1. **`bfc reply --to`.** `bfc reply <ULID> --to <email|ai>...` writes a reply that is also a Question, using the same addressee parsing as `bfc ask` (`addressee` in `cmd/bfc/ask.go`). `core` needs no change: `IsQuestion` and `OpenQuestions` already work on `to`. `tui.Plans.Reply` gets the addressees so the Discussion can write one.
2. **`bfc prime thread <message-ULID>`.** A new built-in skill `answer-thread` (`.beforecode/skills/answer-thread/SKILL.md`, written with the `writing-for-agents` skill) says how to answer: read the plan and the Thread, use `Read`/`Grep`/`Glob` when the Question is about the code, answer in one reply with `bfc reply <Question-ULID>`, and when something is missing say in that reply what is needed, never guess; never change the plan or the code. `prime thread` prints the skill, then the plan header, the Message's `ref` target (the section's text or the AC's text; the whole `plan.md` within the 8 kB limit when the ref is `plan.md` or empty), the whole Thread oldest first with who wrote each Message and which Questions are open, and the exact command to answer. A ULID that is not a Question to `ai` prints a note and exits 0, like other `prime` topics.
3. **`bfc prime` lists Questions to `ai`.** Under the Current plan, a section lists its open Questions to `ai`, each with `bfc prime thread <ULID>`, at most ten like the other lists.
4. **The turn in the TUI.** A new adapter in `cmd/bfc` (`tuiThread`, next to `tuiGrill`) runs one turn through `agent.Agent` with the prompt "Answer Question <ULID> on plan <id>: run `bfc prime thread <ULID>` and follow it" and the allow list above. The plan detail gets a `tui` interface for it, faked in tests. After a Message whose `to` holds `ai` is written, the detail starts the turn; the Discussion shows the streamed text under the selected Thread, Esc stops it, a failure shows its first line with Enter to retry. A key (in `keys.go`, shown only when the selected Message is an open Question to `ai` and no turn runs) starts a turn for that Question. When the turn ends, the screen returns its result message so the app syncs and the detail reloads.
5. **Replying to the AI asks it again.** In the Discussion, `r` on a Message with `agent` set writes the reply with `to: [ai]`, says so on the text line ("Question to ai: "), and starts a turn like a new Question.

## Affected areas

- `cmd/bfc/ask.go`: `bfc reply --to`; tests in `cmd/bfc/ask_test.go`.
- `cmd/bfc/prime.go` and a new `cmd/bfc/primethread.go`: the `thread` topic and the list of Questions to `ai`; tests.
- `.beforecode/skills/answer-thread/SKILL.md` (embedded through `templates.go`); `cmd/bfc/skills_test.go`.
- `cmd/bfc/tuithread.go` (new): the turn adapter, wired in `cmd/bfc/tui.go`.
- `internal/tui/plans.go` (`Reply` with addressees; the thread-turn interface), `internal/tui/detail.go`, `internal/tui/keys.go`, tests and goldens in `internal/tui/testdata/`.
- `docs/design.md` (section 3 "AI in Threads", the `bfc prime` and `bfc reply` paragraphs), `CONTEXT.md` if a term is added, and a new ADR `docs/adr/0022-ai-answers-in-threads.md` for the decisions above.

## Out of scope

- Answering in the background, in CI, or on a schedule (no daemon, ADR 0008).
- Harnesses other than Claude Code (phase 4), and the desktop app (#83).
- The AI editing the plan, `intent.md`, code, or taking any Gate; asking new Questions with `bfc ask`.
- Resuming a Claude Code session across turns.
- Replies with `--to` from the Grill screen; the Grill keeps its own flow.

## Tasks

- T-1: `bfc reply --to <email|ai>...`: a reply that is also a Question in the same Thread, with the addressee rules of `bfc ask`, and `--json` showing `to`; tests in `cmd/bfc` against a temporary repository, including that the reply is listed as an open Question until an addressee answers it.
- T-2: The `answer-thread` skill and `bfc prime thread <message-ULID>`: skill text, the plan header, the `ref` target, the whole Thread, the command to answer, the 8 kB limit and the note for a ULID that is not a Question to `ai`; tests in `cmd/bfc`.
- T-3: `bfc prime` lists the Current plan's open Questions to `ai`, each with `bfc prime thread <ULID>`; tests in `cmd/bfc`.
- T-4: The turn adapter `tuiThread` in `cmd/bfc` (prompt, allow list, agent adapter, the person's clone as the writer) and the `tui` interface it implements, with tests using the fake agent adapter.
- T-5: The Discussion starts a turn after a Question to `ai` is sent, streams it under the Thread, stops it with Esc, retries with Enter after a failure, offers the key on a selected open Question to `ai`, and syncs and reloads after the turn; a reply to an AI Message is a Question to `ai` and starts a turn. teatest tests with golden files at 80x24, reviewed by eye.
- T-6: ADR 0022, `docs/design.md` (section 3, `bfc prime`, `bfc reply`) and `CONTEXT.md` if needed.

## Acceptance criteria

- AC-1: `bfc reply <ULID> --to ai -m <text>` writes a Message with `reply_to` set to that ULID and `to: [ai]`; `bfc show --json` lists it as an open Question until a reply with `agent` set answers it. `--to` with an invalid addressee fails like `bfc ask`.
- AC-2: `bfc prime thread <ULID>` of an open Question to `ai` prints the `answer-thread` skill, then the plan's Short ID, title and state, the text the Question's `ref` points to, every Message of its Thread oldest first with its author and whether it is an open Question, and the command `bfc reply <ULID>`; the output is at most 8 kB. For a ULID that is not a Question to `ai` it prints a note and exits 0.
- AC-3: The repository's `.beforecode/skills/answer-thread/SKILL.md` replaces the built-in skill in `bfc prime thread`.
- AC-4: With a Current plan that has an open Question to `ai`, `bfc prime` lists it with its ULID, its first line and `bfc prime thread <ULID>`; once answered, it is not listed.
- AC-5: Sending a Question to `ai` from the Discussion starts one Claude Code turn with the allow list `Bash(bfc prime:*)`, `Bash(bfc show:*)`, `Bash(bfc reply:*)`, `Read`, `Grep`, `Glob` and a prompt that names `bfc prime thread <ULID>`; the turn's text is shown under the Thread while it runs.
- AC-6: Esc during a turn stops it and nothing is written; a failed turn shows its first error line and Enter starts it again; a turn that ends without a reply says so and Enter asks again.
- AC-7: After a turn whose agent ran `bfc reply`, the Discussion shows the reply under the Question marked as the AI's (`agent: claude-code`, author the git author of the clone), the Question is answered, and the app syncs.
- AC-8: On a selected open Question to `ai` with no turn running, the help line shows the key that starts a turn, and the key starts it; on other Messages the key is not shown.
- AC-9: `r` on a Message written by the AI shows "Question to ai" on the text line and, after Enter, writes a reply with `to: [ai]` and starts a turn for it.
- AC-10: Every new or changed view fits 80x24 with the help line on the bottom row; golden files show a running turn, a failed turn and the answered Thread.
- AC-11: ADR 0022 records the decisions in Context, and `docs/design.md` describes `bfc prime thread`, `bfc reply --to` and the turn in the Discussion.
