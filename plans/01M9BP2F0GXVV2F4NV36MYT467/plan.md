## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #174) reaches plans only through `bfc … --json` (ADR 0008). For its discussion panel it needs three things the CLI lacks today:

1. **A plain comment.** `bfc ask` refuses to run without `--to` (`cmd/bfc/ask.go`), so from the CLI every new Thread is a Question. The data format already allows a Message that addresses nobody, and the TUI writes one when its `to` line is left empty (`docs/design.md`, Plan detail, discussion tab). Decided in the Grill: a new command **`bfc comment`**; `bfc ask` keeps meaning "a Question to someone".
2. **The AI turn outside the TUI.** A Question to `ai` is answered only when the TUI starts a thread turn (`cmd/bfc/tuithread.go`, ADR 0022): Claude Code headless with the prompt from `threadPrompt`, the tools in `threadTools`, run in the clone, replying through `bfc reply`. Decided in the Grill: a new command **`bfc answer <ULID>`** runs that same turn.
3. **The refs a Message may point at.** To comment on or ask about a heading, the app needs the exact `plan.md#<anchor>` that `core.Headings` computes; recomputing slugs in TypeScript would drift. The TUI already builds this list (`refChoices` in `cmd/bfc/tui.go`).

## Approach

- `bfc comment <id> [--ref <ref>] [-m <text>] [--json]`: builds the Message with `newMessage(nil, ref)` and writes it with `writeMessage(cmd, s, v, "comment", m, false)`, the same path as `bfc ask`; text from `-m` or stdin through `messageText`; output through `printMessage`, so `--json` has the `bfc ask --json` shape. Being no Question, it is never open and never blocks approval; replies keep using `bfc reply`.
- `bfc answer <question-ULID> [--json]`: move the body of `tuiThread.Turn` (find the Message, load the plan, locate the clone root, read the configured command, start `claude.New(...).Run` with `threadPrompt` and `threadTools`) into one function that both the TUI adapter and the new command call; no copy. The command first refuses a ULID that is not an open Question to `ai` (not found, not a Question, not to `ai`, already answered), runs the turn to its end, re-reads the Messages and prints the reply the agent wrote (`--json`: the Message shape of `bfc ask --json`), or fails when the turn ended without a reply. Agent errors and a missing `claude` binary become a clear error and a non-zero exit. The agent's streamed text goes to stderr so a client can show progress while stdout stays JSON. It is not listed in `bfc prime`: agents answer Questions themselves, a person or client starts this command.
- `bfc show --json` gets `refs`: an array of `{"label", "ref"}` from `refChoices` (without the "whole plan" entry, whose ref is empty), so clients offer exactly the refs `core.CheckRef` accepts.
- Document `bfc comment`, `bfc answer` and the `refs` field in `docs/design.md` next to `bfc ask` / `bfc reply` and the `bfc show --json` shape.

## Affected areas

- `cmd/bfc/comment.go` (new) and `cmd/bfc/answer.go` (new), registered in `cmd/bfc/root.go`.
- `cmd/bfc/tuithread.go`: the turn's setup moves into a shared function used by `tuiThread.Turn` and `bfc answer`.
- `cmd/bfc/show.go`: the `refs` field of `showJSON`.
- Tests: `cmd/bfc/comment_test.go`, `cmd/bfc/answer_test.go` (with `fakeClaude` from `grillturn_test.go`), `cmd/bfc/show_test.go`; existing `tuithread_test.go` keeps passing.
- `docs/design.md`: the command and `--json` sections.

## Out of scope

- The desktop app itself.
- Changing `bfc prime thread`, the tools a thread turn may use, or how the agent writes its reply.
- Comments in the TUI (it already writes a Thread without a Question) and any change to `bfc ask` or `bfc reply`.
- Pushing: like `bfc ask`, the new commands write locally; the next sync shares them.

## Tasks

- T-1: Add `bfc comment <id> [--ref] [-m] [--json]` writing a Message without addressees through `writeMessage`, with tests (stored, listed in `bfc show`, not in `open_questions`, bad `--ref` refused, `--json` shape) and its entry in `docs/design.md`.
- T-2: Move the thread turn's setup out of `tuiThread.Turn` into a shared function and add `bfc answer <ULID> [--json]` on top of it, with tests using `fakeClaude` (reply printed, refusals for a non-Question, a Question not to `ai`, an answered Question, a turn without a reply, a missing `claude`) and its entry in `docs/design.md`.
- T-3: Add `refs` to `bfc show --json` from `refChoices`, with a test and the shape in `docs/design.md`.

## Acceptance criteria

- AC-1: `bfc comment <id> -m "text" --ref plan.md#approach --json` stores a Message with no `to` and that ref, and prints it in the shape of `bfc ask --json`.
- AC-2: A comment appears in `bfc show <id> --json` under `messages` and not under `open_questions`, and does not keep `bfc approve` from approving.
- AC-3: `bfc comment` with a ref that `core.CheckRef` rejects, or on a closed or done plan, fails with an error and writes nothing.
- AC-4: `bfc answer <ULID> --json` on an open Question to `ai` runs Claude Code with the same prompt and allowed tools as the TUI and prints the reply Message the agent wrote; afterwards the Question is answered.
- AC-5: `bfc answer` fails with a clear message and non-zero exit for a ULID that is not a Message, a Message that is not a Question, a Question not addressed to `ai`, an already answered Question, a turn that ends without a reply, and a missing `claude` command.
- AC-6: The TUI's thread turn and `bfc answer` start the agent through one shared function; `tuithread_test.go` passes unchanged.
- AC-7: `bfc show <id> --json` has `refs` listing `intent.md`, every heading of plan.md as `plan.md#<anchor>` and every `plan.md#AC-<n>`, each with a label, and every listed ref is accepted by `bfc ask --ref` and `bfc comment --ref`.
- AC-8: `docs/design.md` documents `bfc comment`, `bfc answer` and the `refs` field.
