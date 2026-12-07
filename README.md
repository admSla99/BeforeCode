# BeforeCode

**Plan before code.** BeforeCode (`bfc`) is an open source terminal app where a team writes, challenges, approves and shares plans for AI coding agents. Agents then implement only against an approved plan.

Status: early development; phase 2 of [docs/design.md](docs/design.md) is done. Plans can be written, shared, reviewed and approved from the command line and the TUI, and an Intent becomes a plan through a Grill with Claude Code, which implements an approved plan while a hook blocks edits without one (`bfc setup claude`). Of phase 3, team collaboration and the plan check, these parts are implemented: data format v2 (`bfc migrate`), the plan check with `bfc check` and `bfc acknowledge`, the Inbox, and Tasks with Claims, Handoffs and `bfc done` (`bfc ready`, `bfc claim`, `bfc handoff`). The decisions are in ADR 0013 and 0015, the slices in #21.

- Plans live in Git, in a hidden ref (`refs/beforecode/plans`), so they are shared with a plain `git push` and never touch your code branches.
- Claude Code is the first supported agent harness. The design keeps the core independent of any one harness.
- Written in Go with Bubble Tea. Licensed under Apache-2.0.

## Getting started

You need Git 2.38 or newer.

**Install.** One command installs the latest release into your user directory, with no sudo or admin rights. It checks the download against the release's `checksums.txt`.

Linux and macOS (into `~/.local/bin`; it prints the `export PATH=...` line to add when that directory is not on your `PATH`):

```
curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
```

Windows, in PowerShell (into `%LOCALAPPDATA%\Programs\bfc`, which it adds to your user `Path`):

```
irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex
```

Both scripts take environment variables: `BFC_VERSION` installs a given release (`v0.1.5`) instead of the latest, and `BFC_INSTALL_DIR` puts `bfc` into another directory. For example `curl -fsSL …/install.sh | BFC_VERSION=v0.1.5 sh`, or `$env:BFC_INSTALL_DIR = 'C:\tools'` before `irm … | iex`. On Windows, `BFC_SKIP_PATH=1` leaves the user `Path` as it is. Running a script again replaces the installed `bfc`. `bfc --version` (or `bfc version`) prints the installed version.

You can also download the archive for your system from the [latest release](https://github.com/admSla99/BeforeCode/releases/latest) (Linux, macOS and Windows, amd64 and arm64), unpack it and put `bfc` on your `PATH`; `checksums.txt` lets you verify the download.

With Go 1.27 or newer you can instead build it yourself:

```
go install github.com/admSla99/BeforeCode/cmd/bfc@latest
```

**Update.** A `bfc` installed from a release updates itself:

```
bfc update                      # install the latest release in place of this binary
bfc update --check              # only report: exit 0 latest, 1 newer release, 2 lookup failed
bfc update v0.1.5               # install exactly that release, also an older one
```

`bfc update` downloads the archive for your system, checks it against `checksums.txt` and replaces the binary, on Windows too. It looks for a release only when you run it. A `bfc` built with `go install` is updated with `go install` again, and agents may run only `bfc update --check`.

**Start using BeforeCode in a repository.** This writes `.beforecode/config.yaml` and the templates, which you commit like any other change, and creates the plans ref. Nothing is pushed until you push.

```
bfc init
git add .beforecode && git commit -m "Set up BeforeCode" && git push
bfc new "Payments via Stripe"   # writes intent.md in your editor
bfc edit bfc-5v7x               # writes plan.md, with acceptance criteria AC-1, AC-2, …
bfc submit bfc-5v7x             # asks for review
bfc push                        # shares the plans ref
```

**Join a repository that already uses it.** In your clone:

```
bfc bootstrap                   # fetches the plans ref and sets up the fetch refspec
bfc list                        # newest activity first
bfc show bfc-5v7x               # open Questions first, the whole discussion last
bfc ask bfc-5v7x --to jana@example.com -m "EUR only?"   # prints the Question's ULID
bfc reply <ULID> -m "Yes."      # Jana answers; an open Question blocks approval
bfc approve bfc-5v7x            # someone other than the plan author approves (the author
                                # too when approval.required_approvals is 0, ADR 0016)
bfc push
```

**Upgrade the plans of an older bfc.** A plans ref written before phase 3 has `format-version` 1. This `bfc` reads it but writes only after one person migrates it:

```
bfc migrate                     # rewrites format-version 1 to 2 in one commit
bfc push                        # then everyone who writes plans needs this bfc or newer
```

**Work on an approved plan.** `bfc start` puts everyone who works on a plan on the same branch:

```
bfc start bfc-5v7x              # switches to the plan's branch, taking it from origin if someone pushed it,
                                # or creates bfc-5v7x-payments-via-stripe from HEAD
git push -u origin bfc-5v7x-payments-via-stripe   # once, so that others' bfc start finds it
bfc show                        # without an ID: the Current plan, the one named in the branch
```

**Check pull requests against their plans.** A pull request names its plan by the Short ID in its branch (as `bfc start` makes it) or a line `Plan: bfc-5v7x` in its description. Ask Claude Code to check a pull request against its plan ("check PR #42 against its plan"): it follows `bfc prime check` and stores the result in the Plans ref. Where the pull request departs from the plan, the plan author sees the Finding in `bfc`, in the Inbox; nothing is written to the pull request.

**With Claude Code.** `bfc setup claude` writes `.claude/settings.json` (a hook that blocks edits unless the Current plan is approved or in progress, and permissions that let Claude Code run `bfc` but not the Gates) and the `beforecode` skill, which sends Claude Code to `bfc prime` whenever you talk about plans. Commit `.claude` through a pull request so it reaches the whole team. Then:

```
bfc setup claude                # once per repository; commit .claude
bfc new "Payments via Stripe"   # the Intent
bfc                             # the TUI: open the plan, g, then Enter, and Claude Code grills
                                # the Intent; answer each Question, ctrl+f finishes, w has it
                                # write plan.md; submit with s, and a teammate approves with a
bfc start bfc-5v7x              # the approved plan becomes the Current plan
claude                          # "implement the current plan": it runs bfc prime and may edit now
```

Until the Current plan is approved, the hook refuses Claude Code's edits and tells it to run `bfc prime`. The Gates (`submit`, `approve`, `request-changes`, `withdraw`, `close`, `done`) and `acknowledge` refuse to run inside Claude Code: they are yours, in the TUI or the CLI. Approval is by someone other than the plan author, unless `approval.required_approvals: 0` in `.beforecode/config.yaml` allows self-approval, for a developer working alone (ADR 0016). An open Question blocks approval; the plan detail says so.

`bfc pull`, `bfc push` and `bfc sync` share plans; concurrent changes are merged, never force-pushed. `bfc` alone opens the TUI, which syncs in the background. `bfc doctor` checks the setup and says how to fix what is wrong; `bfc doctor --fix` applies the safe fixes.

Plans live in the hidden ref `refs/beforecode/plans`: reading and writing plans never touches your working tree, index or branches. The one command that changes your branch is `bfc start`, because you ask it to; it switches like `git switch` does and never pushes. `bfc use <id>` names the Current plan without changing the branch.

## How we work on this repository

Work is tracked as GitHub issues, one thin vertical slice per issue, one small pull request per issue. See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and [CONTEXT.md](CONTEXT.md) for the vocabulary. Agents follow [CLAUDE.md](CLAUDE.md).

## License

BeforeCode is licensed under the [Apache License 2.0](LICENSE).
