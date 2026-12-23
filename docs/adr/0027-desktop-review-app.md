# ADR 0027: A Desktop app for reviewing plans, in place of the web view of phase 6

Date: 2026-12-08. Status: accepted. Decided by the maintainer in plan bfc-58ge (GitHub #83, #164). Amended by [ADR 0033](0033-desktop-app-submits-plans.md) on 2026-12-15: decision 3, the Desktop app also offers submit; withdraw, close and done stay in the TUI and the CLI. Amended by [ADR 0044](0044-the-first-mate.md) on 2026-12-18: decisions 2 and 3, the Desktop app is also where the developer talks to the First mate and decides what waits on them. Amended by [ADR 0052](0052-the-desktop-app-on-electron.md) on 2026-12-23: decision 5, Electron with React in place of Wails with Svelte.

## Context

Phase 6 of `docs/design.md` promised a web view for clients, next to a sync server, realtime chat, stricter identity, GitLab and multiple repositories. The team wants something else first: a desktop application in which a developer reviews a plan, the way a pull request is reviewed on GitHub, without learning the TUI. Nothing recorded what that application is, what it may do and how it reaches the Plans ref, so each of its slices (`bfc-0nec`, `bfc-9gfj`, `bfc-5p7g`, `bfc-x8ak`, `bfc-gq0j`, and the CLI work in `bfc-xvv2` and `bfc-e7ma`) would have had to decide it again.

## Decision

1. **A Desktop app, not a web view.** The Desktop app runs on the developer's machine, in their clone, as them: their git identity is the author of what it writes (identity is the git commit author), and their own `claude` answers Questions to `ai`. A web view would need a server to host it, an identity of its own and access to the repository; none of these exist, and the sync server stays later (decision 6).
2. **It is for review.** The Desktop app shows a plan's Intent and Plan document, lets developers discuss it (comments and replies on the whole plan or on one part of it, stored as Messages and Threads, ADR 0002), lets a developer ask Claude Code about a part of the plan (a Question to `ai`, answered by a thread turn, ADR 0022), and lets a reviewer approve with an optional note. The TUI stays the full client. A second full client would carry every rule twice, and review is what people without the TUI need.
3. **Approve is the only Gate in the Desktop app.** A review ends in an Approval, so the Desktop app offers `approve`. Submit, request changes, withdraw, close and done, creating or editing plans, Tasks and Claims, implementation, the plan check and setup stay in the TUI and the CLI. ADR 0011 holds: the Desktop app is run by a person, never by an agent, and `bfc approve` still refuses inside an agent. Approval by someone other than the plan author (ADR 0016) is checked by `bfc`, not by the app.
4. **Only through `bfc … --json`.** The Desktop app reads and writes plans only by running the `bfc` CLI with `--json` as a subprocess, like agents and scripts (ADR 0008). It never imports `internal/store` or `internal/index` and never writes the Plans ref itself. There stays one writer of the ref, and the `core.Check*` rules, sync and merge are applied in one place. What the Desktop app needs that the CLI cannot do yet is added to the CLI first: `bfc comment` and `bfc answer <ULID>` (`bfc-xvv2`), the `viewer` and `actions` fields of `bfc show --json` and `bfc approve -m` (`bfc-e7ma`).
5. **Wails v3 with Svelte and TypeScript, as a separate module in `desktop/`.** Wails keeps the backend in Go, next to the rest of the project, and uses the system web view instead of shipping a browser. Svelte with TypeScript is a small frontend with types. Wails v2 is the fallback only if v3 has no usable release when `bfc-0nec` starts. `desktop/` is a Go module of its own with its own `go.mod`, built into its own binary: `bfc` stays one static binary built with `CGO_ENABLED=0`, and its `go.mod` gets no Wails dependency.
6. **The rest of phase 6 stays in #24.** The sync server, realtime chat, stricter identity, GitLab and multiple repositories are not part of this work. Each is a large decision of its own, none is needed to review a plan in a clone, and the settled decisions (GitHub only, single repository, identity is the git commit author) stand until one of them is taken up.

## Considered options

- **A web view served by `bfc`** (a local HTTP server opened in the browser). Not chosen: it adds a server and a port to `bfc`, which has no daemon (ADR 0008), and gives nothing the Desktop app does not.
- **A full second client** with Gates, Tasks and the Grill. Rejected: every rule and screen twice; the TUI already is the full client.
- **The Desktop app writes the ref through `internal/store`.** Rejected: two writers of the ref, and the rules of `core.Check*` and the CLI would be repeated or bypassed.
- **Electron or Tauri.** Not chosen: Electron ships a browser, Tauri moves the backend to Rust; Wails keeps one language for the backend.

## Consequences

- `desktop/` appears in the repository as its own Go module, built and tested apart from `bfc`; CI for it is added with its first code.
- The CLI grows the commands and `--json` fields the Desktop app needs, and they are usable by agents and scripts too.
- The Desktop app needs `bfc` and a clone to open; it shows what `bfc` reports and nothing more. ADR 0029 ships it in each release with the `bfc` of the same tag beside it, which it runs before the one on `PATH`.
- The phase 6 exit criterion in `docs/design.md` becomes: a developer reviews a plan in the Desktop app, discusses it with another developer, asks Claude Code about a part of it and approves it.
