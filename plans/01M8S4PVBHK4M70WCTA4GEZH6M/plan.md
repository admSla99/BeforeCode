## Context

A non-interactive run (`i` on the tasks tab, ADR 0020) works every open or Paused Task of the Current plan through `claude -p`. Its prompt, built by `implementPrompt` in `cmd/bfc/implement.go`, ends with "Do not open a pull request after the last Task", and the `implement-task` skill opens one only after the person says yes, which a headless run cannot ask. The person then pushes and opens the pull request by hand.

Decisions:

- The confirmation after `i` is the person's yes to the pull request. It says that the run opens one when every Task is done; there is no separate choice. Enter starts the run, Esc cancels, as today (Intent).
- The run gets the right to use `gh` from `bfc`, not from the repository's `.claude/settings.json`: `implementTools` gains `Bash(gh pr create:*)` and `Bash(gh pr view:*)`, so the confirmation shows them in the command line. `gh pr view` lets the run find a pull request the branch already has (a second run after a Paused Task) instead of opening another one (Grill, Question 01M8SJ6KW958TKP28Z6AC8KXJ8).
- The ready-to-paste prompt (`p`) keeps today's text: an interactive session can ask the person, and the skill's rule applies there (Intent, Out of scope).
- `bfc` itself never calls the GitHub API (ADR 0015); the agent runs `gh`.

Assumed: a run that cannot open the pull request (for example `gh` is not installed or not authenticated) leaves its completed Tasks as they are and reports the failure as its result; `bfc` does not retry or handle it.

## Approach

Split the prompt in two without duplicating it: `implementPrompt(shortID)` stays the `p` prompt, and a run prompt (`runPrompt(shortID)`, or `implementPrompt` with an option, whichever keeps one shared body) replaces only the last sentence about the pull request. For the run it says: when every Task of the plan is completed, push the code branch, look for the branch's pull request with `gh pr view`; when there is none, open one with `gh pr create` following the repository's rules for pull requests, with a line `Plan: <Short ID>` in the body; never merge it and never take a Gate; when a Task ended Paused, open no pull request; and end the final answer with a last line that names the pull request's URL (or why none was opened). The TUI already shows the last line of the result, so the person sees the URL without a change to the run's handling.

`tuiImplement.setup` passes the run prompt to the agent Task; `Prompt` (used by `p`) keeps `implementPrompt`. `implementTools` gains the two `gh` patterns. The confirmation in `internal/tui/detail.go` adds one line: "When every Task is done, it opens a pull request." It still fits 80x24.

The `implement-task` skill's "After the last Task" gains one sentence: when the user's request already asked for the pull request (as the non-interactive run's prompt does), open it without asking. So the skill and the run prompt agree.

The change to ADR 0020 decisions 2 and 3 is recorded as ADR 0021, which supersedes only those parts; `docs/design.md` (plan detail, workflow step 5, `bfc prime implement`) and `CONTEXT.md` (Implementation prompt) are updated to match.

## Affected areas

- `cmd/bfc/implement.go`: the run prompt, `implementTools`, `tuiImplement.setup`.
- `cmd/bfc/implement_test.go`: tests for the two prompts and the command line.
- `internal/tui/detail.go` and `internal/tui/testdata/TestImplementConfirmation.golden`: the confirmation line.
- `.beforecode/skills/implement-task/SKILL.md` (the copy embedded in the binary and its tests in `cmd/bfc/skills_test.go` / `primeimplement_test.go` if they pin the text).
- `docs/adr/0021-…md` (new), `docs/design.md`, `CONTEXT.md`.

## Out of scope

- Merging, reviewing or commenting on the pull request, and the plan check.
- `bfc` calling the GitHub API itself (ADR 0015).
- The ready-to-paste prompt (`p`): its text stays as it is.
- Forges other than GitHub.
- A choice in the confirmation to run without a pull request.
- Detecting or reporting the pull request in `bfc` itself (parsing the log, storing its URL).

## Tasks

- T-1: Give the non-interactive run its own prompt that opens one pull request with `gh` after the last completed Task (with `Plan: <Short ID>`, never merging, none when a Task is Paused, the URL as the last line of the result), keep the `p` prompt unchanged, and add `Bash(gh pr create:*)` and `Bash(gh pr view:*)` to `implementTools`; tests first in `cmd/bfc/implement_test.go`.
- T-2: Add the line about the pull request to the confirmation after `i` in `internal/tui/detail.go` and update its golden file; reword the `implement-task` skill's "After the last Task" so a request that already asked for the pull request needs no second yes.
- T-3: Record ADR 0021 (the run opens the pull request; the `gh` tools), and update `docs/design.md` and `CONTEXT.md` to match.

## Acceptance criteria

- AC-1: The confirmation after `i` on the tasks tab contains the line "When every Task is done, it opens a pull request." and offers no choice about it: Enter starts the run, Esc cancels and starts nothing; the view fits 80x24 (golden file `TestImplementConfirmation`).
- AC-2: The command line shown in the confirmation and passed to `claude` contains `--allowedTools 'Bash(bfc:*)' 'Bash(git:*)' 'Bash(gh pr create:*)' 'Bash(gh pr view:*)'`.
- AC-3: The prompt of the non-interactive run tells the agent, after every Task is completed, to push the code branch, check for an existing pull request with `gh pr view`, otherwise open one with `gh pr create` whose body has a line `Plan: <Short ID>`, and to end its answer with the pull request's URL as the last line; it no longer says "Do not open a pull request".
- AC-4: The prompt of the non-interactive run says to open no pull request when a Task was handed off without `--done` (Paused), and never to merge the pull request or take a Gate.
- AC-5: The prompt copied with `p` is unchanged: it still tells the agent not to open a pull request after the last Task.
- AC-6: Neither prompt tells the agent to run `bfc start`, and `bfc` makes no call to the GitHub API (no new network code in `bfc`).
- AC-7: `bfc prime implement` prints the `implement-task` skill whose "After the last Task" says that a request that already asked for the pull request opens it without asking again, and otherwise asks as before.
- AC-8: ADR 0021 exists and supersedes the pull request part of ADR 0020 decision 2 and extends decision 3 with the `gh` tools; `docs/design.md` and `CONTEXT.md` describe the run opening the pull request.
