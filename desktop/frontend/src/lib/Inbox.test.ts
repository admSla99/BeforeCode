import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/svelte";
import Inbox from "./Inbox.svelte";

export const emptyInbox = () => ({ identity: { name: "Ada", email: "ada@example.com" }, findings: [], reviews: [], merges: [], questions: [], work: { yours: [], ready: [], paused: [], alone: true } });
const ref = { plan: "01", short_id: "bfc-pn69", title: "Desktop Inbox" };
const task = { id: "T-1", text: "Add Inbox", state: "claimed", holder: { name: "Ada", email: "ada@example.com" }, agent: "claude-code" };
afterEach(cleanup);
describe("issue #276 Inbox", () => {
  // AC-3 and AC-6: empty sections come from the CLI, with no write actions.
  it("shows four sections in order and the working-alone footer", () => {
    render(Inbox, { inbox: emptyInbox(), onopen: () => {} });
    expect(screen.getAllByRole("heading").map(h => h.textContent?.trim())).toEqual(["Ready for you (nothing ready)", "Your work (nothing claimed)", "Ready for an agent (nothing ready)", "Paused (nothing paused)"]);
    expect(screen.getByText("Working alone")).toBeTruthy();
    expect(screen.queryAllByRole("button")).toHaveLength(0);
  });
  // AC-3, AC-4: supplied items open their plan with native button keyboard semantics.
  it("shows supplied work, holders, counts and notes and opens each line", async () => {
    const opened: string[] = [];
    const inbox = { ...emptyInbox(), findings: [{ ...ref, pr: 7, check: "check", criterion: "AC-1", out_of_scope: "" }], reviews: [ref], merges: [{ ...ref, pr: 8 }], questions: [{ ...ref, id: "q", author: task.holder, at: "", to: ["ada@example.com"], ref: "", body: "Which cards?" }], work: { yours: [{ ...ref, labels: ["desktop"], state: "in-progress", done: [{ ...task, state: "completed", text: "Build service" }], now: [task], next: [{ ...task, id: "T-2", state: "open", text: "Wire view" }] }], ready: [{ ...ref, task: { ...task, state: "open" } }], paused: [{ ...ref, task: { ...task, state: "paused" }, note: "Client ready." }], alone: false } };
    render(Inbox, { inbox, onopen: (id: string) => { opened.push(id); } });
    expect(screen.getAllByRole("heading").map(h => h.textContent?.trim())).toEqual(["Ready for you (4)", "Your work (1)", "Ready for an agent (1)", "Paused (1)"]);
    for (const text of [/Done \(1\)/, /Now/, /Next \(1\)/, /you \(claude-code\)/, /Client ready\./, /Which cards\?/]) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    expect(screen.queryByText("Working alone")).toBeNull();
    for (const button of screen.getAllByRole("button")) await fireEvent.click(button);
    expect(opened).toEqual(Array(screen.getAllByRole("button").length).fill("bfc-pn69"));
  });
});
