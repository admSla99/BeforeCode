# BeforeCode

`bfc` is a Go TUI/CLI for managing plans for AI coding agents. Read `docs/design.md` before any design-affecting change and `CONTEXT.md` for the vocabulary. Use those terms exactly in code, issues and docs.

## Decisions that are settled

Do not reopen these without the maintainer asking. Details and reasons are in `docs/design.md`.

- Go + Bubble Tea (Bubbles, Lip Gloss, Glamour, Huh). One static binary, command name `bfc`.
- Plans are plain Markdown/YAML files stored in the hidden git ref `refs/beforecode/plans`. No Dolt, no server. SQLite is a disposable local cache only.
- Only `.beforecode/config.yaml`, `.beforecode/skills/`, `.beforecode/templates/` and the files written by `bfc setup <harness>` (`.claude/settings.json`, `.claude/skills/beforecode/SKILL.md`) live on normal branches (ADR 0010).
- Git is driven through the system `git` binary (subprocess), never a Go git library.
- GitHub only, single repository. No GitLab, no multi-repo plans.
- Two documents per plan: short `intent.md` (human) and `plan.md` (for agents, with acceptance criteria `AC-1`, `AC-2`, …).
- Agents use the `bfc` CLI with `--json`, like people and scripts; their instructions come from the binary (`bfc prime`). No MCP server, no daemon (ADR 0008).
- The Current plan is bound to the branch by its Short ID (`bfc start`), fallback `bfc use` (ADR 0009). `bfc start` is the first command that changes the current branch, on the user's explicit request.
- Gates (`submit`, `approve`, `request-changes`, `withdraw`, `close`, `done`) and `acknowledge` are for people and refuse to run inside an agent; a PreToolUse hook blocks edits unless the Current plan is `approved` or `in-progress`, except for `.beforecode/`, `.claude/` and the paths in `claude.exempt` (ADR 0011, 0034).
- Data format v2 (ADR 0013): Tasks `T-1`, `T-2`, … in `plan.md`; `claimed`, `released`, `completed` and `done` Events; Handoffs and plan check results as files. Two Claims on one Task: the earlier ULID wins. Upgrading a ref is the explicit `bfc migrate`.
- The plan check runs locally in Claude Code when a developer asks for it, following `bfc prime check`; `bfc check record` stores the result and `bfc push` sends it. Nothing is written to the pull request: Findings are seen in `bfc`, and `bfc` writes nothing to GitHub (ADR 0015, which replaced the GitHub Actions run of ADR 0014). The `check` section of the config can require a passing check before `done` and start checks on its own; `bfc` then only reads the plan's pull requests through `gh` (`gh auth status`, `gh pr list`), never through a token or API of its own (`docs/adr/0023-required-and-automatic-plan-check.md`).
- The Grill is stored as Messages (ADR 0002 section 7). Skills ship in the binary like the templates; the repository's copy wins.
- Approval is by someone other than the plan author; `approval.required_approvals: 0` is self-approval, where the author's own Approval counts. An agent never approves (ADR 0016).
- The Grill asks in rounds, at most 3 per plan, and a Question may carry options and a recommended answer (ADR 0017). A person may skip a Grill Question: the skip is a reply and unblocks approval (ADR 0019).
- An approved plan is implemented from the TUI's tasks tab: `p` copies the Implementation prompt, `i` runs it with `claude -p` in the background (ADR 0020). The agent runs `bfc start` itself when needed (ADR 0025) and opens the pull request when every Task is done, never a Gate (ADR 0021, 0024).
- Questions to `ai` in the Discussion are answered by a Claude Code turn that follows `bfc prime thread` and writes only its reply (ADR 0022).
- Identity is the git commit author. No signing or extra trust rules yet.
- The Desktop app (`desktop/`, a separate Go module and binary, Wails v3 with Svelte + TypeScript) is for review: it shows the Intent and Plan document, the Discussion, asks Claude Code about a part of the plan, submits a draft and approves: submit and approve are the only Gates it offers (ADR 0033). It reaches plans only through `bfc … --json`, never `internal/store` (ADR 0027).
- Apache-2.0.

## Workflow

1. Work only on a GitHub issue. Each issue is one thin vertical slice with acceptance criteria. If the issue is unclear, grill the maintainer before writing code.
2. One issue, one branch, one small pull request that says `Closes #<n>`.
3. Test first. Storage and sync code is tested against temporary git repositories, with a local bare repository as the remote. No network in unit tests.
   Starting git is slow on Windows, so tests run in parallel (`t.Parallel()`) and never change process state: in `cmd/bfc` run commands with `bfcIn` (the directory goes in the command's context, see `cmd/bfc/workdir.go`), set variables with `setEnv`, not `t.Setenv` or `t.Chdir`, and start from a fixture (`newLocalRepo`, `newClone`, `twoClones`, `sharedProject`, `joinedClones`; `copyFixture` makes a new one). The plan-state helpers (`draftWithPlan`, `approvedTwoTasks`, `claimedPlan`, `approvedPlan`) start from fixtures too, built in `fixture_test.go` without running bfc in each test. In `internal/store` and `internal/index`, pass variables to `store.Open`. A test that must change process state, such as `PATH`, stays serial and says why.
4. Locally run `go build ./...` and the tests of the packages you changed (`go test -count=1 ./internal/tui -run Grill`), then review the diff against the issue's acceptance criteria. Do not run the full `go test ./...` or `golangci-lint run` locally: it is slow on Windows, and CI runs both on every pull request. Check the pull request's CI result instead, and fix what fails there.
5. If the implementation must depart from the issue or from `docs/design.md`, say so in the pull request and update the document in the same pull request. Record a non-obvious decision as an ADR in `docs/adr/`.

Suggested skills (mattpocock/skills): `grilling` for unclear issues, `prototype` for TUI and state-model questions, `tdd` for implementation, `code-review` before a pull request, `domain-modeling` when touching `CONTEXT.md` or ADRs. They come from the user-installed `mattpocock-skills` plugin, not from this repository; see `CONTRIBUTING.md`. If they are missing, say so instead of guessing their content.

## Commands

Requires Go 1.27+ and golangci-lint v2 (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`).

```
go build ./...
go test -count=1 ./...
golangci-lint run
go run ./cmd/bfc                                          # usage
go run ./cmd/bfc version                                  # prints "bfc dev"
go build -ldflags "-X main.version=v0.1.0" ./cmd/bfc      # inject the version
```

Run tests with `-count=1`: it turns off the test cache, whose bookkeeping (every file and variable a test reads, checked again after the test binary exits) takes longer than the `cmd/bfc` tests themselves on Windows.

The Desktop app is a separate module in `desktop/` (ADR 0027); see `desktop/README.md`. It needs Node.js 24 and the Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`):

```
cd desktop && go test -count=1 ./... && golangci-lint run --config ../.golangci.yml ./...
cd desktop/frontend && npm ci && npm run check && npm test
cd desktop && wails3 build                                # bin/bfc-desktop
```

The CLI uses Cobra (`github.com/spf13/cobra`). Commands live in `cmd/bfc/`.

CI (`.github/workflows/ci.yml`) runs build (also with `CGO_ENABLED=0`) and `go test -race` on Linux and macOS, build and `go test` on Windows in five parallel jobs (`cmd/bfc` in four shards cut by `scripts/test-shard.sh <index> <count> <package>`, every other package in the fifth), every `go test` with `-count=1` (no test cache) and `-timeout 30m`, and `golangci-lint` with the linter set in `.golangci.yml` on every pull request and push to `main`. `.github/workflows/release-config.yml` runs `goreleaser check` on `.goreleaser.yaml`, only when `.goreleaser.yaml`, `go.mod`, `cmd/bfc/**` or that workflow change. Pushing a `v*` tag runs `.github/workflows/release.yml`: GoReleaser builds the release binaries as a draft release (the tag becomes `main.version`), the `desktop` job builds the Desktop app on Windows, macOS and Linux and uploads it packed with the tag's `bfc` (`desktop/build/release/pack.sh`), and the `publish` job uploads `checksums-desktop.txt` and publishes the release (ADR 0029). In `ci.yml`, the `desktop` job builds and tests the Desktop app on Linux, macOS and Windows and lints `desktop/`. A successful pull request run uploads the artifact `tested-tree-<tree>` (job `Tested`); a push to `main` whose tree has one from a pull request run of this repository skips the test and Desktop jobs and runs only `Lint` (job `Already tested`, ADR 0030). `.gitattributes` keeps LF line endings on Windows so gofmt passes there too.

## Package layout (target)

```
templates.go      default templates embedded from .beforecode/templates
cmd/bfc/          entry point
internal/config/  .beforecode/config.yaml parsing (ADR 0003, no I/O)
internal/core/    plan lifecycle, events, approval policy (no I/O)
internal/store/   hidden-ref storage through git plumbing
internal/index/   SQLite cache rebuilt from the ref
internal/doctor/  bfc doctor: setup checks and safe fixes (ADR 0006, 0007)
internal/update/  bfc update: find, download and install a release (ADR 0018)
internal/install/ tests of install.sh and install.ps1 against a fake release
internal/agent/   Agent interface and harness adapters
internal/tui/     Bubble Tea screens
e2e/              end-to-end test: the bfc binary in two clones of one bare remote
desktop/          the Desktop app: its own Go module, Wails v3 + Svelte, runs bfc --json (ADR 0027)
```

`core` must not import `store`, `agent` or `tui`. `core` does not know which harness is running.

## TUI conventions

Set by the plan list (`internal/tui/planlist.go`, issue #16); every new screen follows them.

- Bubble Tea v2: import `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/lipgloss/v2`, not the older `github.com/charmbracelet/...` paths.
- One screen per file in `internal/tui`: a value-type model with an exported constructor that takes its dependencies.
- A screen gets data through a small interface that `tui` defines (`Plans`), implemented in `cmd/bfc` (`tuiPlans` in `tui.go`) and faked in tests. `tui` imports `core` only, never `store`; all I/O runs inside a `tea.Cmd`. Anything that needs the terminal, such as the editor, runs through `tea.ExecProcess` in the adapter. Writes reuse the CLI's code (`writeReview`), never a copy of it.
- The root model `tui.App` switches screens and owns the background sync (`Syncer`, the `syncState` reducer in `sync.go`). Screens know nothing about sync: they receive the status text from the app and reload on its messages. A screen reports a local change by returning its result message (`PlanCreatedMsg`, `PlanEditedMsg`, `reviewDoneMsg`); the app syncs after it.
- A screen shows only the actions the current user may take now; the adapter decides them with the `core.Check*` rules.
- Keys: one key map per screen in `keys.go`, built with `bubbles/key`; the help line is rendered from the bindings. Styles: the `Theme` in `theme.go`, one Lip Gloss style per role built from the logo's palette (cyan, orange, navy), with dark and light shades and explicit ANSI 256 and 16 fallbacks (ADR 0032). The app hands it to every screen through its constructor; `theme.go` is the only file that names a color, and a test fails when another does. The adapter picks dark or light and the color profile before the program starts; `NO_COLOR` turns colors off and the selection keeps reverse video. Plan documents are rendered by `renderMarkdown` with a Glamour style built from the same palette.
- Every view fits 80x24: the help line sits on the bottom row and lines are cut with `truncate`.
- Tests drive the screen with `teatest/v2` and the fake adapter, then compare the final view, stripped of styling, with `testdata/<test name>.golden`. Review each golden file by eye; regenerate them with `go test ./internal/tui -update`. Start a test model with `newTestModel` and wait with `waitFor` (`vscreen_test.go`): it feeds the output into a virtual terminal (`charmbracelet/x/vt`) and searches the text on the screen, because the renderer redraws only changed cells and a word is often not a contiguous string in the output. Results arrive asynchronously, so before the next key or quitting, wait for text that only the expected state shows, not text an earlier step already put on the screen. Keep timer-dependent text such as the sync status out of golden files. Run the TUI tests with `-race`.
- `bfc` without a command opens the TUI only when stdin and stdout are a terminal; otherwise it prints usage.

## Rules for the hidden ref

- Never touch the user's working tree, index, or current branch when reading or writing plans. `bfc start` changes the current branch only because the user asked for it, and it never touches the ref (ADR 0009). Use `hash-object`, a temporary index (`GIT_INDEX_FILE`), `write-tree`, `commit-tree`, `update-ref`.
- Events, messages, handoffs and checks are append-only: one new file per item, named by ULID. Never rewrite them. The file formats are in `docs/adr/0002-data-format-v1.md`.
- Plan state is derived from `events/`, never stored.
- Never force-push the ref. On a rejected push: fetch, merge in memory with `git merge-tree --write-tree`, retry.

## Agent skills

### Issue tracker

GitHub Issues in admSla99/BeforeCode (in cloud sessions through the GitHub MCP tools). See `docs/agents/issue-tracker.md`.

### Triage labels

The five default roles, each label named after its role (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` and `docs/adr/` at the repository root. See `docs/agents/domain.md`.
