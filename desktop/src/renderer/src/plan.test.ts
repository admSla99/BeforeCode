import { beforeEach, describe, expect, it, vi } from "vitest";
import { ada, ben, bfc, calls, emit, resetWindow, settle, showApp } from "../../../test/window";
import { fireEvent, screen, within } from "../../../test/render";

// Plan bfc-5gmf AC-10: what goes on with a plan, on its page.
beforeEach(resetWindow);

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const phase = (message: string, over: object = {}) => ({ name: "merge", message, waits_on: [], command: "", ...over });
const tasks = [
  { id: "T-1", text: "Write the file.\nafter: none", state: "completed", holder: ben, agent: "claude-code", since: ago(185) },
  { id: "T-2", text: "Add the command.", state: "claimed", holder: ada, agent: "", since: ago(12) },
  { id: "T-3", text: "Add the button.", state: "open", waits_for: ["T-2"] },
];
const exports = (over: object) => ({ repository: "C:/work/shop", seq: 1e6, viewer: ada, plans: [{ short_id: "bfc-aaaa", title: "Exports", state: "in-progress", tasks: [], steps: [], ...over }] });
async function open(over: object) {
  bfc.work = { viewer: ada, plans: exports(over).plans };
  await showApp();
  await fireEvent.click(within(screen.getByRole("navigation", { name: "Plans" })).getByRole("button", { name: /^Exports/ }));
  await screen.findByRole("heading", { name: "Exports" });
}
const line = () => screen.queryByRole("group", { name: "Plan phase" });
const rows = () => within(screen.getByRole("list", { name: "Tasks" })).getAllByRole("listitem").map((li) => [...li.querySelectorAll(".block")].map((x) => x.textContent).join(" | "));

describe("the plan's page", () => {
  it("shows the phase and copies its command", async () => {
    await open({ phase: phase("T-2 failed.", { waits_on: [ada], command: "bfc run bfc-aaaa --background" }) });
    expect(line()!.textContent).toContain("Waits for you. T-2 failed.");
    expect(line()!.querySelector("p")!.className).toContain("text-warning");
    await fireEvent.click(screen.getByRole("button", { name: "Copy bfc run bfc-aaaa --background" }));
    expect(calls.CopyText).toHaveBeenCalledWith("bfc run bfc-aaaa --background");
    expect(screen.getByText("Copied")).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: "Copy bfc-aaaa" }));
    expect(calls.CopyText).toHaveBeenLastCalledWith("bfc-aaaa");
  });

  it("names another person it waits for, without the color and a command", async () => {
    await open({ phase: phase("Pull request #7 is open.", { waits_on: [ben] }) });
    expect(line()!.textContent).toBe("Waits for Ben. Pull request #7 is open.");
    expect(line()!.querySelector("p")!.className).not.toContain("text-warning");
  });

  it("shows each Task and step with its state, holder and since when", async () => {
    const steps = [{ step: "change-review", state: "blocked", round: 2, verdict: "blocking" }, { step: "pull-request", state: "open", number: 7 }];
    await open({ phase: phase("Goes on."), tasks, steps });
    expect(rows()).toEqual([
      "T-1: Write the file. | Completed · Ben (claude-code) · 3 h",
      "T-2: Add the command. | Working · you · 12 min",
      "T-3: Add the button. | Open · Waits for T-2",
      "Change review · round 2 | Blocked",
      "Pull request #7 | Open",
    ]);
    // Only what is blocked has the color (AC-13).
    const colored = within(screen.getByRole("list", { name: "Tasks" })).getAllByRole("listitem").filter((li) => li.innerHTML.includes("text-warning"));
    expect(colored.map((li) => li.querySelector(".block")!.textContent)).toEqual(["Change review · round 2"]);
  });

  // The Inbox had this note in its Paused section.
  it("shows what the last Handoff of a Paused Task says", async () => {
    const paused = (short_id: string, note: string) => ({ short_id, task: { id: "T-1", state: "paused" }, note });
    bfc.inbox = { work: { paused: [paused("bfc-bbbb", "Another plan."), paused("bfc-aaaa", "Client ready.")] } };
    await open({ phase: phase("T-1 is Paused."), tasks: [{ ...tasks[0], state: "paused" }] });
    expect(rows()).toEqual(["T-1: Write the file. | Paused · Ben (claude-code) · 3 h | Client ready."]);
  });

  it("shows the labels, and an author without a name by their email", async () => {
    bfc.detail = { labels: ["desktop", "export"], author: { name: "", email: "cy@example.com" } };
    await open({});
    expect(screen.getByText("desktop, export")).toBeTruthy();
    expect(screen.getByText("by cy@example.com")).toBeTruthy();
  });

  it("follows a claim made in a terminal", async () => {
    await open({ phase: phase("Goes on."), tasks: [{ ...tasks[2], waits_for: [] }] });
    expect(rows()).toEqual(["T-3: Add the button. | Open"]);
    await emit("work", exports({ phase: phase("T-3 is worked on."), tasks: [{ ...tasks[1], id: "T-3", text: "Add the button.", waits_for: [] }] }));
    expect(rows()).toEqual(["T-3: Add the button. | Working · you · 12 min"]);
    expect(line()!.textContent).toBe("T-3 is worked on.");
  });

  it("folds the Tasks of a done plan and shows none before a plan is approved", async () => {
    const fold = () => screen.queryByRole("list", { name: "Tasks" })?.closest("details");
    await open({ state: "done", tasks });
    expect(line()).toBeNull();
    expect(document.querySelector("details")!.open).toBe(false);
    expect(document.querySelector("summary")!.textContent).toBe("Tasks 1/3");
    await emit("work", exports({ state: "draft", tasks }));
    expect(fold()).toBeUndefined();
    expect(document.querySelector("summary")).toBeNull();
  });

  it("says why the command was not copied", async () => {
    calls.CopyText.mockRejectedValue(new Error("no clipboard"));
    await open({ phase: phase("Goes on.", { command: "bfc done bfc-aaaa" }) });
    await fireEvent.click(screen.getByRole("button", { name: "Copy bfc done bfc-aaaa" }));
    expect((await screen.findByRole("alert")).textContent).toBe("no clipboard");
  });

  // AC-13: a Question to somebody else is not what waits for the developer.
  it("marks only the open Questions to the developer", async () => {
    const message = (id: string, to: string) => ({ id, author: ben, at: ago(5), to: [to], body: id, answered: false });
    bfc.detail = { messages: [message("01A", "ADA@example.com"), message("01B", "ben@example.com")] };
    await open({});
    expect([...document.querySelectorAll(".status-open")].map((b) => [b.textContent, b.className.includes("text-warning")])).toEqual([["waits for you", true], ["open", false]]);
  });

  // AC-14
  it("scrolls without motion when the system asks for less of it", async () => {
    const scroll = vi.fn();
    Element.prototype.scrollIntoView = scroll;
    await open({});
    await fireEvent.click(screen.getByRole("link", { name: "Context" }));
    expect(scroll).toHaveBeenLastCalledWith({ behavior: "smooth", block: "start" });
    window.matchMedia = vi.fn(() => ({ matches: true })) as never;
    await fireEvent.click(screen.getByRole("link", { name: "Context" }));
    expect(scroll).toHaveBeenLastCalledWith({ behavior: "auto", block: "start" });
    delete (window as Partial<Window>).matchMedia;
    await settle();
  });
});
