import { expect, it } from "vitest";
import { fakeBfc, lines, newService, tempDir, waitFor, write, remove } from "../../test/fake";

// Plan bfc-hpc6 (#322): the crewmates of the open repository and their
// sessions.
const crewmate = (over: object = {}) => ({
  id: "bfc-1aaa/T-1",
  plan: "01",
  short_id: "bfc-1aaa",
  title: "Pay",
  task: "T-1",
  text: "Add the client.\nafter: none",
  state: "working",
  model: "opus",
  start: "2026-12-24T09:00:00Z",
  end: null,
  last_activity: "2026-12-24T09:01:00Z",
  quiet: false,
  last_report: null,
  last_entry: { at: "2026-12-24T09:01:00Z", kind: "tool_use", tool: "Read", tool_id: "t1", input: { file_path: "a.go" } },
  ...over,
});
const status = (...crewmates: object[]) => JSON.stringify({ crewmates });
const asked = (repo: string) => lines(repo, "calls.log").filter((l) => l === "crew|status|--json").length;
const watching = () => newService({ timing: { work: 50 } });

function repoWith(crew?: string): string {
  const repo = tempDir();
  write(repo, { "work.json": '{"plans":[]}', "sync.json": "pull     up to date with origin\n", ...(crew ? { "crew_status_--json.json": crew } : {}) });
  return repo;
}

/** looks waits for n more looks at the crewmates. */
async function looks(repo: string, n: number): Promise<void> {
  const from = asked(repo);
  await waitFor(() => asked(repo) >= from + n, 20_000);
}

it("sends the crewmates when the answer changed, and again when the repository opens again", async () => {
  const repo = repoWith(status(crewmate()));
  const { service, sent } = watching();
  await service.OpenRepository(repo);
  await waitFor(() => sent.crew.length);
  expect(sent.crew[0]).toMatchObject({
    repository: repo,
    crewmates: [{ id: "bfc-1aaa/T-1", state: "working", model: "opus", end: null, last_report: null, last_entry: { tool: "Read", input: { file_path: "a.go" } } }],
  });
  await looks(repo, 3);
  expect(sent.crew).toHaveLength(1);

  write(repo, { "crew_status_--json.json": status(crewmate({ quiet: true })) });
  await waitFor(() => sent.crew.some((c) => c.crewmates[0]?.quiet));
  expect(lines(repo, "calls.log").filter((l) => l === "work|--json")).toHaveLength(1);

  const before = sent.crew.length;
  await service.OpenRepository(repo);
  await waitFor(() => sent.crew.length > before);
});

it("rests without the focus and after another repository opened", async () => {
  const [repo, other] = [repoWith(status(crewmate())), repoWith(status())];
  const { service, sent } = watching();
  await service.SetFocused(false);
  await service.OpenRepository(repo);
  await new Promise((r) => setTimeout(r, 400));
  expect(asked(repo)).toBe(0);
  await service.SetFocused(true);
  await looks(repo, 1);
  await service.OpenRepository(other);
  await looks(other, 2);
  const before = asked(repo);
  await looks(other, 3);
  expect(asked(repo)).toBe(before);
  expect(sent.crew.at(-1)).toEqual({ repository: other, crewmates: [] });
});

// AC-11: a bfc without crew is asked once, and nothing is reported; the work
// goes on.
it("is silent with a bfc that does not know crew", async () => {
  const repo = repoWith();
  write(repo, { "crew_status_--json.err": "Error: unknown flag: --json\n" }); // as v0.11.0 does
  const { service, sent } = watching();
  await service.OpenRepository(repo);
  await waitFor(() => lines(repo, "calls.log").filter((l) => l === "work|--json|--local").length >= 5, 20_000);
  expect([asked(repo), sent.crew.length, sent.work.length]).toEqual([1, 0, 1]);
});

it("keeps the last answer when bfc fails, and tries again", async () => {
  const repo = repoWith(status(crewmate()));
  write(repo, { "crew_status_--json.err": "Error: the index is locked\n" });
  const { service, sent } = watching();
  await service.OpenRepository(repo);
  await looks(repo, 2);
  expect(sent.crew).toEqual([]);
  remove(repo, "crew_status_--json.err");
  await waitFor(() => sent.crew.length);
});

it("reads a session from its tail, then from an offset, and passes on the error of bfc", async () => {
  const repo = tempDir();
  const runs: string[][] = [];
  const bfc = fakeBfc();
  const answers = [
    { id: "bfc-1aaa/T-1", entries: [{ at: null, kind: "text", text: "Hi" }, { at: "2026-12-24T09:00:00Z", kind: "tool_use", tool: "Bash", tool_id: "t", input: { command: "ls" } }], next: 90 },
    { id: "bfc-1aaa/T-1", entries: null, next: 90 },
  ];
  bfc.run = async (_dir, args) => {
    runs.push([...args]);
    const answer = answers.shift();
    if (!answer) throw new Error("this clone has no session log of bfc-1aaa/T-1");
    return JSON.stringify(answer);
  };
  const { service } = newService({ bfc });
  expect(await service.CrewLog(repo, "bfc-1aaa/T-1", -1)).toEqual({
    id: "bfc-1aaa/T-1",
    entries: [
      { at: null, kind: "text", text: "Hi", tool: "", tool_id: "", input: {} },
      { at: "2026-12-24T09:00:00Z", kind: "tool_use", text: "", tool: "Bash", tool_id: "t", input: { command: "ls" } },
    ],
    next: 90,
  });
  expect(await service.CrewLog(repo, "bfc-1aaa/T-1", 90)).toMatchObject({ entries: [], next: 90 });
  await expect(service.CrewLog(repo, "bfc-1aaa/T-1", 90)).rejects.toThrow("no session log");
  expect(runs).toEqual([
    ["crew", "log", "bfc-1aaa/T-1", "--json"],
    ["crew", "log", "bfc-1aaa/T-1", "--json", "--after", "90"],
    ["crew", "log", "bfc-1aaa/T-1", "--json", "--after", "90"],
  ]);
});

// Plan bfc-nkp3 AC-11 (#324): the text goes to bfc as typed, words one after
// the other, and the window hears at once what the crewmate does now.
it("steers and stops a crewmate", async () => {
  const repo = repoWith(status(crewmate()));
  const runs: string[][] = [];
  const bfc = fakeBfc();
  let free = () => {};
  const { service, sent } = newService({ bfc });
  await service.OpenRepository(repo);
  await sent.syncs(1);
  bfc.run = async (_dir, args) => {
    runs.push([...args]);
    if (args[1] === "status") return status(crewmate({ state: "stopped", stopped_by: "developer" }));
    if (args[1] === "stop") return "{}";
    if (args[4] === "first") await new Promise<void>((resolve) => (free = resolve));
    return JSON.stringify({ id: args[2], words: `01-${args[4]}`, state: "read", message: "x" });
  };
  const first = service.SteerCrewmate(repo, "bfc-1aaa/T-1", "first");
  const second = service.SteerCrewmate(repo, "bfc-1aaa/T-1", "-m \"$x\"\n ");
  await waitFor(() => runs.length);
  await new Promise((r) => setTimeout(r, 50));
  expect(runs).toHaveLength(1);
  free();
  expect(await first).toEqual({ words: "01-first", state: "read" });
  await second;
  await waitFor(() => sent.crew.some((c) => c.crewmates[0]?.stopped_by === "developer"));
  await service.StopCrewmate(repo, "bfc-1aaa/T-1");
  expect(runs.filter((r) => r[1] !== "status")).toEqual([
    ["crew", "steer", "bfc-1aaa/T-1", "-m", "first", "--json"],
    ["crew", "steer", "bfc-1aaa/T-1", "-m", "-m \"$x\"\n ", "--json"],
    ["crew", "stop", "bfc-1aaa/T-1", "--json"],
  ]);
  bfc.run = async () => Promise.reject(new Error("bfc-1aaa/T-1 is completed"));
  await expect(service.SteerCrewmate(repo, "bfc-1aaa/T-1", "x")).rejects.toThrow("is completed");
});

// Plan bfc-g5ya AC-13 (#325): a crewmate that got stuck wakes the First mate.
/** idAt is the ID of a report made ms after now. */
const idAt = (ms: number, tail = "0") => {
  let [time, id] = [Date.now() + ms, ""];
  for (let i = 0; i < 10; i++, time = Math.floor(time / 32)) id = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"[time % 32] + id;
  return id + tail.repeat(16);
};
const reported = (n: number, state: string, kind: string, id = idAt(n), said = 0) =>
  crewmate({ id: `bfc-1aaa/T-${n}`, task: `T-${n}`, state, report: { id, kind }, last_activity: new Date(Date.now() + said).toISOString().replace(/\.\d+/, "") });
const answer = (crewmates: object[], finished: object[] = []) => ({ "crew_status_--json.json": JSON.stringify({ crewmates, finished }) });
const woken = (repo: string) => lines(repo, "calls.log").filter((l) => l === "firstmate|wake|--json").length;

/** opened is a repository that is open, after the wake of its opening. */
async function opened(first: object[], timing: object) {
  const repo = repoWith();
  write(repo, answer(first));
  const { service, sent } = newService({ autoWake: true, timing: { work: 50, ...timing } });
  await service.OpenRepository(repo);
  await looks(repo, 1);
  await waitFor(() => woken(repo) === 1);
  return { repo, service, sent };
}

it("wakes the First mate once for new reports, not for done, and not again when the turn fails", async () => {
  const old = reported(1, "stuck", "stuck", idAt(-60_000), -60_000);
  const { repo } = await opened([old, crewmate({ id: "bfc-1aaa/T-2", task: "T-2" })], {});
  await looks(repo, 3);
  expect(woken(repo)).toBe(1); // the opening told of the old one

  write(repo, answer([old, reported(2, "completed", "done")]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);

  write(repo, { "firstmate_wake_--json.err": "Error: claude exited with status 1\n" });
  const stuck = [old, reported(2, "stuck", "stuck"), reported(3, "stuck", "decision")];
  write(repo, answer(stuck));
  await waitFor(() => woken(repo) === 2);
  write(repo, answer([...stuck, crewmate({ id: "bfc-1aaa/T-4", task: "T-4" })]));
  await looks(repo, 5);
  expect(woken(repo)).toBe(2);

  write(repo, answer([reported(2, "stuck", "stuck", idAt(9))]));
  await waitFor(() => woken(repo) === 3);
});

// The session goes on for a moment after its report; bfc says "stuck" when it ended.
it("wakes for a report only once the crewmate waits", async () => {
  const { repo } = await opened([crewmate()], {});
  const id = idAt(0);
  write(repo, answer([reported(1, "working", "stuck", id)]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);
  write(repo, answer([reported(1, "stopped", "stuck", id)])); // stopped as it ended: it waits for words
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);
  write(repo, answer([reported(1, "stuck", "stuck", id)]));
  await waitFor(() => woken(repo) === 2);
});

// The wake of the opening is not told of a report whose session still runs.
it.each(["working", "gone before the first look"])("wakes for a report older than the opening whose session ended after it: %s", async (first) => {
  const id = idAt(-5_000);
  const { repo } = await opened(first === "working" ? [reported(1, "working", "stuck", id, -5_000)] : [], {});
  await looks(repo, 2);
  expect(woken(repo)).toBe(1);
  write(repo, answer([reported(1, "stuck", "stuck", id)]));
  await waitFor(() => woken(repo) === 2);
  write(repo, answer([reported(1, "stuck", "stuck", id), crewmate({ id: "bfc-1aaa/T-2", task: "T-2" })]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(2);
});

it("wakes the First mate once for a plan that the runner finished", async () => {
  const { repo } = await opened([reported(1, "completed", "done")], {});
  const at = new Date(Math.floor(Date.now() / 1000) * 1000).toISOString();
  write(repo, answer([reported(1, "completed", "done")], [{ short_id: "bfc-0000", at: "2026-01-01T00:00:00Z" }, { short_id: "bfc-1aaa", at }]));
  await waitFor(() => woken(repo) === 2);
  write(repo, answer([], [{ short_id: "bfc-1aaa", at }]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(2);
});

it("looks for reports without the focus, less often while nobody works", async () => {
  const { repo, service } = await opened([crewmate()], { away: 50, idle: 3_600_000 });
  await service.SetFocused(false);
  await looks(repo, 3);
  write(repo, answer([reported(1, "stuck", "stuck")]));
  await waitFor(() => woken(repo) === 2);
  await looks(repo, 3); // it is still stuck

  write(repo, answer([reported(1, "completed", "done")])); // the Change review runs
  await looks(repo, 3);
  write(repo, answer([reported(1, "completed", "done")], [{ short_id: "bfc-1aaa", at: new Date().toISOString() }]));
  await waitFor(() => woken(repo) === 3);
  const before = asked(repo);
  await new Promise((r) => setTimeout(r, 400));
  expect(asked(repo)).toBeLessThanOrEqual(before + 1);
});

it("looks at last once a minute without the focus, as a runner may have started elsewhere", async () => {
  const { repo, service } = await opened([], { away: 50, idle: 300 });
  await service.SetFocused(false);
  write(repo, answer([reported(1, "stuck", "decision")]));
  await waitFor(() => woken(repo) === 2);
});

it("does not wake for the crewmates of a bfc that knows no reports", async () => {
  const repo = repoWith(status(crewmate({ state: "paused" })));
  const { service, sent } = newService({ autoWake: true, timing: { work: 50 } });
  await service.OpenRepository(repo);
  await looks(repo, 2);
  write(repo, { "crew_status_--json.json": status(crewmate({ state: "completed" })) });
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);
  expect(sent.crew).toHaveLength(2);
});

// Plan bfc-1716 (#326): a crewmate for a question.
const question = (over: object = {}) => ({ id: "crew-ab12", goal: "Why does CI fail?", words: "Look at why CI fails.", state: "working", stopped_by: null, start: "2026-12-25T09:00:00Z", last_activity: new Date().toISOString(), cost: { spent: 0.4, limit: 5, allow: 5 }, ...over });
const asking = (...questions: object[]) => ({ "crew_status_--json.json": JSON.stringify({ crewmates: [], finished: [], questions }) });

// AC-8, AC-14
it("sends the questions, and wakes the First mate once for an answer and for a stuck one", async () => {
  const { repo, sent, service } = await opened([], { away: 50, idle: 3_600_000 });
  write(repo, asking(question()));
  await waitFor(() => sent.crew.at(-1)?.questions?.length);
  expect(sent.crew.at(-1)!.questions![0]).toMatchObject({ id: "crew-ab12", state: "working", report: null, model: null, last_entry: null, cost: { spent: 0.4, limit: 5, allow: 5 } });
  const report = { id: idAt(0), kind: "answer", sure: "high" };
  write(repo, asking(question({ report }))); // its session goes on for a moment
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);

  await service.SetFocused(false); // while one works it looks without the focus too
  write(repo, asking(question({ state: "answered", report })));
  await waitFor(() => woken(repo) === 2);
  await service.SetFocused(true);
  write(repo, asking(question({ state: "answered", report, last_report: "x" })));
  await looks(repo, 3);
  expect(woken(repo)).toBe(2);

  write(repo, asking(question({ state: "stopped", stopped_by: "limit", report: { id: idAt(5), kind: "limit" } })));
  await looks(repo, 3);
  expect(woken(repo)).toBe(2);
  write(repo, asking(question({ state: "stuck", report: { id: idAt(9), kind: "stuck" } })));
  await waitFor(() => woken(repo) === 3);
});

it("does not wake for a Task whose crewmate is at its cost limit", async () => {
  const { repo } = await opened([crewmate()], {});
  write(repo, answer([reported(1, "paused", "limit")]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);
});

it("reads the reports of a question, allows more and closes it", async () => {
  const runs: string[][] = [];
  const bfc = fakeBfc();
  bfc.run = async (_dir, args) => {
    runs.push([...args]);
    return JSON.stringify({ id: "crew-ab12", reports: [{ id: "01", kind: "answer", sure: "low", text: "Yes.", at: "2026-12-25T09:00:00Z", claim: "crew-ab12" }] });
  };
  const { service } = newService({ bfc });
  expect(await service.CrewReports("x", "crew-ab12")).toEqual([{ id: "01", kind: "answer", sure: "low", text: "Yes.", at: "2026-12-25T09:00:00Z" }]);
  await service.AllowCrewmate("x", "bfc-1aaa/T-1", 2.5);
  await service.CloseCrewmate("x", "crew-ab12");
  expect(runs.filter((r) => r[1] !== "status")).toEqual([
    ["crew", "show", "crew-ab12", "--json"],
    ["crew", "allow", "bfc-1aaa/T-1", "2.50", "--json"],
    ["crew", "close", "crew-ab12"],
  ]);
});

// Plan bfc-8dfc AC-15 (#323): what is Queued, and the limit of the subscription.
const wait = (reason: string) => ({ reason, since: "2026-12-27T09:00:00Z" });
const atLimit = (over: object = {}) => ({ since: "2026-12-27T09:00:00Z", reset: null, waiting: ["bfc-1aaa/T-1"], auto_resume: false, next: null, ...over });
const queued = (over: object, extra: object = {}) => ({ "crew_status_--json.json": JSON.stringify({ crewmates: [], finished: [], questions: [], queued: { crewmates: [crewmate({ state: "queued", ...over })], questions: [] }, limit: null, ...extra }) });

it("sends what is Queued and the limit, and wakes nobody for the limit or a spending cap", async () => {
  const { repo, sent } = await opened([], {});
  write(repo, queued({ wait: { ...wait("limit"), reset: "2026-12-27T14:00:00Z" } }, { limit: atLimit({ reset: "2026-12-27T14:00:00Z" }) }));
  await waitFor(() => sent.crew.at(-1)?.limit);
  expect(sent.crew.at(-1)).toMatchObject({ crewmates: [], queued: { crewmates: [{ id: "bfc-1aaa/T-1", state: "queued", wait: { reason: "limit", reset: "2026-12-27T14:00:00Z" } }] }, limit: { waiting: ["bfc-1aaa/T-1"], auto_resume: false } });
  write(repo, answer([reported(1, "stopped", "spend"), reported(2, "paused", "spend")]));
  await looks(repo, 3);
  expect(woken(repo)).toBe(1);
});

const review = { "crew_status_--json.json": JSON.stringify({ crewmates: [reported(1, "completed", "done")], finished: [], limit: atLimit({ waiting: ["bfc-1aaa/change-review"] }) }) };

it.each([
  ["often", "one waits for room", queued({ wait: wait("room") })],
  ["often", "auto resume is on", queued({ wait: wait("limit") }, { limit: atLimit({ auto_resume: true }) })],
  ["seldom", "all waits for a resume", queued({ wait: wait("limit") }, { limit: atLimit() })],
  ["seldom", "a step waits for a resume", review],
])("looks %s without the focus while %s", async (how, _, files) => {
  const { repo, service } = await opened([], { away: 50, idle: 3_600_000 });
  write(repo, files);
  await looks(repo, 2);
  await service.SetFocused(false);
  if (how === "often") return looks(repo, 3);
  await new Promise((r) => setTimeout(r, 150)); // one look may run
  const before = asked(repo);
  await new Promise((r) => setTimeout(r, 600));
  expect(asked(repo)).toBe(before);
});

it("resumes, and turns auto resume on and off, and hears at once what goes on", async () => {
  const repo = repoWith(status());
  const runs: string[] = [];
  const bfc = fakeBfc();
  const { service, sent } = newService({ bfc });
  await service.OpenRepository(repo);
  await sent.syncs(1);
  bfc.run = async (_dir, args) => {
    runs.push(args.join(" "));
    return args[1] === "status" ? JSON.stringify({ crewmates: [], limit: atLimit({ since: `${runs.length}` }) }) : "{}";
  };
  for (const call of [() => service.ResumeCrew(repo), () => service.SetAutoResume(repo, true), () => service.SetAutoResume(repo, false)]) {
    const before = sent.crew.length;
    await call();
    expect(sent.crew.length).toBe(before + 1);
  }
  expect(runs).toEqual(["crew resume --json", "crew status --json", "config set crewmate.auto_resume on", "crew status --json", "config set crewmate.auto_resume off", "crew status --json"]);
});
