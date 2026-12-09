---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-09T19:42:59Z
agent: claude-code
task: T-2
done: true
---

Plan view: header, Plan document/Intent switch, safe Markdown, anchors, criteria
## Changed
desktop service Plan(); frontend markdown.ts (marked + DOMPurify), slug.ts, PlanView.svelte, PlanList opens a plan; anchors.fixture.json with internal/core/anchor_desktop_test.go. Commit 905b439.
## Acceptance criteria
- AC-2: PlanView.test.ts shows the header, PlanList opening test
- AC-3: markdown.test.ts renders lists/code/tables/links; PlanView switch test
- AC-4: PlanView opens on the Intent without plan.md
- AC-5: markdown.test.ts fixture + TestHeadingsMatchTheDesktopFixture; criteria marker test
- AC-6: markdown.test.ts never renders HTML; PlanView opens links in the system browser
## Tests
root go test ./... and golangci-lint: pass; desktop go test, golangci-lint, npm run check (0 errors), npm test (21 passed), wails3 build: pass
## Left
none
## Questions
01M9BT4WAH2RE130N1DKFJCKWM: deviation, slug.ts port instead of github-slugger (no reply needed)
