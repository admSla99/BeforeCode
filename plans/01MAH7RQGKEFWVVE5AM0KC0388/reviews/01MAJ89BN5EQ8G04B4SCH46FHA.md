---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T20:08:08Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 9de3e5c3319bd5204c4f5e06a46d7bf58ffd7b19
base_sha: ad9c1eb4f62e6cad6a23494ef8978d0198fc89a5
plan_blob: 655abe2f26a0a20db905aa92f1b5c18a9ff86854
findings:
  - severity: blocking
    file: .github/workflows/ci.yml
    line: 193
    text: No check builds the packages. The desktop job stops at `npm run build` and the e2e tests; electron-builder runs only in release.yml on a pushed tag. The T-3 Handoff says no AppImage or .deb was built or started, and the recorded packing runs are Windows `--dir` runs, which make no installer. So the linux, appImage (beta runtime 1.0.3) and deb parts of electron-builder.yml, the Linux afterPack check, the artifact names and the .deb entry in latest-linux.yml that release.mjs demands have never run. release.test.ts only compares the YAML with hand-written names. AC-2 has no evidence, and a mistake shows first at a real tag, where it also holds back the bfc release as a draft. Build bfc with a test version in this job, run `electron-builder --publish never` on Linux and Windows, and check the output names and latest*.yml; then start both Linux packages for AC-2.
  - severity: advice
    file: docs/release-checklist.md
    line: 22
    text: No Evidence covers AC-1 (the installer without administrator rights, then `bfc version` in a new terminal), AC-3 and AC-4 (a real update, also while a runner works) or AC-7 (`bfc update` from the bfc-4z9e release). quitAndInstall is replaced in the tests, and the T-3 and T-4 Handoffs list these as not done. The plan leaves them to tests by hand, so the pull request must say they are open and, for AC-2, whether Chromium's sandbox was on. In the Linux update test, confirm that the AppImage updates as an AppImage and not as a .deb, because both targets are packed from one build.
  - severity: advice
    file: desktop/src/main/shared.ts
    line: 223
    text: The user Path is changed only in install(), at the start that installs bfc. If addToUserPath fails or reaches its 30 s limit then, the next start finds bfc in the install directory, goes to update() and neither tries again nor says anything. After one dismissed warning, terminals and hooks stay without bfc. On Windows, consider calling addPath whenever the bfc found is in the install directory and that directory is not on PATH.
  - severity: advice
    file: .goreleaser.yaml
    text: 'The comment above `draft: true` still cites ADR 0029 for the Desktop downloads. ADR 0053 replaces ADR 0029, so the comment should cite 0053.'
  - severity: advice
    file: internal/update/updatetest/server.go
    line: 36
    text: '`Release.Failing` and the server''s `failing` map have no user left in the tests of cmd/bfc, internal/update and internal/install now that the Desktop update tests are deleted. Remove them, or use them to test a failed download of the bfc archive.'
---

The shared bfc, the click-only update, the release check and the Wails removal match the plan and are well tested on Windows. The AppImage and the .deb have never been built or started, and no check before a release tag builds any package, so AC-2 has no evidence. AC-1, AC-3, AC-4 and AC-7 still need their tests by hand.
