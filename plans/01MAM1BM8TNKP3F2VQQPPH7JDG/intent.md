---
title: 'Crewmates: say something to one, and stop it'
labels: [autonomy, desktop-app]
---

## The ask

> "naplánuj #324"

The decision behind it:

> "324: sprava moze prist pocas prace"

## Problem

The developer sees a crewmate work but cannot say anything to it. When it goes the wrong way, the only way out is to stop the run in the TUI, which gives the Task back, ends the session and leaves a running command behind. The First mate cannot do even that.

## Who it is for

The developer who watches or checks a crewmate in the Desktop app, and the First mate that passes on what they say.

## How we know it worked

The developer types a sentence under a crewmate's session. The crewmate reads it as soon as its current command ends, without starting over. Stop ends the turn at once and keeps the work, and the next words start it again where it was.

## Out of scope

- Changing an approved plan with words to a crewmate.
- Reports that wake the First mate, and conflicts that go back to the crewmate (#325).
- A cost limit, and crewmates without a plan (#326).
