---
title: "Agent SDK or claude -p: decide, and check that each session has its shell gate"
labels: [autonomy]
---

## The ask

"rozmyslam o prechode z claude -p na agent sdk. prosim spravne teraz analyzu a nazklade toho spravime issue a plan"

The analysis, with its measurements and sources, is in #359.

## Problem

- It is not decided whether `bfc` stays on `claude -p` or moves to the Claude Agent SDK. The analysis found that the SDK starts the same `claude` program over the same protocol, exists only for TypeScript and Python, and offers nothing it tried that Go could not reach. It recommends to stay.
- A session that `bfc` starts does not check that its shell gate is active. The gate comes from `.claude/settings.json` of the directory the session works in. Without it the session starts all the same.
- Claude Code announces that `-p` will start in bare mode by default, without a date. Bare mode runs no hooks and does not use the login of the subscription, and `bfc` needs both.

## Who it is for

- The maintainer, who has to know what the next work on agents builds on.
- Developers who let Crewmates work unattended and rely on the shell gate.

## How we know it worked

- An ADR says which way was chosen, why, and what would reopen it.
- A session whose shell gate is not active runs no command, and says why.
- A session has its gate also when the repository's settings lack it.

## Out of scope

- A live process for the conversation with the First mate (ADR 0044, #321).
- Adapters for other harnesses (#22).
- API keys and the monthly API credits.
