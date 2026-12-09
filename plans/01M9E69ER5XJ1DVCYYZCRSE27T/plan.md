## Context

The GitHub page is the first thing a new user sees, and today it does not show what `bfc` is. The README opens with a status paragraph about phases and ADRs, has no image, and mixes the install with long command walk-throughs. The repository has no description, topics or social preview, and no code of conduct, security policy or bug and feature templates (only `.github/ISSUE_TEMPLATE/slice.md`).

Decisions from the author (Questions on intent.md):

- Logo: a simple SVG drawn by hand in the repository (a terminal and checklist motif with the `bfc` wordmark), with light and dark variants.
- TUI demo: an animated GIF recorded with VHS from a scripted demo repository, plus a few static PNG screenshots. VHS runs from its Docker image, so recording does not depend on the host OS.
- Contact: security reports go through GitHub private vulnerability reporting, and conduct reports go to the maintainer through GitHub. No email address is published.
- The long walk-throughs move from the README to `docs/guide.md`. The README keeps a short quick start and links to the guide.

Constraints:

- The README must describe `bfc` as it is today (v0.4.0). Do not document features that are planned but not built.
- Use the vocabulary of `CONTEXT.md` (Intent, Grill, Gate, Current plan, Task, Claim, Handoff, Finding) exactly.
- Images live on the normal branch under `docs/assets/` (ADR 0010 restricts only `.beforecode/` content on branches, not docs).
- GitHub renders Mermaid in Markdown, so the plan flow diagram is a Mermaid block, not an image.
- The social preview image cannot be set through the API. The maintainer uploads it in the repository settings.
- Assumed: the demo repository is fictional, for example a "Payments via Stripe" plan with sample Tasks, and has no real people's names or emails.

## Approach

Build the visual assets first, then rewrite the README around them, then add the community files and repository metadata.

1. **Assets.** Hand-written SVGs for the logo (`docs/assets/logo.svg`, `docs/assets/logo-dark.svg`), shown in the README with `<picture>` and `prefers-color-scheme`. A 1280x640 social preview PNG made from the logo and the tagline.
2. **Demo.** `scripts/demo/setup.sh` builds `bfc` for Linux and creates a temporary repository with a local bare remote and a few plans in different states (draft with a Grill, in review, approved with Tasks, in progress), with `approval.required_approvals: 0`. VHS tapes in `scripts/demo/*.tape` drive the TUI over that repository. `scripts/demo/record.sh` runs the setup and the tapes inside the `ghcr.io/charmbracelet/vhs` Docker image and writes `docs/assets/demo.gif` and the PNG screenshots. One command regenerates everything, and the README of `scripts/demo/` documents it. The GIF stays under 5 MB, 80x24 or a little larger, and lasts at most about 30 seconds.
3. **README.** New order: centred logo, a one-sentence tagline, badges (CI workflow status, latest release, license, Go version from go.mod), the demo GIF, then "Why BeforeCode" (three or four points), "How it works" (the Mermaid flow: Intent → Grill → plan.md → review and approval → implementation with Tasks → plan check), "Quick start" (install one-liners, `bfc init`, `bfc setup claude`, `bfc new`, `bfc`), screenshots, a "Documentation" section with links (guide, design, ADRs, CONTEXT), "Contributing", "License". The status paragraph becomes one short line ("Early development, v0.x: the data format may change").
4. **Guide.** `docs/guide.md` gets today's walk-throughs (join a repository, migrate, work on an approved plan, implement from the TUI, check pull requests, with Claude Code, syncing), checked against the current CLI help.
5. **Community files.** `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1, reporting through GitHub to the maintainer), `SECURITY.md` (supported versions: the latest release; how to report through private vulnerability reporting), issue forms `bug_report.yml` (bfc version, OS, git version, steps, expected and actual) and `feature_request.yml`, and `config.yml` that keeps blank issues off and links to the guide. `slice.md` stays.
6. **Repository metadata.** Set the description and topics with `gh repo edit` (topics such as `cli`, `tui`, `go`, `bubbletea`, `ai-agents`, `claude-code`, `planning`, `git`, `developer-tools`), enable private vulnerability reporting, and list the manual step of uploading `docs/assets/social-preview.png` in `docs/release-checklist.md`.

## Affected areas

- `README.md` (rewritten)
- `docs/guide.md` (new), `docs/assets/` (new: logo SVGs, social preview, demo GIF, screenshots)
- `scripts/demo/` (new: setup script, VHS tapes, record script, short README)
- `CODE_OF_CONDUCT.md`, `SECURITY.md` (new)
- `.github/ISSUE_TEMPLATE/bug_report.yml`, `feature_request.yml`, `config.yml` (new)
- `CONTRIBUTING.md` (links to the code of conduct and the guide)
- `docs/release-checklist.md` (regenerate the demo when the TUI changes, upload the social preview)
- GitHub repository settings: description, topics, private vulnerability reporting
- No Go code changes

## Out of scope

- A website or GitHub Pages site.
- Changes to `bfc` behaviour or the TUI to make screenshots look better.
- Translations of the README.
- Announcing or promoting the project elsewhere.
- A published contact email.
- Running the demo recording in CI.

## Tasks

- T-1: Draw the logo as hand-written SVGs, `docs/assets/logo.svg` and `docs/assets/logo-dark.svg`, and make the 1280x640 social preview `docs/assets/social-preview.png` from the logo and the tagline.
- T-2: Write the demo: `scripts/demo/setup.sh` (Linux build of bfc, temporary repository with a bare remote and sample plans in draft, in-review, approved and in-progress states), VHS tapes, and `scripts/demo/record.sh`, which runs them in the VHS Docker image and writes `docs/assets/demo.gif` and the PNG screenshots. Commit the generated assets and document the command in `scripts/demo/README.md`.
- T-3: Move the walk-throughs from the README into `docs/guide.md`, checked against `bfc --help` and the help of each command they use.
- T-4: Rewrite `README.md`: logo, tagline, badges, demo GIF, why, Mermaid flow, quick start, screenshots, documentation links, contributing and license, with links to `docs/guide.md`.
- T-5: Add `CODE_OF_CONDUCT.md`, `SECURITY.md`, the issue forms `bug_report.yml` and `feature_request.yml`, and `.github/ISSUE_TEMPLATE/config.yml`. Link the code of conduct and the guide from `CONTRIBUTING.md`.
- T-6: Set the repository description and topics with `gh repo edit` and enable private vulnerability reporting, after the maintainer confirms. Add to `docs/release-checklist.md` the steps to regenerate the demo and to upload the social preview by hand.

## Acceptance criteria

- AC-1: On GitHub, the README shows the logo (the dark variant in dark mode), the one-sentence tagline, the four badges (CI, latest release, license, Go version) and the demo GIF before any install command, and every image and badge loads.
- AC-2: The README has a Mermaid diagram of the plan flow (Intent, Grill, plan.md, review and approval, implementation with Tasks, plan check) that GitHub renders as a diagram.
- AC-3: The README's quick start goes from install to a first plan open in the TUI in at most six commands, and every command and flag it names exists in `bfc` v0.4.0.
- AC-4: `docs/guide.md` holds every walk-through that the old README had (join a repository, migrate, work on an approved plan, Tasks, implement from the TUI, check pull requests, with Claude Code, syncing), and the README links to it.
- AC-5: Running `scripts/demo/record.sh` on a machine with Docker and Go, from a clean clone, regenerates `docs/assets/demo.gif` and the screenshots without manual steps. The GIF is smaller than 5 MB and shows a plan going from the plan list to the plan detail and its tasks tab.
- AC-6: The demo data has no real people's names or email addresses other than generic examples (for example `jana@example.com`).
- AC-7: `CODE_OF_CONDUCT.md` and `SECURITY.md` exist, name GitHub as the reporting channel, and publish no email address. GitHub's community profile (Insights → Community standards) shows description, README, code of conduct, contributing, license, security policy and issue templates as complete.
- AC-8: Opening a new issue offers Bug report, Feature request and Slice, and blank issues are off.
- AC-9: The repository has a description and at least six topics. `docs/release-checklist.md` lists the manual social preview upload and the demo regeneration.
- AC-10: `go build ./...`, `go test ./...` and `golangci-lint run` pass unchanged, because no Go code changed.
