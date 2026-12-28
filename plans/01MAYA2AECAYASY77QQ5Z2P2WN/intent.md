---
title: "Runner: work several plans at the same time"
labels: [autonomy]
---

## The ask

"preco je ten novy plan v queue a nepustil sa paralelne ?"

"toto je dost velky nedostatok. pre mna je klucove ze viacero planov sa moze spracovavat paralelne cize sustat viacero runnerov preco toot nieje implementovane v beforecode? bolo to niekde rozhodnute"

"ano zaloz plan"

## Problem

The runner works one plan at a time and takes the rest from a queue (`cmd/bfc/run.go`). A small approved plan waits until the whole plan before it is done, although the computer has room for more Crewmates.

This changes a decision: ADR 0037 made one runner per clone, and ADR 0061 rejected several plans at once ("it stays with one plan at a time"). The developer asks to reopen it.

## Reading of the ask

Approved plans are worked in parallel. One runner that works several plans is enough; more runner processes are not the goal. How many Crewmates run stays decided by the room on the computer (ADR 0061).

## How we know it worked

- With one plan running, a second approved plan that is started gets its first Task claimed without waiting for the first plan to finish, when the computer has room.

## Open for the Grill

- Change review and pull request of several plans at once.
- Stopping one plan while the others go on.
- Plans that change the same files.
- Which plan gets room first.
