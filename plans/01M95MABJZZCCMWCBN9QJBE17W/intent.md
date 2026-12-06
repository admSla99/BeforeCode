---
title: "Inbox v2: Your work with Tasks in progress"
labels: [phase-3]
---

## Problem

The Inbox (v1, #106) shows only what waits on me: Findings, reviews and Questions. It does not show the work in progress: which Tasks I hold, who holds the others, what an agent could take next, and which Tasks were Paused with a Handoff. To see that I open each plan and its tasks tab one by one. GitHub issue #82; the layout was chosen in #113 (variant B, the stages tree).

## Who it is for

- A developer who opens `bfc` and wants to see at a glance what needs them, what they and their agents are working on, and what comes next.
- A team where several people and agents hold Claims on the same plan.

## How we know it worked

- Opening `bfc` shows a summary box and four sections: **Ready for you**, **Your work** (by plan), **Ready for an agent**, **Paused**. An empty section says so on one line.
- Under **Your work**, each plan in progress shows its Tasks grouped by state: Done collapsed to one line, Now with the claimed Tasks and who holds each Claim (my own highlighted), Next with the open Tasks on one line.
- I can open the plan of any line, and claim a Task that is ready, from the Inbox.
- It fits 80x24 with several plans in progress.

## Out of scope

- The `tasks` tab of the plan detail (#112) stays a flat list.
- Starting an agent from the Inbox (the Build screen, phase 4).
- Labels as badges, a Short ID per Task, and Until's wording ("Workspace").
