## Context

The Grill screen (`internal/tui/grill.go`) ends in three steps today: `f` (or `ctrl+f` in the answer line) runs the summary turn (`TurnSummary`) and the screen goes to `phaseEnded`; the author presses `w` to start the write turn (`TurnWritePlan`); when `plan.md` is already written (`GrillSnapshot.PlanWritten`) the screen first asks "plan.md is already written. Replace it with the agent's version? (y: yes, n: no)" and only a yes sets `GrillTurn.Force`. The adapter (`cmd/bfc/tuigrill.go`) builds the write turn's prompt: it points the agent to `bfc prime plan <id>` and, with `Force`, allows `bfc edit <id> --stdin --force`. `bfc prime plan` (`cmd/bfc/primeplan.go`) and the `write-plan` skill (`.beforecode/skills/write-plan/SKILL.md`) tell the agent to ask the author before it changes a written `plan.md`; that rule is right for a developer who asks for `plan.md` in the chat, not for the Grill. `docs/design.md` (Grill screen, "Finishing") describes the current flow.

Decisions (the author's request, with the recommended options):
- Finishing the Grill is the author's agreement to write or replace `plan.md`. No `w`, no y/n question, no question from the agent in the write turn.
- The summary turn stays and its text stays on the screen; the write turn starts by itself as soon as the summary turn ends without an error and without Esc.
- On a plan with a written `plan.md`, the write turn adapts it: it builds on the existing text, keeps every `AC-n` and `T-n` ID (a removed one leaves a gap, a new one takes the next unused number) and stores it with `--force`.
- The ask-first rule of `bfc prime plan` and the `write-plan` skill stays for use outside the Grill; the Grill's write prompt says that it does not apply there.
- An approved plan whose `plan.md` changes returns to review, as with every `bfc edit`.

## Approach

In `GrillScreen.endTurn`, when a `TurnSummary` ends normally, keep the summary and start `GrillTurn{Kind: TurnWritePlan, Force: m.snap.PlanWritten}` right away, so the screen goes from the summary straight to "writing plan.md". Remove the confirm state (`confirm`, the y/n line, the `Yes`/`No` keys where nothing else uses them). `w` stays only in `phaseEnded` after a write turn that was cancelled with Esc, to start it again, again without a question; Enter still retries a failed turn.

In the adapter, the `TurnWritePlan` prompt with `Force` says: `plan.md` is already written and shown by `bfc prime plan`; finishing the Grill is the author's agreement, so do not ask; adapt it to the Grill's answers, build on its text and keep every `AC-n` and `T-n` ID; check with `--check`, then store once with `bfc edit <id> --stdin --force`. Without `Force` the prompt stays as it is.

Record the change as a new ADR (the next free number; 0026 and 0027 are taken) and update `docs/design.md` so the Grill's "Finishing" describes the automatic write and the adapting of a written `plan.md`.

## Affected areas

- `internal/tui/grill.go`: `endTurn`, `press`, the view and the help bindings of the end of the Grill; `internal/tui/keys.go` if `Yes`/`No` lose their last use.
- `internal/tui/grill_test.go` and `internal/tui/testdata/TestGrill*.golden`: `TestGrillAsksBeforeReplacingPlanMd` is replaced by tests of the automatic write; goldens of the end of the Grill change.
- `cmd/bfc/tuigrill.go` (write prompt) and its tests.
- `docs/design.md`, a new ADR in `docs/adr/`.

## Out of scope

- The Grill's rounds, its Questions and options, skipping, and `f` with open Questions listing them first (ADR 0019).
- `bfc prime plan`, the `write-plan` skill and `bfc edit` outside the Grill: they keep asking before they replace a written `plan.md`.
- Gates and Approvals: what a changed `plan.md` does to an approved plan stays as it is.
- The session file and resume logic of the Grill.

## Tasks

- T-1: In the Grill screen, start the write turn by itself after the summary turn, with `Force` when `plan.md` is written; remove the y/n confirmation; keep `w` only to restart a cancelled write turn; update the tests and goldens.
- T-2: In the adapter, make the write prompt with `Force` adapt the written `plan.md` without asking, keeping its `AC-n` and `T-n` IDs; test the prompt.
- T-3: Record the decision in a new ADR and update the Grill's "Finishing" in `docs/design.md`.

## Acceptance criteria

- AC-1: In a Grill of a plan without `plan.md`, after `f` the summary turn runs and then the write turn starts with no other key; a `TurnWritePlan` turn without `Force` is requested.
- AC-2: In a Grill of a plan whose `plan.md` is written, after `f` the write turn starts with no other key and with `Force`; the screen never shows "Replace it with the agent's version?".
- AC-3: The summary text stays on the screen while the write turn runs.
- AC-4: Esc during the summary turn starts no write turn; Esc during the write turn leaves the screen in the ended state, where `w` starts the write turn again without any question; Enter retries a write turn that failed.
- AC-5: The write prompt with `Force` tells the agent not to ask the author, to adapt the written `plan.md` to the Grill's answers keeping every `AC-n` and `T-n` ID, and to store it with `bfc edit <id> --stdin --force`; without `Force` it allows no `--force`.
- AC-6: After the save the app returns to the plan detail on `plan.md`, as now.
- AC-7: `bfc prime plan` and the `write-plan` skill still tell an agent outside the Grill to ask before replacing a written `plan.md`.
- AC-8: `docs/design.md` and the new ADR describe the automatic write; `go test ./...` and `golangci-lint run` pass.
