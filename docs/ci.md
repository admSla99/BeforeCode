# CI and local commands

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

The fixtures that a test starts from are named in `AGENTS.md`. The plan-state helpers (`draftWithPlan`, `approvedTwoTasks`, `claimedPlan`, `approvedPlan`) start from fixtures too, built in `fixture_test.go` without running bfc in each test.

The Desktop app is an npm package in `desktop/` (ADR 0052); see `desktop/README.md`. It needs Node.js 24.15 or newer, and Go for the `bfc` of its tests. The root `go.mod` ignores the folder, so the Go commands above do not look into it:

```
cd desktop && npm ci && npm run check && npm test
cd desktop && npm run build && npm run test:e2e       # starts the built app
```

The CLI uses Cobra (`github.com/spf13/cobra`). Commands live in `cmd/bfc/`.

CI (`.github/workflows/ci.yml`) runs build (also with `CGO_ENABLED=0`) and `go test -race` on Linux, build and `go test` on Windows in five parallel jobs (`cmd/bfc` in four shards cut by `scripts/test-shard.sh <index> <count> <package>`, every other package in the fifth), every `go test` with `-count=1` (no test cache) and `-timeout 30m`, and `golangci-lint` with the linter set in `.golangci.yml` on every pull request and push to `main`. `.github/workflows/release-config.yml` runs `goreleaser check` on `.goreleaser.yaml`, only when `.goreleaser.yaml`, `go.mod`, `cmd/bfc/**` or that workflow change. Pushing a `v*` tag runs `.github/workflows/release.yml`: GoReleaser builds the release binaries as a draft release (the tag becomes `main.version`), the `desktop` job checks and tests `desktop/` on Windows and Linux, takes the tag's `bfc` from GoReleaser's archives (`node scripts/release.mjs unpack`), packs it into the NSIS installer, the AppImage and the `.deb` with `electron-builder` (`desktop/electron-builder.yml`) and uploads them with `latest.yml` and `latest-linux.yml`, and the `publish` job publishes the release only when `node scripts/release.mjs check` finds all of them and their sums match. A release has no macOS app. In `ci.yml`, the `desktop` job checks, tests and builds the Desktop app on Linux and Windows and runs the Playwright tests of the built app, on Linux under `xvfb`. It then builds the packages of that system with a `bfc` of the test version `v0.0.1` (`electron-builder --publish never`), checks their names and `latest*.yml` (`release.mjs check <tag> <dir> win32|linux`), and on Linux starts the AppImage and the installed `.deb` (`desktop/e2e/packaged.spec.ts`), writing to the job summary whether Chromium's sandbox was on; `macos.yml` only builds the app. macOS is tested after the merge, never on pull requests, because GitHub's macOS runners often took longer to start than the rest of CI took to finish (ADR 0043): `.github/workflows/macos.yml` runs the same build, `go test -race` and Desktop app steps on `macos-latest` on every push to `main`, daily at 03:17 UTC, and on request for any branch (`gh workflow run macos.yml --ref <branch>`), which is worth doing before merging a change to macOS-specific code. A successful pull request run uploads the artifact `tested-tree-<tree>` (job `Tested`); a push to `main` whose tree has one from a pull request run of this repository skips the test and Desktop jobs of `ci.yml` and runs only `Lint` there (job `Already tested`, ADR 0030); `macos.yml` runs either way. `.gitattributes` keeps LF line endings on Windows so gofmt passes there too. `scripts/test-shard.sh --list <index> <count> ./cmd/bfc` prints the tests of one shard. Branch protection on `main` requires `Test (ubuntu-latest)` and `Lint`; every check must pass before a pull request can be merged.

The docs check (`internal/docscheck`, ADR 0035 and issue #210) is an ordinary Go test. It runs in the job that tests every package outside `cmd/bfc`, through the same `go test` as the rest. It fails when `AGENTS.md` has more than 1,500 words, when two files in `docs/adr` share a number, when a page under `docs/` is missing from `docs/README.md`, or when `docs/README.md` lists a page that does not exist. Each failure names the file and what makes the check pass.

