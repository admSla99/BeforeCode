import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada, bfc, calls, emit, resetWindow, settle, showApp } from "../../../test/window";
import { act, fireEvent, screen, within } from "../../../test/render";

// Plan bfc-hpc6 (#322): the crewmates above the text box, and a session in a
// sheet.
const motion = (reduced: boolean) => vi.stubGlobal("matchMedia", () => ({ matches: reduced, addEventListener: () => {}, removeEventListener: () => {} }));
beforeEach(() => {
  resetWindow();
  motion(true); // jsdom runs no animation, so none would end
  const task = (id: string, text: string, state: string, waits_for: string[] = []) => ({ id, text, state, waits_for });
  bfc.work = {
    viewer: ada,
    plans: [
      {
        short_id: "bfc-aaaa",
        title: "Exports",
        state: "in-progress",
        phase: { name: "working", message: "T-2 is worked on." },
        tasks: [
          task("T-1", "Add the client.\nafter: none", "completed"),
          task("T-2", "Wire the flag.\nafter: T-1", "claimed"),
          task("T-3", "Write the guide.\nafter: T-1", "claimed"),
          task("T-4", "Remove the old one.\nafter: T-2, T-3", "open", ["T-2", "T-3"]),
        ],
      },
      { short_id: "bfc-bbbb", title: "Imports", state: "in-review" },
    ],
  };
  calls.CrewLog.mockImplementation((_dir: string, _id: string, after: number) => ({ id: "", ...log(after) }));
  entries = [said("Reading the plan."), ran("Bash", { command: "git log --oneline", description: "See\nthe history" })];
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const said = (text: string) => ({ at: null, kind: "text", text, tool: "", tool_id: "", input: {} });
const ran = (tool: string, input: object) => ({ at: null, kind: "tool_use", text: "", tool, tool_id: "", input });
/** entries is the session that bfc crew log prints, an offset for each. */
let entries: object[] = [];
const log = (after: number) => ({ entries: entries.slice(Math.max(after, 0)), next: entries.length });

const minutesAgo = (n: number) => new Date(Date.now() - n * 60_000).toISOString();
const crewmate = (n: number, over: object = {}) => ({
  id: `bfc-aaaa/T-${n}`,
  short_id: "bfc-aaaa",
  title: "Exports",
  task: `T-${n}`,
  text: ["", "Add the client.\nafter: none", "Wire the flag.\nafter: T-1", "Write the guide.\nafter: T-1"][n],
  state: "working",
  model: "opus",
  start: minutesAgo(4.5),
  end: null,
  last_activity: minutesAgo(1),
  quiet: false,
  last_report: null,
  last_entry: null,
  ...over,
});
const done = crewmate(1, { state: "completed", start: minutesAgo(30), end: minutesAgo(10), last_report: "Added the client." });
const crew = (...crewmates: object[]) => emit("crew", { repository: "C:/work/shop", crewmates });

const panel = () => screen.queryByRole("region", { name: "Crewmates" });
const nodes = () => within(within(panel()!).getByRole("list", { name: "Tasks of Exports" })).getAllByRole("listitem").map((li) => li.textContent!.replace(/\s+/g, " ").trim());
const fold = () => within(panel()!).getByRole("button", { expanded: true }) as HTMLElement;
const node = (name: RegExp) => within(panel()!).getByRole("button", { name }) as HTMLButtonElement;
const sheet = () => screen.queryByRole("dialog");
const session = () => within(sheet()!).getByRole("region", { name: "Session" });
const click = (element: Element) => fireEvent.click(element);

describe("the panel", () => {
  // AC-6
  it("shows each Task once in the order of the line, and goes when nobody works", async () => {
    await showApp();
    expect(panel()).toBeNull();
    await crew(done, crewmate(2, { last_entry: ran("Edit", { file_path: "cmd/run.go" }) }), crewmate(3));
    expect(fold().textContent).toContain("2 crewmates at work");
    expect(nodes()).toEqual(["T-1: Add the client. Done", "T-2: Wire the flag. Working: Edits run.go", "T-3: Write the guide. Working", "T-4: Remove the old one. Waits for T-2, T-3"]);
    expect(screen.queryByText("Reading the plan.")).toBeNull();
    expect(calls.CrewLog).not.toHaveBeenCalled();
    await crew(done, crewmate(2, { state: "completed" }));
    expect(panel()).toBeNull();
  });

  it("says since when a crewmate is quiet", async () => {
    await showApp();
    await crew(crewmate(2, { quiet: true, last_activity: minutesAgo(25), last_entry: said("Waiting.") }));
    expect(node(/Wire the flag/).textContent).toMatch(/Quiet since .*\d/);
  });

  it("folds to one line, and is folded while a plan is open", async () => {
    await showApp();
    await crew(done, crewmate(2));
    await click(fold());
    expect(within(panel()!).queryByRole("list")).toBeNull();
    expect(panel()!.textContent).toContain("1 crewmate at work");
    expect(panel()!.textContent).toContain("Wire the flag.");
    await click(within(panel()!).getByRole("button"));
    expect(nodes()).toHaveLength(4);
    await click(screen.getByRole("button", { name: "Imports" }));
    await screen.findByRole("heading", { name: "Imports" });
    expect(within(panel()!).queryByRole("list")).toBeNull();
    await click(within(panel()!).getByRole("button"));
    expect(nodes()).toHaveLength(4);
  });

  it("shows two plans, and nothing of another repository", async () => {
    await showApp();
    await emit("crew", { repository: "elsewhere", crewmates: [crewmate(2)] });
    expect(panel()).toBeNull();
    await crew(crewmate(2), { ...crewmate(1), id: "bfc-cccc/T-1", short_id: "bfc-cccc", title: "Refunds" });
    expect(within(panel()!).getAllByRole("list").map((l) => l.getAttribute("aria-label"))).toEqual(["Tasks of Exports", "Tasks of Refunds"]);
  });

  // AC-13: a mark goes back along the line when one ends.
  it("sends a mark back when a crewmate ends, also the last one", async () => {
    motion(false);
    await showApp();
    await crew(crewmate(2), crewmate(3));
    const marks = () => panel()!.querySelectorAll("[data-mark=back]");
    // React listens to the name that the browser has; jsdom has the older one.
    const arrive = () => act(async () => void ["animationend", "webkitAnimationEnd"].map((name) => marks()[0]?.dispatchEvent(new Event(name, { bubbles: true }))));
    expect(panel()!.querySelectorAll("[data-line=grows]")).toHaveLength(2);
    expect(marks()).toHaveLength(0);
    await crew(crewmate(2, { state: "completed" }), crewmate(3));
    expect(marks()).toHaveLength(1);
    await arrive();
    expect(marks()).toHaveLength(0);
    await crew(crewmate(2, { state: "completed" }), crewmate(3, { state: "paused" }));
    expect(marks()).toHaveLength(1);
    await arrive();
    expect(panel()).toBeNull();
  });

  it("only changes the state with reduced motion", async () => {
    await showApp();
    await crew(crewmate(2), crewmate(3));
    await crew(crewmate(2, { state: "completed" }), crewmate(3));
    expect(panel()!.querySelectorAll("[data-mark=back]")).toHaveLength(0);
    expect(node(/Wire the flag/).textContent).toContain("Done");
  });
});

describe("the session", () => {
  // AC-7
  it("opens with its Task, state, model and time; Escape closes it and gives the focus back", async () => {
    await showApp();
    await crew(done, crewmate(2));
    node(/Wire the flag/).focus();
    await click(node(/Wire the flag/));
    await settle();
    expect(sheet()!.getAttribute("aria-label")).toBe("Crewmate on T-2");
    expect(within(sheet()!).getByRole("heading").textContent).toBe("Wire the flag.");
    expect(sheet()!.textContent).toContain("Crewmate on T-2 with opus. At work for 4 min.");
    expect(within(sheet()!).getByRole("button", { name: "Close" })).toBe(document.activeElement);
    expect(calls.CrewLog).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "bfc-aaaa/T-2", -1);
    await fireEvent.keyDown(document.activeElement!, { key: "Escape" });
    expect(sheet()).toBeNull();
    expect(document.activeElement).toBe(node(/Wire the flag/));
    await click(node(/Wire the flag/));
    await settle();
    await click(within(sheet()!).getByRole("button", { name: "Close" }));
    expect(sheet()).toBeNull();
  });

  it("gives the focus to the text box when the crewmate is gone from the panel", async () => {
    await showApp();
    await crew(crewmate(2));
    await click(node(/Wire the flag/));
    await crew();
    expect(panel()).toBeNull();
    await fireEvent.keyDown(document.activeElement!, { key: "Escape" });
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Message to the First mate" }));
  });

  // AC-7, AC-10
  it("grows without a click every 2 seconds, each entry once, and asks nothing once closed", async () => {
    await showApp();
    await crew(crewmate(2));
    vi.useFakeTimers();
    const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
    node(/Wire the flag/).click();
    await pass(0);
    expect(session().textContent).toContain("Reading the plan.");
    entries.push(said("It works."));
    await pass(2000);
    expect(calls.CrewLog).toHaveBeenLastCalledWith("C:/work/shop", "bfc-aaaa/T-2", 2);
    await pass(2000);
    expect(within(session()).getAllByText("It works.")).toHaveLength(1);
    expect(within(session()).getAllByText("Reading the plan.")).toHaveLength(1);
    within(sheet()!).getByRole("button", { name: "Close" }).click();
    await pass(0);
    const asked = calls.CrewLog.mock.calls.length;
    await pass(10_000);
    expect(calls.CrewLog.mock.calls.length).toBe(asked);
  });

  // AC-8
  it("says a tool call in one line and shows its whole input on a click", async () => {
    await showApp();
    await crew(crewmate(2));
    await click(node(/Wire the flag/));
    await settle();
    const call = session().querySelector("details")!;
    expect(call.open).toBe(false);
    expect(call.querySelector("summary")!.textContent).toBe("Runs git log --oneline");
    expect(call.textContent).toContain("command");
    expect(call.querySelector("pre")!.textContent).toBe("git log --oneline");
    expect(call.textContent).toContain("See\nthe history");
  });

  it("stays at the end, and where the developer scrolled to", async () => {
    await showApp();
    await crew(crewmate(2));
    vi.useFakeTimers();
    const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
    node(/Wire the flag/).click();
    await pass(0);
    const box = session();
    let height = 1000;
    Object.defineProperties(box, { scrollHeight: { get: () => height }, clientHeight: { get: () => 300 } });
    const grow = async (text: string) => {
      entries.push(said(text));
      height += 200;
      await pass(2000);
    };
    await grow("one");
    expect(box.scrollTop).toBe(1200);
    box.scrollTop = 100;
    await act(async () => void box.dispatchEvent(new Event("scroll", { bubbles: true })));
    await grow("two");
    expect(box.scrollTop).toBe(100);
    box.scrollTop = 1100;
    await act(async () => void box.dispatchEvent(new Event("scroll", { bubbles: true })));
    await grow("three");
    expect(box.scrollTop).toBe(1600);
  });

  // AC-9
  it("of a completed Task opens the same way, says that it ended and what it reported", async () => {
    await showApp();
    await crew(done, crewmate(2));
    await click(node(/Add the client/));
    await settle();
    expect(sheet()!.textContent).toMatch(/Done\. Its session ended .* after 20 min\./);
    expect(sheet()!.textContent).toContain("Added the client.");
    expect(session().textContent).toContain("Reading the plan.");
    expect(node(/Remove the old one/).disabled).toBe(true);
  });

  it("says when the log is gone, and keeps trying after another failure", async () => {
    calls.CrewLog.mockRejectedValue(new Error("this clone has no session log of bfc-aaaa/T-2: the log is gone, or no crewmate worked on it here; `bfc crew status` lists the crewmates"));
    await showApp();
    await crew(crewmate(2));
    vi.useFakeTimers();
    const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
    node(/Wire the flag/).click();
    await pass(0);
    expect(within(sheet()!).getByRole("alert").textContent).toBe("The log of this session is gone.");
    calls.CrewLog.mockRejectedValue(new Error("the index is locked"));
    await pass(2000);
    expect(within(sheet()!).getByRole("alert").textContent).toBe("the index is locked");
    calls.CrewLog.mockImplementation((_dir: string, _id: string, after: number) => ({ id: "", ...log(after) }));
    await pass(2000);
    expect(within(sheet()!).queryByRole("alert")).toBeNull();
    expect(session().textContent).toContain("Reading the plan.");
  });

  it("begins anew when the log was replaced, and shows text as text", async () => {
    entries = [said("a"), said("b"), said("<img src=x onerror=alert(1)>")];
    await showApp();
    await crew(crewmate(2));
    vi.useFakeTimers();
    const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
    node(/Wire the flag/).click();
    await pass(0);
    expect(session().querySelector("img")).toBeNull();
    expect(session().textContent).toContain("<img src=x");
    entries = [said("new")];
    calls.CrewLog.mockImplementation(() => ({ id: "", entries, next: 1 }));
    await pass(2000);
    expect(within(session()).getByText("new")).toBeTruthy();
    expect(within(session()).queryByText("a")).toBeNull();
  });
});

// Plan bfc-nkp3 (#324): words to a crewmate, and Stop.
describe("steering", () => {
  const steered = (n: number, over: object = {}) => crewmate(n, { stopped_by: null, ...over });
  const box = () => within(sheet()!).getByRole("textbox", { name: "Message to this crewmate" }) as HTMLTextAreaElement;
  /** passing lets an event end, which waits for a timer, while the timers are fake. */
  async function passing(event: Promise<void>) {
    await vi.advanceTimersByTimeAsync(1);
    await event;
  }
  const type = (text: string) => passing(fireEvent.input(box(), { target: { value: text } }));
  const enter = (over: object = {}) => passing(fireEvent.keyDown(box(), { key: "Enter", ...over }));
  const heard = (id: string, text: string, from = "developer") => ({ ...said(text), kind: "words", id, from });
  const waiting = () => [...session().querySelectorAll("div")].map((el) => el.textContent!).filter((t) => t.includes("not read yet"));
  const pass = (ms: number) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));
  let unread: object[] = [];
  /** answer ends the call of bfc crew steer that runs. */
  let answer: { resolve: (id: string) => void; reject: (e: Error) => void };

  async function openSheet(over: object = {}) {
    await showApp();
    await crew(steered(2, over));
    vi.useFakeTimers();
    node(/Wire the flag/).click();
    await pass(0);
  }
  beforeEach(() => {
    unread = [];
    calls.CrewLog.mockImplementation((_dir: string, _id: string, after: number) => ({ id: "", unread, ...log(after) }));
    calls.SteerCrewmate.mockImplementation(() => new Promise((resolve, reject) => (answer = { resolve: (id) => resolve({ words: id, state: "waiting" }), reject })));
  });

  // AC-11
  it("sends the words as typed, shows them at once and turns them into read words, once", async () => {
    await openSheet();
    const text = "Use  “tabs”.\n  $HOME & `x` ";
    await type(text);
    await enter({ shiftKey: true });
    expect(calls.SteerCrewmate).not.toHaveBeenCalled();
    await enter();
    expect(calls.SteerCrewmate).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "bfc-aaaa/T-2", text);
    expect(box().value).toBe("");
    expect(document.activeElement).toBe(box());
    expect(waiting()).toHaveLength(1);
    expect(waiting()[0]).toMatch(/^You, not read yetUse/);
    // The next look has them before bfc has answered the call.
    unread = [{ id: "01A", from: "developer", text }];
    await pass(2000);
    expect(waiting()).toHaveLength(1);
    await act(async () => answer.resolve("01A"));
    expect(waiting()).toHaveLength(1);
    unread = [];
    entries.push(heard("01A", text));
    await pass(2000);
    expect(waiting()).toHaveLength(0);
    expect(session().textContent!.split("“tabs”")).toHaveLength(2);
    // The same words once more are new words.
    await type(text);
    await enter();
    expect(waiting()).toHaveLength(1);
    await act(async () => answer.resolve("01B"));
    expect(waiting()).toHaveLength(1);
    expect(calls.SendToFirstmate).not.toHaveBeenCalled();
    expect((screen.getByRole("textbox", { name: "Message to the First mate" }) as HTMLTextAreaElement).value).toBe("");
  });

  it("says who spoke, also for words of the First mate", async () => {
    entries.push(heard("01A", "Use tabs.", "firstmate"));
    unread = [{ id: "01B", from: "firstmate", text: "No, spaces." }];
    await openSheet();
    expect(session().textContent).toContain("First mateUse tabs.");
    expect(waiting()).toEqual(["First mate, not read yetNo, spaces."]);
  });

  it("puts the words back when bfc refuses them, before what was typed since", async () => {
    await openSheet();
    await type("Use tabs.");
    await enter();
    await type("And");
    await act(async () => answer.reject(new Error("bfc-aaaa/T-2 has finished and its work is being merged")));
    expect(box().value).toBe("Use tabs.\nAnd");
    expect(waiting()).toHaveLength(0);
    expect(within(sheet()!).getByRole("alert").textContent).toContain("is being merged");
  });

  it("stops a working crewmate with the keyboard and keeps the focus in the sheet", async () => {
    let done = () => {};
    calls.StopCrewmate.mockImplementation(() => new Promise<void>((resolve) => (done = resolve)));
    await openSheet();
    const stop = within(sheet()!).getByRole("button", { name: "Stop" }) as HTMLButtonElement;
    stop.focus();
    stop.click();
    await pass(0);
    expect(calls.StopCrewmate).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "bfc-aaaa/T-2");
    expect(document.activeElement).toBe(box());
    expect((within(sheet()!).getByRole("button", { name: "Stopping…" }) as HTMLButtonElement).disabled).toBe(true);
    await act(async () => done());
    await crew(steered(2, { state: "stopped", stopped_by: "developer" }));
    expect(within(sheet()!).queryByRole("button", { name: /Stop/ })).toBeNull();
    expect(sheet()!.textContent).toContain("Stopped by you. Its work is kept, and it goes on when you say something to it.");
    expect(box().placeholder).toBe("Say what it should do now");
  });

  it("says why the stop failed", async () => {
    calls.StopCrewmate.mockRejectedValue(new Error("the stop came too late: bfc-aaaa/T-2 has finished"));
    await openSheet();
    within(sheet()!).getByRole("button", { name: "Stop" }).click();
    await pass(0);
    expect(within(sheet()!).getByRole("alert").textContent).toContain("too late");
  });

  it("has one sentence instead of the box for a crewmate that is done or blocked", async () => {
    await showApp();
    await crew(steered(2, { state: "completed" }), steered(3, { state: "blocked" }), steered(1));
    for (const [name, says] of [[/Wire the flag/, "edit the plan"], [/Write the guide/, "belongs in the plan"]] as const) {
      await click(node(name));
      await settle();
      expect(within(sheet()!).queryByRole("textbox")).toBeNull();
      expect(within(sheet()!).queryByRole("button", { name: "Stop" })).toBeNull();
      expect(sheet()!.textContent).toContain(says);
      await fireEvent.keyDown(document.activeElement!, { key: "Escape" });
    }
  });

  // AC-12
  it("keeps the panel while a crewmate is stopped, marked as waiting for the developer", async () => {
    motion(false);
    await showApp();
    await crew(steered(2), steered(3));
    await crew(steered(2, { state: "stopped", stopped_by: "firstmate" }), steered(3));
    expect(fold().textContent).toContain("1 crewmate at work, 1 stopped");
    expect(panel()!.querySelectorAll("[data-mark=back]")).toHaveLength(0);
    expect(node(/Wire the flag/).textContent).toContain("Stopped by the First mate");
    expect(node(/Wire the flag/).querySelector("svg")!.getAttribute("class")).toContain("text-warning");
    motion(true);
    await crew(steered(2, { state: "stopped", stopped_by: "firstmate" }), steered(3, { state: "completed" }));
    expect(fold().textContent).toContain("1 crewmate stopped");
    await crew(steered(2, { state: "completed" }));
    expect(panel()).toBeNull();
  });

  // Plan bfc-g5ya AC-13 (#325)
  it("says of a stuck crewmate that it waits for the First mate, and takes words for it", async () => {
    motion(false);
    await showApp();
    await crew(steered(2), steered(3));
    const stuck = steered(2, { state: "stuck", last_report: "Which client?", report: { id: "01", kind: "stuck" } });
    await crew(stuck, steered(3));
    expect(fold().textContent).toContain("1 crewmate at work, 1 stuck");
    expect(panel()!.querySelectorAll("[data-mark=back]")).toHaveLength(0);
    expect(node(/Wire the flag/).textContent).toContain("Waits for the First mate");
    expect(node(/Wire the flag/).querySelector("svg")!.getAttribute("class")).not.toContain("text-warning");
    motion(true);
    await crew(stuck, steered(3, { state: "completed" }));
    expect(fold().textContent).toContain("1 crewmate stuck");
    await click(node(/Wire the flag/));
    await settle();
    expect(sheet()!.textContent).toContain("Waits for the First mate.");
    expect(sheet()!.textContent).toContain("Last report: Which client?");
    expect(within(sheet()!).queryByRole("button", { name: "Stop" })).toBeNull();
    expect(box().placeholder).toBe("Say what it should do now");
    await fireEvent.input(box(), { target: { value: "The old one." } });
    await fireEvent.keyDown(box(), { key: "Enter" });
    expect(calls.SteerCrewmate).toHaveBeenLastCalledWith("C:/work/shop", "bfc-aaaa/T-2", "The old one.");
  });

  it("has neither the box nor Stop with a bfc that cannot steer", async () => {
    calls.CrewLog.mockImplementation((_dir: string, _id: string, after: number) => ({ id: "", ...log(after) }));
    await showApp();
    await crew(crewmate(2));
    await click(node(/Wire the flag/));
    await settle();
    expect(within(sheet()!).queryByRole("textbox")).toBeNull();
    expect(within(sheet()!).queryByRole("button", { name: "Stop" })).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

// AC-11
it("shows the plans and no panel with a bfc that does not know crew", async () => {
  await showApp();
  await settle();
  expect(panel()).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.getByRole("button", { name: /^Exports/ })).toBeTruthy();
});

// Plan bfc-1716 AC-14 (#326): the questions under the plans, and the cost limit.
describe("a question", () => {
  const cost = (spent: number) => ({ spent, limit: 5, allow: 5 });
  const question = (over: object = {}) => ({ id: "crew-ab12", goal: "Why does CI fail on main?", words: "Look at why CI fails.", state: "working", stopped_by: null, model: "opus", start: minutesAgo(4.5), last_activity: minutesAgo(1), quiet: false, last_report: null, report: null, cost: cost(0.41), last_entry: null, ...over });
  const answered = question({ state: "answered", last_report: "The cache is stale.", report: { id: "01", kind: "answer" } });
  const both = (crewmates: object[], ...questions: object[]) => emit("crew", { repository: "C:/work/shop", crewmates, questions });
  const lines = () => within(within(panel()!).getByRole("list", { name: "Questions" })).getAllByRole("listitem").map((li) => li.textContent!.replace(/\s+/g, " ").trim());
  const button = (name: string | RegExp) => within(sheet()!).queryByRole("button", { name }) as HTMLButtonElement | null;
  beforeEach(() => void calls.CrewReports.mockResolvedValue([]));
  const text = "The cache is stale.\n\n## Evidence\n\n- `ci.yml:12` <img src=x>\n- [the run](https://example.com/run)\n\n## Not checked\n\nnone";

  it("has one line under the plans, and keeps the panel while it is open", async () => {
    await showApp();
    await both([crewmate(2)], question({ last_entry: ran("Bash", { command: "gh run view 5" }) }));
    expect(fold().textContent).toContain("2 crewmates at work");
    expect(fold().textContent).toContain("Exports, 1 question");
    expect(nodes()).toHaveLength(4); // it is no Task on the line
    expect(lines()).toEqual(["Why does CI fail on main? Working: Runs gh run view 5"]);
    await both([], answered);
    expect(fold().textContent).toContain("1 crewmate answered");
    expect(within(panel()!).queryByRole("list", { name: /^Tasks/ })).toBeNull();
    expect(lines()).toEqual(["Why does CI fail on main? Answered"]);
    await click(fold());
    expect(panel()!.textContent).toContain("Why does CI fail on main?");
    await both([]);
    expect(panel()).toBeNull();
  });

  it("opens with its goal, words and newest report whole, and a link of it outside", async () => {
    calls.CrewReports.mockResolvedValue([{ id: "00", kind: "stuck", sure: "", text: "No access.", at: "" }, { id: "01", kind: "answer", sure: "medium", text, at: "" }]);
    await showApp();
    await both([], answered);
    await click(node(/Why does CI fail/));
    await settle();
    expect(sheet()!.getAttribute("aria-label")).toBe("Crewmate crew-ab12");
    expect(within(sheet()!).getByRole("heading", { level: 2, name: "Why does CI fail on main?" })).toBeTruthy();
    expect(sheet()!.textContent).toContain("Crewmate crew-ab12 with opus. Answered. Ask it further, or close it.");
    expect(sheet()!.textContent).toContain("Cost $0.41 of $5.00");
    expect(session().textContent).toMatch(/^You askedLook at why CI fails\..*Answer, how sure: medium.*The cache is stale\..*Not checked.*Reading the plan\./s);
    expect(session().textContent).not.toContain("No access.");
    expect(session().querySelector("img")).toBeNull();
    await click(within(session()).getByText("the run"));
    expect(calls.OpenURL).toHaveBeenCalledExactlyOnceWith("https://example.com/run");
    expect(calls.CrewReports).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "crew-ab12");
    // A new report comes without a click.
    calls.CrewReports.mockResolvedValue([{ id: "02", kind: "stuck", sure: "", text: "Which log?", at: "" }]);
    await both([], { ...answered, state: "stuck", report: { id: "02", kind: "stuck" } });
    await settle();
    expect(session().textContent).toContain("Why it is stuckWhich log?");
  });

  it("takes words, a stop and the closing with the keyboard alone", async () => {
    calls.SteerCrewmate.mockResolvedValue({ words: "01", state: "starting" });
    await showApp();
    await both([], question());
    node(/Why does CI fail/).focus();
    await click(document.activeElement!);
    await settle();
    expect(button("Close crewmate")).toBeNull(); // it works: only Stop
    button("Stop")!.focus();
    await click(document.activeElement!);
    expect(calls.StopCrewmate).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "crew-ab12");
    await both([], answered);
    const box = within(sheet()!).getByRole("textbox", { name: "Message to this crewmate" }) as HTMLTextAreaElement;
    expect(box.placeholder).toBe("Ask it further");
    await fireEvent.input(box, { target: { value: "And the lint?" } });
    await fireEvent.keyDown(box, { key: "Enter" });
    expect(calls.SteerCrewmate).toHaveBeenCalledExactlyOnceWith("C:/work/shop", "crew-ab12", "And the lint?");

    calls.CloseCrewmate.mockRejectedValueOnce(new Error("crew-ab12 is closed, but its worktree is still there"));
    button("Close crewmate")!.focus();
    await click(document.activeElement!);
    await settle();
    expect(within(sheet()!).getByRole("alert").textContent).toContain("still there");
    await click(button("Close crewmate")!);
    await settle();
    expect(calls.CloseCrewmate).toHaveBeenLastCalledWith("C:/work/shop", "crew-ab12");
    expect(sheet()).toBeNull();
    expect(document.activeElement).not.toBe(document.body);
  });

  it("at its cost limit says what it cost and allows the named amount, as a crewmate of a Task does", async () => {
    await showApp();
    const limited = { state: "stopped", stopped_by: "limit", cost: cost(5.02) };
    await both([crewmate(2, limited)], question(limited));
    expect(fold().textContent).toContain("2 crewmates stopped");
    for (const [name, id] of [[/Why does CI fail/, "crew-ab12"], [/Wire the flag/, "bfc-aaaa/T-2"]] as const) {
      expect(node(name).textContent).toContain("At its cost limit, $5.02 of $5.00");
      expect(node(name).querySelector("svg")!.getAttribute("class")).toContain("text-warning");
      await click(node(name));
      await settle();
      expect(sheet()!.textContent!.split("$5.02 of $5.00")).toHaveLength(2); // once
      expect(within(sheet()!).queryByRole("textbox")).toBeNull();
      button("Allow $5.00 more")!.focus();
      await click(document.activeElement!);
      expect(calls.AllowCrewmate).toHaveBeenLastCalledWith("C:/work/shop", id, 5);
      await fireEvent.keyDown(document.activeElement!, { key: "Escape" });
    }
    expect(calls.AllowCrewmate).toHaveBeenCalledTimes(2);
  });

  it("shows nothing of it with an older bfc", async () => {
    await showApp();
    await crew(crewmate(2));
    expect(within(panel()!).queryByRole("list", { name: "Questions" })).toBeNull();
    await click(node(/Wire the flag/));
    await settle();
    expect(sheet()!.textContent).not.toMatch(/Cost|Allow|Close crewmate/);
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

// Plan bfc-8dfc AC-15 (#323): what is Queued, and the limit of the subscription.
describe("queued crewmates", () => {
  const clock = (at: string) => new Date(at).toLocaleTimeString(undefined, { timeStyle: "short" });
  const soon = () => new Date(Date.now() + 60_000).toISOString();
  const queued = (n: number, reason: string, over: object = {}) => crewmate(n, { state: "queued", stopped_by: null, wait: { reason, since: minutesAgo(5) }, last_activity: null, ...over });
  const limit = (over: object = {}) => ({ since: minutesAgo(5), reset: null, waiting: ["bfc-aaaa/T-2", "bfc-aaaa/T-3"], auto_resume: false, next: null, ...over });
  const say = (over: object) => emit("crew", { repository: "C:/work/shop", crewmates: [], questions: [], ...over });
  const line = () => within(panel()!).queryByRole("group", { name: "Limit of the Claude subscription" });
  const decide = () => screen.getByRole("region", { name: "For you to decide", hidden: true });
  const cards = () => within(decide()).queryAllByRole("group", { name: "Limit of the Claude subscription" });
  const auto = () => within(line()!).getByRole("switch", { name: "Auto resume" }) as HTMLInputElement;

  it("shows one that waits for room, which needs nothing of the developer", async () => {
    await showApp();
    await say({ crewmates: [crewmate(2)], queued: { crewmates: [queued(3, "room", { start: null })], questions: [] }, limit: null });
    expect(fold().textContent).toContain("1 crewmate at work, 1 queued");
    expect(nodes()[2]).toBe("T-3: Write the guide. Queued for room");
    expect([line(), cards().length]).toEqual([null, 0]);
    calls.CrewLog.mockRejectedValue(new Error("this clone has no session log of bfc-aaaa/T-3"));
    await click(node(/Write the guide/));
    await settle();
    expect(sheet()!.textContent).toContain("Queued. It waits for room on this computer and starts by itself.");
    expect(session().textContent).toBe("Nothing said yet.");
    expect(within(sheet()!).queryByRole("alert")).toBeNull();
    expect(within(sheet()!).queryByRole("button", { name: "Stop" })).toBeNull();
  });

  it("is one card for all that wait at the limit, and one line with the crewmates also when they are folded", async () => {
    await showApp();
    const reset = soon();
    await say({ queued: { crewmates: [queued(2, "limit"), queued(3, "limit")], questions: [] }, limit: limit({ reset }) });
    expect(cards()).toHaveLength(1);
    expect(cards()[0].textContent).toContain(`resets at ${clock(reset)}`);
    expect(cards()[0].textContent).toContain("bfc-aaaa/T-2, bfc-aaaa/T-3 wait with all work kept.");
    expect(screen.getByRole("button", { name: /^First mate/ }).textContent).toContain("1");
    expect(line()!.textContent).toContain(`resets at ${clock(reset)}`);
    expect(line()!.textContent).toContain("2 wait until you resume.");
    await click(fold());
    expect(line()).not.toBeNull();
    // With auto resume nothing waits for the developer.
    await say({ queued: { crewmates: [queued(2, "limit")], questions: [] }, limit: limit({ auto_resume: true, next: reset }) });
    expect(cards()).toHaveLength(0);
    expect(auto().checked).toBe(true);
    expect(line()!.textContent).toContain(`Tries again at ${clock(reset)}.`);
    await say({ crewmates: [crewmate(2)], queued: { crewmates: [], questions: [] }, limit: null });
    expect(line()).toBeNull();
  });

  it("resumes from the line and from the card, and keeps the focus", async () => {
    calls.ResumeCrew.mockImplementation(() => say({ crewmates: [crewmate(2)], limit: null }));
    await showApp();
    for (const resume of [() => within(line()!).getByRole("button", { name: "Resume" }), () => within(cards()[0]).getByRole("button", { name: "Resume" })]) {
      await say({ queued: { crewmates: [queued(2, "limit")], questions: [] }, limit: limit() });
      resume().focus();
      await click(resume());
      await settle();
      expect([line(), cards().length]).toEqual([null, 0]);
      expect(document.activeElement).not.toBe(document.body);
    }
    expect(calls.ResumeCrew.mock.calls).toEqual([["C:/work/shop"], ["C:/work/shop"]]);
  });

  it("says why the resume failed", async () => {
    calls.ResumeCrew.mockRejectedValue(new Error("bfc-aaaa did not start and waits as before"));
    await showApp();
    await say({ queued: { crewmates: [queued(2, "limit")], questions: [] }, limit: limit() });
    await click(within(line()!).getByRole("button", { name: "Resume" }));
    expect(within(line()!).getByRole("alert").textContent).toContain("waits as before");
  });

  it("switches auto resume, and shows what bfc says when that failed", async () => {
    await showApp();
    await say({ limit: limit({ waiting: ["bfc-aaaa/change-review"] }) }); // a step, without a crewmate
    let end = (_?: Error) => {};
    calls.SetAutoResume.mockImplementation(() => new Promise<void>((resolve, reject) => (end = (e) => (e ? reject(e) : resolve()))));
    await click(auto());
    expect(calls.SetAutoResume).toHaveBeenLastCalledWith("C:/work/shop", true);
    expect(auto().checked).toBe(true); // at once
    await act(async () => end(new Error("the config is locked")));
    expect(auto().checked).toBe(false);
    expect(within(line()!).getByRole("alert").textContent).toContain("locked");
    await say({ limit: limit({ auto_resume: true }) });
    await click(auto());
    expect(calls.SetAutoResume).toHaveBeenLastCalledWith("C:/work/shop", false);
    await act(async () => end());
  });

  it("shows nothing of it with an older bfc", async () => {
    await showApp();
    await crew(crewmate(2));
    expect(fold().textContent).toContain("1 crewmate at work");
    expect([line(), cards().length]).toEqual([null, 0]);
    expect(screen.queryByText(/queued|limit/i)).toBeNull();
  });
});
