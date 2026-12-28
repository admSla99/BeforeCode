import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { calls, fakeBfc, newService, remove, tempDir, waitFor, write } from "../../test/fake";
import { Bfc, NotFoundError } from "./bfc";
import { timing } from "./service";

const up = "pull     up to date with origin\n";
const written = '{"id":"01NEW","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:00:00Z","ref":"plan.md#approach","options":[],"recommended":null,"body":"Looks right."}';

// The cases of service_test.go.
describe("bfc", () => {
  it("reports the version, or that bfc was not found and where to get it", async () => {
    expect(await newService().service.Bfc()).toMatchObject({ found: true, version: "v9.9.9", error: "" });
    const notFound = new NotFoundError(["/Applications", "PATH"]);
    const status = await newService({ bfc: new Bfc({ notFound }) }).service.Bfc();
    expect(status).toEqual({ found: false, version: "", error: `${notFound.message}.`, installURL: "https://github.com/admSla99/BeforeCode#getting-started" });
  });
});

describe("the plans", () => {
  it("come in the order of bfc", async () => {
    const repo = tempDir();
    write(repo, {
      "list_--json.json": `[{"id":"01","short_id":"bfc-2bbb","state":"in-review","title":"Second","labels":[],"author":{"name":"Ada","email":"ada@example.com"},"last_activity":"2026-12-08T10:00:00Z","approvals":0,"required_approvals":1,"tasks":[]},
{"id":"02","short_id":"bfc-1aaa","state":"draft","title":"First","labels":["x"],"author":{"name":"Ben","email":"ben@example.com"},"last_activity":"2026-12-07T10:00:00Z"}]`,
    });
    const { service } = newService();
    expect(await service.Plans(repo)).toEqual([
      { short_id: "bfc-2bbb", title: "Second", state: "in-review", author: { name: "Ada", email: "ada@example.com" }, labels: [], last_activity: "2026-12-08T10:00:00Z" },
      { short_id: "bfc-1aaa", title: "First", state: "draft", author: { name: "Ben", email: "ben@example.com" }, labels: ["x"], last_activity: "2026-12-07T10:00:00Z" },
    ]);
    write(repo, { "list_--json.json": "[]" });
    expect(await service.Plans(repo)).toEqual([]);
  });

  it("carry bfc's error", async () => {
    const repo = tempDir();
    write(repo, { "list_--json.err": "Error: not a git repository (or any of the parent directories)\n" });
    await expect(newService().service.Plans(repo)).rejects.toThrow(/^not a git repository \(or any of the parent directories\)$/);
    await expect(newService({ bfc: new Bfc({}) }).service.Plans(repo)).rejects.toBeInstanceOf(NotFoundError);
  });

  it("decodes one with bfc show, without its pull requests (bfc-pn5b AC-8)", async () => {
    const repo = tempDir();
    write(repo, {
      "show_bfc-1aaa_--json_--no-prs.json": `{"id":"01","short_id":"bfc-1aaa","state":"in-review","title":"Pay","labels":["x"],"author":{"name":"Ada","email":"ada@example.com"},
"created":"2026-12-01T10:00:00Z","intent":"---\\ntitle: Pay\\n---\\n\\n## Problem\\n","plan":"## Context\\n","acceptance_criteria":["AC-1"],
"refs":[{"label":"intent.md","ref":"intent.md"}],"viewer":{"name":"Ben","email":"ben@example.com"}}`,
    });
    expect(await newService().service.Plan(repo, "bfc-1aaa")).toMatchObject({
      short_id: "bfc-1aaa",
      created: "2026-12-01T10:00:00Z",
      plan: "## Context\n",
      viewer: { email: "ben@example.com" },
      author: { name: "Ada" },
      refs: [{ label: "intent.md", ref: "intent.md" }],
      acceptance_criteria: ["AC-1"],
    });
  });

  it("asks a bfc from before --no-prs again without it", async () => {
    const repo = tempDir();
    write(repo, {
      "show_bfc-1aaa_--json_--no-prs.err": "Error: unknown flag: --no-prs\n",
      "show_bfc-1aaa_--json.json": `{"id":"01","short_id":"bfc-1aaa","state":"draft","title":"Pay","labels":[],"author":{"name":"Ada","email":"ada@example.com"},
"created":"2026-12-01T10:00:00Z","intent":"","plan":"## Context\\n","acceptance_criteria":[],"refs":[],"viewer":{"name":"Ben","email":"ben@example.com"}}`,
    });
    const { service } = newService();
    expect(await service.Plan(repo, "bfc-1aaa")).toMatchObject({ short_id: "bfc-1aaa", plan: "## Context\n" });
    expect(calls(repo)).toEqual(["show|bfc-1aaa|--json|--no-prs", "show|bfc-1aaa|--json"]);

    write(repo, { "show_bfc-2bbb_--json_--no-prs.err": "Error: no plan bfc-2bbb\n" });
    await expect(service.Plan(repo, "bfc-2bbb")).rejects.toThrow(/^no plan bfc-2bbb$/);
  });
});

// The case of inbox_test.go.
it("reads the Inbox in the chosen clone", async () => {
  const repo = tempDir();
  write(repo, {
    "inbox_--json.json": `{"identity":{"name":"Ada","email":"ada@example.com"},"findings":[],"reviews":[{"plan":"01","short_id":"bfc-pn69","title":"Desktop Inbox"}],"submits":[{"plan":"03","short_id":"bfc-ab12","title":"Rate limits"}],"questions":[{"plan":"03","short_id":"bfc-ab12","title":"Rate limits","id":"01Q","author":{"name":"Ben","email":"ben@example.com"},"at":"","to":["ada@example.com"],"body":"Per user?","blocks":[],"options":["Per user","Per repository"],"recommended":"Per user","grill":true}],"merges":[],"work":{"yours":[],"ready":[{"plan":"01","short_id":"bfc-pn69","title":"Desktop Inbox","task":{"id":"T-1","text":"Add Inbox","state":"open"}}],"paused":[{"plan":"02","short_id":"bfc-2bbb","title":"Retries","task":{"id":"T-2","text":"Retry","state":"paused","holder":{"name":"Ben","email":"ben@example.com"},"agent":"claude-code"},"note":"Client ready."}],"alone":false}}`,
  });
  const { service } = newService();
  expect(await service.Inbox(repo)).toMatchObject({
    identity: { name: "Ada" },
    findings: [],
    reviews: [{ short_id: "bfc-pn69" }],
    submits: [{ short_id: "bfc-ab12", approve: false }],
    questions: [{ options: ["Per user", "Per repository"], recommended: "Per user", grill: true }],
    work: { ready: [{ task: { id: "T-1", holder: null } }], paused: [{ note: "Client ready.", task: { holder: { name: "Ben" } } }], alone: false },
  });
  expect(calls(repo)).toEqual(["inbox|--json"]);
  write(repo, { "inbox_--json.err": "Error: no plans ref\n" });
  await expect(service.Inbox(repo)).rejects.toThrow(/^no plans ref$/);
});

// AC-7: the cases of service_test.go and work_test.go on the settings.
describe("the settings", () => {
  const start = (settings: string, chosen: string) => newService({ settings, choose: async () => chosen }).service;

  it("remember the last repository, also after a cancelled choice", async () => {
    const settings = join(tempDir(), "BeforeCode", "settings.json");
    const s = start(settings, "C:/work/shop");
    expect(await s.LastRepository()).toBe("");
    expect(await s.ChooseRepository()).toBe("C:/work/shop");
    const restarted = start(settings, "");
    expect(await restarted.LastRepository()).toBe("C:/work/shop");
    expect(await restarted.ChooseRepository()).toBe("");
    expect(await restarted.LastRepository()).toBe("C:/work/shop");
  });

  it("reads what the old app wrote", async () => {
    const dir = tempDir();
    write(dir, { "settings.json": '{\n  "repository": "C:\\\\work\\\\shop",\n  "tasks_pane_hidden": true\n}' });
    const s = start(join(dir, "settings.json"), "");
    expect(await s.LastRepository()).toBe("C:\\work\\shop");
  });

  // Plan bfc-5gmf AC-8: the last 5 repositories, newest first.
  it("keep the last 5 repositories, each once", async () => {
    const settings = join(tempDir(), "BeforeCode", "settings.json");
    const s = start(settings, "");
    expect(await s.Repositories()).toEqual([]);
    for (const dir of ["a", "b", "c", "a", "d", "e", "f"]) await s.RememberRepository(dir);
    expect(await s.RememberRepository("c")).toEqual(["c", "f", "e", "d", "a"]);
    expect(await start(settings, "").Repositories()).toEqual(["c", "f", "e", "d", "a"]);
    expect(await start(settings, "").LastRepository()).toBe("c");
  });

  it("take the repository of an app before the list, and skip a broken list", async () => {
    const dir = tempDir();
    write(dir, { "settings.json": '{"repository": "C:/work/shop", "tasks_pane_hidden": true}' });
    const s = start(join(dir, "settings.json"), "");
    expect(await s.Repositories()).toEqual(["C:/work/shop"]);
    expect(await s.RememberRepository("C:/work/web")).toEqual(["C:/work/web", "C:/work/shop"]);
    write(dir, { "settings.json": '{"repository": "C:/work/shop", "repositories": ["a", 1]}' });
    expect(await s.LastRepository()).toBe("C:/work/shop");
    expect(await s.Repositories()).toEqual(["C:/work/shop"]);
  });

  it("are empty when the file is broken", async () => {
    const dir = tempDir();
    write(dir, { "settings.json": '{"repository": 1}' });
    expect(await start(join(dir, "settings.json"), "").LastRepository()).toBe("");
  });
});

// The cases of approve_test.go and submit_test.go.
describe("the Gates", () => {
  it("approve runs bfc approve, with -m only for a note, and syncs", async () => {
    const repo = tempDir();
    write(repo, { "approve.json": '{"short_id":"bfc-1aaa","state":"approved","approvals":1,"required_approvals":1,"approvers":["ben@example.com"]}', "sync.json": "" });
    const { service, sent } = newService();
    expect(await service.Approve(repo, "bfc-1aaa", "Looks good.")).toEqual({ short_id: "bfc-1aaa", state: "approved", approvals: 1, required_approvals: 1, approvers: ["ben@example.com"] });
    await service.Approve(repo, "bfc-1aaa", "");
    await sent.syncs(2);
    expect(calls(repo)).toEqual(["approve|bfc-1aaa|-m|Looks good.|--json", "approve|bfc-1aaa|--json"]);
  });

  it("submit runs bfc submit and syncs", async () => {
    const repo = tempDir();
    write(repo, { "submit.json": '{"short_id":"bfc-1aaa","state":"in-review","approvals":0,"required_approvals":0,"approvers":[]}', "sync.json": "" });
    const { service, sent } = newService();
    expect(await service.Submit(repo, "bfc-1aaa")).toMatchObject({ short_id: "bfc-1aaa", state: "in-review", required_approvals: 0 });
    await sent.syncs(1);
    expect(calls(repo)).toEqual(["submit|bfc-1aaa|--json"]);
  });

  it("carry bfc's refusal with the problems it lists, and sync nothing", async () => {
    const repo = tempDir();
    write(repo, {
      "approve.err": "Error: bfc-1aaa has 1 open Question\n",
      "submit.err": 'Error: bfc-1aaa cannot be submitted; fix plan.md with bfc edit bfc-1aaa:\n  plan.md missing section "## Approach"\n',
    });
    const { service, sent } = newService();
    await expect(service.Approve(repo, "bfc-1aaa", "ok")).rejects.toThrow(/^bfc-1aaa has 1 open Question$/);
    await expect(service.Submit(repo, "bfc-1aaa")).rejects.toThrow('missing section "## Approach"');
    expect(sent.sync).toEqual([]);
  });
});

// The cases of discussion_test.go and inbox_test.go on what the app writes.
describe("the Messages", () => {
  it("run bfc comment, reply and ask, each with a sync", async () => {
    const repo = tempDir();
    write(repo, { "comment.json": written, "reply.json": written, "ask.json": written, "sync.json": up });
    const { service, sent } = newService();
    expect(await service.Comment(repo, "bfc-1aaa", "plan.md#approach", "Looks right.")).toMatchObject({ id: "01NEW", ref: "plan.md#approach", to: [] });
    await service.Comment(repo, "bfc-1aaa", "", "Whole plan.");
    await service.Reply(repo, "01Q", [], "Yes.");
    await service.Reply(repo, "01Q", ["ben@example.com", "cy@example.com"], "Ben?");
    await service.Ask(repo, "bfc-1aaa", ["ben@example.com"], "plan.md#AC-1", "Enough?");
    await service.Ask(repo, "bfc-1aaa", ["ben@example.com"], "", "Whole?");
    await sent.syncs(6);
    expect(calls(repo)).toEqual([
      "comment|bfc-1aaa|--ref|plan.md#approach|-m|Looks right.|--json",
      "comment|bfc-1aaa|-m|Whole plan.|--json",
      "reply|01Q|-m|Yes.|--json",
      "reply|01Q|--to|ben@example.com,cy@example.com|-m|Ben?|--json",
      "ask|bfc-1aaa|--to|ben@example.com|--ref|plan.md#AC-1|-m|Enough?|--json",
      "ask|bfc-1aaa|--to|ben@example.com|-m|Whole?|--json",
    ]);
  });

  it("carry bfc's error", async () => {
    const repo = tempDir();
    write(repo, { "ask.err": 'Error: --to "bob" is neither an email address nor ai\n' });
    await expect(newService().service.Ask(repo, "bfc-1aaa", ["bob"], "", "?")).rejects.toThrow(/^--to "bob" is neither an email address nor ai$/);
  });

  it("record an answer verbatim and a skip; an empty answer runs nothing", async () => {
    const repo = tempDir();
    write(repo, { "reply.json": written, "sync.json": "" });
    const { service, sent } = newService();
    await expect(service.AnswerQuestion(repo, "01Q", "  ")).rejects.toThrow("give the answer");
    expect(await service.AnswerQuestion(repo, "01Q", "Per user")).toMatchObject({ id: "01NEW" });
    await service.SkipQuestion(repo, "01Q");
    await sent.syncs(2);
    expect(calls(repo)).toEqual(["reply|01Q|--verbatim|-m|Per user|--json", "reply|01Q|--skip|--json"]);
  });
});

// The cases of TestSync and TestSyncLoop.
describe("sync", () => {
  it("reports changes, errors and conflicts", async () => {
    const repo = tempDir();
    const { service, sent } = newService();
    write(repo, { "sync.json": "pull     fast-forwarded to origin (abc1234)\npush     origin is up to date\n" });
    expect(await service.SyncNow(repo)).toMatchObject({ ok: true, changed: true, error: "", repository: repo, at: expect.stringMatching(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/) as string });
    write(repo, { "sync.json": "pull     up to date with origin\npush     pushed to origin (abc1234)\n" });
    expect(await service.SyncNow(repo)).toMatchObject({ ok: true, changed: false });
    write(repo, { "sync.json": "pull     origin has no plans yet\n" });
    expect(await service.SyncNow(repo)).toMatchObject({ ok: true, changed: false });
    write(repo, { "sync.err": "Error: cannot fetch from origin: could not resolve host\nmore\n" });
    expect(await service.SyncNow(repo)).toMatchObject({ ok: false, error: "cannot fetch from origin: could not resolve host", conflict: false });
    for (const text of ["conflict in plans/01/plan.md", "both changed the same files differently: x"]) {
      write(repo, { "sync.err": `Error: ${text}\n` });
      expect(await service.SyncNow(repo)).toMatchObject({ ok: false, error: `${text} Resolve it with bfc sync in a terminal or in the TUI.`, conflict: true });
    }
    expect(sent.sync).toHaveLength(6);
  });

  it("runs one at a time", async () => {
    let now = 0;
    let most = 0;
    const bfc = fakeBfc();
    bfc.run = async () => {
      most = Math.max(most, ++now);
      await new Promise((r) => setTimeout(r, 5));
      now--;
      return up;
    };
    const { service } = newService({ bfc });
    await Promise.all([service.SyncNow("A"), service.SyncNow("A"), service.SyncNow("B")]);
    expect(most).toBe(1);
  });

  it("runs at once and on the timer while focused, for the repository opened last", async () => {
    expect(timing).toEqual({ sync: 15_000, work: 5_000, merge: 60_000, away: 15_000, idle: 60_000, wakeShown: 1_000 });
    const repos: string[] = [];
    const bfc = fakeBfc();
    bfc.run = async (dir) => {
      repos.push(dir);
      return up;
    };
    const { service, sent } = newService({ bfc, timing: { sync: 20 } });
    await service.OpenRepository("A");
    await sent.syncs(3);
    await service.SetFocused(false);
    const before = repos.length;
    await new Promise((r) => setTimeout(r, 120));
    expect(repos).toHaveLength(before);
    await service.SetFocused(true);
    await service.OpenRepository("B");
    await waitFor(() => repos.filter((r) => r === "B").length >= 3);
    expect(repos.slice(repos.indexOf("B"))).not.toContain("A");
  });
});

// AC-5: closing waits for what still runs, so that on Windows no write or its
// sync is cut off, and starts nothing after it.
it("lets a write and its sync end before it closes", async () => {
  const repo = tempDir();
  write(repo, { "comment.json": written, "sync.json": up });
  const { service, sent } = newService({ timing: { sync: 10 } });
  await service.OpenRepository(repo);
  await sent.syncs(1);
  const comment = service.Comment(repo, "bfc-1aaa", "", "Last words.");
  await service.StopAll();
  await expect(comment).resolves.toMatchObject({ id: "01NEW" });
  const after = calls(repo).length;
  const syncs = sent.sync.length;
  remove(repo, "sync.json");
  await new Promise((r) => setTimeout(r, 100));
  expect(calls(repo)).toHaveLength(after);
  expect(sent.sync).toHaveLength(syncs);
  expect(sent.sync.at(-1)).toMatchObject({ ok: true });
});

// Plan bfc-efwv T-2: a restart for an update names the running turns, stops
// them, and a restart that fails leaves the app working.
it("names the running turns, stops for a restart and resumes", async () => {
  const repo = tempDir();
  write(repo, { "sync.json": "pull     up to date with origin\n", "firstmate.echo": "", "firstmate.hang": "", "answer.hang": "" });
  const { service, sent } = newService();
  await service.OpenRepository(repo);
  await sent.syncs(1);
  expect(service.RunningTurns()).toEqual([]);
  await service.Answer(repo, "bfc-aaaa", "01Q");
  await service.SendToFirstmate(repo, "Plan an export\nas CSV");
  await service.SendToFirstmate(repo, "and then this");
  expect(service.RunningTurns()).toEqual(['the First mate\'s turn on "Plan an export"', "1 message waiting for the First mate", "Claude's answer on bfc-aaaa"]);

  const resume = await service.StopForRestart();
  expect(service.RunningTurns()).toEqual([]);
  await expect(service.SendToFirstmate(repo, "too late")).rejects.toThrow("closing");

  remove(repo, "firstmate.hang");
  remove(repo, "answer.hang");
  resume();
  await sent.syncs(2);
  const id = await service.SendToFirstmate(repo, "again");
  await waitFor(() => sent.firstmate.find((e) => e.kind === "answered" && e.id === id));
});
