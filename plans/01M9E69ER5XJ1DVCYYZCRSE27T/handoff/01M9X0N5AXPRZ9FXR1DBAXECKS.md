---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T14:10:43Z
agent: claude-code
task: T-6
done: false
---

Release checklist done; repository description, topics and private vulnerability reporting wait for the maintainer's confirmation.

## Changed
- docs/release-checklist.md: "Before the tag" step 5 (run scripts/demo/record.sh when the TUI changed, review, commit), "The repository page, by hand" step 6 (render and upload the social preview under Settings, General, Social preview) and step 7 (once: Settings, Moderation options, Reported content, allow all users, for CODE_OF_CONDUCT.md reports).
- Commit: docs/release-checklist: regenerate the demo, upload the social preview. Branch pushed.
- No GitHub setting changed yet: private vulnerability reporting is {"enabled":false}, description empty, no topics.

## Acceptance criteria
- AC-9: partly; the checklist lists the social preview upload and the demo regeneration. Description and at least six topics are not set.
- AC-7: partly; the community profile needs the description, and SECURITY.md needs private vulnerability reporting enabled.
- AC-10: no Go file, go.mod, go.sum or desktop/ file changed on the branch against origin/main.

## Tests
- No Go code changed.

## Left
After the maintainer answers Question 01M9X038392MEJGSKMX9BJCWZ2 (yes, or with changes):
- gh repo edit --description "Plan before code: write, grill, approve and share plans for AI coding agents, stored in Git. A terminal app (TUI and CLI) written in Go."
- gh repo edit --add-topic cli,tui,go,golang,bubbletea,ai-agents,claude-code,planning,git,developer-tools
- gh api -X PUT repos/admSla99/BeforeCode/private-vulnerability-reporting
- then hand off --done, push the branch and open the pull request with "Plan: bfc-xj1d" (every other Task is completed).

## Questions
- 01M9X038392MEJGSKMX9BJCWZ2: confirm the description, topics and private vulnerability reporting (open).
- 01M9WZSB7A27RWNDCF6QAS4DY3: T-2's Linux build sits in record.sh, not setup.sh (open, informational).
