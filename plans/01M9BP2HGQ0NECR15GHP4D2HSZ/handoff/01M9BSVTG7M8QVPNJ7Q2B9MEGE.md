---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:44:56Z
agent: claude-code
task: T-3
done: true
---

Service and views: bfc version, open repository, plan list, errors
## Changed
internal/service (Bfc, ChooseRepository, LastRepository, Plans; settings.json in UserConfigDir/BeforeCode); main.go; frontend App.svelte, BfcVersion, PlanList, ErrorMessage, vitest tests; generated bindings.
## Acceptance criteria
- AC-2: TestBfcStatus, ErrorViews.test.ts
- AC-3: TestPlansInTheOrderOfBfc, PlanList.test.ts
- AC-4: TestPlansCarryBfcsError, ErrorViews.test.ts
- AC-5: TestTheLastRepositoryIsRemembered
- AC-6: covered
## Tests
desktop: go vet, go test ./... (bfccli, service), golangci-lint (0 issues), npm run check (0 errors), npm test (6 passed), wails3 build on Windows; root go build ./... unaffected (no desktop package in the root module)
## Left
none
## Questions
none
