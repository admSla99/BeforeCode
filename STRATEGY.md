# BeforeCode strategy

BeforeCode serves one developer and the agent that works for them, also when that developer works in a team. The developer says what they want. Their agent asks what it needs to know, writes the plan and builds it. The rest of the team reads the same plans, approves them and reads the result, and each developer still has one agent they talk to.

BeforeCode owns one thing: the agreement before the code, and the proof that the code met it. The agreement is a plan in Git: a short intent for people and a plan with acceptance criteria for agents, approved by a person before any code is written. The proof is the Evidence each Task records and the plan check, which reads the pull request against every acceptance criterion.

The feeling BeforeCode aims for is speed: you say what you want and get a finished pull request. The speed comes from the work that runs without you, such as the Grill, the plan, Tasks in their own worktrees and a Change review before the pull request. A gate moves from a person to an agent only where the Evidence shows the agent takes it safely, and an ADR records the move.

## How the autonomy roadmap fits

The roadmap (#207) lets BeforeCode build an approved plan while nobody watches: a worktree per Task (track B), a runner that starts each Task once the Tasks it waits for are done (track C), Evidence and a Change review before the pull request (track D), decisions instead of a stream in the Inbox (track E), measured prompts (track F) and one agent the developer talks to (track G). It borrows from agent harnesses that serve a single person. What BeforeCode keeps that such a harness does not:

- Plans are a shared contract in Git, in the hidden ref `refs/beforecode/plans`, which every clone reads and anyone on the team can approve.
- A plan is approved by someone other than its author, unless the team chose self-approval, and never by an agent.
- Every acceptance criterion is traced to the pull request by the plan check.

## A change aligns when it

- brings an approved plan to a finished pull request with fewer steps for the developer;
- runs more of the work without the developer watching, inside a worktree and behind the gates;
- makes the proof stronger: Evidence that `bfc` recorded rather than one the agent claimed, a review its author did not write;
- turns waiting into one decision in the Inbox;
- keeps plans plain files in Git that any clone reads.

## A change should be resisted when it

- lets an agent take a Gate without an ADR and the Evidence that it takes it safely;
- starts code before a person approved the plan;
- hides or weakens the Evidence a person reads before merging;
- needs a server, a service that keeps running, or an account beyond Git and GitHub;
- ties plans to one harness's own storage;
- adds a stream of progress the developer has to watch.

This file changes only when the maintainer asks for it.