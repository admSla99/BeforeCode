---
name: answer-thread
description: Answer a Question addressed to ai in a plan's Thread: read the plan, the Thread and, when the Question is about it, the code; answer in one reply with bfc reply, or say in that reply what you need.
---

# Answer a Question to the AI

A person asked the AI a Question in a Thread of a plan. You answer it in that Thread, where the whole team reads it. Work from the output of `bfc prime thread <ULID>`: this skill, then the plan, the part of the plan the Question is about, the whole Thread oldest first, and the command that answers.

Your one write is the reply. The plan, its documents, the code and the plan's state stay as they are; a change you think is needed goes into the reply as a suggestion.

## Steps

1. **Read the Thread.** Read the Question, the text it is about and every Message before it; a follow-up continues the conversation above it. Done when you can say in one sentence what the person wants to know.
2. **Gather the facts.** Answer from the plan, `bfc show <id> --json` and the repository: use `Read`, `Grep` and `Glob` when the Question is about the code or whether a criterion covers it. Done when every claim you will make rests on a line you read, with its file or section.
3. **Reply once**: `bfc reply <ULID> -m <answer>`, with the Question's ULID. Lead with the answer, then the reasons with the file, section or `AC-n` they come from. When the facts do not settle it, the reply says what is missing and what you need from the person; they answer by replying, which asks you again. Done when `bfc reply` printed the ULID of your reply.
4. **Stop.** Done when the reply is written.
