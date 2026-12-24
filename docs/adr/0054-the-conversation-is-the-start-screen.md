# ADR 0054: The Desktop app opens on the conversation, with each plan once at its left

Date: 2026-12-23. Status: accepted. Decided by the maintainer in plan bfc-5gmf (tracking issue #330), on a prototype they chose. Amends [ADR 0044](0044-the-first-mate.md), decisions 1 and 5: the First mate's text box is on every page of the app, not on an Inbox, and what waits on the developer is a card in the conversation or a plan under "Waits for you".

## Context

The app showed the same work in three places: the Inbox, the Plans list and the Tasks pane. The First mate was one box among them, with its latest exchange only. Many borders, IDs and colors hid what really waited for the developer.

## Decision

1. **One window, two parts.** At the left is the list of plans, each once. Beside it is the conversation with the First mate, which is the start screen, or an open plan. There are no tabs, no Inbox view, no table of plans and no Tasks pane. The TUI keeps its Inbox.
2. **One rule for the group of a plan**, the first that matches: Done (7 days); Waits for you, when the Inbox of `bfc` has an item of the plan or its Plan phase waits on the viewer; Working, also when it is queued; Waits for others; Drafts. `bfc` decides the Plan phase and the items; the app only sorts. A search finds every plan that is not closed.
3. **Decided in the conversation**: a Question with its options, a pull request to merge, a Finding. Submit and approve stay the only Gates of the app and are on the plan's page. A Finding is accepted in the TUI.
4. **One color.** The app has ink, greys and hairlines, and one color that means that something waits for the developer or failed, always with words. A test checks the contrast of each text in light and dark, and that no view names a color of its own.
5. **The message is the developer's words.** The app sends to `bfc firstmate` exactly what they typed and adds nothing, such as the open plan ([ADR 0049](0049-gates-in-the-developers-words.md)).
6. **The address of a pull request comes from git.** `bfc` names a pull request by its number. The app reads the remote `origin` with `git remote get-url` to open its page. It is no plan data, so [ADR 0027](0027-desktop-review-app.md), decision 4, stands: plans are reached only through `bfc … --json`.

## Considered options

- **Keep the Inbox as the start screen** and restyle it. Not chosen: it repeats the list, and the conversation stays a side view.
- **Keep the Tasks pane beside the new list.** Not chosen: both would list the same plans in the same groups.
- **Let `bfc inbox` print the address of the pull request.** Not chosen for this plan, which changes nothing in `bfc`.

## Consequences

- The choice to hide the Tasks pane is no longer kept in `settings.json`, which now has the last 5 repositories. An older app still reads the file.
- Submit and approve are one click further than in the Inbox.
- The window is at least 900 pixels wide.
