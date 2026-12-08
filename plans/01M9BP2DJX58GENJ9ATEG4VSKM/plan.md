## Context

Phase 6 of `docs/design.md` (section 7 roadmap, line "6. Web and server (later)") promises a web view for clients. The team decided instead on a desktop app for **reviewing** plans (GitHub #83, #164). This plan records that decision only in documents; no code changes. Later plans build on it: `bfc-xvv2` and `bfc-e7ma` (CLI), `bfc-0nec`, `bfc-9gfj`, `bfc-5p7g`, `bfc-x8ak`, `bfc-gq0j` (the app).

Decisions to record (from the triage of #83 and the Grill of this plan):

- Purpose: review. The app shows a plan's Intent and Plan document, lets developers discuss it (comments and replies, on the whole plan or one part of it, as Messages and Threads, ADR 0002), lets a developer ask Claude Code about a part of the plan (a Question to `ai` answered by a thread turn, ADR 0022), and lets a reviewer approve with an optional note.
- Approve is the only Gate in the app. Submit, request changes, withdraw, close, done, creating or editing plans, Tasks, Claims, implementation, plan check and setup stay in the TUI and CLI.
- Built with Wails v3 (fall back to v2 only if v3 has no stable release when `bfc-0nec` starts) and a Svelte + TypeScript frontend.
- It reads and writes plans only through the `bfc` CLI with `--json`, run as a subprocess (ADR 0008). It never imports `internal/store` or `internal/index` and never writes the plans ref itself. What it needs that the CLI cannot do yet is added to the CLI first: `bfc comment` and `bfc answer <ULID>` (`bfc-xvv2`), an `actions` field in `bfc show --json` and `bfc approve -m` (`bfc-e7ma`).
- It is a separate binary in `desktop/`, a Go module of its own, so `bfc` stays one static binary built with `CGO_ENABLED=0` and its `go.mod` gets no Wails dependency.
- The sync server, stricter identity, GitLab and multi-repository plans stay in #24 and are not part of this work.

## Approach

Write one ADR, `docs/adr/0026-desktop-review-app.md`, in the style of the existing ADRs (Status, Context, Decision, Consequences), giving each decision above with its reason: why a desktop app and not a web view (no server to host, runs as the developer with their git identity and their `claude`), why only review (the TUI stays the full client; a second full client doubles every rule), why only through the CLI (ADR 0008: one writer of the ref, the `core.Check*` rules applied in one place), why approve is the one Gate (review ends in an Approval; ADR 0011 holds because the app runs as a person), why a separate module.

Then bring the other documents in line with it, changing only the lines that mention the web view or that list the layout and terms.

## Affected areas

- `docs/adr/0026-desktop-review-app.md` (new).
- `docs/design.md`: the Users row of section 2 ("a web view comes later"), the paragraph after the architecture diagram ("A sync server and a web view can be added later"), and the phase 6 row of the roadmap with its exit criterion.
- `CLAUDE.md`: a line in "Decisions that are settled" and `desktop/` in "Package layout (target)".
- `CONTEXT.md`: the term **Desktop app**.

## Out of scope

- Any code of the app or the CLI.
- The sync server, stricter identity, GitLab and multi-repository plans of phase 6 (#24).
- README changes; the app is documented when it can be installed.

## Tasks

- T-1: Write `docs/adr/0026-desktop-review-app.md` with every decision in Context and its reason; update `docs/design.md` (Users row, the paragraph after the architecture diagram, the phase 6 roadmap row with the exit criterion: a developer reviews a plan in the desktop app, discusses it with another developer, asks Claude Code about a part of it and approves it), add the settled decision and `desktop/` to `CLAUDE.md`, and add **Desktop app** to `CONTEXT.md`.

## Acceptance criteria

- AC-1: `docs/adr/0026-desktop-review-app.md` exists and states: the review purpose, approve as the only Gate in the app, Wails v3 with Svelte + TypeScript, access only through `bfc … --json`, the separate `desktop/` module, and #24's other items as out of scope, each with a reason.
- AC-2: `docs/design.md` no longer says a web view comes in phase 6; its phase 6 roadmap row names the desktop app, its exit criterion and links ADR 0026.
- AC-3: `CLAUDE.md` lists the desktop app under "Decisions that are settled" and `desktop/` in the package layout, both pointing to ADR 0026.
- AC-4: `CONTEXT.md` defines **Desktop app**, and the ADR, `docs/design.md` and `CLAUDE.md` use that exact term.
