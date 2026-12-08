## Context

First code of the desktop review app (ADR 0026 from plan `bfc-58ge`, GitHub #83, #165). Decided there: Wails v3 (v2 only if v3 has no stable release when this starts), a Svelte + TypeScript frontend, a separate Go module in `desktop/`, and access to plans only through the `bfc` CLI with `--json` run as a subprocess (ADR 0008). The app never imports `internal/...` packages of `bfc` and never runs `git` on the plans ref itself.

This slice gives every later slice its window, its build and its single way of calling `bfc`, and shows something useful already: a repository's plans. Later slices: reading a plan (`bfc-9gfj`), the discussion (`bfc-5p7g`), Ask Claude (`bfc-x8ak`), approve (`bfc-gq0j`).

`bfc list --json` (shape in `docs/design.md`, "Reading plans from the command line") gives `short_id`, `title`, `state`, `author`, `labels`, `last_activity`. A nested `go.mod` keeps `desktop/` out of the root module, so `go build ./...`, `go test ./...` and the `CGO_ENABLED=0` build of `bfc` are unaffected.

## Approach

- Scaffold `desktop/` from the official Wails v3 Svelte + TypeScript template: `desktop/go.mod` (module `github.com/admSla99/BeforeCode/desktop`), `desktop/main.go`, `desktop/frontend/` (Vite, Svelte, TypeScript). Product name "BeforeCode".
- A Go package `desktop/internal/bfccli` with one runner: `Run(ctx, dir string, args ...string) ([]byte, error)` runs `bfc <args>` in `dir` with a timeout, returns stdout, and turns a non-zero exit into an error carrying bfc's stderr text; `JSON[T]` decodes it. The `bfc` path is found with `exec.LookPath`. Every later slice calls `bfc` only through this package. Tests use a fake `bfc` executable built in the test (a tiny Go program in `testdata`), never a real ref or network.
- A Wails service exposed to the frontend with: `Version()` (`bfc version`), `ChooseRepository()` (native folder dialog), `Plans(dir)` (`bfc list --json`), and the last repository stored in `settings.json` under `os.UserConfigDir()/BeforeCode/`.
- Frontend: a start view that shows the `bfc` version or "bfc was not found on PATH" with a link to the install instructions in the README; a "Open repository…" action; the plan list (Short ID, title, state, author, newest activity first as `bfc` returns it). Errors from `bfc` (not a git repository, no plans ref, `bfc doctor` hints) are shown as text in the view, never as a crash or a blank window.
- CI: a new job `desktop` in `.github/workflows/ci.yml` on ubuntu, macos and windows: set up Go and Node, install the GTK/WebKitGTK development packages on Linux, install the Wails v3 CLI, then `go vet`/`go test ./...` in `desktop/`, `npm ci`, `npm run check` (svelte-check) and `npm test` (vitest) in `desktop/frontend/`, and the Wails build. golangci-lint also runs on `desktop/` with the repository's `.golangci.yml`. The existing jobs stay unchanged.
- `desktop/README.md`: prerequisites, how to run in dev mode and how to build.

## Affected areas

- `desktop/` (new): `go.mod`, `go.sum`, `main.go`, `internal/bfccli/`, the service, `frontend/` (Svelte + TypeScript), `README.md`, Wails build config.
- `.github/workflows/ci.yml`: the new `desktop` job and the lint step for `desktop/`.
- `.gitignore`: build output and `node_modules` of `desktop/`.
- `CLAUDE.md`, "Commands": how to build and test the app.

## Out of scope

- Reading a plan, the discussion, Ask Claude and approve (later plans).
- Tabs, several repositories at once, sync.
- Release packaging, installers, code signing and notarisation.
- Any change to `bfc` itself.

## Tasks

- T-1: Scaffold the Wails v3 Svelte + TypeScript app in `desktop/` as its own Go module, with `desktop/README.md`, `.gitignore` entries and the build and test commands in `CLAUDE.md`.
- T-2: Add `desktop/internal/bfccli` (run `bfc` in a directory, decode `--json`, errors with stderr text, `bfc` missing) with tests against a fake `bfc`.
- T-3: Add the service and views: `bfc` version or "not found", choose a repository, remember it in the user config dir, list its plans from `bfc list --json`, readable errors; frontend tests for the list and error views.
- T-4: Add the `desktop` CI job on Linux, macOS and Windows and lint `desktop/` with golangci-lint, leaving the existing jobs unchanged.

## Acceptance criteria

- AC-1: Following `desktop/README.md`, the app builds and opens a window on Windows, macOS and Linux.
- AC-2: With `bfc` on PATH the window shows its version; without it the window says `bfc` was not found and where to get it.
- AC-3: After choosing a clone that has plans, the list shows the same plans, in the same order, with the same Short ID, title, state and author as `bfc list` in that clone.
- AC-4: Choosing a folder that is not a git repository, or a repository without a plans ref, shows bfc's error text in the window; the app keeps running.
- AC-5: After a restart the app opens the repository chosen last.
- AC-6: `go test ./...` in `desktop/` passes using a fake `bfc`, with no network and no real plans ref; `npm run check` and `npm test` pass in `desktop/frontend/`.
- AC-7: CI builds and tests the app on all three systems and lints `desktop/`; `go build ./...` with `CGO_ENABLED=0` at the repository root still builds `bfc` without any Wails dependency in the root `go.mod`.
