# ADR 0021: A non-interactive run opens the pull request when every Task is done

Date: 2026-12-01. Status: accepted; the part of decision 2 that leaves the pull request of the ready-to-paste prompt (`p`) to the person is superseded by ADR 0024. Decided by the maintainer in plan bfc-k4m7. Supersedes the pull request part of ADR 0020 decision 2 and extends ADR 0020 decision 3.

## Context

A non-interactive run (`i` on the tasks tab, ADR 0020) works every open or Paused Task of the Current plan, but its prompt told the agent to leave the pull request to people, and the `implement-task` skill opens one only after the person says yes. A headless run cannot ask. So after a run had done every Task, the person pushed the branch and opened the pull request by hand, or started another agent only for that, right after asking an agent to implement the whole plan. The run also could not have opened one: its `--allowedTools` were `Bash(bfc:*)` and `Bash(git:*)` only.

## Decision

1. **The confirmation is the yes.** The confirmation after `i` says "When every Task is done, it opens a pull request." It offers no choice: Enter starts the run with it, Esc cancels as before.
2. **Two prompts, one body.** The ready-to-paste prompt (`p`, `implementPrompt`) is unchanged and still leaves the pull request to the person, whom an interactive session can ask. The run gets its own prompt (`runPrompt`) with the same body and a different end: when every Task is completed, push the code branch, find the branch's pull request with `gh pr view`, and only when there is none open one with `gh pr create`, following the repository's rules and with a line `Plan: <Short ID>` in its body, so `bfc check find` finds the plan. When a Task ended Paused, it opens no pull request. It never merges it and never takes a Gate. Its answer ends with a line that is the pull request's URL, or why none was opened, which the TUI shows as the run's last line.
3. **`gh` from `bfc`.** `implementTools` adds `Bash(gh pr create:*)` and `Bash(gh pr view:*)`, shown in the confirmation's command line. `gh pr view` lets a second run, after a Paused Task, find the pull request it opened before instead of opening another.
4. **The skill agrees.** The `implement-task` skill's "After the last Task" opens the pull request without asking again when the request already asked for it, as the run's prompt does, and otherwise offers it as before.
5. **No GitHub API in `bfc`.** The agent runs `gh`; `bfc` itself still never calls GitHub (ADR 0015).

## Considered options

- **A choice in the confirmation** (open a pull request or not). Rejected: asking an agent to implement the whole plan already includes ending with a pull request; a second choice on every run is noise.
- **Leave `gh` to the repository's `.claude/settings.json`.** Rejected: every repository would have to add it before the run could finish, and `bfc` now depends on it.
- **Only `gh pr create`.** Rejected: a second run after a Paused Task would fail on the pull request the first one opened.

## Consequences

- When `gh` is missing or not authenticated, the Tasks stay completed and the run reports the failure as its result; the person opens the pull request by hand.
- `bfc` does not read or store the pull request's URL; the run's last line is the only place it shows in `bfc`.
