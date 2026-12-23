---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T20:17:31Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: 35bae358280d6901582dca69d7af54102b0c4e55
base_sha: ad9c1eb4f62e6cad6a23494ef8978d0198fc89a5
plan_blob: 655abe2f26a0a20db905aa92f1b5c18a9ff86854
findings:
  - severity: blocking
    file: .github/workflows/ci.yml
    line: 215
    text: 'This step has no `shell: bash`, and the desktop job sets only a working-directory default, so on windows-latest it runs in pwsh. PowerShell ends an unquoted token that looks like a parameter at the first period, so `-c.extraMetadata.version=0.0.1` reaches electron-builder as `-c` and `.extraMetadata.version=0.0.1`. electron-builder then takes the second part as the path of a config file and fails, or at best packs without version 0.0.1, which the afterPack check rejects. The Windows part of the round 1 finding is then not checked and the job is red. release.yml runs the same command under a job default of `shell: bash`, and the steps before and after this one set it too. Add `shell: bash` here or quote the argument. This comes from reading the workflow; no run of the step is recorded.'
  - severity: advice
    file: desktop/e2e/packaged.spec.ts
    line: 43
    text: 'No Evidence is recorded for the fix commits: neither for this test, nor for the new cases in release.test.ts and shared.test.ts, nor for each of them failing once against broken code, as AGENTS.md asks. The Linux packages have still never been built or started, so AC-2 rests on the first CI run of the pull request. docs/ci.md says branch protection requires only `Test (ubuntu-latest)` and `Lint`, so a red Desktop job would not stop the merge by itself. Wait for both Desktop jobs, and copy the two sandbox lines of the job summary into the pull request.'
  - severity: advice
    file: desktop/src/main/shared.ts
    line: 233
    text: joinUserPath now runs at every start when bfc lies in the default directory and that directory is not on PATH, not only after the app's own failed attempt. Someone who installed with `BFC_SKIP_PATH=1`, which docs/guide.md says leaves the user Path as it is, or who removed the entry on purpose, gets it added again at each start. While adding fails, each start also waits for PowerShell, up to 30 s, before the window opens. Consider remembering that the app's own attempt failed and retrying only then.
  - severity: advice
    file: desktop/e2e/packaged.spec.ts
    line: 71
    text: CI now builds the AppImage and the .deb from one build, but nothing checks which updater the AppImage will use. electron-updater picks it from the file `package-type` in the app's resources. If packing the .deb leaves that file in the shared folder, the AppImage would try to update as a .deb and AC-3 would fail on Linux. I could not confirm this without node_modules. Check in this step that the resources of the AppImage have no `package-type`, or name the case in docs/release-checklist.md.
  - severity: advice
    file: .github/workflows/ci.yml
    line: 225
    text: '`apt-get install` of the .deb runs without `apt-get update` first. If a dependency is not preinstalled, the package lists of the runner image can be out of date and the download fails with a 404, which would look like a broken package. Run `sudo apt-get update` before it.'
  - severity: advice
    file: .github/workflows/ci.yml
    line: 197
    text: The comment says the app never runs with --no-sandbox. desktop/README.md and ADR 0053 say that the AppImage adds it itself where user namespaces are restricted, and the new step at line 221 starts that AppImage and reports it. Limit the comment to the app built from source.
---

The fix adds the missing CI steps: it builds the packages on Linux and Windows, checks their names and latest*.yml, and starts the AppImage and the .deb. The packing step has no `shell: bash`, so on Windows it runs in PowerShell, which splits the unquoted -c.extraMetadata argument, and the Windows half of the check should fail before it packs anything. No run of the new steps is recorded, and AC-1, AC-3, AC-4 and AC-7 still need their tests by hand.
