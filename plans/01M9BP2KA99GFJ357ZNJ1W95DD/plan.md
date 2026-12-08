## Context

The desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #167) builds on the skeleton of plan `bfc-0nec`: a Wails v3 + Svelte + TypeScript app in `desktop/` that calls `bfc` only through `desktop/internal/bfccli` and lists a repository's plans. This slice opens one plan for reading, like the left and middle columns of the reference screen in #83 (`docs/references/desktop-plan-view.webp`): an outline, a header and the rendered document.

`bfc show <id> --json` gives `title`, `state`, `author`, `labels`, `intent` (with its YAML front matter), `plan` (null without `plan.md`) and `acceptance_criteria`. It has no creation time; the plan's ULID encodes it, but clients should not decode IDs, so this plan adds a `created` field to the CLI.

Heading anchors: `core.Headings` (`internal/core/anchor.go`) gives each heading of plan.md a GitHub-style slug, which Messages use as `plan.md#<anchor>`. The app gives each rendered heading the same anchor as its element id, so the discussion slice (`bfc-5p7g`) can point Messages at it.

## Approach

- CLI: `bfc show --json` gets `created`, the RFC 3339 time of the plan's `created` Event, documented in `docs/design.md`. Old clients ignore it.
- App, Go side: a service method `Plan(dir, id)` returning the decoded `bfc show --json`.
- App, frontend: clicking a plan in the list opens the plan view:
  - a header with created date, title, Plan state, author, and "You" when the author's email equals the current git author (`viewer` from plan `bfc-e7ma` when present; until then the header leaves "You" out);
  - a switch between **Plan document** and **Intent**, Plan document first; without `plan.md` only the Intent; the Intent's front matter is not shown (its title and labels are in the header);
  - Markdown rendered with `marked` and sanitised with `DOMPurify`: no raw HTML, scripts, event handlers or remote content run; links open in the system browser, never inside the app;
  - headings get the GitHub-style anchor (`github-slugger`) as id, the same rule as `core.Headings`; `AC-n` items of the Acceptance criteria section are marked so they stand out and get the id `AC-n`;
  - an outline column listing the shown document's headings, indented by level; clicking scrolls to the heading; the heading in view is highlighted while scrolling;
  - a back action to the plan list.
- Read only: no editing anywhere.

## Affected areas

- `cmd/bfc/show.go`: `created` in `showJSON`; `cmd/bfc/show_test.go`; `docs/design.md`.
- `desktop/`: the service method, the plan view, header, document switch, Markdown rendering and sanitising, outline, and their frontend tests; `desktop/frontend/package.json` (`marked`, `dompurify`, `github-slugger`).

## Out of scope

- The discussion panel, comments, Ask Claude and approve (later plans).
- Editing the Intent or the Plan document.
- Tabs, Tasks, Handoffs, checks and Findings of the plan.
- Themes beyond one light and one dark variant following the system setting.

## Tasks

- T-1: Add `created` to `bfc show --json` from the plan's `created` Event, with a test and the shape in `docs/design.md`.
- T-2: Add the plan view: open from the list, header (created, title, state, author), switch between Plan document and Intent, Markdown rendered and sanitised, heading anchors and marked acceptance criteria, back to the list; with frontend tests.
- T-3: Add the outline: headings of the shown document, scroll on click, highlight of the heading in view; with frontend tests.

## Acceptance criteria

- AC-1: `bfc show <id> --json` has `created`, the RFC 3339 time of the plan's `created` Event.
- AC-2: Opening a plan from the list shows its created date, title, state and author in the header, matching `bfc show`.
- AC-3: The Plan document and the Intent are both readable through the switch; headings, lists, code blocks, tables and links render as formatted text; the Intent's front matter is not shown.
- AC-4: A plan without `plan.md` opens on its Intent and offers no Plan document.
- AC-5: Each rendered heading of plan.md has as id the anchor `core.Headings` gives it (checked in a test on headings with punctuation, repeats and non-ASCII letters), and each acceptance criterion has the id `AC-n` and a visible marker.
- AC-6: `<script>`, inline event handlers and raw HTML in a plan document are not executed or rendered as HTML; a link opens in the system browser.
- AC-7: The outline lists every heading of the shown document in order; clicking one scrolls it into view; the highlighted entry follows the scroll position.
