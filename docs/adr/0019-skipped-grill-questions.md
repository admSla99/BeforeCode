# ADR 0019: The author can skip a Grill Question; a skip is a reply marked `skipped: true`

Date: 2026-11-29. Status: accepted. Decided by the maintainer in plan bfc-jzrd. Amends ADR 0002 section 7 (an optional `skipped` field on Messages) and ADR 0012 (finishing the TUI Grill with open Questions).

## Context

In the TUI Grill, finishing (`f`, or `ctrl+f` in the answer line) while a Question waited wrote only the agent's summary. The Question stayed open, and every open Question blocks approval (`core.CheckOpenQuestions`). Only `bfc reply` closed it, so ending a Grill early left the plan blocked, and the plan detail pointed to `bfc show`, a CLI the author of a TUI Grill may never use.

## Decision

1. **A skip is a reply.** Skipping a Grill Question writes a direct reply by the Question's addressee without `agent`, with the new optional front-matter field `skipped: true`. Its body is the fixed text "Skipped in the Grill.", or the author's reason when one is given. The field is added without a format bump, like `options` (ADR 0017); an older `bfc` reads the skip as an answer, so it unblocks approval there too.
2. **A skip answers the Question.** `core.OpenQuestions`, `core.AnswerOf` and `core.CheckOpenQuestions` count it as the answer, so a skipped Question no longer blocks approval.
3. **A later real answer wins.** When the addressee answers after a skip, that answer replaces the skip: the answer of a Question is its first direct answering reply that is not a skip, else its first skip. `bfc show`, the Grill and the prompts show that answer and no longer call the Question skipped.
4. **Rounds.** A skip ends a Grill round as an answer does (`core.GrillRounds`). A real answer that later replaces a skip does not move the round boundary: the first reply decides it.
5. **Who may skip.** Only a Grill Question (by an agent, to the plan author), only while it is open, and only by a person it is addressed to (`core.CheckSkip`). `bfc reply --skip <id> [-m <reason>]` is for people and refuses to run inside an agent, like the Gates. A Question from a reviewer or from an agent during implementation cannot be skipped and still blocks approval until it is answered.
6. **The TUI Grill.** A Question with options lists "Skip this Question" after "Write my own answer"; in the answer line `ctrl+x` skips. Open Questions are shown one at a time, oldest first, with "Question n of m open". Finishing while Grill Questions are open first lists them all; Enter skips every one, then the summary turn runs; Esc goes back to the Question without writing anything. The Grill never shows a skipped Question again.
7. **Prompts.** `bfc prime grill` marks a skipped Question "skipped by the author; do not ask it again", and the next round's turn prompt says the same. `bfc prime plan` lists the skipped Questions under "Not decided in the Grill", and the `write-plan` skill turns each into a stated assumption or an Out of scope line. When the author stops a Grill in Claude Code with Questions open, the `grill-intent` skill lists each with its `bfc reply --skip <id>` command, for the author to run.
8. **The plan detail** says "Approval waits on n open Questions; g opens the Grill to answer or skip them" to the plan author while Grill Questions are open and the Grill is available. A reviewer kept from approving only by Grill Questions reads "…; the author answers or skips them in the Grill", since only the author may skip; when any other Question blocks, "…; tab to the discussion to answer them". It shows "n Grill Questions skipped" when there are any, and the Discussion marks a skipped Question "skipped by <name>".

## Considered options

- **A new Event type, or a format version bump.** Rejected: a reply keeps one path for Grill Messages (ADR 0012), needs no new Event and works with older readers.
- **Withdrawing the Question** (a Message or Event that removes it). Rejected: Messages are append-only, and the record should say the author chose not to decide.
- **Finishing without asking.** Rejected: the author should see which decisions they leave open before they are recorded as skipped.
- **Skipping any Question.** Rejected: a Question from a reviewer is a request to that person; only the Grill's own Questions are the author's to skip.

## Consequences

- `bfc wait` (and `bfc ask --wait`) prints a skip as "Skipped <id> by <email>: not decided; …", never as an answer, so an agent grilling outside the TUI does not take the reason for a decision.
- A skipped Question is answered later with `bfc reply` or in the Discussion tab of the plan detail, not in the Grill, which shows only open Questions.
- `bfc show --json` gives the skip reply `"skipped": true` and the skipped Question `"skipped_by"`, the author of the skip.
- `writeSkip` in `cmd/bfc` is the one write path; the CLI and the TUI adapter both use it.
