---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T12:51:32Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 2ffbb8aa1c9bb724f9a4449d40378422d3ab21d8
base_sha: bea2c63ff3498396ea8784fe7c4e8b6424dc9874
plan_blob: a15f63bb5bb8e9fc77eaeab07bb3f86a7e9c77d7
findings:
  - severity: advice
    file: cmd/bfc/update.go
    line: 197
    text: 'The branch assumes that a release without a Desktop download is newer than the Wails app. `bfc update <version>` also rolls back, and a release from before ADR 0029 has no checksums-desktop.txt either. Rolling back to one with the app installed now replaces bfc alone and prints that the new Desktop app is on that old release''s page and that the installed one may be deleted, which is false: the page has no app. Before this change the command refused. Consider different note text when target is older than current.'
---

A release without checksums-desktop.txt, or without a line for the platform, now updates bfc alone with a note, and --desktop without an installed app fails before anything is replaced. Failed downloads, wrong checksums and listed but missing archives still change neither. The new tests cover AC-1 to AC-5 and the Evidence shows each one failing against code it should reject; the existing tests are unchanged.
