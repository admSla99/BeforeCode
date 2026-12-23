import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, within } from "../../../../test/render";
import { TasksPane } from "./TasksPane";
import { duration, groupOf, taskWords } from "@/lib/work";
import type { Person, Work, WorkPlan, WorkStep, WorkTask } from "@shared/types";

// #294, plan bfc-2rt2: the Tasks pane.
const ada: Person = { name: "Ada", email: "ada@example.com" };
const ben: Person = { name: "Ben", email: "ben@example.com" };
const now = new Date("2026-12-22T12:00:00Z");

const task = (id: string, state: string, over: Partial<WorkTask> = {}): WorkTask => ({ id, text: `Do ${id}.\nMore.`, state, holder: null, agent: "", since: null, waits_for: [], ...over });
const plan = (short_id: string, state: string, phase: string, waits_on: Person[] = [], over: Partial<WorkPlan> = {}): WorkPlan => ({
  short_id, title: `Title ${short_id}`, state,
  phase: phase ? { name: phase, message: `Message ${phase}.`, waits_on, command: "" } : null, tasks: [], steps: [], ...over,
});
const work = (...plans: WorkPlan[]): Work => ({ repository: "repo", seq: 1, viewer: ada, plans });

afterEach(cleanup);
function show(w: Work | null, over: Record<string, unknown> = {}) {
  const on = { onOpen: vi.fn(), onShow: vi.fn(), onHide: vi.fn(), onCopy: vi.fn(async () => {}) };
  render(TasksPane, { work: w, now, open: true, ...on, ...over });
  return on;
}
const sections = () => screen.getAllByRole("region").map((s) => s.getAttribute("aria-label"));

describe("groupOf", () => {
  // AC-8, AC-13: the group of every phase, by whom the plan waits for.
  const cases: [string, WorkPlan, string][] = [
    ...["asking", "findings", "merged", "review-blocked", "merge", "stopped", "no-pull-request"].flatMap((name): [string, WorkPlan, string][] => [
      [`${name}, mine`, plan("a", "in-progress", name, [ada]), "you"],
      [`${name}, Ben's`, plan("a", "in-progress", name, [ben]), "others"],
    ]),
    ["working", plan("a", "in-progress", "working"), "working"],
    ["reviewing", plan("a", "in-progress", "reviewing"), "working"],
    ["queued, approved", plan("a", "approved", "queued"), "queued"],
    ["ready, nobody started it", plan("a", "approved", "ready", [ada]), "backlog"],
    ["ready, stalled, mine", plan("a", "in-progress", "ready", [ada]), "you"],
    ["ready, stalled, Ben's", plan("a", "in-progress", "ready", [ben]), "others"],
    ["stopped before its first Task", plan("a", "approved", "stopped", [ada]), "you"],
    ["draft", plan("a", "draft", ""), "backlog"],
    ["in review", plan("a", "in-review", ""), "backlog"],
    ["done", plan("a", "done", ""), "done"],
    ["the email in another case", plan("a", "in-progress", "merge", [{ name: "", email: "ADA@example.com" }]), "you"],
  ];
  it.each(cases)("%s", (_, p, want) => expect(groupOf(p, ada)).toBe(want));
});

describe("TasksPane", () => {
  // AC-8: the groups in their order; an empty one is left out.
  it("shows the groups that have plans, in their order", () => {
    show(work(plan("bfc-1", "done", ""), plan("bfc-2", "draft", ""), plan("bfc-3", "in-progress", "merge", [ben]), plan("bfc-4", "approved", "queued"), plan("bfc-5", "in-progress", "working"), plan("bfc-6", "in-progress", "merge", [ada])));
    expect(sections()).toEqual(["Waits for you", "Working", "Queued", "Waits for others", "Backlog", "Done · 7 days"]);
    cleanup();
    show(work(plan("bfc-5", "in-progress", "working")));
    expect(sections()).toEqual(["Working"]);
  });

  it("names whom a plan of someone else waits for", () => {
    show(work(plan("bfc-3", "in-progress", "merge", [ben])));
    expect(screen.getByText("Waits for Ben")).toBeTruthy();
    expect(screen.getByText("Message merge.")).toBeTruthy();
  });

  // AC-13: Backlog is folded at the start, shows its count, and says the
  // state of each plan in words.
  it("folds Backlog and Done with their counts", async () => {
    show(work(plan("bfc-2", "draft", ""), plan("bfc-7", "in-review", ""), plan("bfc-8", "approved", "ready", [ada]), plan("bfc-1", "done", "")));
    expect(screen.queryByText(/Title bfc-2/)).toBeNull();
    const backlog = screen.getByRole("button", { name: "Backlog (3)" });
    expect(backlog.getAttribute("aria-expanded")).toBe("false");
    expect(screen.getByRole("button", { name: "Done · 7 days (1)" }).getAttribute("aria-expanded")).toBe("false");
    await fireEvent.click(backlog);
    for (const words of ["Draft", "In review", "Approved, not started"]) expect(screen.getByText(words)).toBeTruthy();
    await fireEvent.click(backlog);
    expect(screen.queryByText(/Title bfc-2/)).toBeNull();
  });

  // AC-2, AC-14: in Working the Tasks and the steps under them are unfolded,
  // told by text; the steps do not count.
  it("shows the Tasks and steps of a plan in Working", async () => {
    const steps: WorkStep[] = [{ step: "change-review", state: "working", round: 2, verdict: "", number: 0 }, { step: "pull-request", state: "open", round: 0, verdict: "", number: 293 }];
    show(work(plan("bfc-5", "in-progress", "working", [], { steps, tasks: [
      task("T-1", "completed", { holder: ben, agent: "claude-code", since: "2026-12-22T09:00:00Z" }),
      task("T-2", "claimed", { holder: ada, since: "2026-12-22T11:48:00Z" }),
      task("T-3", "open", { waits_for: ["T-2"] }),
    ] })));
    const count = screen.getByRole("button", { name: "1/3 Tasks completed" });
    const rows = () => within(screen.getByRole("list", { name: "Tasks of bfc-5" })).getAllByRole("listitem").map((r) => r.textContent!.replace(/\s+/g, " ").trim());
    expect(rows()).toEqual([
      "T-1 Do T-1.Completed · Ben (claude-code) · 3 h",
      "T-2 Do T-2.Working · you · 12 min",
      "T-3 Do T-3.Open · Waits for T-2",
      "Change review · round 2Working",
      "Pull request #293Open",
    ]);
    await fireEvent.click(count);
    expect(screen.queryByRole("list")).toBeNull();
    expect(count.getAttribute("aria-expanded")).toBe("false");
  });

  // AC-14, AC-15: how a step that ended reads, and none when none ran.
  it.each([
    ["passed", "pass", "Passed"], ["blocked", "blocking", "Blocked"], ["blocked", "failed", "Failed"],
  ])("says a Change review %s with the verdict %s is %s", async (state, verdict, want) => {
    const steps: WorkStep[] = [{ step: "change-review", state, round: 1, verdict, number: 0 }];
    show(work(plan("bfc-5", "in-progress", "reviewing", [], { steps, tasks: [task("T-1", "completed")] })));
    expect(within(screen.getByRole("list")).getByText(want)).toBeTruthy();
  });

  it("folds the Tasks elsewhere, without a review row when none ran", async () => {
    show(work(plan("bfc-6", "in-progress", "merge", [ada], { tasks: [task("T-1", "completed")] })));
    expect(screen.queryByRole("list")).toBeNull();
    await fireEvent.click(screen.getByRole("button", { name: "1/1 Tasks completed" }));
    expect(screen.getAllByRole("listitem")).toHaveLength(1);
    expect(screen.queryByText(/Change review/)).toBeNull();
  });

  // AC-8, AC-12: opening, copying and folding are all the pane offers.
  it("opens a plan, copies its command and offers nothing that writes", async () => {
    const p = plan("bfc-6", "in-progress", "merged", [ada], { tasks: [task("T-1", "completed")] });
    p.phase!.command = "bfc done bfc-6";
    const on = show(work(p));
    await fireEvent.click(screen.getByRole("button", { name: "Copy bfc done bfc-6" }));
    expect(on.onCopy).toHaveBeenCalledWith("bfc done bfc-6");
    expect(await screen.findByText("Copied")).toBeTruthy();
    expect(on.onOpen).not.toHaveBeenCalled();
    await fireEvent.click(screen.getByRole("button", { name: /Title bfc-6/ }));
    expect(on.onOpen).toHaveBeenCalledWith("bfc-6");
    const buttons = screen.getAllByRole("button").map((b) => b.getAttribute("aria-label") ?? b.textContent!.trim());
    expect(buttons).toEqual(["Hide", "bfc-6 Title bfc-6", "1/1 Tasks completed", "Copy bfc done bfc-6"]);
  });

  // AC-9: the rail has the number of plans that wait for the viewer and of
  // those worked on.
  it("shows the two numbers on the rail", async () => {
    const on = show(work(plan("bfc-6", "in-progress", "merge", [ada]), plan("bfc-3", "in-progress", "merge", [ben]), plan("bfc-5", "in-progress", "working"), plan("bfc-9", "in-progress", "reviewing"), plan("bfc-4", "approved", "queued")), { open: false });
    expect(screen.queryByRole("complementary")).toBeNull();
    await fireEvent.click(screen.getByRole("button", { name: "Show the Tasks pane: 1 waiting for you, 2 working" }));
    expect(on.onShow).toHaveBeenCalled();
  });

  it("says when there is nothing, and shows a failure beside what it had", () => {
    show(work());
    expect(screen.getByText("No plans to work on.")).toBeTruthy();
    cleanup();
    show(work(plan("bfc-5", "in-progress", "working")), { error: "git failed" });
    expect(screen.getByRole("alert").textContent).toBe("git failed");
    expect(screen.getByText(/Title bfc-5/)).toBeTruthy();
  });
});

describe("the words", () => {
  it("tells a duration in one unit", () => {
    const ago = (min: number) => duration(new Date(now.getTime() - min * 60000).toISOString(), now);
    expect([ago(-5), ago(0), ago(59), ago(60), ago(47 * 60), ago(48 * 60)]).toEqual(["under 1 min", "under 1 min", "59 min", "1 h", "47 h", "2 days"]);
  });
  it("says a Paused Task with its last holder", () => {
    expect(taskWords(task("T-1", "paused", { holder: ben, since: "2026-12-22T11:00:00Z" }), ada, now)).toBe("Paused · Ben · 1 h");
  });
});
