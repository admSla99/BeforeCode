# ADR 0049: Gates in the developer's words

Date: 2026-12-22. Status: accepted. Decided by the maintainer (#306). Amends [ADR 0011](0011-gates-for-people-and-the-edit-hook.md), [ADR 0016](0016-self-approval.md) and decisions 3 and 8 of [ADR 0044](0044-the-first-mate.md).

## Context

A Gate makes sure that a person decided. ADR 0011 enforced it by who runs the command: every Gate refused inside an agent. A developer who works through one agent (ADR 0044) then tells it "approve the plan", and has to repeat the decision in a terminal, for their own plan twice: to submit and to approve. That checks nothing more, because the decision was already made.

What ADR 0011 guards against stays real: an agent runs under the developer's git identity, and one that misjudges could approve a plan nobody approved.

## Decision

1. **An agent may carry out a Gate, never decide one.** `submit`, `approve`, `withdraw`, `request-changes`, `close` and `done` run inside an agent with `--words "<sentence>"`, the developer's own words that ask for it. Without them they refuse as before. `acknowledge` still refuses: it accepts what a check found in an agent's work, so a person reads it first.
2. **Code checks facts, the agent judges meaning.** Code checks that the developer wrote these words, in this session, and that the plan has not changed since. What the words mean and which plan they are about is the agent's judgment: the developer names it by its Short ID, its title or freely. The agent asks when no plan or more than one fits, and "OK" or "looks good" is no Approval by itself. No code reads meaning out of the words; that would fail in the next language.
3. **The record of messages.** `bfc hook prompt`, a Claude Code `UserPromptSubmit` hook, keeps the developer's messages of each session in `beforecode/words/<session>.jsonl` of the clone's common git directory, each with the time and the tip of the Plans ref: the last 20, and no file older than 7 days. `bfc firstmate` records the message it is given the same way. Claude Code gives the hook and the commands an agent runs the same session ID, so `bfc` needs no word of the agent for what was said. The hook prints nothing and never fails, because it must not hold up a prompt.
4. **Whole sentences.** The words are one or more whole sentences of one message, so that "do not approve it" cannot be quoted as "approve it". Only they go into the Plans ref, which may be public, never the rest of the message.
5. **The plan the developer could see.** The words count only while `plan.md` is what it was when the message was sent and no Gate was taken on the plan since. So "write a plan and approve it" approves nothing, and old words approve nothing twice.
6. **`close` and `done` ask once more**, because they are final. The first call writes nothing to the plan and prints the question to ask. The second adds `--confirm "<sentence>"` from a message sent after it.
7. **The record says what happened.** The Event has `agent` and `words`. An `approved` or `done` Event with `agent` counts only with `words`; one without is skipped, as before.
8. **Sessions that work unattended take no Gate.** With `BFC_RUN` set, every Gate refuses with words too, except in a turn of the First mate that a message of the developer started. A wake is no such turn.
9. **One step for one's own draft.** Under Self-approval `bfc approve` on the author's own draft writes `submitted` and `approved` in one commit, for a person too. ADR 0016 rejected approving at submit, and that stays: here the Approval submits, not the other way round.

## Considered options

- **Keep the refusal.** The rule stays simple, but the developer opens a terminal for every plan, which is what the First mate should end.
- **Let the agent say what the developer said.** Rejected: one mistake of the agent is then enough for an Approval nobody gave.
- **Store the whole message.** Rejected: it may hold what does not belong in a shared plan.
- **A list of words that mean "approve".** Rejected: a language parser, wrong in the next language and in the next phrase.
- **Ask for a confirmation of every Gate.** Rejected: `withdraw` undoes an Approval, and a question that is always answered yes is not read.

## Consequences

- Like ADR 0011, this guards against mistakes and not against a hostile agent: one that writes to the git directory, or starts another `claude` with a prompt of its own, gets past it. A program around Claude Code that sends text as the developer counts as the developer.
- The agent can still take the wrong plan. Its reply names the plan it approved, the Event shows the words, and `withdraw` takes the Approval back. The runner may have started by then, but it merges nothing.
- An older `bfc` skips an `approved` or `done` Event with `agent`, so a clone with an older binary shows such a plan in review. ADR 0016 accepted the same.
- `bfc setup claude` adds the hook and moves the six Gates from `permissions.deny` to `permissions.allow`; `bfc doctor` names a repository that still has the old rules. Until then the Gates are refused by Claude Code, as before.
- A harness without such a hook keeps the refusal of ADR 0011.
