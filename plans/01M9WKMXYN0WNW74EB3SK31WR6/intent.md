---
title: "Faster CI: no test-cache bookkeeping, sharded Windows tests, no second run of a tested tree on main"
labels: [ci]
---

## Problem

CI holds up every pull request and every release. Over the last ten runs `Test (windows-latest)` took 27 to 57 minutes, `Test (macos-latest)` 8.5 to 10.5 and `Test (ubuntu-latest)` about 2.5. Every push to `main` then runs it all again, 40 to 57 minutes, before a release can be tagged.

Most of the Windows time is not spent on tests. `go test` runs without `-count=1`, so the test binary logs every getenv, stat and open, and after it exits `go test` checks each entry to fill its test cache. For `cmd/bfc` that log has about 1.8 million entries, and checking it takes 16 to 35 minutes on the Windows runner (8 minutes locally after a 6.5 minute run). The result is never used: the setup-go cache key depends only on `go.sum`, so the cache is never saved again. The `cmd/bfc` tests themselves still take 10 to 19 minutes on Windows, one job on four cores. On macOS the test step has no `-timeout`, and `cmd/bfc` under `-race` came close to and once over Go's default 10 minutes.

## Who it is for

The maintainer and agents waiting for CI on pull requests, and the maintainer waiting for `main` before a release.

## How we know it worked

CI on a pull request takes about 10 minutes or less instead of 40 to 57, with the same tests on the same three systems, `-race` where it runs now, and the same lint. A push to `main` whose tree a pull request run already tested in full finishes in a few minutes; any other push to `main` runs everything. The workflow change itself is measured in its pull request.

## Out of scope

Changes to tests or product code (a separate plan); dropping tests, systems or `-race`; paid larger runners; moving `TEMP` or the Go cache to another drive.
