---
title: Make the README and GitHub repository inviting for open source users
labels: [docs]
---

## Problem

The GitHub page of BeforeCode does not invite anyone in. The README opens with a long status paragraph full of phase numbers and ADR references, then goes straight to install scripts and dense command walk-throughs. There is not a single image: a visitor never sees the TUI, the plan flow (Intent, Grill, plan.md, approval, implementation) or what makes `bfc` different. The repository has no description, no topics and no social preview, and it lacks the usual signs of a living open source project: badges, a logo, a code of conduct, a security policy, issue templates for bugs and feature requests.

## Who it is for

Developers who land on the repository from a link or a search and decide in under a minute whether to try `bfc`; teams that use AI coding agents and want to see how a plan flows before they install anything; and contributors who look for how to report a bug or send a first pull request. The maintainer benefits when the project looks cared for and is easier to share.

## How we know it worked

- The top of the README, without scrolling, says what `bfc` is in one sentence, shows a logo and badges (CI, latest release, license, Go version), and shows an image or animated recording of the TUI.
- A visitor can see the whole plan flow in one diagram and try `bfc` with a short quick start, before the detailed walk-throughs, which stay but move lower or into `docs/`.
- The images are generated from the real `bfc` (for example a VHS tape for the terminal recording), live in the repository, and can be regenerated with one documented command.
- The repository has a description, topics, a social preview image, `CODE_OF_CONDUCT.md`, `SECURITY.md`, and bug report and feature request issue templates next to the existing slice template.
- Everything the README says still matches what `bfc` does today.

## Out of scope

- A website or GitHub Pages site.
- Changes to `bfc` behaviour or the TUI to make it look better in screenshots.
- Translations of the README.
- Announcing or promoting the project elsewhere.
