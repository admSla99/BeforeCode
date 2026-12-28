import { appendFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { beforeAll, expect, it } from "vitest";
import { twoClones } from "../../test/clones";
import { tempDir, waitFor } from "../../test/fake";
import { git, goBuild, plainEnvironment } from "../../test/repository";

// The cases of clones_test.go, inbox_test.go and work_test.go with the real
// bfc in two clones of one bare remote. Starting git is slow on Windows, so
// they run beside each other.
let bfc: string;
beforeAll(async () => {
  bfc = await goBuild(tempDir(), "bfc", "./cmd/bfc");
  plainEnvironment(tempDir());
}, 300_000);

const slash = (path: string) => path.replaceAll("\\", "/");

it.concurrent("carries the Discussion between the clones, also after a time offline", async (test) => {
  const { ana, ben, short, bare } = await twoClones(test, bfc);
  const comment = await ana.service.Comment(ana.dir, short, "plan.md#approach", "Why Stripe?");
  expect(comment).toMatchObject({ ref: "plan.md#approach", to: [] });
  await ana.sync();
  expect((await ben.sync()).changed).toBe(true);
  expect(await ben.message(short, "Why Stripe?")).toMatchObject({ ref: "plan.md#approach", to: [], author: { name: "Ana" } });

  const question = await ben.service.Ask(ben.dir, short, ["ana@example.com"], "plan.md#AC-1", "Is AC-1 enough?");
  await ben.sync();
  await ana.sync();
  expect((await ana.message(short, "Is AC-1 enough?")).answered).toBe(false);
  expect(await ana.service.Reply(ana.dir, question.id, [], "Yes.")).toMatchObject({ reply_to: question.id });
  expect((await ana.message(short, "Is AC-1 enough?")).answered).toBe(true);
  await expect(ana.service.Ask(ana.dir, short, ["bob"], "", "?")).rejects.toThrow("bob");

  // Offline the sync fails, reading and writing work; the next sync pushes.
  await git(ana.dir, "remote", "set-url", "origin", join(tempDir(), "gone.git"));
  expect(await ana.service.SyncNow(ana.dir)).toMatchObject({ ok: false, error: expect.stringMatching(/./) as string });
  await ana.service.Comment(ana.dir, short, "", "Written offline.");
  await ana.message(short, "Written offline.");
  await git(ana.dir, "remote", "set-url", "origin", bare);
  await ana.sync();
  await ben.sync();
  await ben.message(short, "Written offline.");
}, 120_000);

it.concurrent("shows in the Inbox what the other clone asked, and takes the answer", async (test) => {
  const { ana, ben, short } = await twoClones(test, bfc);
  const inbox = () => ana.service.Inbox(ana.dir);
  expect(await inbox()).toMatchObject({ questions: [], work: { yours: [], ready: [], paused: [] } });
  const question = await ben.service.Ask(ben.dir, short, ["ana@example.com"], "plan.md#AC-1", "Per user or per repository?");
  expect((await inbox()).questions).toEqual([]);
  await ben.sync();
  await ana.sync();
  expect((await inbox()).questions).toMatchObject([{ id: question.id, short_id: short, body: "Per user or per repository?", grill: false, options: [] }]);
  await expect(ana.service.SkipQuestion(ana.dir, question.id)).rejects.toThrow("not a Grill Question");
  expect(await ana.service.AnswerQuestion(ana.dir, question.id, "Per user")).toMatchObject({ body: "Per user", reply_to: question.id });
  await ana.sync();
  expect((await inbox()).questions).toEqual([]);
}, 120_000);

it.concurrent("runs a turn of Claude whose reply reaches the other clone", async (test) => {
  const { ana, ben, short } = await twoClones(test, bfc);
  const claude = await goBuild(tempDir(), "claude", "./internal/agent/claude/testdata/fakeclaude");
  const config = join(ana.dir, ".beforecode", "config.yaml");
  // bfc init writes a claude section; point its command at the fake.
  const kept = readFileSync(config, "utf8").replace(/^claude:\r?\n(?:[ \t].*\r?\n)*/m, "");
  writeFileSync(config, `${kept}claude:\n  command: '${slash(claude)}'\n`);

  const question = await ana.bfc(["ask", short, "--to", "ai", "--ref", "plan.md#approach", "-m", "Why Stripe?"]);
  process.env.FAKECLAUDE_FIXTURE = resolve(import.meta.dirname, "../../../internal/agent/claude/testdata/hello.jsonl");
  process.env.FAKECLAUDE_EXEC = `CLAUDECODE=1 '${slash(bfc)}' reply ${question} -m 'Because the shop already uses it.'`;
  await ana.service.Answer(ana.dir, short, question);
  const last = await waitFor(() => ana.sent.turn.find((e) => e.kind === "answered" || e.kind === "failed"), 60_000);
  expect(last).toMatchObject({ kind: "answered", reply: { body: "Because the shop already uses it.", agent: "claude-code" } });
  await ana.sync();
  await ben.sync();
  expect(await ben.message(short, "Why Stripe?")).toMatchObject({ answered: true, ref: "plan.md#approach" });
  await ben.message(short, "Because the shop already uses it.");
}, 180_000);

// Plan bfc-hpc6: what bfc crew prints is what the app decodes, and an unknown
// crewmate has bfc's own words.
it.concurrent("reads the crewmates of its clone and a session", async (test) => {
  const { ana, short } = await twoClones(test, bfc, { work: 200 });
  const dir = join(ana.dir, ".git", "beforecode", "run", short);
  mkdirSync(dir, { recursive: true });
  const entry = (text: string) => JSON.stringify({ at: "2026-12-24T09:00:00Z", kind: "text", text }) + "\n";
  writeFileSync(join(dir, "T-1.log"), entry("First") + entry("Second"));
  await ana.bfc(["submit", short]);
  await ana.sync();
  const log = await ana.service.CrewLog(ana.dir, `${short}/T-1`, -1);
  expect(log.entries.map((e) => e.text)).toEqual(["First", "Second"]);
  appendFileSync(join(dir, "T-1.log"), entry("Third"));
  expect((await ana.service.CrewLog(ana.dir, `${short}/T-1`, log.next)).entries).toMatchObject([{ at: "2026-12-24T09:00:00Z", kind: "text", text: "Third" }]);
  await expect(ana.service.CrewLog(ana.dir, `${short}/T-9`, -1)).rejects.toThrow("bfc crew status");
  await ana.service.OpenRepository(ana.dir);
  // An open Task has a log but no crewmate.
  expect(await waitFor(() => ana.sent.crew.at(-1), 30_000)).toEqual({ repository: ana.dir, crewmates: [], questions: [], queued: { crewmates: [], questions: [] }, limit: null });

  // Plan bfc-1716 (#326): a question that was answered, its reports, and closing it.
  const crew = join(ana.dir, ".git", "beforecode", "run", "crew");
  mkdirSync(join(crew, "crew-ab12.reports"), { recursive: true });
  const report = { id: "01MAPP579FT28BN2MPQHZ8N49R", kind: "answer", sure: "high", text: "Yes.\n\n## Evidence\nx", claim: "crew-ab12", at: "2026-12-25T09:00:00Z" };
  writeFileSync(join(crew, "crew-ab12.reports", `${report.id}.json`), JSON.stringify(report));
  writeFileSync(join(crew, "crew-ab12.answered.json"), JSON.stringify(report));
  writeFileSync(join(crew, "crew-ab12.cost.json"), JSON.stringify({ spent: 0.41 }));
  // The session runs, so that the next sync does not close it for its age.
  writeFileSync(join(crew, "crew-ab12.json"), JSON.stringify({ worktree: "", claimed: new Date().toISOString(), question: { goal: "Can the package go?", words: "Can we drop it?" } }));
  const seen = await waitFor(() => ana.sent.crew.at(-1)?.questions?.[0], 30_000);
  expect(seen).toMatchObject({ id: "crew-ab12", goal: "Can the package go?", words: "Can we drop it?", state: "answered", stopped_by: null, last_report: "Yes.", report: { id: report.id, kind: "answer" }, cost: { spent: 0.41, limit: null, allow: null } });
  expect(await ana.service.CrewReports(ana.dir, "crew-ab12")).toEqual([{ id: report.id, kind: "answer", sure: "high", text: report.text, at: report.at }]);
  await expect(ana.service.AllowCrewmate(ana.dir, "crew-ab12", 5)).rejects.toThrow("no cost limit");
  await ana.service.CloseCrewmate(ana.dir, "crew-ab12");
  await waitFor(() => ana.sent.crew.at(-1)?.questions?.length === 0, 30_000);
  expect(await ana.service.CrewReports(ana.dir, "crew-ab12")).toHaveLength(1);
}, 120_000);

it.concurrent("approves with a note when bfc allows it", async (test) => {
  const { ana, ben, short } = await twoClones(test, bfc);
  await ana.bfc(["submit", short]);
  await ana.sync();
  await ben.sync();
  expect(await ana.action(short, "approve")).toMatchObject({ allowed: false, reason: expect.stringMatching(/./) as string });
  const question = await ben.bfc(["ask", short, "--to", "ana@example.com", "-m", "Refunds?"]);
  expect(await ben.action(short, "approve")).toMatchObject({ allowed: false, reason: expect.stringContaining(question) as string });
  await expect(ben.service.Approve(ben.dir, short, "x")).rejects.toThrow();
  await ben.sync();
  await ana.sync();
  await ana.bfc(["reply", question, "-m", "Later."]);
  await ana.sync();
  await ben.sync();
  expect(await ben.action(short, "approve")).toMatchObject({ allowed: true });
  expect(await ben.service.Approve(ben.dir, short, "Looks good.")).toMatchObject({ state: "approved", approvals: 1 });
  await ben.sync();
  await ana.sync();
  expect(await ana.service.Plan(ana.dir, short)).toMatchObject({ state: "approved", approvers: ["ben@example.com"] });
  await ana.message(short, "Looks good.");
}, 120_000);

it.concurrent("submits for the author only, who may approve under Self-approval", async (test) => {
  const { ana, ben, short } = await twoClones(test, bfc);
  const config = join(ana.dir, ".beforecode", "config.yaml");
  writeFileSync(config, readFileSync(config, "utf8").replace(/required_approvals: \d+/, "required_approvals: 0"));
  expect(await ben.action(short, "submit")).toMatchObject({ allowed: false, reason: expect.stringContaining("only the plan author") as string });
  await expect(ben.service.Submit(ben.dir, short)).rejects.toThrow();
  expect(await ana.action(short, "submit")).toMatchObject({ allowed: true });
  expect(await ana.service.Submit(ana.dir, short)).toEqual({ short_id: short, state: "in-review", approvals: 0, required_approvals: 1, approvers: [] });
  expect(await ana.action(short, "approve")).toMatchObject({ allowed: true });
  await ana.sync();
  await ben.sync();
  expect((await ben.service.Plan(ben.dir, short)).state).toBe("in-review");
}, 120_000);

it.concurrent("reports a write of another process in the clone within 10 seconds", async (test) => {
  const { ana, short } = await twoClones(test, bfc, { work: 5_000, sync: 3_600_000 });
  expect(await ana.service.Work(ana.dir)).toMatchObject({
    viewer: { email: "ana@example.com" },
    plans: [{ short_id: short, state: "draft", phase: null, tasks: [{ id: "T-1" }] }],
  });
  await ana.service.OpenRepository(ana.dir);
  await ana.bfc(["submit", short]);
  await waitFor(() => ana.sent.work.length);
  expect(ana.sent.work[0].plans[0].state).toBe("in-review");
}, 120_000);
