---
title: "Desktop app: system notifications"
labels: [desktop-app]
---

## Problem

A developer who lets agents implement plans does not watch the app all day. Today they learn that a review waits, that someone asked them a Question, that an agent finished a Task or that a plan check found a Finding only when they open `bfc` and look. The Desktop app runs on their machine anyway and could tell them, but it syncs only while its window is focused and has no notifications.

## Who it is for

Developers and reviewers who keep the Desktop app running in the background while they or their agents work.

## How we know it worked

- With the window in the background, the app shows a system notification when something new appears: a review the user may approve, a Question addressed to them, a Finding on their plan, a Task of their plan completed or Paused with a Handoff.
- Each notification is shown once; nothing is notified for what was already there when the app opened the repository, or for what the app itself wrote. Writes by the user's agents are notified: agents write as the same git author.
- Clicking a notification brings the window up on the plan.
- Notifications can be turned off in the app, and the choice is kept between starts.
- The app syncs in the background at a slower interval while unfocused.

## Out of scope

- Email, Slack or any notification outside this machine.
- A tray icon or running with the window closed.
- Changes to `bfc` or the TUI.
