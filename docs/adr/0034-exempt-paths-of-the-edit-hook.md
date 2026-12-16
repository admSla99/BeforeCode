# ADR 0034: Paths a team edits without a plan

Date: 2026-12-16. Status: accepted. Decided by the maintainer in plan bfc-94vc. Amends the PreToolUse hook of [ADR 0011](0011-gates-for-people-and-the-edit-hook.md).

## Context

The PreToolUse hook (ADR 0011) blocks `Edit`, `Write`, `MultiEdit` and `NotebookEdit` of a file in the repository unless the Current plan is `approved` or `in-progress`. Only `.beforecode/` and `.claude/` were exempt, a list fixed in the code. A small change that needs no plan, such as a paragraph in `docs/guide.md` or the README, therefore needed an Intent, a `plan.md`, an Approval and `bfc start`, or `claude.enforce: false`, which turns the hook off for the whole repository and everyone in it. Both were out of proportion to the change, and the second removed the control everywhere.

## Decision

1. **`claude.exempt` lists the paths outside the hook's rule.** It sits in `.beforecode/config.yaml` next to `claude.enforce`, which controls the same hook, and needs config version 7 (ADR 0003). The team changes it through a pull request like any other setting; it is not per person or per clone.

   ```yaml
   claude:
     exempt:
       - docs/
       - "**/*.md"
   ```

2. **Entries are globs from the repository root.** `/` separates directories; `*`, `?` and `[...]` match within one segment (Go's `path.Match`), `**` matches any number of segments, also none, and a trailing `/` means everything under that directory. An entry without the trailing `/` matches a file with that path and every file under a directory with that path, so `docs` and `docs/` both cover `docs/guide.md`, but `docs/` does not match a file named `docs`. There is no negation and no gitignore rule that a pattern without `/` matches at any depth. Matching ignores case on Windows and macOS, like the fixed exemptions, and is exact elsewhere. `bfc` has its own small matcher; no new dependency.
3. **An exempt file is edited in every plan state**, also without a Current plan. `.beforecode/` and `.claude/` stay exempt without being listed. `claude.enforce: false` still turns the whole hook off, and `exempt` is then ignored.
4. **Invalid entries are refused** by every command that reads the config, `bfc doctor` included: an empty entry, an absolute path (leading `/` or a drive letter), a `..` segment, a backslash, an invalid glob such as an unclosed `[`, or a value that is not a list of strings. The error names `claude.exempt` and the entry. Inside the hook such a config blocks every edit outside `.beforecode/` and `.claude/`, with the fix, as any unreadable config does (the hook fails closed, ADR 0011); the config itself can still be corrected.
5. **The agent and the developer can see the list.** `bfc prime` names the entries after its edit rule (at most ten, then how many more), so the agent does not ask for a plan for them; the `claude hook` line of `bfc doctor` names them when it passes.
6. **The hook stays fast.** The config is a file read, not a git start, so an exempt edit costs only the git start that finds the repository.

## Considered options

- **A quick change granted by a person for one branch** (`bfc quick` or a key in the TUI). Rejected by the maintainer: it needs a manual step from a person for every small change, which is what the plan wanted to remove.
- **A light plan without a Grill or `plan.md`.** Rejected: it is still a plan, only a cheaper one.
- **A new `hook.exempt` section**, apart from the Claude Code settings. Rejected: `claude.enforce` already controls the hook, and a later harness can get its own key.
- **Full gitignore syntax**, with negation and patterns that match at any depth. Rejected: more rules to explain and a larger matcher or a dependency, for no case the team has.
- **Only directory and file prefixes.** Rejected: `**/*.md` could not be written.

## Consequences

- A team that lists `docs/` lets agents change it without a plan; review of the pull request is the only control there, as for any file outside the hook's rule.
- Like `claude.enforce`, the list lives in `.beforecode/`, which the hook always allows, so an agent could widen it. Such a change is a diff on a normal branch that review sees (ADR 0011, Consequences).
- The plan check is unchanged: a pull request without a plan is handled as before, and exempt paths are not treated differently in a plan check.
- A `bfc` older than version 7 of the config stops on it with "update bfc", and its hook then blocks every edit outside `.beforecode/` and `.claude/` until the clone updates `bfc`.
