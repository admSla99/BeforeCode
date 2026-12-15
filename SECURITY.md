# Security policy

## Supported versions

Only the [latest release](https://github.com/admSla99/BeforeCode/releases/latest) of `bfc` and the Desktop app gets security fixes. `bfc update` installs it.

## Report a vulnerability

Please do not report a vulnerability in a public issue, pull request or discussion.

Report it privately through GitHub: open the repository's [Security tab](https://github.com/admSla99/BeforeCode/security) and choose **Report a vulnerability**, or go straight to [the form](https://github.com/admSla99/BeforeCode/security/advisories/new). Only the maintainer sees the report, and you talk with them in the advisory until the fix is released.

Helpful details:

- the `bfc` version (`bfc version`), your operating system and Git version;
- what an attacker can do, and what they need first (for example a malicious repository, a crafted plan or a pull request);
- the steps to reproduce it, or a proof of concept.

## Scope

In scope: the `bfc` binary, the install scripts `install.sh` and `install.ps1`, `bfc update`, the Desktop app, and the files `bfc setup claude` writes, such as the hook that blocks an agent's edits.

Out of scope: vulnerabilities in Git, GitHub, the `gh` CLI or Claude Code themselves; report those to their makers.
