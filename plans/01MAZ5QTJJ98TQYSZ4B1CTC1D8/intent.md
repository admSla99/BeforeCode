---
title: "Index: an index written by an older bfc is rebuilt"
labels: [cli]
rigor: quick
---

## Problem

After an update from bfc v0.9.0 or older, finished plans still show as in review and their Approvals are missing. The plans themselves are correct; only the local index is old. `bfc doctor` says that the index is fine, so nothing tells the developer what is wrong.

Issue: #352.

## Who it is for

Every developer who updates `bfc` in a clone that an older version has already read.

## How we know it worked

After the update, `bfc list` shows the real state of every plan without a manual step. A later change of how a state is read cannot forget the same step without a failing test.

## Out of scope

- Any change to the plans or to how their state is decided.
