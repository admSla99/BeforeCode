import { expect, it } from "vitest";
import { calls, newService, remove, tempDir, waitFor, write, type Sent } from "../../test/fake";

// The cases of turns_test.go.
const question = '{"id":"01Q","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:00:00Z","to":["ai"],"ref":"plan.md#approach","options":[],"recommended":null,"body":"Why?"}';
const reply = '{"id":"01R","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:01:00Z","agent":"claude-code","reply_to":"01Q","options":[],"recommended":null,"body":"Because."}';
const running = "another Question on this plan is being answered by Claude; wait for it or stop it";

function turnRepo(): string {
  const repo = tempDir();
  write(repo, { "ask.json": question, "reply.json": question, "answer.json": reply, "sync.json": "pull     up to date with origin\n" });
  return repo;
}

const kinds = (sent: Sent) => sent.turn.map((e) => e.kind).join(" ");
const wait = (sent: Sent, kind: string) => waitFor(() => sent.turn.find((e) => e.kind === kind)!);

it("asks Claude: the lines stream, then the reply comes, then a sync", async () => {
  const repo = turnRepo();
  write(repo, { "answer.stream": "Reading the plan.\nWriting the reply.\n" });
  const { service, sent } = newService();
  expect(await service.AskClaude(repo, "bfc-1aaa", "plan.md#approach", "Why?")).toMatchObject({ id: "01Q" });
  expect(await wait(sent, "answered")).toMatchObject({ plan: "bfc-1aaa", question: "01Q", reply: { id: "01R", agent: "claude-code" } });
  await sent.syncs(1);
  expect(kinds(sent)).toBe("started text text answered");
  expect(sent.turn[1].text).toBe("Reading the plan.");
  expect(calls(repo)).toEqual(["ask|bfc-1aaa|--to|ai|--ref|plan.md#approach|-m|Why?|--json", "answer|01Q|--json"]);
  expect(await service.Answering("bfc-1aaa")).toBe("");
});

it("runs one turn per plan and stops it", async () => {
  const repo = turnRepo();
  write(repo, { "answer.hang": "" });
  const { service, sent } = newService();
  await service.Answer(repo, "bfc-1aaa", "01Q");
  expect(await service.Answering("bfc-1aaa")).toBe("01Q");
  await expect(service.Answer(repo, "bfc-1aaa", "01X")).rejects.toThrow(running);
  await expect(service.AskClaude(repo, "bfc-1aaa", "", "Another?")).rejects.toThrow(running);
  await expect(service.AskClaudeAgain(repo, "bfc-1aaa", "01R", "Another?")).rejects.toThrow(running);
  await service.Answer(repo, "bfc-2bbb", "01Y"); // a turn on another plan
  await service.StopAnswer("bfc-1aaa");
  expect(sent.turn.filter((e) => e.plan === "bfc-1aaa").map((e) => e.kind)).toEqual(["started", "stopped"]);
  await service.StopAnswer("bfc-1aaa"); // none runs
  // AC-5: closing stops the others.
  await service.StopAll();
  expect(await service.Answering("bfc-2bbb")).toBe("");
  expect(sent.turn.at(-1)).toMatchObject({ plan: "bfc-2bbb", kind: "stopped" });
  expect(sent.sync).toEqual([]);
  expect(calls(repo).some((c) => c.startsWith("ask") || c.startsWith("reply"))).toBe(false);
});

// AC-5: a Question whose write ends while the app closes gets no turn.
it("starts no turn while it closes", async () => {
  const repo = turnRepo();
  const { service, sent } = newService();
  const asked = expect(service.AskClaude(repo, "bfc-1aaa", "", "Why?")).rejects.toThrow("the app is closing");
  await service.StopAll();
  await asked;
  expect(sent.turn).toEqual([]);
});

it("reports a failed turn with bfc's error, and answers the same Question again", async () => {
  const repo = turnRepo();
  write(repo, { "answer.stream": "Error: the Claude Code turn failed: rate limited\n", "answer.err": "" });
  const { service, sent } = newService();
  await service.Answer(repo, "bfc-1aaa", "01Q");
  expect(await wait(sent, "failed")).toMatchObject({ error: "the Claude Code turn failed: rate limited", missingClaude: false, installURL: "" });
  expect(kinds(sent)).toBe("started failed");

  remove(repo, "answer.err");
  remove(repo, "answer.stream");
  await service.Answer(repo, "bfc-1aaa", "01Q");
  await wait(sent, "answered");
  await sent.syncs(1);
  expect(calls(repo)).toEqual(["answer|01Q|--json", "answer|01Q|--json"]);
});

it("names a missing claude and a reply it cannot read", async () => {
  const repo = turnRepo();
  write(repo, { "answer.stream": 'Error: cannot start Claude Code: "claude" is not installed or not on PATH\n', "answer.err": "" });
  const { service, sent } = newService();
  await service.Answer(repo, "bfc-1aaa", "01Q");
  expect(await wait(sent, "failed")).toMatchObject({ missingClaude: true, installURL: "https://docs.anthropic.com/en/docs/claude-code/overview" });

  const other = turnRepo();
  write(other, { "answer.json": "nothing" });
  const second = newService();
  await second.service.Answer(other, "bfc-1aaa", "01Q");
  expect((await wait(second.sent, "failed")).error).toContain("bfc answer printed no reply: ");
});

it("asks Claude again under its Message", async () => {
  const repo = turnRepo();
  const { service, sent } = newService();
  await service.AskClaudeAgain(repo, "bfc-1aaa", "01R", "And refunds?");
  await wait(sent, "answered");
  await sent.syncs(1);
  expect(calls(repo)).toEqual(["reply|01R|--to|ai|-m|And refunds?|--json", "answer|01Q|--json"]);
});
