## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #175) lets a developer ask Claude Code about a part of the plan while reviewing ("Agent Asks" in the reference screen). It builds on the plan view of `bfc-9gfj` (heading and `AC-n` ids) and the discussion panel and sync of `bfc-5p7g`, and uses the CLI of plan `bfc-xvv2`: `bfc ask <id> --to ai [--ref] -m … --json` stores the Question, and `bfc answer <ULID> [--json]` runs the same headless Claude Code turn the TUI runs (ADR 0022), streams the agent's text on stderr and prints the reply Message on stdout.

A Message's `ref` can only be `intent.md`, `plan.md`, `plan.md#<heading anchor>` or `plan.md#AC-n` (`core.CheckRef`); there is no ref to an arbitrary piece of text or to a heading of the Intent.

The TUI's behaviour is the model (`docs/design.md`, Plan detail, discussion tab): one turn at a time per plan, its text streams under the Thread, stopping it writes nothing, a failure or a turn without a reply can be retried, a reply to an AI Message addressed to `ai` asks again.

## Approach

- **Asking.** In the plan view, a heading or criterion's hover menu and a text selection's popup offer "Ask Claude"; the panel also has "Ask Claude about the plan". The question box opens in the panel with the ref shown:
  - a heading or criterion: `--ref plan.md#<anchor>` or `plan.md#AC-n`;
  - a text selection: the ref of the nearest heading or criterion above it (`intent.md` in the Intent), and the selected text quoted at the top of the body as a Markdown blockquote, so Claude and readers see what was meant;
  - the whole plan: no ref.
  The app writes the Question with `bfc ask <id> --to ai … --json`, then starts `bfc answer <ULID> --json`.
- **The turn.** The Go side runs `bfc answer` as a cancellable subprocess and forwards stderr lines to the frontend as events; the Thread shows "Claude is answering…" with the streamed text. On success the reply Message replaces the streamed text and the app syncs. Stop kills the process and writes nothing. On failure (non-zero exit) the Thread shows bfc's first error line with Retry, which runs `bfc answer` again on the same Question. A missing `claude` command is reported as such, with a pointer to install Claude Code. One turn runs at a time per plan; while it runs, other Ask Claude actions are disabled with the reason.
- **Follow-ups.** Reply on a Message written by the AI offers "Ask Claude again": `bfc reply <ULID> --to ai -m … --json`, then `bfc answer` on the new Question.
- **Questions from elsewhere.** An open Question to `ai` that no turn is answering (asked in another clone or the CLI) shows "Answer with Claude", which runs `bfc answer` on it.
- Closing the plan view or the window stops a running turn first.

## Affected areas

- `desktop/`: Ask Claude actions in the plan view and panel, the question box with ref and quote, the turn runner (subprocess with stderr events and cancel) in Go, the Thread's running, failed and retry states, and their Go and frontend tests.

## Out of scope

- Any change to the CLI, `bfc prime thread`, the tools the turn may use, or the agent's prompt.
- Claude changing the plan or code; it only replies (ADR 0022).
- Other agents or models, and several turns at once on one plan.
- New ref forms for a piece of text or an Intent heading.

## Tasks

- T-1: Add the Ask Claude entry points (heading or criterion, text selection with quote, whole plan) and the question box that writes the Question to `ai` with the right ref through `bfc ask`; with frontend tests for the ref and body chosen in each case.
- T-2: Add the turn runner: `bfc answer` as a cancellable subprocess, streamed stderr to the Thread, reply on success, stop, failure with Retry, missing `claude`, one turn per plan, stop on close; with Go tests against a fake `bfc`.
- T-3: Add follow-ups ("Ask Claude again" on AI Messages through `bfc reply --to ai`) and "Answer with Claude" on open Questions to `ai` without a running turn; with frontend tests.

## Acceptance criteria

- AC-1: Choosing Ask Claude on a heading of plan.md stores a Question with `to: [ai]` and `ref: plan.md#<that anchor>`, and Claude's reply appears in its Thread without leaving the app.
- AC-2: Asking about a text selection stores the selected text as a blockquote at the top of the Question's body and the ref of the nearest heading or criterion above it (`intent.md` in the Intent).
- AC-3: While the turn runs, the Thread shows that Claude is answering and the streamed text; afterwards it shows the reply Message, and a second clone sees Question and reply after sync.
- AC-4: Stop ends the turn and nothing is written; the Question stays open and can be answered with Claude again.
- AC-5: A failed turn shows bfc's error and Retry; Retry runs `bfc answer` on the same Question without asking it again.
- AC-6: Without the `claude` command, asking shows that Claude Code is not installed, and the app does not hang.
- AC-7: "Ask Claude again" on an AI Message writes a reply addressed to `ai` and starts a turn for it; an open Question to `ai` from another clone can be answered with "Answer with Claude".
- AC-8: Only one turn runs per plan at a time; closing the plan view or the window stops a running turn.
