## Context

The PreToolUse hook `bfc hook pre-tool-use` (ADR 0011, `cmd/bfc/hook.go`) blocks `Edit`, `Write`, `MultiEdit` and `NotebookEdit` of a file in the repository unless the Current plan is `approved` or `in-progress`. The only exemptions are `.beforecode/` and `.claude/` (`exemptDirs`, checked in `needsPlan`, case-insensitive on Windows and macOS). The only other way out is `claude.enforce: false`, which turns the hook off for the whole repository. This plan lets a team list, in `.beforecode/config.yaml`, the paths that the hook's rule does not cover, so that small changes to documentation and similar files need no plan.

Decisions from the Grill:

- The list is `claude.exempt`, next to `claude.enforce`, which already controls the same hook.
- Patterns are globs matched against the path from the repository root, with `/` as the separator: `*`, `?` and `[...]` match within one segment, `**` matches any number of segments (also none), and a trailing `/` means everything under that directory. Examples: `docs/`, `README.md`, `**/*.md`, `docs/**/*.png`. `bfc` has its own small matcher; no new dependency.

Assumed (not asked in the Grill):

- A pattern without a trailing `/` matches a file with that path and also every file under a directory with that path, so `docs` and `docs/` both cover `docs/guide.md`; `docs/` does not match a file named `docs`.
- Matching ignores case where `needsPlan` already does (Windows, macOS), and is exact elsewhere.
- An entry is refused when it is empty, absolute (leading `/` or a drive letter), contains a `..` segment or a backslash, or is not a valid glob (an unclosed `[`). The error names `claude.exempt` and the entry.
- `claude.exempt` needs config version 7; under version 6 or older it is an error that names version 7. `bfc init` writes version 7 and no `exempt` key, so a new repository behaves as today.
- An exempt path is allowed in every state of the Current plan and without one. `claude.enforce: false` still turns the whole hook off; `exempt` is then ignored.
- An older `bfc` stops on version 7 with "update bfc"; inside its hook that blocks every edit outside `.beforecode/` and `.claude/` until the clone updates `bfc` (the hook fails closed, ADR 0011). The guide says so.
- Like `claude.enforce`, the list lives in `.beforecode/`, which the hook always allows, so an agent could widen it; such a change is a diff that review sees (ADR 0011, Consequences).

## Approach

1. **Config.** `internal/config` version 7: `claude.exempt` is a list of strings, kept in `Config.Exempt` in the order written. `Parse` validates each entry (rules above) by compiling it with the matcher, so a pattern that parses is one the hook can use. `Render` writes the key, with a comment, only when it is set. ADR 0003 gets a "Version 7" section.
2. **Matcher.** A small function in `internal/config`, `Exempt(rel string, foldCase bool) bool` on `Config` (or a separate `ExemptMatcher` built once by `Parse`), takes a slash-separated path relative to the root and reports whether an entry matches. Segments are matched with `path.Match`; `**` and the trailing `/` are handled by the matcher around it. Table tests cover each rule and example above.
3. **Hook.** `needsPlan` takes the parsed config's exempt list besides `exemptDirs`. In `runPreToolUse` the config is read before the `needsPlan` check of the fast path (a file read, no git start), so an exempt edit is allowed without starting git beyond `store.Locate`. `checkEdit` uses the same check. A config that fails to parse keeps today's behaviour: the edit is denied with the error and the fix.
4. **prime.** When `claude.exempt` is set, `bfc prime` adds one line after the edit rule: files matching `claude.exempt` in `.beforecode/config.yaml` (the entries listed, up to `primeListLimit`) are edited without a plan, in any plan state. Without it the output is unchanged.
5. **doctor.** The `claude hook` check, when it passes, names the exempt entries (`… edits without a plan: docs/, **/*.md`); without them its text is unchanged.
6. **Documents.** ADR 0034 records the decision and amends ADR 0011 (the fixed exemption list becomes fixed plus configured). `docs/design.md`, `CONTEXT.md` (Exempt path), `docs/guide.md` (With Claude Code: the setting, an example and the "update bfc" note), the `bfc hook pre-tool-use` help text and `CLAUDE.md`'s line on the hook follow.

This keeps the hook's rule and its speed: the list is part of the committed config like `enforce`, the hook reads it from the working tree as it already does, and nothing new is stored in the Plans ref.

## Affected areas

- `internal/config`: `config.go` (version 7, `Exempt`, validation, `Render`), a matcher file, `config_test.go` and matcher tests.
- `cmd/bfc`: `hook.go` (`needsPlan`, fast path, `checkEdit`), `hook_test.go`, `prime.go`, `prime_test.go`, `init.go` and its test (writes version 7).
- `internal/doctor`: `doctor.go` (`checkClaudeHook`) and its tests.
- Docs: `docs/adr/0034-…`, `docs/adr/0003-config-file-v1.md`, `docs/adr/0011-…` (status line pointing to 0034), `docs/design.md`, `CONTEXT.md`, `docs/guide.md`, `CLAUDE.md`.

## Out of scope

- A per-branch or per-change permission granted by a person (a "quick change").
- Blocking Bash; it stays allowed as in ADR 0011.
- Changing the plan check: pull requests without a plan are handled as today, and exempt paths are not treated differently in a plan check.
- Exempting paths per person or per clone; the list is shared by the team.
- Negation (`!`) and gitignore rules such as a pattern without `/` matching at any depth.
- Setting `claude.exempt` in this repository's own `.beforecode/config.yaml`; that comes with the separate change that turns on `done.on_merge: auto`.
- The Desktop app.

## Tasks

- T-1: Config version 7 with `claude.exempt`: parsing, validation errors naming the key and the entry, `Render`, `bfc init` writing version 7, the glob matcher with `*`, `?`, `[...]`, `**` and trailing `/`, and table tests for both.
- T-2: The hook allows an edit of a file that matches `claude.exempt` with no Current plan or a plan in any state, through the fast path and `checkEdit`; tests in `cmd/bfc/hook_test.go` for allowed, blocked, case folding and a broken config.
- T-3: `bfc prime` names the exempt entries when they are set, and the `claude hook` check of `bfc doctor` names them when it passes; tests for both with and without the key.
- T-4: Documents: ADR 0034 amending ADR 0011, the "Version 7" section of ADR 0003, `docs/design.md`, `CONTEXT.md`, `docs/guide.md`, the hook's help text and `CLAUDE.md`.

## Acceptance criteria

- AC-1: With `claude.exempt: [docs/]` in a version 7 config and no Current plan, the hook allows an `Edit` of `docs/guide.md` (no output, exit code 0) and blocks an `Edit` of `cmd/bfc/main.go` with today's reason.
- AC-2: With a Current plan in `draft`, `in-review`, `approved`, `in-progress`, `done` or `closed`, an `Edit` of a file that matches `claude.exempt` is allowed.
- AC-3: The matcher: `docs/` and `docs` match `docs/a/b.md`; `docs/` does not match a file `docs`; `**/*.md` matches `README.md` and `docs/adr/x.md`; `*.md` matches `README.md` but not `docs/x.md`; `docs/**/*.png` matches `docs/a.png` and `docs/a/b.png`; `[ab].md` matches `a.md`, not `c.md`.
- AC-4: On Windows and macOS, `claude.exempt: [Docs/]` allows `docs/guide.md`; on Linux it does not.
- AC-5: An entry that is empty, absolute, contains `..` or a backslash, or has an unclosed `[`, is refused by `bfc doctor` and by every command that reads the config, with an error naming `claude.exempt` and the entry; `claude.exempt` under version 6 is refused with an error naming version 7.
- AC-6: Without `claude.exempt` the hook, `bfc prime` and `bfc doctor` behave and print exactly as before, and `.beforecode/` and `.claude/` stay exempt with or without the key.
- AC-7: With `claude.enforce: false` every edit is allowed, whatever `claude.exempt` holds.
- AC-8: `bfc prime` prints the exempt entries and that they are edited without a plan, when `claude.exempt` is set.
- AC-9: `bfc doctor`'s `claude hook` line names the exempt entries when the key is set and the check passes.
- AC-10: `bfc init` writes version 7 without `exempt`, and the written file parses; a config with `version: 7` makes an older `bfc` stop with "update bfc".
- AC-11: An exempt edit through the hook's fast path starts no git process beyond the one `store.Locate` starts.
