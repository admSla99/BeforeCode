---
title: Give the TUI the colors of the logo
labels: [tui]
---

## Problem

BeforeCode now has a logo with a clear identity: a cyan (#22e5f5) and orange (#f26a1b) drawing on deep navy (#000720), retro-futuristic. The README, the social preview and the repository page show it. The TUI does not: it uses the 16 basic ANSI colors (yellow, green, cyan, magenta, red, reverse video) and renders plan documents with Glamour's standard "dark" style. In the demo GIF and the screenshots, which sit right under the logo in the README, `bfc` looks like any terminal app, and someone who tries it does not recognise the product they saw.

## Who it is for

People who see `bfc` in the README, the demo or a shared screenshot and then open it in their own terminal; the maintainer, who wants one recognisable identity for marketing; and everyone who works in the TUI every day, for whom it must stay as readable as it is now.

## How we know it worked

- Every color the TUI uses comes from one palette derived from the logo, defined in one place; no screen picks its own colors.
- Next to the logo, the demo GIF and the screenshots read as the same product: the cyan and orange of the logo carry the accents, states and selection.
- The TUI stays readable: text and its background meet WCAG AA contrast in the terminals the plan supports, and terminals with only 256 or 16 colors still show every state distinctly.
- The demo GIF and the screenshots in `docs/assets` are recorded again with the new colors.

## Out of scope

- Changes to layout, keys, wording or behaviour of any screen.
- A new logo or changes to the README beyond the re-recorded images.
