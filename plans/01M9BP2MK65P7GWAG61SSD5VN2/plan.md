## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #171) lets developers discuss a plan in the right panel of the reference screen (`docs/references/desktop-plan-view.webp`). It builds on plan `bfc-0nec` (app, `bfc` runner) and `bfc-9gfj` (plan view with heading ids and `AC-n` ids), and uses the CLI from plan `bfc-xvv2`: `bfc comment <id> [--ref] -m … --json` for a comment that addresses nobody, and `refs` in `bfc show --json` listing every ref a Message may carry.

The discussion is stored as Messages (ADR 0002 section 7): a Message without `reply_to` starts a Thread; a Message with `to` is a Question, open until answered; `ref` points at `intent.md`, `plan.md`, `plan.md#<anchor>` or `plan.md#AC-n`. `bfc show --json` gives `messages` (each with `id`, `author`, `at`, `agent`, `to`, `reply_to`, `ref`, `options`, `recommended`, `skipped`, `body`, `answered`, `skipped_by`) and `open_questions`. The TUI's discussion tab (`docs/design.md`, Plan detail) shows the same data and is the model for order and wording: Threads in the order of their first Message, replies nested, stale refs marked.

Sync: the TUI pulls and pushes the plans ref in the background every `config.DefaultSyncInterval` (15 s) and after each write. The app does the same through `bfc sync`; it does not read `.beforecode/config.yaml` itself.

## Approach

- **Panel.** A right column "Discussion" next to the plan view, rendered from `bfc show --json`: Threads in order of their first Message, replies nested under the Message they reply to; each Message shows author (and harness for an agent, e.g. "AI · claude-code"), relative time, `to`, and its ref as a chip. Questions show open / answered / skipped; Grill Questions show their options with the recommended one marked. Bodies are Markdown, rendered and sanitised like the plan. A plan without Messages shows an empty state: "Discuss this plan with your team and ask Claude about any part of it."
- **Refs in the document.** Each heading or criterion with Messages gets a small count marker in the plan view; clicking a ref chip scrolls the document to it (`intent.md` switches to the Intent). A ref that is not among the plan's current `refs` is shown as stale and does not scroll.
- **Comment.** A text box at the bottom of the panel writes a comment on the whole plan (`bfc comment <id> -m … --json`). Selecting a heading or criterion in the document ("Comment on this" in its hover menu, or the outline's context menu) pre-fills the ref (`--ref`), shown above the box with a way to clear it. Refs offered are exactly those in `refs`.
- **Reply and ask a person.** Each Message has Reply (`bfc reply <ULID> -m … --json`). An optional "Ask" field takes email addresses; with it a new Thread is written with `bfc ask <id> --to … [--ref] -m … --json` and a reply with `bfc reply --to …`. Errors from `bfc` (unknown address, closed plan) are shown under the box and the text is kept.
- **Sync.** A Go-side loop per open repository runs `bfc sync` when a repository opens, every 15 s while the window is focused, on a refresh button and right after each write; after a sync that changed the plans ref, the list, the plan and the panel reload (compare the tip from `bfc list --json`'s `last_activity` values or re-read the open plan). A status line shows "synced Ns ago" or the first line of the error. A failed sync (offline, a conflict) does not block reading or writing; a conflict says to resolve it with `bfc sync` in the terminal or the TUI.
- Writes go to the local ref first; the new Message is shown as soon as the command returns.

## Affected areas

- `desktop/`: the discussion panel, comment and reply boxes, ref chips and document markers, the sync loop and status, their service methods (`Comment`, `Reply`, `Ask`, `Sync`) over `desktop/internal/bfccli`, and their Go and frontend tests.

## Out of scope

- Ask Claude and Questions to `ai` (plan `bfc-x8ak`); the panel shows existing AI Messages read only.
- Skipping Grill Questions, Grill rounds, approve (plan `bfc-gq0j`) and other Gates.
- Editing or deleting Messages, text selection below heading level as a ref, notifications, a realtime server.
- Reading the sync settings of `.beforecode/config.yaml`.

## Tasks

- T-1: Add the read-only discussion panel: Threads and nested replies from `bfc show --json`, Question status, Grill options, ref chips with stale marking and scroll-to, document markers, the empty state; with frontend tests on a fixture of `bfc show --json` output.
- T-2: Add writing: comment on the plan or on a selected heading or criterion through `bfc comment`, reply through `bfc reply`, optional addressees through `bfc ask --to` / `bfc reply --to`, errors under the box; with Go tests against a fake `bfc` and frontend tests.
- T-3: Add the sync loop and status: `bfc sync` on open, every 15 s while focused, on refresh and after each write, reload after changes, offline and conflict handling; with Go tests against a fake `bfc`.

## Acceptance criteria

- AC-1: For a plan with Threads, the panel shows every Message of `bfc show --json` once, Threads in the order of their first Message and replies under the Message they reply to, with author, time, `to` and ref.
- AC-2: Open Questions are visibly marked; answered and skipped ones say so; a Grill Question lists its options with the recommended one marked.
- AC-3: A plan without Messages shows the empty state that explains the panel.
- AC-4: A comment written on a selected heading in the app is stored with `ref: plan.md#<that heading's anchor>` and no `to`, and appears in `bfc show` of a second clone after both sync.
- AC-5: A reply written in the app appears under its Message; a reply to an open Question addressed to the current user makes it answered.
- AC-6: A Message written in a second clone appears in the app within one sync interval (15 s) while the window is focused, without a restart.
- AC-7: Clicking a ref chip scrolls the document to that heading or criterion; a ref that plan.md no longer has is marked stale.
- AC-8: With the remote unreachable, the app shows the sync error, keeps showing the plan and the panel, and still writes comments locally; the next successful sync pushes them.
- AC-9: A `bfc` error on a write (for example an unknown addressee) is shown under the box and the typed text is kept.
