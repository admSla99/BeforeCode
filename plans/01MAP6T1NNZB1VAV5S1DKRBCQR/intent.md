---
title: rtk in the sessions bfc starts
labels: [autonomy]
---

## The ask

> "suhlasim s bodmi 1,2 ... 3 nesuhlasim, nesuhlasim ani s vlastnymi prikazmi rtk. 340 som uz mergol"

It answers proposals of the agent; issue #341 has what was found and decided. On the cost:

> "ja nechcem posudzovat kazdy jeden prikaz to je drahe na tokeny"

## Problem

A developer who shortens command output with `rtk` has a hook that rewrites `git status` to `rtk git status`. In a repository without `bfc setup claude`, Crewmates and the First mate are then refused ordinary commands and get stuck. In every repository a Crewmate can run a refused command, such as a force push, by writing `rtk` before it. And the Change review can judge a diff that rtk has cut.

## Who it is for

Developers who use rtk, and everyone who relies on the shell gate and the Change review.

## How we know it worked

With rtk installed, a Crewmate and the First mate work as they do without it, in both kinds of repository. A command that the gate refuses is refused behind rtk too. The Change review and the plan check see every changed line.

## Out of scope

- A setting to turn this on or off.
- Rules for rtk's own commands, such as `rtk gain` or `rtk init`.
- A model that judges commands.
- Changing the developer's Claude Code or rtk settings.
