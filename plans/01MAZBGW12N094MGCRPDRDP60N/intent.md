---
title: "Crewmates: a Task no longer spends most of its time on local test runs"
labels: [autonomy]
---

## The ask

"preco trva prava na plane Runner: work several plans at the same time tak dlho ?"

"pozri si co sa presne dialo v session kde sa implmeentoval ten plan a kroka cast planu trvala tak dlho a preco. potom zaloz issue na to aby sme to uz znova neopakovalo"

## Problem

The five Tasks of `bfc-ayas` took about 1.5 hours, before its Change review. Times are from `.git/beforecode/run/bfc-ayas/T-<n>.log` (UTC, 2026-12-28), some rounded.

| Task | Time | Where it went |
| --- | --- | --- |
| T-1 | about 12 min (to 20:43) | small change |
| T-2 | 40 min (to 21:23) | the whole `cmd/bfc` package 17 min (20:55 to 21:12), then about 10 min on one failing test |
| T-3 | 40 min (to 22:04) | code and tests passing after 7 min; proofs that tests fail 9 min; the whole package 17 min; rerun of failures on the code and on the base 7 min |
| T-4 | 34 min (to 21:57) | code and tests passing after about 6 min; then about 27 min of the existing runner tests, with a 9 min timeout |
| T-5 | 3 min | docs |

## Causes

- A Crewmate runs the whole or a wide part of `cmd/bfc` locally, although CI runs all tests on every pull request. It takes about 17 minutes here.
- Inside an agent session about 140 `cmd/bfc` tests fail, because the session's markers make `bfc` refuse commands for people. So a run proves little, and the Crewmate runs tests again on the base to compare.
- Inferred, not measured: T-3 and T-4 ran their tests at the same time on one computer, which slows both.
- Small: the shell gate refused a few commands, which were then done another way.

## How we know it worked

- The `cmd/bfc` tests give the same result inside a Crewmate's session as outside it.
- A Crewmate does not run the whole `cmd/bfc` package locally; it runs the tests of what it changed and leaves the rest to CI.
- A Task of the size of T-3 or T-4 takes well under half of the time above.
