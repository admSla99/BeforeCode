---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T10:14:05Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 3a559ba72a5733d04947c816818b1eec4e4a975d
base_sha: 6676a391e66e6074ffb005d55baccefd0f96a647
plan_blob: dc70e4f04195dc03ff299bdaf10be6c27da00d8c
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 228
    text: homePath does not match `~+`, which bash expands to the current directory. `cat ~+/../x` therefore falls to the `..` case, where filepath.Join(cwd, "~+/../x") cancels `~+` against `..` and gives cwd/x, inside the worktree, while the shell opens the file in the parent directory. Every word starting with `~` was refused before, so this is newly allowed. ADR 0042 names only `~-`; match `~+` and `~-` here, or add `~+` to that list.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 291
    text: 'The first part must equal a system directory exactly, so a known directory directly followed by a colon is read as text: in `docker run -v /etc:/x image` the first part is `etc:`, and the command now runs, while `-v /etc/ssh:/x` is refused. It was refused before the change, and ADR 0042 does not list it among the forms the rule does not see. Cut the first part at `:` before the comparison, or name the gap in the ADR.'
  - severity: advice
    file: docs/adr/0042-a-gate-on-shell-commands.md
    line: 51
    text: The consequence on harmless words that stay refused names only patterns that start with a system directory. On Windows, a pattern that starts with the letter of an existing drive (`sed '/c/d' f`) and a comment without a space that looks like a share (`//path/to`) are refused too, by the drive check and by networkPath. Add both so that the list is complete.
---

The new rule in outsideRoot and leadsSomewhere meets the acceptance criteria: the listed comments, patterns and routes run, and the listed outside paths are refused in all four forms, with links followed and existing root directories checked on Linux and macOS. The recorded Evidence covers this on Windows and in a Linux container, with each new or edited test failing on a broken copy. What remains are narrow gaps that ADR 0042 does not name; AC-7 still needs the pull request text to say how each test failed.
