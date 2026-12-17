## Context

Issue #210 (part of #208, under the roadmap #207) asks for a check in CI for the repository's own documents. It builds on #209 (AGENTS.md is a short agent memory; main has it at 1,110 words) and #212 (docs hold how the project works now; closed and on main).

The duplicate ADR 0023 must be fixed. `0023-event-ids-after-the-newest-event.md` keeps 0023. `0023-required-and-automatic-plan-check.md` becomes 0035, the next free number (0036 to 0042 are reserved for plan BEFO-8). Every text reference to the plan-check ADR is renamed to 0035 and every reference to the event-ID ADR stays 0023. Judge each reference by what it cites: the plan check, `check.required`, `check.run`, skip_check and the plan-check trigger mean 0035; the Event ULID order and the Event Message's ordering mean 0023.

The check runs as a Go test in a package of its own, read from the repository root, so the existing `go test ./...` step in the test job of `.github/workflows/ci.yml` runs it on every pull request. No workflow change is needed.

Words in AGENTS.md are counted as the whitespace-separated fields of the file.

## Approach

1. Write failing tests first: one per failure case (a long AGENTS.md, two ADR files with one number, an unlisted docs page, a listed page that does not exist), each building its fixture in a temporary directory, plus a test that the real repository passes.
2. Implement the check: a function that takes a repository root and returns the problems, each as a message naming the file and the fix. The test calls it with fixtures and with the real root.
3. Rename the plan-check ADR to 0035, update its title and every reference, then fix the duplicate's cross-links.
4. Add `docs/README.md` with one line for each page under docs/ (including docs/adr, docs/agents and docs/assets/README.md). It does not list itself.
5. Document the check in `docs/ci.md`, where CI is described.

## Affected areas

- New Go package (name `docscheck`) with its test file, read by the existing test job.
- `docs/adr/0023-required-and-automatic-plan-check.md` renamed to `docs/adr/0035-required-and-automatic-plan-check.md`, its title changed to ADR 0035.
- Text references to the plan-check ADR in AGENTS.md, CONTEXT.md, docs/design.md, docs/guide.md, docs/adr/0003, 0013, 0026 and 0031, and in Go comments under cmd/bfc and internal/ (config, core, doctor, index, tui).
- New `docs/README.md`; `docs/ci.md` gains a paragraph on the check.

## Out of scope

- Checking CONTEXT.md vocabulary in code (the issue excludes it).
- Any change to `.github/workflows/ci.yml`.
- Plan BEFO-8's ADRs 0036 to 0042.

## Tasks

- T-1: Write the failing tests for the check's four cases and the real-repository pass, and run them against the missing code to see them fail.
- T-2: Implement the check so the tests pass, with each failure message naming the file and the fix.
- T-3: Rename ADR 0023 (plan check) to 0035, change its title, and update every reference to it.
- T-4: Add docs/README.md with one line per page under docs/, and document the check in docs/ci.md.
- T-5: Run `go build ./...` and the tests of the packages changed, then check the pull request against this plan.

## Acceptance criteria

- AC-1: `go test` of the docs check fails with a message naming AGENTS.md and the fix ("move the excess to the docs page that owns it; the table in AGENTS.md names it") when AGENTS.md has more than 1,500 words, and passes at 1,500 words.
- AC-2: The check fails when two ADR files share a number, and its message names both files and says to renumber the later one to the next free number.
- AC-3: `docs/adr/0023-event-ids-after-the-newest-event.md` keeps number 0023, and `docs/adr/0035-required-and-automatic-plan-check.md` exists with title "ADR 0035"; no file `0023-required-and-automatic-plan-check.md` remains.
- AC-4: Every reference to the plan-check ADR reads 0035 and links to its new file, and no reference to it reads 0023; the references to the event-ID ADR still read 0023.
- AC-5: The check fails when a page under docs/ is missing from `docs/README.md`, and its message names the page and says to add a line for it to the index.
- AC-6: The check fails when `docs/README.md` lists a file that does not exist, and its message names the index line and says to remove it or restore the page.
- AC-7: Every failure message names the file and what makes the check pass (AC-1 to AC-6).
- AC-8: The check passes on the repository as it is after this change, and `go test ./...` in the test job covers it with no workflow change.
