---
title: "Roles of bfc: lean sessions, with effort, skills, tools and MCP servers set in the config"
labels: [autonomy]
---

## Problem

Every Claude Code session that `bfc` starts begins with what the developer uses in their own sessions: all their MCP servers, about 80 skills, every built-in tool, and their effort level. Before it does anything, the First mate has about 48,000 tokens and a Task about 43,000, and with `effortLevel: xhigh` in the developer's settings even the First mate thinks at that level. The first short answer of the First mate cost $0.21, as much as a whole small Task.

A lean default alone takes something away: a repository could no longer give the First mate a skill, or a Task the one MCP server it needs. Issue #302, part of #299.

## The ask

> "chcem aby tieto nastavenia boli mozne aj konfigurovat napr pridat skill pre first mate a pod. vytvarat prenho skilly"

> "first mate by mal vediet citat standartne ai agents veci ako .claude/skills a pod ale mala by byt moznost to vypnut zapnut"

> "súhlasím s oboma, doplň príkazy do #302"

> "nastavenia v 302 by malo hovorit o nastavenia pre usra a pre tim. kedze to sa moze lisit"

The settings of one developer and of the team are kept apart, because they may differ. The one before that is about commands: the First mate gets commands that only read (`git`, `gh`, `bfc usage`), and the config can give it more. The developer wants to set these things per role, add and create skills for the First mate, have it read the standard places for skills, and turn that on and off.

## Who it is for

The developer whose account the sessions use, above all in many short turns of the First mate, and who wants to teach it their way of working.

## How we know it worked

In this repository a session of the First mate or of a Task starts with at most 17,000 tokens. A skill put into the repository is used by the First mate in its next turn, and one personal setting turns that off without a change for the team.

## Out of scope

The models of the roles. How often the First mate wakes (#304). The paths that the shell gate reads wrong. Switches in the Desktop app.
