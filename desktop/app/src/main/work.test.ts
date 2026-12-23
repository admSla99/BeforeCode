import { renameSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { lines, newService, remove, tempDir, waitFor, write } from "../../test/fake";

// The cases of work_test.go (#294).
const oneTask = `{"viewer":{"name":"Ada","email":"ada@example.com"},"plans":[{"id":"01","short_id":"bfc-1aaa","title":"Pay","state":"in-progress",
"author":{"name":"Ada","email":"ada@example.com"},"last_activity":"2026-12-22T10:00:00Z",
"phase":{"name":"stopped","message":"T-1 failed.","waits_on":[{"name":"Ada","email":"ada@example.com"}],"command":"bfc run bfc-1aaa --background"},
"tasks":[{"id":"T-1","text":"Add the client.","state":"paused","holder":{"name":"Ben","email":"ben@example.com"},"agent":"claude-code","since":"2026-12-22T09:00:00Z","waits_for":[]},
{"id":"T-2","text":"Wire it.","state":"open","since":null,"waits_for":["T-1"]}],
"steps":[{"step":"change-review","state":"blocked","round":4,"verdict":"blocking"},{"step":"pull-request","state":"open","number":7}]},
{"id":"02","short_id":"bfc-2bbb","title":"Idea","state":"draft","author":{"name":"Ada","email":"ada@example.com"},"last_activity":"","phase":null,"tasks":[],"steps":[]}]}`;
const inPhase = (name: string) => oneTask.replaceAll('"stopped"', `"${name}"`);

const locals = (repo: string) => lines(repo, "calls.log").filter((l) => l === "work|--json|--local").length;
const fulls = (repo: string) => lines(repo, "calls.log").filter((l) => l === "work|--json").length;

/** reads waits for n more reads of the clone. */
async function reads(repo: string, n: number): Promise<void> {
  const from = locals(repo);
  await waitFor(() => locals(repo) >= from + n, 20_000);
}

/** replace changes a file that the fake bfc may read at any moment, so that no call sees half of it. */
async function replace(repo: string, name: string, data: string): Promise<void> {
  write(repo, { [`${name}.new`]: data });
  await waitFor(() => {
    try {
      renameSync(join(repo, `${name}.new`), join(repo, name));
      return true;
    } catch {
      return false; // Windows refuses it while the file is read
    }
  });
}

function repoWith(work: string): string {
  const repo = tempDir();
  write(repo, { "work.json": work, "sync.json": "pull     up to date with origin\n" });
  return repo;
}

const watching = (options: Parameters<typeof newService>[0] = {}) => newService({ ...options, timing: { work: 50, ...options.timing } });

it("decodes bfc work and numbers each answer", async () => {
  const repo = repoWith(oneTask);
  const { service } = newService();
  const work = await service.Work(repo);
  expect(work).toMatchObject({
    repository: repo,
    viewer: { name: "Ada" },
    plans: [
      {
        short_id: "bfc-1aaa",
        phase: { name: "stopped", command: "bfc run bfc-1aaa --background", waits_on: [{ email: "ada@example.com" }] },
        tasks: [
          { holder: { name: "Ben" }, since: "2026-12-22T09:00:00Z" },
          { holder: null, since: null, waits_for: ["T-1"] },
        ],
        steps: [
          { step: "change-review", state: "blocked", round: 4, verdict: "blocking", number: 0 },
          { step: "pull-request", number: 7 },
        ],
      },
      { state: "draft", phase: null },
    ],
  });
  expect((await service.Work(repo)).seq).toBeGreaterThan(work.seq);
  await expect(service.Work(tempDir())).rejects.toThrow('unknown command "work');
});

describe("the loop", () => {
  it("reads only the clone while nothing changes, and reports a change once", async () => {
    const repo = repoWith(oneTask);
    const { service, sent } = watching();
    const first = await service.Work(repo);
    await service.OpenRepository(repo);
    await reads(repo, 4);
    expect([fulls(repo), sent.work.length]).toEqual([1, 0]);

    await replace(repo, "work.json", inPhase("working"));
    await waitFor(() => sent.work.length);
    expect(sent.work[0]).toMatchObject({ repository: repo, plans: [{ phase: { name: "working" } }, {}] });
    expect(sent.work[0].seq).toBeGreaterThan(first.seq);
    await reads(repo, 4);
    expect([fulls(repo), sent.work.length]).toEqual([2, 1]);
  });

  it("rests without the focus and after another repository opened", async () => {
    const [repo, other] = [repoWith(oneTask), repoWith(oneTask)];
    const { service } = watching();
    await service.SetFocused(false);
    await service.OpenRepository(repo);
    await new Promise((r) => setTimeout(r, 400));
    expect([locals(repo), fulls(repo)]).toEqual([0, 0]);
    await service.SetFocused(true);
    await reads(repo, 2);

    await service.OpenRepository(other);
    await reads(other, 1); // the read of the first repository has ended
    const before = locals(repo);
    await reads(other, 4);
    expect(locals(repo)).toBe(before);
  });

  it("asks GitHub for a merge at most once per interval", async () => {
    const repo = repoWith(inPhase("merge"));
    let now = Date.now();
    const { service, sent } = watching({ now: () => now });
    await service.Work(repo);
    await service.OpenRepository(repo);
    now += 59_000;
    await reads(repo, 4);
    expect(fulls(repo)).toBe(1);

    // The merge changes only what GitHub says.
    await replace(repo, "work_--json.json", inPhase("merged"));
    now += 1_000;
    await waitFor(() => sent.work.length);
    expect(sent.work[0].plans[0].phase?.name).toBe("merged");
    now += 3_600_000;
    await reads(repo, 4);
    expect(fulls(repo)).toBe(2);
  });

  it("reports no failure and tries again", async () => {
    const repo = repoWith(oneTask);
    write(repo, { "work_--json.err": "Error: boom\n" });
    const { service, sent } = watching();
    await expect(service.Work(repo)).rejects.toThrow("boom");
    await service.OpenRepository(repo);
    await reads(repo, 2);
    expect(sent.work).toEqual([]);
    remove(repo, "work_--json.err");
    await waitFor(() => sent.work.length);
    expect(sent.work[0].plans).toHaveLength(2);
  });
});
