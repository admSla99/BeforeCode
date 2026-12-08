---
title: Discuss a plan in the desktop app (comments, replies, sync)
labels: [desktop-app]
---

## Problem

Reviewing a plan is a conversation between developers, but in the desktop app there is nowhere yet to see or write it (GitHub #171). The discussion already exists as Messages and Threads in the plans ref; the app must show it, let a developer comment on the plan or on one section and reply, and bring in what others wrote without a restart.

## Who it is for

Developers reviewing a plan together, whether the others use the app or the TUI.

## How we know it worked

- The panel next to the plan shows every Thread with its replies, who wrote them, when, and which part of the plan they refer to; open Questions stand out; a plan without Messages explains what the panel is for.
- A developer comments on the whole plan or on a selected section, and replies to any Message; the other developer sees it after sync, in the app or the TUI.
- The app syncs on its own and after each write; a failed sync is shown but reading still works offline.

## Out of scope

- Asking Claude (#175) and approve (#178).
- Editing or deleting Messages; realtime chat or a server.
