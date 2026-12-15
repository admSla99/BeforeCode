---
title: 'Faster index update: read new plans in one batch'
labels: []
---

## Problem

When the plans ref brings plans the local index does not know yet, `index.Update` reads them one at a time: for each plan `readPlan` lists the plan's directory and its `events/` directory and reads the blobs, about five git starts per plan. Starting git is slow, on Windows about 20 ms, so the first bfc command after a pull that brings many plans, or in a clone with many plans and no index yet, waits for minutes: with 500 plans `bfc submit` took 37 s and `bfc reply` with 600 new plans 35 s (measured on 2026-12-15, plan bfc-d9kh). The two tests that set up hundreds of plans, `TestHookAnswersWithin200msWith500Plans` and `TestReplyFindsTheMessageAmongManyPlans`, stay over 60 s in the full run of `cmd/bfc` for this reason alone; plan bfc-d9kh accepted that and left it to this plan.

## Who it is for

Everyone who joins or pulls a project with many plans, and the first bfc command after that: the TUI, the hook, `bfc show`, the Desktop app. And the people waiting on CI, where the Windows shards of `cmd/bfc` carry these tests.

## How we know it worked

- Bringing the index up to date with 500 new plans starts a number of git processes that does not grow with the number of plans.
- `bfc submit` in the many-plans fixture, the step that indexes its 500 plans, takes under 5 s on the machine of plan bfc-d9kh's measurement.
- `TestHookAnswersWithin200msWith500Plans` and `TestReplyFindsTheMessageAmongManyPlans` take under 60 s each in the full run of `go test -count=1 ./cmd/bfc`.
- The index has the same content as before for every plan: the same title, state, events, labels, text for search and last activity.

## Out of scope

- Git calls of bfc commands outside `index.Update`, and remembering git's path in `store.Store`.
- A Go git library: git stays a subprocess (settled in `CLAUDE.md`).
- The format of the plans ref and of the index cache beyond what the batch read needs.
