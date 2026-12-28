---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T13:08:09Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 14d3b92e26f3c47f95b98520df731b22ddb5944a
base_sha: a4ca3aabc733a1bade63d32f193e97c23c6d0342
plan_blob: e4d2a2519bd40a4ec238388a2622fa42990d693a
findings:
  - severity: blocking
    file: desktop/src/main/service.ts
    line: 189
    text: '`Plan` always passes `--no-prs`. A `bfc` from before this change refuses it with `unknown flag: --no-prs` (the T-3 reject run shows this error), so every click on a plan fails. The app supports an older `bfc`: the manual checklist in `desktop/README.md:183` says that with an older `bfc` on PATH plans and Tasks show as before, `decode.ts` and `older.test.ts` handle its answers, and `crew.ts:7` handles its `unknown flag` error. The app can meet one when it runs from source, when the `bfc` is an older `dev` build, or when replacing the old release fails (`shared.ts:215`). Retry without the flag on that error, and add a test for it in `service.test.ts`; no test covers this case now.'
  - severity: advice
    file: internal/tui/detail.go
    line: 357
    text: What enter does on an open `d` prompt is decided from `m.detail` at the time of the key press, and the late read now replaces `m.detail` while the prompt may be open. If the last known state had no `CheckProblems` and the new read brings some, an optional note that was already typed is sent as the reason of `ActionDoneSkipCheck`, which skips a required plan check. If the read makes `AllMerged` true, the typed note is dropped without a word. A sync reload could already cause this, but AC-10 now keeps `d` available during every later read, so it is more likely. Keep the kind of prompt that was opened, or cancel the prompt when its kind changes.
  - severity: advice
    file: cmd/bfc/show.go
    line: 404
    text: '`approvalsInWords` still calls `s.ObjectID` for `plan.md` instead of `planMDID`. For every plan with an Approval, `bfc show` therefore starts extra git processes and reads the object ID at the current tip, not at the tip of the single read. The plan''s Approach says that `plan.md`''s object ID comes from that one read.'
  - severity: advice
    file: cmd/bfc/gitcount_test.go
    line: 98
    text: The count tests run `bfc list` first, so they only cover an index that is up to date. The T-2 Handoff says that the first open after the Plans ref moved costs about 5 more processes and would exceed 12, and T-5 did not time that case either. Name this limit in the pull request, or add a case with its own bound, so that a regression there is noticed.
---

The single read of a plan's directory, `bfc show --no-prs` and the late read of pull requests in the TUI do what the acceptance criteria ask, and the recorded measurements are under 0.5 s. However, the Desktop app now always passes `--no-prs`, so with an older `bfc` every plan fails to open, although `desktop/README.md` says plans still show there. The other findings are advice.
