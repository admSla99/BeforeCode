# ADR 0022: The AI answers Questions to ai in their Thread

Date: 2026-12-06. Status: accepted. Decided by the maintainer in plan bfc-mraj (issue #116).

## Context

A person can address a Question to the AI with `bfc ask <id> --to ai` or from the Discussion in the plan detail (#115), but nothing answered it: `bfc` started no agent, and `bfc prime` did not list such Questions, so an agent in the terminal did not know of them. The Question stayed open and blocked approval. Asking the AI in a Claude Code session instead left the answer in that session, away from the plan where the team discusses it.

Agents use the `bfc` CLI and get their instructions from the binary; there is no daemon (ADR 0008). The TUI Grill already runs Claude Code headless and never records an answer from the agent's text (ADR 0012). The data format allows a Message with both `to` and `reply_to` (ADR 0002 section 7), and `core.OpenQuestions` already counts a reply with `agent` set as the answer to a Question to `ai`.

## Decision

1. **The instructions come from the binary.** `bfc prime thread <message-ULID>` prints the `answer-thread` skill (the repository's `.beforecode/skills/answer-thread/SKILL.md` wins over the built-in one), then the plan's Short ID, title and state, the text the Question's `ref` points to (its own ref, else that of the Thread's first Message), the whole Thread oldest first with who wrote each Message and which Questions are open, and the command `bfc reply <ULID>`, within 8 kB. A ULID that is not an open Question to `ai` prints a note and exits 0. The TUI, an agent in the terminal and later the desktop app (#83) use the same instructions.
2. **`bfc prime` lists the open Questions to `ai`** of the plan it shows, each with `bfc prime thread <ULID>`, so an agent in the terminal answers them with one command.
3. **The turn starts right after the Question is sent** from the Discussion, without a key. Its text streams under the Thread, Esc stops it and nothing is written, a failure shows its first line with Enter to try again, and a turn that ends without a reply says so with Enter to ask again. `A` on a selected open Question to `ai` that came from the CLI or another clone starts a turn for it.
4. **One turn at a time, owned by the plan detail**, like the Grill's turn and unlike the implementation run, which the app owns (ADR 0020): a turn is short and its text belongs under the Thread on the screen. Leaving the plan detail stops it.
5. **Every turn is a new Claude Code session**, prompted with "Answer Question <ULID> on plan <id>: run `bfc prime thread <ULID>` and follow it". The Thread on the plan is the memory; `bfc prime thread` prints all of it. No session is kept.
6. **The AI writes only its reply.** The allow list is `Bash(bfc prime:*)`, `Bash(bfc show:*)`, `Bash(bfc reply:*)` and the read-only `Read`, `Grep`, `Glob` over the repository, so it can answer questions about the code. It changes no plan, document, code or state and asks no new Question with `bfc ask`. When it cannot answer, it says in its reply what it needs.
7. **The agent writes the reply, never the TUI** (the rule of ADR 0012): it runs `bfc reply <Question-ULID>` in the person's clone, so the reply's author is that clone's git author, with `agent: claude-code`. The first direct reply from an addressee answers a Question, as before, so the answered Question no longer blocks approval. After a turn that replied, the app syncs and the detail reloads.
8. **A follow-up is a reply that asks.** `bfc reply <ULID> --to <email|ai>...` writes a reply that is also a Question in the same Thread, with the addressees checked like `bfc ask`. In the Discussion, a reply to a Message the AI wrote is a Question to `ai` ("Question to ai: " on the text line) and starts a turn for it.
9. **Keys.** The reply key of the Discussion stays Enter, not `r`: `r` is request changes and `q` quit on the plan detail. The key that starts a turn is `A` ("ask ai"), shown only on an open Question to `ai` while no turn runs.

## Considered options

- **Start a turn only on a key.** Rejected: a Question to `ai` sent from the Discussion is a request to answer it now.
- **Resume one Claude Code session per Thread**, like the Grill. Rejected: the Thread is short and already on the plan, a new session from `bfc prime thread` sees replies from other clones, and no session file is left to clean up.
- **Record the answer from the agent's text in the TUI.** Rejected for the reason of ADR 0012: the agent's text is not the reply the person would accept as written; the agent writes its reply with `bfc reply`.
- **Let the app own the turn**, like the implementation run. Rejected: the run works for minutes without the screen, a thread turn answers one Question on the screen where it was asked.

## Consequences

- A Question to `ai` sent from another clone or the CLI waits until someone presses `A` on it or an agent in the terminal answers it; nothing answers it in the background (ADR 0008).
- `tui.Plans.Ask` and `tui.Plans.Reply` return the ULID they wrote, and `Reply` takes addressees.
- Only Claude Code answers (phase 4 adds other harnesses); the desktop app (#83) can reuse `bfc prime thread`.
