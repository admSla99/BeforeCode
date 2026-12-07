# ADR 0024: The pasted implementation prompt opens the pull request too

Date: 2026-12-07. Status: accepted. Decided by the maintainer. Supersedes the part of ADR 0021 decision 2 that leaves the pull request of the ready-to-paste prompt (`p`) to the person.

## Context

ADR 0021 made the non-interactive run (`i`) open the plan's pull request when every Task is done, because asking an agent to implement the whole plan already includes the pull request. The ready-to-paste prompt (`p`, `implementPrompt`) kept the opposite end: "Do not open a pull request after the last Task: end by saying that every Task is done, and the person opens it." The same request, pasted into an interactive Claude Code session, so ended without the pull request, and the person opened it by hand or asked the agent again.

## Decision

1. **Both prompts end with the pull request.** `implementPrompt` and `runPrompt` share one end (`pullRequestEnd`): the person asked for the pull request with the prompt, so do not ask; when every Task is completed, push the code branch, find the branch's pull request with `gh pr view`, and only when there is none open one with `gh pr create`, following the repository's rules and with a line `Plan: <Short ID>` in its body. When a Task ended Paused, open no pull request. Never merge it.
2. **Only the run ends with the URL line.** The run's answer still ends with a line that is the pull request's URL, or why none was opened, because the TUI shows that line as the run's result. The pasted prompt needs no such line.
3. **The skill already agrees.** The `implement-task` skill opens the pull request without asking again when the request already asked for it (ADR 0021 decision 4); the pasted prompt now says so.

## Consequences

- In an interactive session, `gh pr create` and `gh pr view` run under the person's own Claude Code permissions; unless allowed there, Claude Code asks before running them.
- Neither prompt takes a Gate or merges; `bfc` itself still never calls GitHub (ADR 0015).
