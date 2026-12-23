---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T13:29:38Z
agent: claude-code
plan: 01MAH7RPQ65ZJWZQ1K3D5V1V82
pr: 319
head_sha: 6f13929d16e660de7b6cbb3fe706cb74396e35cc
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
plan_blob: e0978243ef00461a0db830af41d13f9b1c10240e
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: not-met
  AC-10: met
out_of_scope: []
---

**9 met, 1 not met, 0 could not be verified.** Head `6f13929`.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | Calls, events and types are compared with the Wails bindings in `shared/api.test.ts`; the Go test cases have vitest counterparts; CI ran 257 of 257 on Linux at `c38b4f4`, and only the e2e test changed since. `StopAll` is run by the main process, and the pull request says so. |
| AC-2 | met | Every Svelte test case has a React case of the same name, and every text and role literal of the Svelte tests is in the React ones. |
| AC-3 | met | `shared/decode.ts` fills missing fields; `decode.test.ts` and `older.test.ts` show the views with them. |
| AC-4 | met | `bfc.ts` strips `Error:`, IPC returns the error as a value; unit tests and the e2e review test compare the exact text. |
| AC-5 | met | `Service.StopAll` stops both kinds of turn and drops waiting messages; the e2e test shows the runner stays alive. On Windows `bfc` is killed, as in the Wails app; no test checks that Claude Code itself ended there. |
| AC-6 | met | `window.ts` sets the three preferences; e2e tests show that a `javascript:` link and raw HTML run nothing. |
| AC-7 | met | Same `BeforeCode/settings.json` and keys; `service.test.ts` and the e2e test start from a file the Wails app wrote. |
| AC-8 | met | `ci.yml` job `desktop-app` on Linux and Windows, `macos.yml` builds it on push to `main`. At the time of the check the Linux job had passed at the head and the Windows job was still pending. |
| AC-9 | not-met | The pull request has no comment with the checklist result, and its description says the manual run waits for the maintainer. |
| AC-10 | met | No file of the Wails app changed; its Linux job passed at `c38b4f4`; at the head its jobs were still pending. |

No out-of-scope changes.
