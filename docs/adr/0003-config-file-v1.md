# ADR 0003: `.beforecode/config.yaml` version 1 (and versions 2 to 12)

Date: 2026-11-17. Status: accepted. Settled with the maintainer for issue #8 (`bfc init`).

## Decision

`.beforecode/config.yaml` lives on normal branches (ADR 0001) and changes through pull requests. Version 1 has exactly these keys:

```yaml
# BeforeCode configuration. Change it through a pull request.
version: 1

approval:
  # Approvals by people other than the plan author needed before a plan is approved.
  required_approvals: 1

sync:
  # false: plans stay in this clone and are never pushed (bfc init --local).
  enabled: true
  # The git remote that receives refs/beforecode/plans. Only when enabled.
  remote: origin
```

| Key | Type | Rule |
| --- | --- | --- |
| `version` | integer, required | `1`. A greater value makes `bfc` stop with "update bfc". |
| `approval.required_approvals` | integer ≥ 1, required (≥ 0 from version 4, ADR 0016) | Copied into each `submitted` event at submit time (ADR 0002, section 4). Same name as that field. |
| `sync.enabled` | boolean, required | `false` is local mode. |
| `sync.remote` | string | Required when `sync.enabled` is `true`, absent when it is `false`. The **name** of a git remote, not its URL. |

- **Strict reading.** An unknown key is an error that names the key. A misspelt approval policy must not be silently ignored.
- **Generated with comments.** `bfc init` writes the file with short comments, as above, because people edit it in pull requests.
- **Code.** Parsing and validation live in `internal/config`, which reads bytes and does no git I/O. The YAML library is `go.yaml.in/yaml/v3` with known-field checking.

## `bfc init` behaviour that follows

- `sync.remote` defaults to `origin`; `--remote <name>` picks another. If the remote does not exist, `init` fails and suggests `--remote` or `--local`.
- Before creating the plans ref, `init` runs `git ls-remote <remote> refs/beforecode/plans`. If the ref is there, `init` refuses and points to `bfc bootstrap`. If the remote cannot be reached, `init` fails and suggests retrying or `--local`, because skipping the check could create a second, unrelated plans ref.
- `init` never pushes. It ends by telling the user to commit `.beforecode/` and run `bfc push`.
- `init` never overwrites. An existing `config.yaml`, template or plans ref is kept and reported as already there. The fetch refspec is added only when the config in place has `sync.enabled: true` and the refspec is missing.
- With a `config.yaml` in place, `--local` and `--remote` have no effect and `init` says so. If that config names a remote missing from this clone, the error says to add the remote or edit the file.
- The default templates are embedded in the binary from this repository's own `.beforecode/templates/` through a small package at the module root, so there is one copy of each file.

## Considered options

- **A `harnesses` section now.** `docs/design.md` mentions it, but nothing reads it before phase 2. Added then, in a new ADR.
- **Sync off as an empty or missing `sync.remote`, or a `sync.mode` string.** Rejected; an explicit boolean is the clearest to read in a pull request.
- **Remote URL instead of name.** Rejected because the URL differs between clones (SSH or HTTPS), while the remote name is shared.
- **Local mode in `.git/config` instead of `config.yaml`.** Rejected to keep the issue's design: local mode is for a solo repository where nothing is shared.
- **Canonical templates under `internal/`, kept equal to `.beforecode/templates/` by a test.** Rejected; two copies of the same files with a test to keep them equal is more to maintain than one embed package.

## Consequences

- Local mode is committed, so everyone who clones the repository also gets `sync.enabled: false`. Turning sync on later is a pull request that changes this file, followed by `bfc init` again to add the refspec.
- The `ls-remote` check runs only while the plans ref is missing locally. A repository that started in local mode and later turns sync on is not checked against an unrelated plans ref on the remote; the first `bfc push` will reveal it.
- Changing `required_approvals` does not change the state of plans already submitted, because the count is fixed in each `submitted` event.
- Every new key bumps `version`, so an older binary stops with "update bfc" instead of an unknown-key error.

## Version 2 (2026-11-17, issue #17)

Version 2 adds one optional key, following the rule above that every new key bumps `version`:

| Key | Type | Rule |
| --- | --- | --- |
| `sync.interval` | integer, optional | Seconds between background syncs while the TUI is open, 5 to 3600. Missing means 15. Allowed from version 2 and only when `sync.enabled` is `true`. |

- `bfc` reads versions 1 and 2. A version 1 file keeps working unchanged, with an interval of 15 seconds.
- `bfc init` writes version 2, and `interval: 15` when sync is on.
- A version 1 binary stops on a version 2 file with "update bfc".
- The interval is in the committed file, so the whole team shares it. A per-clone setting was not needed.

## Version 3 (2026-11-19, issue #59)

Version 3 adds an optional `claude` section for Claude Code, the first harness (ADR 0008, 0011):

```yaml
claude:
  # The command that starts Claude Code: a name on PATH or an absolute path.
  command: claude
  # false: the PreToolUse hook allows edits without an approved plan.
  enforce: true
```

| Key | Type | Rule |
| --- | --- | --- |
| `claude.command` | string, optional | The command the agent adapter starts (`<command> -p --output-format stream-json --verbose … -- <prompt>`). Missing means `claude`; empty is an error. |
| `claude.enforce` | boolean, optional | Whether `bfc hook pre-tool-use` blocks edits without an approved Current plan (ADR 0011). Missing means `true`. |

- The section and both keys are optional. A missing key takes its default, so a version 1 or 2 file keeps working with `claude` and enforcement on.
- The section is allowed only in version 3; in an older file it is an error that names version 3. Unknown keys inside it are errors, as everywhere.
- `bfc init` writes version 3 with the whole section and its defaults, commented, so that a team sees both settings in the file it edits in pull requests.
- `bfc doctor` reports whether `claude.command` is found (`exec.LookPath`). Claude Code is optional for `bfc`, so a missing command is a warning, not a failure.
- `claude.command` is one executable, not a shell line; arguments for it are not supported. It is a name looked up on `PATH` or an absolute path: a relative path would be resolved against a different directory by `bfc doctor` and by the agent adapter, which runs in the agent's working directory.
- A version 2 binary stops on a version 3 file with "update bfc".

## Version 4 (2026-11-26, issue #143)

`approval.required_approvals` may be `0`, which is self-approval: the plan author's own Approval counts, and one Approval is still needed (ADR 0016).

| Key | Type | Rule |
| --- | --- | --- |
| `approval.required_approvals` | integer ≥ 0, required | `0` only in version 4; in an older file it is an error that names version 4. Negative values are errors. |

- No key is added; the version changes because an older binary must stop with "update bfc" instead of rejecting the value.
- `bfc init` writes version 4 with the default `required_approvals: 1` and a comment that explains `0`.
- A version 3 binary stops on a version 4 file with "update bfc".

## Version 5 (2026-12-06, plan bfc-6ds2)

An optional `check` section configures the plan check (ADR 0035).

| Key | Type | Rule |
| --- | --- | --- |
| `check.required` | boolean, optional | Default `false`. `true`: `bfc done` refuses a plan whose open or merged pull requests have no passing plan check, unless `--skip-check "<reason>"` is given. Any other value is an error that says `true or false`. |
| `check.run` | `manual` or `auto`, optional | Default `manual`: a plan check runs only when someone asks Claude Code for it. `auto`: `bfc` also starts one after a non-interactive run and offers one in `bfc done` and the TUI. Any other value is an error that names both. |

- The section is allowed only in version 5; in an older file it is an error that names version 5.
- `bfc init` writes version 5 and no `check` section, so a new repository behaves as before; the section is added by hand through a pull request.
- A version 4 binary stops on a version 5 file with "update bfc".

## Version 6 (2026-12-08, plan bfc-1qqj)

An optional `done` section says what `bfc` does when every counted pull request of a plan is merged (ADR 0026).

| Key | Type | Rule |
| --- | --- | --- |
| `done.on_merge` | `offer` or `auto`, optional | Default `offer`: the plan detail offers `done` and a person confirms it with one key. `auto`: after each successful sync in the TUI and in `bfc sync`, `bfc` takes `done` on its own. Any other value is an error that names both. |

- The section is allowed only in version 6; in an older file it is an error that names version 6.
- `bfc init` writes version 6 and no `done` section, so a new repository behaves as `offer`.
- A version 5 binary stops on a version 6 file with "update bfc".

## Version 7 (2026-12-16, plan bfc-94vc)

An optional `claude.exempt` key lists the paths the PreToolUse hook allows without a plan (ADR 0034).

| Key | Type | Rule |
| --- | --- | --- |
| `claude.exempt` | list of strings, optional | Globs from the repository root, with `/` between directories: `*`, `?` and `[...]` within one segment, `**` across segments, a trailing `/` for everything under a directory. Missing or empty means no path besides `.beforecode/` and `.claude/` is exempt. An entry that is empty, absolute (leading `/` or a drive letter), contains a `..` segment or a backslash, or is not a valid glob is an error that names the key and the entry; so is a value that is not a list of strings. |

- The key is allowed only in version 7; in an older file it is an error that names version 7.
- `bfc init` writes version 7 and no `exempt` key, so a new repository behaves as before.
- A version 6 binary stops on a version 7 file with "update bfc"; inside its hook that blocks every edit outside `.beforecode/` and `.claude/` until the clone updates `bfc`.

## Version 8 (2026-12-17, issue #251)

An optional `claude.models` key lists the models `bfc` starts Claude Code with (ADR 0041).

| Key | Type | Rule |
| --- | --- | --- |
| `claude.models` | list of strings, optional | Model names from the one that runs Tasks to stronger ones. Missing means `bfc` names no model. An empty list, an empty or blank name, an entry that is not a string and a value that is not a list are errors that name the key. |

- The key is allowed only in version 8; in an older file it is an error that names version 8.
- `bfc init` writes version 8 and no `models` key, so a new repository behaves as before.
- A version 7 binary stops on a version 8 file with "update bfc".

## Version 9 (2026-12-17, issue #256)

An optional `gate` section configures the shell gate of the sessions `bfc` starts (ADR 0042).

| Key | Type | Rule |
| --- | --- | --- |
| `gate.allow` | list of strings, optional | Prefixes of commands that the table of ADR 0042 would refuse and this repository permits, matched word by word (`git stash` matches `git stash pop`, not `git stashx`). Missing and `[]` mean no exception. An empty prefix, an entry that is not a string and a value that is not a list are errors that name the key. |
| `gate.model` | string, optional | Does nothing since #303, because the gate asks no model; `bfc doctor` says to remove it. An empty name is an error. |

- The section is allowed only in version 9; in an older file it is an error that names version 9.
- `bfc init` writes version 9 and no `gate` section, so a new repository behaves as the default list says.
- A version 8 binary stops on a version 9 file with "update bfc".

## Version 10 (2026-12-21, issue #232)

An optional `rigor` key sets the default rigor of the plans of the repository (ADR 0046).

| Key | Type | Rule |
| --- | --- | --- |
| `rigor` | `quick`, `default` or `careful`, optional | The level of a plan whose `intent.md` sets none. Missing means `default`. Any other value, an empty one included, is an error that names the three levels. |

- The key is allowed only in version 10; in an older file it is an error that names version 10.
- `bfc init` writes version 10 and no `rigor` key, so a new repository behaves as `default`.
- A version 9 binary stops on a version 10 file with "update bfc".

## Version 11 (issue #223)

Version 11 adds `run.parallel`, an optional positive integer limiting simultaneous Task sessions of the runner (ADR 0037). Missing means 2, including in older config files. An explicit zero or negative value is refused. Claims and merges are serialized; only dependency-ready Task sessions overlap (ADR 0038). The Plans ref remains data format v2. Since [ADR 0061](0061-room-and-the-limit-of-the-subscription.md) (2026-12-27) the key is read and does nothing.

```yaml
run:
  parallel: 2
```

## Version 12 (2026-12-23, plan bfc-p4jw)

An optional section `roles` sets what the sessions that `bfc` starts begin with, per role ([ADR 0051](0051-what-a-session-starts-with.md)).

```yaml
roles:
  firstmate:
    effort: low
    skills: project         # off, project, all, or a list of names
    tools: [WebSearch]      # beside the tools of the role
    commands: [go test]     # beside the commands of the First mate, or all
  task:
    mcp: [playwright]       # servers of the repository's .mcp.json
```

| Key of a role | Type | Rule |
| --- | --- | --- |
| `effort` | `low`, `medium`, `high`, `xhigh` or `max` | Replaces the effort of the role. |
| `skills` | `off`, `project`, `all` or a list of names | A name is the directory of a `SKILL.md` in `.claude/skills` or `.agents/skills`. |
| `tools` | list of built-in tools of Claude Code | Adds to the tools of the role. A tool that writes files is refused for a role that has none, `Skill` always (`skills: all` gives it), and one that runs commands beside the shell gate. |
| `mcp` | list of servers of `.mcp.json` | Adds them; without the key a session has no MCP server. |
| `commands` | `all` or a list of command prefixes | `firstmate` only. |

- The roles are `firstmate`, `grill`, `write-plan`, `thread`, `task`, `review-fix`, `review`, `plan-check`, `pull-request` and `doctor`. Any other name, key or value is an error that names the key.
- The section is allowed only in version 12; in an older file it is an error that names version 12.
- The section counts only from the default branch's committed copy, like `gate.allow`.
- A developer's own settings of the first four roles have the same form, without `version`, in `beforecode/config.yaml` of the common git directory. That file has no other section.
- `bfc init` writes version 12 and no `roles` section, so a new repository has the built-in defaults.
- A version 11 binary stops on a version 12 file with "update bfc".

## Version 13 (2026-12-25, #326, [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md))

- `roles` may name the role `crewmate`, that of a Crewmate for a question, with the keys of version 12. In an older file it is an error that names version 13; a file without it stays valid in its version.
- `crewmate` can also be set in the developer's own file, and only there it has the key `max_cost`: what each Crewmate may cost, in dollars, a positive number with at most two decimals. In the team's file `max_cost` is an error.
- `bfc init` writes version 13. A version 12 binary stops on it with "update bfc".
