## Context

From reading the code, not tried in the running app: each turn in `desktop/src/renderer/src/views/Talk.tsx` has a heading with the class `sr-only`, which is `position: absolute`. The scrolling box of the conversation has no positioned ancestor, so these headings are not clipped by its `overflow-y-auto`; they make the whole document taller, and it gets a scroll bar of its own. The list of plans in `views/Sidebar.tsx` scrolls too and holds `sr-only` text, so it can do the same.

## Approach

Reproduce it first with a long conversation and a long list of plans. Then make both scrolling boxes `relative`. If the second scroll bar stays, find the real cause and fix that, and say so in the pull request.

## Affected areas

- `desktop/src/renderer/src/views/Talk.tsx`, `views/Sidebar.tsx` and their tests.

## Out of scope

- The layout or look of any screen.
- The Discussion panel of an open plan.

## Tasks

- T-1: Reproduce the second scroll bar, fix it in the conversation and the list of plans, with a test that fails without the fix.

## Acceptance criteria

- AC-1: In the running app with a conversation and a list of plans longer than the window, the document does not scroll: its `scrollHeight` equals its `clientHeight`.
- AC-2: The conversation and the list of plans still scroll on their own.
- AC-3: A test fails when the scrolling box of the conversation or of the list of plans is not the containing block of its `sr-only` text.
