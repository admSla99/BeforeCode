---
title: 'Crewmates: the name, and their live work in the Desktop app'
labels: [autonomy, desktop-app]
---

## The ask

> "vytvor plán pre #322"

The words behind it, on who does the work after an approval:

> "ja chcem aby runner bol vlastne crewmate agent ktory robi pracu ktoru mu dal first mate"

> "Chcem to iste podstate ako v infinatry tam to funguje dobre"

> "princip je fajn ale ten dizajn je gic. chcem nieco moderne a minimalisticke"

> "ano, toto je ten smer" (on the clean prototype)

## Problem

After an approval the runner starts a Claude Code session for each Task, but nothing says so. The Tasks pane shows a Task as "Working · you (claude-code)"; the developer cannot tell that an agent of its own does it, see what it does, or notice that it went quiet. Only the TUI shows its log.

## Who it is for

The developer who works in the Desktop app and lets the runner build approved plans.

## How we know it worked

While a plan runs, the developer sees above the First mate's text box which crewmate works on which Task and what comes next, opens a session with one click and watches it grow. A crewmate that said nothing for 20 minutes is marked.

## Out of scope

- Saying something to a crewmate and stopping it from the app (#324).
- Reports that wake the First mate (#325), and crewmates that answer a question (#326).
- The limit of `run.parallel` (#323).
