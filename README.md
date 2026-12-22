<p align="center">
  <img src="docs/assets/logo.png" alt="The BeforeCode logo: a robot with a checklist in front of a retro sunset" width="220">
</p>

<h1 align="center">BeforeCode</h1>

<p align="center"><b>Plan before code:</b> a terminal app where your team writes, grills, approves and shares plans for AI coding agents, stored in Git.</p>

<p align="center">
  <a href="https://github.com/admSla99/BeforeCode/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/admSla99/BeforeCode/ci.yml?branch=main&label=CI&style=flat-square" alt="CI"></a>
  <a href="https://github.com/admSla99/BeforeCode/releases/latest"><img src="https://img.shields.io/github/v/release/admSla99/BeforeCode?style=flat-square&color=0891b2" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/admSla99/BeforeCode?style=flat-square&color=f26a1b" alt="License: Apache-2.0"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/admSla99/BeforeCode?style=flat-square&color=0891b2" alt="Go version"></a>
</p>

<p align="center">
  <img src="docs/assets/demo.gif" alt="The bfc TUI: the Inbox, the plan list, a plan's plan.md, its tasks tab and a Handoff" width="800">
</p>

> Early development, v0.x: the data format may change.

## Why BeforeCode

- **Agents build only what was agreed.** An agent implements an approved plan with acceptance criteria. Until the plan is approved, a Claude Code hook blocks its edits.
- **Questions come before code.** In the Grill, Claude Code asks about the Intent in a few rounds, with options and a recommended answer, before `plan.md` is written.
- **Plans live in Git.** Plans are plain Markdown in a hidden ref, `refs/beforecode/plans`, shared with `git push`. No server, no account, and your branches stay untouched.
- **Made for teams.** Someone other than the author approves. Tasks are claimed and handed off between people and agents, and a plan check compares each pull request with its plan.

## How it works

```mermaid
flowchart LR
    intent["Intent<br/>intent.md"] --> grill["Grill<br/>Questions and answers"]
    grill --> plan["plan.md<br/>Tasks, acceptance criteria"]
    plan --> review{"Review and<br/>approval"}
    review -- changes requested --> plan
    review -- approved --> impl["Implementation<br/>Tasks: Claim, Handoff"]
    impl --> check["Plan check<br/>pull request vs plan"]
    check --> finished(["Done"])

    classDef step fill:#000720,stroke:#22e5f5,stroke-width:2px,color:#e6f9ff
    classDef gate fill:#000720,stroke:#f26a1b,stroke-width:2px,color:#ffe9dc
    class intent,grill,plan,impl,check step
    class review,finished gate
```

A person writes the **Intent**: the problem, who it is for and how to tell it worked. Claude Code **grills** it and writes **plan.md**, with Tasks `T-1`, `T-2`, … and acceptance criteria `AC-1`, `AC-2`, …. A teammate **reviews and approves** it; approving, like every other Gate, is a person's decision, which they take themselves or tell their agent in words. People and agents **implement** the Tasks: each one is claimed first and ends with a Handoff for whoever continues. The **plan check** compares the pull request with the plan, and a departure shows up as a Finding in the author's Inbox.

## Quick start

In a clone of your repository, with Git 2.38 or newer and an `origin` remote (or `bfc init --local` for plans that stay in this clone):

```
curl -fsSL https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.sh | sh
bfc init                       # writes .beforecode/ and creates the plans ref
bfc setup claude               # Claude Code: the skill, the hook and its permissions
bfc new "Payments via Stripe"  # write the Intent in your editor
bfc                            # the TUI: open the plan, press g to grill it
```

On Windows, install in PowerShell with `irm https://raw.githubusercontent.com/admSla99/BeforeCode/main/install.ps1 | iex`. Commit `.beforecode` and `.claude` so your team gets them, and push the plans with `bfc push`. The [guide](docs/guide.md) covers every other way to install and each step that follows.

## Screenshots

<table>
  <tr>
    <td><img src="docs/assets/screenshot-plans.png" alt="The plan list, grouped by state"></td>
    <td><img src="docs/assets/screenshot-grill.png" alt="The Grill: a Question with options and a recommended answer"></td>
  </tr>
  <tr>
    <td align="center">Plans, grouped by state</td>
    <td align="center">The Grill</td>
  </tr>
  <tr>
    <td><img src="docs/assets/screenshot-tasks.png" alt="The tasks tab of an in-progress plan"></td>
    <td><img src="docs/assets/screenshot-inbox.png" alt="The Inbox: reviews, Questions and Tasks ready for an agent"></td>
  </tr>
  <tr>
    <td align="center">Tasks with Claims and Handoffs</td>
    <td align="center">The Inbox: what waits on you</td>
  </tr>
</table>

The demo and the screenshots are recorded from the real `bfc` with `scripts/demo/record.sh` ([how](scripts/demo/README.md)).

## Documentation

- [Guide](docs/guide.md): install, update and every walk-through, from the first plan to checking pull requests.
- [Desktop app](desktop/README.md): review plans and approve them outside the terminal.
- [CONTEXT.md](CONTEXT.md): the vocabulary (Intent, Grill, Gate, Current plan, Task, Claim, Handoff, Finding).
- [Design](docs/design.md) and the [ADRs](docs/adr/): how `bfc` works and why.

## Contributing

Bug reports, ideas and pull requests are welcome. Work is tracked as GitHub issues, one thin vertical slice per issue and one small pull request per issue. Read [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow and the [code of conduct](CODE_OF_CONDUCT.md); report security problems as [SECURITY.md](SECURITY.md) describes. Agents follow [AGENTS.md](AGENTS.md).

## License

BeforeCode is licensed under the [Apache License 2.0](LICENSE).
