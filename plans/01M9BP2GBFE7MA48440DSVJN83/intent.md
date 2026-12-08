---
title: CLI support for approving from a client (allowed actions, approve with a note)
labels: [desktop-app, cli]
---

## Problem

The desktop review app should offer approve only to someone who may approve now, and let them leave a note, as the reference screen in GitHub #83 shows (#176). The rules live in `core.Check*` and only the TUI adapter applies them; `bfc show --json` does not say what the current user may do, and `bfc approve` takes no note.

## Who it is for

Reviewers approving in the desktop app, and any client that must not re-implement the approval rules (self-approval, open Questions, Gates for people).

## How we know it worked

- `bfc show <id> --json` lists the actions the current git author may take now, with a reason for one that is not possible; it matches what the TUI offers, and inside an agent no Gate is listed.
- `bfc approve <id> -m <note>` approves and stores the note as a Message of the plan; without `-m` nothing changes.

## Out of scope

- The desktop app itself.
- Changing the approval policy or who may approve.
