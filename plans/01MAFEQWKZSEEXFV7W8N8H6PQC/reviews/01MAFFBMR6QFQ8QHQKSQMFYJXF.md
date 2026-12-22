---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:14:00Z
agent: claude-code
round: 1
verdict: pass
head_sha: a9ba0d5363369d1c8bb452fe9120a26c1fb2c6da
base_sha: 2d332899d4445ed5b1bd530a144a5bcfd75b5a06
plan_blob: 71848f58fd8069e3fe75b43c677a7e8f8b91ab05
findings:
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 397
    text: The whole prompt is passed to claude as one command-line argument (internal/agent/claude/claude.go, args), and Windows limits a command line to 32,767 characters. With plan.md at 16 KiB, the Questions at 8 KiB and about 3 KiB of instructions, only around 5 KiB is left for the command and for the escaping of quotes. A long plan with long answers and a command that writes a file through a heredoc can exceed that; claude then cannot start and the gate denies the command, although it would have fitted before this change. Consider one shared budget for the plan and the Questions, or passing the prompt on stdin.
  - severity: advice
    file: cmd/bfc/hookshell.go
    line: 416
    text: 'questionBlock replaces <<< and >>> so that a Question or an answer cannot end its marks, but the command, which the judged agent writes, and plan.md are still inserted unescaped. A command that contains >>> followed by a made-up Questions section with ''Answer from <author>: ...'' can imitate the new part of the prompt. The instructions reduce this by saying that the Questions stand last and that a text elsewhere settles nothing, but applying the same replacement to the command and the plan would close it now that an author''s answer carries weight.'
---

The reviewer's prompt now holds the Questions named by the Handoffs of the session's own Task, with only people's answers, bounded to 8 KiB with the newest kept, and it explains what an answer settles and what bfc push is. The fixed denials still run before the reviewer, the output of retryPrompt is unchanged, and each acceptance criterion has a test that exercises it. From reading the code and tests, without running them, I found no blocking problem; two points are advice.
