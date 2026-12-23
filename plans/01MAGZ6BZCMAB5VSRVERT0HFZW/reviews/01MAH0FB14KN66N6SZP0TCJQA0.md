---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:32:21Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: ff4750fc0dc42ee2374f9addee4284deea84cef8
base_sha: 2657671ce772420fe9249dc0e8658261cb120245
plan_blob: 074a4ee70b35b36a8d52e1229c9121684704315b
findings:
  - severity: blocking
    file: internal/shellgate/fixed.go
    line: 38
    text: 'AC-6 says an entry of gate.allow never lets a command of step 1 run. Refused strips shell keywords (then, do, if, !, {), but Fixed and MentionsPush do not. For `if go test ./...; then git push --force origin x; fi`, fixedPart sees `then` as the command, so gitSubcommand returns "" and no fixed denial applies. Step 2 then strips `then`, finds `git push`, and `gate.allow: [git push]` permits it. That is exactly the entry the refusal message suggests. The same happens with `for i in 1; do git push origin main; done` and `{ git push --force; }`. A Gate such as `if true; then bfc approve x; fi` passes both steps with no gate.allow entry at all, leaving only bfc''s own check. Before this change such lines went to the reviewer model, because no part started with a listed prefix; now they run at once. ADR 0042 as edited also says each command in a loop or a condition is judged. Strip the keywords, and unwrap again, in a place both steps share, such as Line.Commands(), and add tests for a force push, a default-branch push and a Gate behind keywords with `git push` in gate.allow.'
  - severity: blocking
    file: internal/shellgate/refused.go
    line: 167
    text: AC-3 says the forms of git that only show or list run at once. branchReads understands option values only in the `--opt=value` form, but git also accepts the value as the next word. `git branch -a --sort -committerdate` is refused because `-committerdate` is read as an unknown option. `git branch --sort committerdate` and `git branch --format '%(refname:short)'` are refused because the value is read as the name of a branch to create. `git branch -v --abbrev=12` and `--no-abbrev` are refused because those options are missing from the list. An unattended agent gets a false refusal that tells it not to look for another way. Skip the next word after `--sort` and `--format`, accept `--abbrev` and `--no-abbrev`, and add these forms to TestRefusedLeavesEverythingElseAlone, which tests only `--sort=-committerdate`.
---

The joined short options of git branch from round 1 are fixed and tested, and the reviewer model is gone. AC-6 is not met: the fixed denials do not look behind shell keywords while the table does, so a gate.allow entry for git push lets a force push or a push to the default branch run inside a condition or loop. AC-3 still misses git branch listings whose option value is a separate word.
