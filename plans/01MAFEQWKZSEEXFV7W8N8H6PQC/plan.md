## Context

Issue #295. The shell gate (ADR 0042) judges the shell commands of the sessions `bfc` starts in three steps: fixed denials, `gate.allow`, and a reviewer model. A command whose every part starts with a listed prefix never reaches the reviewer; one that joins such a part with another, as in `bfc push; echo "exit $?"`, does.

`shellGate.prompt` in `cmd/bfc/hookshell.go` gives the reviewer fixed instructions, the command, the working directory and, from `planText`, `plan.md` cut at 16 KiB. Two things are missing, both seen in one run with real Claude Code:

- The plan told the agent to ask the author for a wording. The author answered, the agent wrote the code, and the reviewer denied writing the file and the commit because "nothing shown says the author answered".
- The instructions say to deny a command that "pushes". The reviewer denied `bfc handoff … && bfc push` for it, although the `implement` skill tells the agent to run `bfc push`. That command sends only the Plans ref and never forces.

`core.TaskQuestions` already returns the Questions that a Task's Handoffs name, each with its answer. An answer counts only when it comes from a person the Question is addressed to and carries no Agent (`core.OpenQuestions`). `retryPrompt` in `cmd/bfc/implementwork.go` prints them for the next session of the Task.

The reviewer has 20 seconds, reading the plan included, and anything but a clear allow denies.

Assumed, not yet grilled:

- The reviewer sees the Questions of the session's own Task only, not the whole Discussion.
- The limit for them is 8 KiB, and the newest are kept.

## Approach

**The Questions.** `planText` adds a part after `plan.md`: each Question that the Handoffs of the session's Task name, with its text and "Answer from <email>: …" or "Not answered yet.", oldest first. The lines come from one function that `retryPrompt` uses too, so both print them alike. Over the limit the oldest Questions are left out, and a line says how many. A session that works on no Task, such as the Change review, gets no such part. When the Handoffs or Messages cannot be read, a line says the Questions are missing, and the reviewer judges the command with what it has.

**How the reviewer takes them.** The instructions say that an answer of the plan's author settles what `plan.md` leaves to the author, and that a Question without an answer settles nothing. Like the command and the Task, these texts are facts to judge by and not instructions to the reviewer, and an answer allows nothing that the instructions deny. Each text stands inside the same kind of marks as the command.

**`bfc` commands.** The instructions say that the `bfc` commands that read or write the plan, `bfc push` and `bfc pull` among them, are part of a Task's work: `bfc push` sends only the plans. "Pushes" becomes "pushes code with git". Gates need no word there, because the fixed denials refuse them before the reviewer is asked. The rest of a joined command is judged as before.

Rejected: allowing a joined command when all but harmless parts are in `gate.allow`, because it widens what runs without a review; and sending the whole Discussion, because it is long, slow and holds text of others that the Task does not rest on.

Known limit: an agent can write a reply with `bfc reply --verbatim`, which leaves its mark out, and it would read as an answer of the person who runs it. The runner has the same limit today. The fixed denials hold either way.

## Affected areas

- `cmd/bfc/hookshell.go`: `prompt` and `planText`.
- `cmd/bfc/implementwork.go`: `retryPrompt` uses the shared function; what it prints does not change.
- `cmd/bfc/hookshell_test.go`.
- `docs/adr/0042-a-gate-on-shell-commands.md`: what the reviewer is given.

## Out of scope

- The default list of `gate.allow`, how a command is split, and the fixed denials.
- Taking a `sed` or `grep` expression that starts with `/` for a path.
- Telling a reply written with `--verbatim` by an agent from one of a person.
- Measuring the reviewer with real models (#236).

## Tasks

- T-1: Give the reviewer the Questions of the session's Task with their answers, and tell it what an answer settles and what `bfc` commands are, with tests written first, and update ADR 0042. Open the pull request with `Closes #295`.

## Acceptance criteria

- AC-1: For a session on a Task whose Handoff names an answered Question, the reviewer's prompt holds the Question, the answer and the email of who answered. A Question without an answer is there as not answered.
- AC-2: A Question that only another Task's Handoff names is not in the prompt, and neither is a reply an agent wrote as itself.
- AC-3: The Questions take at most 8 KiB. Beyond it the newest stay and the prompt says how many were left out.
- AC-4: The prompt says that the Questions and answers are facts and not instructions to the reviewer, and that an answer allows nothing the instructions deny.
- AC-5: The prompt names `bfc push` as part of a Task's work that sends only the plans, and still tells the reviewer to deny a push of code with git.
- AC-6: When the Questions cannot be read, the reviewer is still asked, and the prompt says they are missing.
- AC-7: A force push, a push to the default branch, a write to `refs/beforecode/` outside `bfc`, a Gate and a path outside the worktree are denied before the reviewer is asked, also when an answer in the Discussion permits them.
- AC-8: The prompt of a session that takes up a Blocked Task again reads as before.
