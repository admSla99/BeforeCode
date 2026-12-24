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
