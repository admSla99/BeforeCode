---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T14:00:25Z
agent: claude-code
task: T-5
done: true
---

Code of conduct, security policy, bug and feature issue forms, issue config; CONTRIBUTING links them.

## Changed
- CODE_OF_CONDUCT.md: Contributor Covenant 2.1; Enforcement names the maintainer (@admSla99) and reports through GitHub's Report content, then "Report to repository admins", or an issue that asks for contact without details. No email.
- SECURITY.md: supported = latest release; report through private vulnerability reporting (Security tab, /security/advisories/new); what to include; scope (bfc, install scripts, bfc update, Desktop app, bfc setup claude files) and out of scope (Git, GitHub, gh, Claude Code).
- .github/ISSUE_TEMPLATE/bug_report.yml (bfc version, OS dropdown, Git version, steps, expected, actual, anything else; labels bug, needs-triage), feature_request.yml (problem, proposal, alternatives; labels enhancement, needs-triage), config.yml (blank_issues_enabled: false; links to the guide and the security advisory form). slice.md unchanged.
- CONTRIBUTING.md: links the code of conduct and the guide, and a "Report a bug or suggest a feature" section.
- Commit: Add a code of conduct, a security policy and issue forms.

## Acceptance criteria
- AC-7: files covered; no email address in them (grep). The community profile becomes complete once this is on main and T-6 sets the description; check Insights, Community standards after the merge.
- AC-8: covered in files; the chooser shows Bug report, Feature request and Slice after the merge to main, with blank issues off.

## Tests
- The three YAML files parse with go.yaml.in/yaml/v3. No Go code changed.

## Left
- For Report content to reach the maintainer, the repository setting Settings, Moderation options, Reported content must allow reports (a one-time manual step; no API). T-6 names it.
- Private vulnerability reporting is enabled in T-6.

## Questions
none
