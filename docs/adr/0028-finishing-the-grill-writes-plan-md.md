# ADR 0028: Finishing the Grill writes or adapts `plan.md` without asking

Date: 2026-12-11. Status: accepted. Decided by the maintainer in plan bfc-agh0. Changes the "Finishing" of the Grill screen (issue #66, ADR 0012).

## Context

The Grill screen ended in three steps: `f` ran the summary turn and the screen showed "Grill finished"; the author pressed `w` to start the write turn; when `plan.md` was already written, the screen first asked "plan.md is already written. Replace it with the agent's version? (y: yes, n: no)", and only a yes let the agent use `bfc edit --stdin --force`. The author had already said what they wanted by finishing the Grill, so `w` and the question were two more keys for the same decision. `bfc prime plan` and the `write-plan` skill tell an agent to ask the author before it changes a written `plan.md`; that rule is right for a developer who asks for `plan.md` in the chat, not for the Grill, where the author has just answered every Question about it.

## Decision

1. **Finishing is the author's agreement.** Finishing the Grill (`f`, or `ctrl+f` in the answer line) agrees to write `plan.md`, or to replace the written one. No `w`, no y/n question, and no question from the agent in the write turn.
2. **The write turn follows the summary by itself.** As soon as the summary turn ends without an error and without Esc, the screen starts `GrillTurn{Kind: TurnWritePlan, Force: PlanWritten}`. The summary stays on the screen above "Claude is writing plan.md…".
3. **A written `plan.md` is adapted, not rewritten.** The write prompt with `Force` says that the ask-first rule of `bfc prime plan` and the `write-plan` skill does not apply here: the agent builds on the existing text, keeps every `AC-n` and `T-n` ID (a removed one leaves a gap, a new one takes the next unused number), checks it with `bfc edit <id> --stdin --check` and stores it once with `bfc edit <id> --stdin --force`. Without `Force` the prompt allows no `--force`.
4. **Esc and errors.** Esc during the summary turn starts no write turn. Esc during the write turn leaves the screen in the ended state with the summary, where `w` starts the write turn again, without a question; this is the only use of `w`. Enter retries a failed write turn with the same `Force`.
5. **Outside the Grill nothing changes.** `bfc prime plan`, the `write-plan` skill and `bfc edit` still ask before they replace a written `plan.md`. An approved plan whose `plan.md` changes returns to review, as with every `bfc edit`.

## Considered options

- **Keep `w` and the question.** Rejected: two more keys for a decision the author already took by finishing.
- **Drop the summary turn and write at once.** Rejected: the summary shows the author what was decided while `plan.md` is written.
- **Let the agent ask the author in the write turn.** Rejected: a headless turn has no one to answer, and the Grill's answers are the author's decisions.

## Consequences

- One key (`f`) takes the author from the last answer to `plan.md` on the plan detail.
- Finishing the Grill of an approved plan changes its `plan.md` and so sends it back to review; finishing is how the author asks for that.
- The `Yes`/`No` key bindings of the Grill are gone.
