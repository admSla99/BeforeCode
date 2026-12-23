---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:29:30Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 0aa97e58835129fa6710888f9527b32ff820ba68
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: 8ddd21b5f008ec9c18323d19ce54677978b981eb
findings:
  - severity: blocking
    file: cmd/bfc/hookshell.go
    line: 77
    text: 'The First mate branch now answers `allow` for every permitted line, and it recognises the First mate only by BFC_RUN=firstmate. A Grill or write-plan session that the First mate starts with `bfc grill` inherits that mark: grillTask and writePlanTask set no BFC_RUN, and the sessionKind comment in cmd/bfc/words.go says so. An allow decision overrides --allowedTools, as the comment further down in runShellHook states. Before this change the hook returned no decision here, so the Grill stayed limited to `bfc prime`, `show` and `ask`, and write-plan to `prime`, `show` and `edit`. Now both may run `bfc run <id> --background`, `bfc new`, `bfc edit`, the reading commands and whatever roles.firstmate.commands adds; with `commands: all` they may run anything the table of ADR 0042 passes. This breaks the intent of AC-3 (permissions of the other roles unchanged) and the rule that `commands` belongs to firstmate only. Give the allow only when BFC_SESSION (claude.StartedEnv) is also `firstmate`, as sessionKind does, or give the Grill its own mark. Add a test for a Grill started inside the First mate; none covers this.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 240
    text: 'With `commands: all`, a line such as `CLAUDECODE= bfc approve <id>` or `env -u CLAUDECODE bfc approve <id>` passes. The fixed denials drop the Gates for the First mate, and the table does not list bfc. bfc then sees no agent and records the Gate as the person''s own, without words, which goes around ADR 0049. The default prefix list refuses such a line because it must start with `bfc`. agent.go accepts that an agent may unset the variable, but the gate could cheaply refuse a Gate whose part does not start with plain `bfc`.'
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 250
    text: The path check now also covers the First mate's own bfc commands, and it treats any quoted argument that starts with `/`, `~` or a backslash as a path. So `bfc comment <id> -m "/login returns 500"`, a Gate whose --words start with `~`, and `grep '\.go'` are refused with `no path outside the worktree`. The bfc lines passed before this change. Consider skipping the values of text options and the pattern of grep, or at least naming the cause in the refusal.
  - severity: advice
    file: .beforecode/skills/firstmate/SKILL.md
    line: 30
    text: '`You have the skill from your first turn after the merge` is not accurate. roleSkills reads the developer''s checkout, so the skill appears only once the merged file is in that checkout, as docs/guide.md says correctly. The First mate would promise the developer a skill it does not have yet.'
  - severity: advice
    file: internal/shellgate/shellgate.go
    line: 9
    text: 'The package comment still says that the First mate runs only plain bfc commands. Since this change it also runs reading commands and configured ones, and with `commands: all` it may run a Dynamic line.'
---

The role table, the three config layers, bfc config, the skills list and the doctor check match the acceptance criteria and have tests. The new outright allow for the First mate in the shell hook also reaches the Grill and write-plan sessions that the First mate starts, because they inherit BFC_RUN=firstmate. Those sessions can now run every First mate command, and with commands: all almost any command, past their own AllowedTools.
