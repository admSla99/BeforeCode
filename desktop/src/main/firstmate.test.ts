import { existsSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { calls, lines, newService, remove, Sent, tempDir, waitFor, write } from "../../test/fake";
import { fakeBfc } from "../../test/fake";
import { Firstmate } from "./firstmate";
import type { Service } from "./service";

// The cases of firstmate_test.go.
const up = "pull     up to date with origin\n";
const asleep = '{"woke":false}\n';
const summary = (sent: Sent) => sent.firstmate.map((e) => `${e.kind}:${e.id}`).join(" ");
const wait = (sent: Sent, kind: string, id: number) => waitFor(() => sent.firstmate.find((e) => e.kind === kind && e.id === id)!);
const wakes = (repo: string) => calls(repo).filter((c) => c === "firstmate|wake|--json").length;
const settled = () => new Promise((r) => setTimeout(r, 250));

// Plan bfc-5gmf AC-5: the window finds the turn of a wake in the log by this time.
it("says when the run of a wake began, not when the window hears of it", async () => {
  const repo = tempDir();
  write(repo, { "firstmate.json": '{"kind":"reply","text":"News."}\n', "firstmate.hang": "" });
  const sent = new Sent();
  const queue = new Firstmate(fakeBfc(), sent.emit, 400);
  queue.wake(repo);
  await wait(sent, "started", 1);
  expect(Date.now() - Date.parse(sent.firstmate[0].at)).toBeGreaterThanOrEqual(390);
  remove(repo, "firstmate.hang");
  expect((await wait(sent, "answered", 1)).at).toBe(sent.firstmate[0].at);
});

it("says when the run of a message began, not when it came", async () => {
  const repo = tempDir();
  write(repo, { "firstmate.echo": "", "firstmate.hang": "" });
  const { service, sent } = newService();
  await service.SendToFirstmate(repo, "yes");
  await service.SendToFirstmate(repo, "yes");
  await wait(sent, "started", 1);
  await settled();
  remove(repo, "firstmate.hang");
  const [ended, began] = [await wait(sent, "answered", 1), await wait(sent, "started", 2)];
  const came = sent.firstmate.find((e) => e.kind === "queued" && e.id === 2)!;
  expect(Date.parse(began.at)).toBeGreaterThan(Date.parse(came.at) + 200);
  expect(Date.parse(began.at)).toBeGreaterThan(Date.parse(ended.at));
});

describe("messages", () => {
  it("run one at a time in the order sent", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.echo": "", "firstmate.hang": "" });
    const { service, sent } = newService();
    expect(await service.SendToFirstmate(repo, "first")).toBe(1);
    await waitFor(() => lines(repo, "firstmate.trace").length);
    await service.SendToFirstmate(repo, "second");
    await service.SendToFirstmate(repo, "third");
    expect(summary(sent)).toBe("queued:1 started:1 queued:2 queued:3");
    expect(lines(repo, "firstmate.trace")).toHaveLength(1);
    expect(sent.firstmate[2]).toEqual({ id: 2, at: expect.any(String), repository: repo, kind: "queued", wake: false, message: "second", reply: "", error: "" });

    remove(repo, "firstmate.hang");
    await wait(sent, "answered", 3);
    expect(summary(sent)).toBe("queued:1 started:1 queued:2 queued:3 answered:1 started:2 answered:2 started:3 answered:3");
    expect(sent.firstmate.filter((e) => e.kind === "answered").map((e) => e.reply)).toEqual(["echo: first", "echo: second", "echo: third"]);
    expect(lines(repo, "firstmate.trace")).toEqual(["first", "second", "third"].flatMap((m) => [`start|firstmate|-m|${m}|--json`, `end|firstmate|-m|${m}|--json`]));
  });

  it("show only the final reply", async () => {
    const repo = tempDir();
    write(repo, {
      "firstmate.json": '{"kind":"text","text":"Let me look."}\n{"kind":"tool_use","tool":"Bash","tool_id":"t1","input":{"command":"bfc list"}}\n{"kind":"reply","text":"Two plans wait for you."}\n',
    });
    const { service, sent } = newService();
    await service.SendToFirstmate(repo, "what is up?");
    expect(await wait(sent, "answered", 1)).toMatchObject({ reply: "Two plans wait for you.", message: "what is up?" });
    expect(JSON.stringify(sent.firstmate)).not.toMatch(/Let me look|Bash/);
    expect(calls(repo)).toEqual(["firstmate|-m|what is up?|--json"]);
  });

  it("show the first line of an error, and the next one still runs", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.err": "Error: a First mate turn is running in this clone\nmore\n" });
    const { service, sent } = newService();
    await service.SendToFirstmate(repo, "hi");
    expect((await wait(sent, "failed", 1)).error).toBe("a First mate turn is running in this clone");
    remove(repo, "firstmate.err");
    write(repo, { "firstmate.echo": "" });
    await service.SendToFirstmate(repo, "again");
    await wait(sent, "answered", 2);
    await expect(service.SendToFirstmate(repo, " \n")).rejects.toThrow("give the First mate a message");
  });

  it("say when bfc printed no reply", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.json": asleep });
    const { service, sent } = newService();
    await service.SendToFirstmate(repo, "hi");
    expect((await wait(sent, "failed", 1)).error).toBe("bfc firstmate printed no reply");
  });
});

it("reads the conversation", async () => {
  const repo = tempDir();
  write(repo, {
    "firstmate_log_--json.json": `[{"at":"2026-12-20T10:00:00Z","message":"hi","reply":"Hello.","events":[{"kind":"text","text":"Thinking."},{"kind":"tool_use","tool":"Bash","input":{"command":"bfc inbox"}},{"kind":"result","text":"Hello."}]},
{"at":"2026-12-20T10:05:00Z","message":"again","reply":"","events":[],"error":"rate limited"}]`,
  });
  const { service } = newService();
  const log = await service.FirstmateLog(repo);
  expect(log).toMatchObject([{ message: "hi", reply: "Hello.", error: "", events: [{}, { tool: "Bash" }, {}] }, { error: "rate limited", events: [] }]);
  write(repo, { "firstmate_log_--json.json": "[]" });
  expect(await service.FirstmateLog(repo)).toEqual([]);
  expect(calls(repo)).toEqual(["firstmate|log|--json", "firstmate|log|--json"]);
});

describe("wakes", () => {
  it("show nothing, or the reply with no message above it", async () => {
    const repo = tempDir();
    write(repo, { "firstmate_wake_--json.json": asleep, "sync.json": up });
    const { service, sent } = newService({ autoWake: true });
    await service.OpenRepository(repo);
    await waitFor(() => wakes(repo) === 1);
    await settled();
    expect(sent.firstmate).toEqual([]);

    write(repo, { "firstmate_wake_--json.json": '{"kind":"text","text":"Checking."}\n{"kind":"reply","text":"Ana answered your Question; the Grill goes on."}\n', "sync.json": "pull     fast-forwarded\n" });
    await service.SyncNow(repo);
    expect(await wait(sent, "answered", 2)).toMatchObject({ wake: true, message: "", reply: "Ana answered your Question; the Grill goes on." });
    expect(sent.firstmate.map((e) => e.kind)).not.toContain("queued");
  });

  it("show the working mark when slow, and take it back when nothing came of it", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.delay": "", "firstmate_wake_--json.json": asleep });
    const sent = new Sent();
    new Firstmate(fakeBfc(), sent.emit, 10).wake(repo);
    await wait(sent, "idle", 1);
    expect(summary(sent)).toBe("started:1 idle:1");
  });

  it("come when a repository opens and after a sync that brings changes", async () => {
    const repo = tempDir();
    write(repo, { "firstmate_wake_--json.json": asleep, "sync.json": up });
    const { service } = newService({ autoWake: true });
    await service.SyncNow(repo);
    await settled();
    expect(wakes(repo)).toBe(0);
    write(repo, { "sync.json": "pull     fast-forwarded to origin (abc1234)\n" });
    await service.SyncNow(repo);
    await waitFor(() => wakes(repo) === 1);

    const opened = tempDir();
    write(opened, { "firstmate_wake_--json.json": asleep, "sync.json": up });
    await service.OpenRepository(opened);
    await waitFor(() => wakes(opened) === 1);
    await settled();
    expect([wakes(repo), wakes(opened)]).toEqual([1, 1]);
  });

  it.each<[string, (s: Service, repo: string) => Promise<unknown>]>([
    ["reply", (s, repo) => s.Reply(repo, "01Q", [], "Yes.")],
    ["submit", (s, repo) => s.Submit(repo, "bfc-1aaa")],
    ["approve", (s, repo) => s.Approve(repo, "bfc-1aaa", "")],
    ["answer", (s, repo) => s.AnswerQuestion(repo, "01Q", "Per user")],
    ["skip", (s, repo) => s.SkipQuestion(repo, "01Q")],
  ])("come once after the app's own %s", async (_name, act) => {
    const repo = tempDir();
    write(repo, { "reply.json": '{"id":"01R"}', "submit.json": '{"state":"in-review"}', "approve.json": '{"state":"approved"}', "firstmate_wake_--json.json": asleep, "sync.json": up });
    const { service, sent } = newService({ autoWake: true });
    await act(service, repo);
    await sent.syncs(1);
    await waitFor(() => wakes(repo) >= 1);
    await settled();
    expect(wakes(repo)).toBe(1);
  });

  it("do not come after a comment or a Question", async () => {
    const repo = tempDir();
    write(repo, { "comment.json": '{"id":"01C"}', "ask.json": '{"id":"01Q"}', "sync.json": up });
    const { service, sent } = newService({ autoWake: true });
    await service.Comment(repo, "bfc-1aaa", "", "Hm.");
    await service.Ask(repo, "bfc-1aaa", ["ben@example.com"], "", "Ben?");
    await sent.syncs(2);
    await settled();
    expect(wakes(repo)).toBe(0);
  });

  it("behind a turn are one", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.hang": "", "firstmate_wake_--json.json": asleep });
    const sent = new Sent();
    const firstmate = new Firstmate(fakeBfc(), sent.emit, 1000);
    firstmate.send(repo, "busy");
    for (let i = 0; i < 3; i++) firstmate.wake(repo);
    remove(repo, "firstmate.hang");
    await waitFor(() => wakes(repo) === 1);
    await settled();
    expect(wakes(repo)).toBe(1);
    expect(lines(repo, "firstmate.trace")).toHaveLength(4);
  });
});

describe("stopping", () => {
  it("interrupts the running turn, and the next message goes on", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.hang": "", "firstmate.echo": "" });
    const { service, sent } = newService();
    await service.SendToFirstmate(repo, "stuck");
    await waitFor(() => lines(repo, "firstmate.trace").length);
    await service.SendToFirstmate(repo, "next");
    await service.StopFirstmate();
    expect(sent.firstmate.filter((e) => e.id === 1).map((e) => e.kind)).toEqual(["queued", "started", "stopped"]);
    // Windows has no interrupt to send; bfc is killed there.
    expect(existsSync(join(repo, "firstmate.interrupted"))).toBe(process.platform !== "win32");
    remove(repo, "firstmate.hang");
    await wait(sent, "answered", 2);
  });

  // AC-5: closing the window.
  it("ends the turn on closing, drops what waits and takes no more", async () => {
    const repo = tempDir();
    write(repo, { "firstmate.hang": "" });
    const { service, sent } = newService();
    await service.SendToFirstmate(repo, "running");
    await waitFor(() => lines(repo, "firstmate.trace").length);
    await service.SendToFirstmate(repo, "waiting");
    await service.StopAll();
    expect(summary(sent)).toBe("queued:1 started:1 queued:2 stopped:1");
    await expect(service.SendToFirstmate(repo, "late")).rejects.toThrow("the app is closing");
    await settled();
    expect(lines(repo, "firstmate.trace").join()).not.toContain("waiting");
  });
});
