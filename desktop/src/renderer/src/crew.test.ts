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

// AC-11
it("shows the plans and no panel with a bfc that does not know crew", async () => {
  await showApp();
  await settle();
  expect(panel()).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.getByRole("button", { name: /^Exports/ })).toBeTruthy();
});
