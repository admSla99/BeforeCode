---
name: implement-task
description: Implement one Task of an approved plan: claim it, read it, confirm what delivery and evidence take, write the tests first, implement, run the checks, read the diff, commit and push, hand it off and push the plans; offer the pull request after the last Task.
---

# Implement one Task

The user asked you to implement a plan or one of its Tasks ("implement T-2 of bfc-xxxx"). You work one Task from claim to Handoff, so that the next agent can continue from the Handoff alone. Work from the output of `bfc prime implement [id] [T-n]`; run it first if you have not.

When the user names no Task, take the one shown below: the Task you already hold, else the first one `bfc ready` offers. Tell the user which Task you took; do not ask.

## Steps

1. **Current plan.** The plan must be the Current plan and `approved` or `in-progress`; the hook blocks edits in its other states. Run `bfc start <id>` only when the user asked to work on that plan, because it switches the branch. The Implementation prompt is the user's request to work on the plan it names. `bfc start` refuses uncommitted changes inside an agent: then stop and tell the user, changing nothing. When `bfc start` created the branch, push it at once with `git push -u` and the command it printed. In another state, tell the user it needs a Gate in the `bfc` TUI and stop. Done when `bfc prime` names it as the Current plan, `approved` or `in-progress`.
2. **Get the latest**: `bfc pull`, and `git pull` on the code branch when it has an upstream. Done when both succeeded.
3. **Claim the Task**: `bfc claim <id> T-n --json`. The first Claim wins: when it fails, take the next Task `bfc ready <id> --json` offers, run `bfc prime implement <id> T-n` for it, and tell the user. Done when the Claim printed you as the holder.
4. **Read** the Task, the acceptance criteria it touches, `plan.md` (run `bfc show <id>` when it is cut below) and every earlier Handoff of the Task, oldest first; a Paused Task continues where its last stopped. Done when you can name the criteria this Task covers and what is left of it.
5. **Before your first edit, name what delivery and evidence take** (pushing, the pull request, the test runner, anything a criterion needs shown) and confirm each with a call that changes nothing: the runner's version, `git push --dry-run`. Close a gap you can; for one only another person can close, stop as in "When a check fails or a decision is missing". Done when each need is confirmed or you stopped.
6. **Write the tests first**, following the repository's test conventions: tests for each criterion the Task covers, named after it where the repository does so. Done when the new tests fail for the reason the Task fixes.
7. **Implement** the Task as `plan.md` describes it, and nothing outside it. Done when the new tests and the old ones pass.
8. **Run the repository's checks** (`CLAUDE.md` or `CONTRIBUTING.md` name them) as `bfc evidence run -- <command>`; `bfc` records the reading, you never type one. Run each test the Task adds or edits once with `--rejects` against code it should reject and see it fail, then several times in a row, with no retries, and see it pass. Done when every check passes; when one fails and you cannot fix it within the Task, see "When a check fails or a decision is missing".
9. **Read the whole diff** against the Task and `plan.md`. Revert every change the plan did not ask for; keep one only as a departure, as in "Departing from plan.md". Done when each hunk traces to the Task or a departure.
10. **Commit** the Task's work following the repository's commit rules, then push the code branch (`git push -u origin <branch>` at first). Every commit comes before the Handoff. Done when `git status` is clean and the branch is pushed.
11. **Hand off with `bfc handoff`**: `bfc handoff <id> T-n --done -m <note>` when finished, the note structured as in "The Handoff". It copies your readings and refuses without one; `--unchecked "<claim>"` and `--not-done "<item>"` record what you did not check or finish, `--no-checks "<reason>"` replaces readings only when none can run. Done when it printed `completed T-n`.
12. **Send the plans**: `bfc push`. Done when it succeeded.
13. **Stop.** Work one Task per turn unless the user asked for more. Tell the user what changed, the criteria it covers and what comes next, in the five headings of "The report". When it was the last open Task, follow "After the last Task". Done when the user has the report.

## Rigor

The plan's rigor is the `rigor` of its `intent.md`, else the repository's in `.beforecode/config.yaml`, else `default`. `bfc prime implement` prints only the subsection of that level.

### quick

Run only the checks that cover your change. No Change review: open the pull request once every Task is completed.

### default

The steps as written.

### careful

The whole gate, again after a rebase. Name in each Handoff the check for each criterion; list unshown ones under not done. A passing Change review is required before any pull request.

## The Handoff

The first line is a one-line summary (`bfc ready` and `bfc show` print only it). The headings follow, each present, "none" when empty:

```
<one-line summary of what this Task did>

## Changed
<files and behaviour changed, the commits>

## Acceptance criteria
<AC-n: covered, by which test; or partly, what is missing>

## Tests
<the checks you ran and their result>

## Left
<what remains of the Task>

## Questions
<open Questions, with their ULIDs>
```

## The report

The final report to the user, like the pull request description, has these headings in order, each present, "none" when empty:

```
## Intent
<the need behind the Task and the acceptance criteria it covers>

## What changed
<files and behaviour that changed>

## Verified
<the exact commands run and what each showed; for each test the Task adds or edits, its run against code it should reject and the failure it showed>

## Risk
<low, medium or high, with one sentence why>

## Not done
<what is left out or unproven>
```

A test the Task adds or edits is never called a flake. Weakening, skipping or deleting an existing test needs the maintainer's approval; ask.

## When a check fails or a decision is missing

- Hand off without `--done`: `bfc handoff <id> T-n -m <note>`. The Task is Paused and the note says why under `## Left`: the failing check and its output, or the decision you need. Commit and push what works first, then run `bfc push`.
- When only a person can decide (a choice the plan leaves open, access, a sign-in): `bfc ask <id> --to <plan author email> --ref plan.md#AC-n -m <the question>` once, and name its ULID under `## Questions`. The Task is then Blocked until the author answers; do not wait or guess.
- Never hand off with `--done` while a check fails or a criterion of the Task is unmet.

## Departing from plan.md

Implement `plan.md` as approved. When the work must depart from it, record the deviation with `bfc ask <id> --to <plan author email> --ref plan.md#AC-n -m <what and why>`, tell the user, and name it in the Handoff.

## After the last Task

When every Task is completed, run `bfc review <id> --no-fix` (long timeout) unless your rigor skips it, fix blocking findings, rerun. If the user's request already asked for the pull request, open it without asking again: push the code branch, run `gh pr view`, and open one only when there is none. Otherwise, tell the user every Task is done and offer one pull request for the plan. Only when the user says yes, run `gh pr create` with a line `Plan: <Short ID>` in the body, so `bfc check find` finds the plan. Follow the repository's rules for pull requests. Never merge it and never take a Gate (`done` or any other): those are for people in the `bfc` TUI.

When `bfc prime implement` asks for the plan check (under `check.run: auto`), run it after the pull request is open: `bfc check run <id> --json` with a long timeout, then report its result.
