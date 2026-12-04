---
title: "AI in Threads: Claude Code answers Questions addressed to ai"
labels: [phase-3]
---

## Problem

A person can address a Question to the AI today, with `bfc ask <id> --to ai` or by typing `ai` on the to line of the Discussion in the plan detail (#115). Nothing answers it. `bfc` starts no agent, and `bfc prime` does not list Questions to the AI, so an agent in the terminal does not know they exist. The Question stays open, and an open Question with an addressee keeps the plan from being approved.

So the only way to ask the AI about a plan is to open Claude Code and ask it there. The answer then stays in that person's session and never reaches the plan, where the rest of the team discusses it. GitHub issue #116, `docs/design.md` section 3 ("AI in Threads").

## Who it is for

- People reading or reviewing a plan who want the AI to explain or check something in a section or an acceptance criterion ("why is T-3 before T-2?", "does AC-4 cover the empty case?"), without leaving `bfc`.
- The rest of the team, who see the AI's answer in the Thread after a sync, like any other reply.
- Later, the desktop app (#83). It reads a plan and discusses it in comments and should answer Questions to the AI the same way, from the same instructions in the binary.

## How we know it worked

- A person sends a Question to `ai` from the Discussion. Claude Code answers it in the same Thread without the person leaving `bfc` or typing a command. The answer is visible in the plan detail and, after a sync, in another clone.
- The answer is a reply to that Question marked as written by an agent (`agent: claude-code`), so the Question counts as answered and no longer blocks approval.
- When the AI cannot answer, it asks the person back in the Thread instead of guessing.
- An agent working in the terminal sees the open Questions to the AI on the Current plan in `bfc prime` and can answer them with one command.
- How to answer a Question to the AI is printed by the binary (`bfc prime thread <ULID>`), so the TUI, an agent in the terminal and later the desktop app use the same instructions.

## Out of scope

- Answering automatically in the background, in CI, or without a person or an agent in the loop (no daemon, ADR 0008).
- Harnesses other than Claude Code (phase 4).
- The desktop app itself (#83).
- The AI changing the plan, its code or its state. It answers in the Thread and nothing else.
