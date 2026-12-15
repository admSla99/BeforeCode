---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T10:57:05Z
agent: claude-code
task: T-3
done: true
---

Jobs Tested and Already tested: a push to main skips the test and Desktop jobs of a tree a pull request run tested; ADR 0030

## Changed
- .github/workflows/ci.yml: `already-tested` (name "Already tested", only on push, permissions contents+actions read) computes HEAD^{tree}, lists artifacts `tested-tree-<tree>` via gh api, counts only unexpired ones with workflow_run.head_repository_id == github.repository_id, outputs skip, writes the job summary (run URL and branch, or none); on an API error it warns and sets skip=false. test, test-windows and desktop `needs: already-tested` with `if: !cancelled() && needs.already-tested.outputs.skip != 'true'`. Lint unchanged. `tested` (name "Tested") needs test, test-windows, lint, desktop, runs only on pull_request when all four results are success (spelled out because already-tested is skipped there), uploads `tested-tree-<tree>` with upload-artifact@v4, 30 days, overwrite.
- docs/adr/0030-main-skips-a-tested-tree.md (new); CLAUDE.md CI paragraph and CONTRIBUTING.md describe the skip.
- Commit 399d2b3.

## Acceptance criteria
- AC-5: implemented; the summary names the run. Locally the step's script, pointed at the existing `dist` artifact, printed skip=true and the run URL. The real check is the push to main after the merge (T-4).
- AC-6: implemented: no artifact -> skip=false (run locally on this tree), other repository ID (as a fork) -> no match (checked with REPO_ID=42), expired filtered by `.expired`, API failure -> skip=false (checked with a missing repository). Real check after the merge.
- AC-4: required job names unchanged; on pull requests already-tested is skipped and every job runs.
- AC-7: covered with T-1 and T-2: commands with -count=1, CI layout described, ADR 0030.

## Tests
- ci.yml and release.yml parse with go.yaml.in/yaml/v3; needs/if checked. The Already tested script run locally in its three paths. No actionlint locally; the pull request's CI run is the real test.

## Left
none

## Questions
none
