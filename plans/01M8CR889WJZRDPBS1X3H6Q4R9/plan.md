## Context

In the TUI Grill, finishing (`f`, or `ctrl+f` in the answer line) while a Question waits writes only the agent's summary. The Question stays open, and every open Question blocks approval (`core.CheckOpenQuestions`). Today only `bfc reply` closes it. This plan adds a way to skip Grill Questions so that ending a Grill never leaves the plan blocked.

What the code already does: the Grill opens in every state that is not final (`core.CheckWritable`), so an `in-review` plan can reach it too. `GrillSnapshot.open` (`internal/tui/grill.go`) shows the first open Question of the last round, or else the oldest open one, one at a time. A Grill Question is a Message from an agent addressed to the plan author (`core.IsGrillQuestion`). Its answer is the first direct reply the author wrote without an agent (`core.GrillRounds`, `core.AnswerOf`, `firstAnswer`).

Decisions from the Grill:
- **Storage**: a skip is a reply by the Question's addressee without an agent. It has a new optional front-matter field `skipped: true` (added without a format bump, like `options`). Its body is a fixed text, or the author's reason when one is given. Older `bfc` versions read it as an answer, so it unblocks approval there too.
- **Finishing** with open Grill Questions first shows a confirmation that lists every open Grill Question of the plan. Confirming skips all of them; Esc goes back to the Question.
- **Skipping one Question**: a "Skip this Question" item comes after "Write my own answer" in the options. In the answer line (Questions without options) the key is `ctrl+x`.
- **Rounds and prompts**: a skip counts as answered when rounds are worked out. The next turn's prompt (`bfc prime grill`) marks the Question as skipped and tells the agent not to ask it again.
- **Answering later**: a later real answer by the author replaces the skip in `bfc show`, the Grill and the agent prompts.
- **CLI**: `bfc reply --skip <id> [-m <reason>]` is for people and refuses to run inside an agent, like the Gates. It refuses Questions that are not Grill Questions and people the Question was not addressed to.
- **Showing open Questions**: still one at a time, oldest open first, with a count such as "Question 2 of 4 open".
- **Plan detail**: when only Grill Questions block approval it says "Approval waits on n open Questions; g opens the Grill to answer or skip them". When any other Question blocks it, it says "Approval waits on n open Questions; tab to the discussion to answer them", replacing the `bfc show` hint.
- **Writing plan.md**: `bfc prime plan` lists skipped Questions under "Not decided in the Grill", and the `write-plan` skill tells the agent to turn each one into a stated assumption or an Out of scope line.
- **Grill in Claude Code**: when the author stops with Questions open, the `grill-intent` skill lists them with the `bfc reply --skip <id>` command for each, for the author to run.

Not decided in the Grill (round 3 is unanswered). These are assumptions; the author may change them before approving:
- Assumed: a skipped Question is answered later with `bfc reply` or by replying in the Discussion tab of the plan detail. The Grill shows only open Questions, not skipped ones.
- Assumed: the plan detail shows "n Grill Questions skipped" to everyone, and `bfc show` marks each skipped Question.
- Assumed: the decision is recorded in a new ADR 0019 (skipped Grill Questions), which amends ADR 0002 section 7 and ADR 0012.

## Approach

Put the rule in `core`, so that the CLI, the TUI and the prompts all agree. `Message` gains `Skipped bool`, encoded as `skipped: true`. `firstAnswer` and `AnswerOf` keep treating a skip as an answer, so `OpenQuestions` and `CheckOpenQuestions` need no change. A later non-skip reply by the same addressee wins over an earlier skip; a helper returns the answer and whether it is a skip. `core.GrillQuestion` gains `Skipped`, and `GrillRounds` counts a skip as the answer that ends a round. A new `core.CheckSkip` holds the rules: Grill Question only, addressee only, still open.

The write path is one function in `cmd/bfc` (next to `bfc reply` in `ask.go`). `bfc reply --skip` and the TUI adapter (`tuigrill.go`) both use it, so the TUI never copies it. The TUI gets a skip operation on its Grill interface, a confirmation phase in `GrillScreen`, the extra options item, the `ctrl+x` binding in `keys.go` and the "Question n of m open" count. The prompts (`bfc prime grill`, `bfc prime plan`) and the built-in skills render skipped Questions as described above.

Why this way: a reply keeps one path for Grill Messages (ADR 0012), needs no new Event type and works with older readers.

## Affected areas

- `internal/core/message.go`, `internal/core/grill.go`: the `Skipped` field, its encoding and parsing, answer precedence, `CheckSkip`, skips in rounds.
- `cmd/bfc/ask.go` (`bfc reply --skip`), `cmd/bfc/show.go`, `cmd/bfc/grill.go` and `cmd/bfc/primeplan.go` (prompts), `cmd/bfc/tuigrill.go`, `cmd/bfc/tui.go` (detail data: open Grill Questions, number skipped).
- `internal/tui/grill.go`, `internal/tui/detail.go`, `internal/tui/plans.go`, `internal/tui/keys.go`, golden files in `internal/tui/testdata/`.
- `.beforecode/skills/grill-intent/`, `.beforecode/skills/write-plan/` (the built-in copies embedded in the binary).
- `docs/design.md`, `docs/adr/0019-skipped-grill-questions.md` (new), notes in ADR 0002 section 7 and ADR 0012, `CONTEXT.md` (the term "skipped Question").

## Out of scope

- Withdrawing or skipping Questions outside the Grill: Questions from reviewers or agents during implementation still block approval until answered.
- Changing what blocks approval for non-Grill Questions.
- Answering Questions in the plan detail (bfc-mmst) and answer options (bfc-121s), beyond adding the skip item to the options.
- Showing skipped Questions again in the Grill.
- A new Event type or a data format version bump.

## Tasks

- T-1: Core: add `Message.Skipped` (`skipped: true`), its encoding and parsing, a later real answer winning over a skip, `CheckSkip`, and skips in `GrillRounds`, test first.
- T-2: CLI: `bfc reply --skip <id> [-m <reason>]`, refused inside an agent and for non-Grill Questions or other people; `bfc show` and `--json` mark skipped Questions; `bfc prime grill` marks them skipped and tells the agent not to ask them again.
- T-3: TUI Grill: the "Skip this Question" options item, `ctrl+x` in the answer line, the "Question n of m open" count, and the finish confirmation that lists and skips every open Grill Question (Esc goes back), through the adapter's shared skip function.
- T-4: TUI plan detail: the "g opens the Grill to answer or skip them" hint when only Grill Questions block approval, the "tab to the discussion to answer them" hint when any other Question does, and "n Grill Questions skipped".
- T-5: Prompts and skills: "Not decided in the Grill" in `bfc prime plan`, the `write-plan` instruction for it, and the `grill-intent` list of `bfc reply --skip` commands when the author stops.
- T-6: Docs: ADR 0019, the notes in ADR 0002 section 7 and ADR 0012, `docs/design.md` and `CONTEXT.md`.

## Acceptance criteria

- AC-1: A plan whose only open Question is a Grill Question, finished in the TUI Grill with the confirmation accepted, has no open Questions afterwards: `bfc submit` and `bfc approve` succeed as if the Question had not been asked.
- AC-2: After a skip, the Question's file has a reply by the author with `skipped: true` and no `agent`, and its body is the fixed text, or the reason given with `-m`.
- AC-3: `bfc show` and its `--json` output, and the Discussion tab, list a skipped Question marked as skipped by the author.
- AC-4: Pressing finish in the Grill while Grill Questions are open shows a confirmation that lists every open Grill Question of the plan. Esc returns to the Question without writing anything; confirming skips all of them.
- AC-5: In the Grill, "Skip this Question" comes after "Write my own answer" in the options, and `ctrl+x` in the answer line skips a Question without options. Either one goes on to the next open Question or the next round.
- AC-6: With several open Grill Questions, the Grill shows them one at a time, oldest open first, with "Question n of m open", and asks a new round only after each has been answered or skipped.
- AC-7: Opening the Grill again after a finish that skipped Questions does not show the skipped Questions. `bfc prime grill` lists them as skipped and tells the agent not to ask them again, and a skip ends a round as an answer does (`core.GrillRounds`).
- AC-8: A plan blocked only by an open Grill Question written before this change shows "g opens the Grill to answer or skip them" in the plan detail, and skipping the Question there unblocks the plan without the CLI. A plan blocked by any other open Question shows "tab to the discussion to answer them" instead, and no detail hint names `bfc show`.
- AC-9: A Question that is not a Grill Question still blocks approval. `bfc reply --skip` on it, by someone it was not addressed to, or inside an agent (`CLAUDECODE` set) exits 1 and writes nothing.
- AC-10: A real answer by the author written after a skip replaces the skip: `bfc show`, the Grill and the prompts show that answer and no longer call the Question skipped.
- AC-11: `bfc prime plan` lists skipped Questions under "Not decided in the Grill", and the built-in `write-plan` skill tells the agent to turn each into a stated assumption or an Out of scope line.
- AC-12: The built-in `grill-intent` skill tells the agent, when the author stops with Questions open, to list each open Question with its `bfc reply --skip <id>` command.
- AC-13: The plan detail shows "n Grill Questions skipped" when the plan has skipped Grill Questions.
- AC-14: Every changed TUI view fits 80x24, and `go test ./...`, `go test -race ./internal/tui` and `golangci-lint run` pass.
