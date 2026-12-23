## Context

Slice 1 of the new design of the Desktop app (#330), which has the rules of the look, the table of where today's things go and the link to the prototype the maintainer chose. Read #330 and open the prototype before you start. Its code is not reused.

Start after `bfc-efwv` is merged (pull request #329): it moves the app to `desktop/` and adds the bar for an update. The paths below are those after it.

What is there today:

- `App.tsx` shows three tabs (Inbox, Plans, Conversation) or an open plan, and the Tasks pane beside them. `lib/app.ts` holds the state and is tested without React. `lib/work.ts` decides the group of a plan from its Plan phase.
- The data is enough: `bfc inbox --json` has what waits for the developer, `bfc work --json` the phase and Tasks of each plan, `bfc list --json` all plans that are not closed, and `bfc firstmate log --json` the finished turns with what the First mate did.
- `bfc work` does not know that a draft waits for its author to answer or submit, or that a plan in review waits for this reviewer. Only the Inbox does.
- `bfc firstmate` keeps the developer's message word for word as proof for a Gate (ADR 0049), so the app never adds anything to it.

Decided in #330: colour only for what waits for the developer or failed; system type; each thing once; light and dark; no new Gate.

Assumed, not grilled:

- The look follows the system, as today; the choice of it comes with Settings (slice 5).
- An approved plan that nobody started waits for its author: it needs a `bfc run`, or the First mate.
- Every open Question is a card in the conversation, also those of a Grill. Slice 3 moves the Grill to the plan's page.
- Submit and approve move from the Inbox to the plan's page, one click further.
- The menu keeps the last 5 repositories.

## Approach

- **The look**: `style.css` keeps the names of shadcn/ui and gets the values of the prototype: ink, greys, hairlines and one warning colour for each look. Blue as the accent and green for success go. The components in `components/ui` are restyled once, and views name no colour of their own.
- **The list on the left** has "First mate", then the groups Working, Waits for you, Waits for others, Drafts and Done of the last 7 days. One function without React decides the group from both answers of `bfc`, the first that matches: Done; Waits for you, when the Inbox has a Question, Finding, review, submit or merge of the plan, or its phase waits on the viewer; Working, also when it is queued; Waits for others; Drafts. A row has the title and at most one short word or number: the Tasks done of all, the open Questions, or "Queued". A search finds every plan of `bfc list` by title or ID.
- **The conversation** is the start screen: the turns of the log, then the messages that run or wait, then a card for each thing that is decided there. A Question has its options, an own answer and, in a Grill, Skip; it says its plan and leads to it. A merge leads to the pull request in the browser. A Finding leads to its plan and says that accepting it happens in the TUI. The oldest Question is open and the others say how many follow. What the First mate did in a turn stays in a fold. Only the last 50 turns are drawn at first.
- **The text box** is at the bottom of every page. Sending goes to the conversation. While a turn runs, a line says so and Stop takes the place of Send.
- **The menu under the repository's name** has the last repositories, Open repository, the version of `bfc`, and the last sync with Sync now. A failed sync shows as a word beside the name, with its reason in the menu. The offer of an update is at the bottom of the list.
- **The plan's page** keeps its two documents, outline, Discussion, Ask Claude and Gates, in the new look. New on it, from `bfc work`: one line for the phase, its command with Copy, and the Tasks and steps with their state, holder and since when. Its rebuilding is slice 3.
- **States without content**: no `bfc`, no repository, a folder that is no clone, no plan yet. Each says what to do next, with its one action.
- **Removed**: the tabs, the Inbox view, the plan table, the Conversation tab, the Tasks pane with its rail and its setting.

## Affected areas

- `desktop/src/renderer/src`: `style.css`, `App.tsx`, `components/ui`, `lib` (`app.ts`, `work.ts`, `firstmate.ts`, new modules for the groups and the conversation), all of `views`.
- `desktop/src/main` (`settings.ts`, `service.ts`) and `desktop/src/shared` (`api.ts`): the last repositories in, the call for the Tasks pane out.
- The tests beside them, `desktop/e2e`, `desktop/README.md`.
- `CONTEXT.md` (Inbox, Tasks pane, Desktop app), `AGENTS.md`, `docs/design.md`, a new ADR that amends ADR 0044 decisions 1 and 5.
- No change in `bfc`.

## Out of scope

- Crewmates (`bfc-hpc6`), the plan's page as one document with the Discussion in a sheet and the Grill (slice 3), the live step of the First mate (#321), Settings (#313).
- Telling the First mate which plan is open. It needs a way in `bfc` beside the message, because the message is kept as the developer's words; slice 3 decides it.
- Request changes and acknowledge in the app, notifications, a command palette and an own title bar.

## Tasks

- T-1: Give the app the new look: the colours for light and dark, type, and the components in `components/ui`, with a test of the contrast and one that finds a colour named in a view. Tests first.
  after: none
- T-2: Add the logic without React: the group and the word of a plan, the search, the conversation from the log, the running messages and the Inbox, and the last repositories in the settings. Tests first.
  after: none
- T-3: Build the window: the list on the left with search, the repository menu with sync and version, the offer of an update, and the states without content. Tests first.
  after: T-1, T-2
- T-4: Build the conversation as the start screen, with the cards and the text box on every page. Tests first.
  after: T-3
- T-5: Bring the plan's page into the new look and add the phase, its command and the Tasks with their steps. Tests first.
  after: T-3
- T-6: Remove the old views and the setting of the Tasks pane, change the end-to-end tests, and write the ADR, `CONTEXT.md`, `AGENTS.md`, `docs/design.md` and `desktop/README.md` with its manual checklist and the list of every function with its new place.
  after: T-4, T-5

## Acceptance criteria

- AC-1: The app opens on the conversation with the plans on the left. No tab, plan table or Tasks pane is left, and no plan is in two groups.
- AC-2: A test with one plan for each Plan phase and each kind of Inbox item finds each in the group that the Approach says. A draft with an open Question for the viewer is under Waits for you, a draft without under Drafts.
- AC-3: Everything in `bfc inbox --json` that waits for the developer is decided or opened from the first screen with at most two clicks.
- AC-4: A click on an option of a Question records exactly that text, an own answer is recorded word for word, and Skip shows only on a Question of a Grill. When `bfc` refuses, the card stays with its reason and what was typed.
- AC-5: The conversation shows the finished turns of the log in their order and a new message at once; the message reaches `bfc firstmate` unchanged. Stop ends the running turn only, and a message sent meanwhile goes next.
- AC-6: With a log of 500 turns the conversation opens at its end and draws 50; a click shows earlier ones, and the place where one reads stays.
- AC-7: The search finds a plan by a part of its title or by its Short ID, also one done long ago, and works with the keyboard alone.
- AC-8: The menu opens one of the last 5 repositories with one click. One that is gone says so and the open one stays. The settings of the app before this plan still open their repository.
- AC-9: When the sync fails, a word beside the repository's name says so, the menu has the reason and Sync now, and reading, answering and commenting still work.
- AC-10: The plan's page shows the phase, its command with Copy, and each Task with state, holder and since when, and follows a claim made in a terminal within 10 seconds.
- AC-11: Submit, Approve with a note, comment, reply, Ask Claude on selected text and the outline work as before; the existing tests of these views pass with changes only to how they find an element.
- AC-12: Without `bfc`, without a repository, in a folder that is no clone and without plans the window says what to do and offers that one action.
- AC-13: In light and dark each text has a contrast of at least 4.5:1, and the warning colour is only on what waits for the developer or failed.
- AC-14: Every action works with the keyboard alone with a visible focus, a closed menu gives the focus back, and with reduced motion nothing moves.
- AC-15: From 900 pixels of width nothing is cut off and no page scrolls sideways.
- AC-16: The pull request lists every function that `desktop/README.md` named before with its new place, and none is missing.
