import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, within } from "../../../../test/render";
import type { InboxData } from "@shared/types";
import { Inbox } from "./Inbox";

const emptyInbox = (): InboxData => ({ identity: { name: "Ada", email: "ada@example.com" }, findings: [], reviews: [], submits: [], merges: [], blocked: [], questions: [], work: { yours: [], ready: [], paused: [], alone: true } });
const ref = { plan: "01", short_id: "bfc-pn69", title: "Desktop Inbox" };
const task = { id: "T-1", text: "Add Inbox", state: "claimed", holder: { name: "Ada", email: "ada@example.com" }, agent: "claude-code" };
afterEach(cleanup);
describe("issue #276 Inbox", () => {
  // AC-3 and AC-6: empty sections come from the CLI, with no write actions.
  it("shows four sections in order and the working-alone footer", () => {
    render(Inbox, { inbox: emptyInbox(), onOpen: () => {} });
    expect(screen.getAllByRole("heading").map(h => h.textContent?.trim())).toEqual(["Ready for you (nothing ready)", "Your work (nothing claimed)", "Ready for an agent (nothing ready)", "Paused (nothing paused)"]);
    expect(screen.getByText("Working alone")).toBeTruthy();
    expect(screen.queryAllByRole("button")).toHaveLength(0);
  });
  // AC-3, AC-4: supplied items open their plan with native button keyboard semantics.
  it("shows supplied work, holders, counts and notes and opens each line", async () => {
    const opened: string[] = [];
    const inbox = { ...emptyInbox(), findings: [{ ...ref, pr: 7, check: "check", criterion: "AC-1", out_of_scope: "" }], reviews: [ref], merges: [{ ...ref, pr: 8 }], questions: [{ ...ref, id: "q", author: task.holder, at: "", to: ["ada@example.com"], ref: "", body: "Which cards?", options: [], recommended: "", grill: false }], work: { yours: [{ ...ref, labels: ["desktop"], state: "in-progress", done: [{ ...task, state: "completed", text: "Build service" }], now: [task], next: [{ ...task, id: "T-2", state: "open", text: "Wire view" }] }], ready: [{ ...ref, task: { ...task, state: "open" } }], paused: [{ ...ref, task: { ...task, state: "paused" }, note: "Client ready." }], alone: false } };
    render(Inbox, { inbox, onOpen: (id: string) => { opened.push(id); } });
    expect(screen.getAllByRole("heading").map(h => h.textContent?.trim())).toEqual(["Ready for you (4)", "Your work (1)", "Ready for an agent (1)", "Paused (1)"]);
    for (const text of [/Done \(1\)/, /Now/, /Next \(1\)/, /you \(claude-code\)/, /Client ready\./, /Which cards\?/]) expect(screen.getAllByText(text).length).toBeGreaterThan(0);
    expect(screen.queryByText("Working alone")).toBeNull();
    for (const button of screen.getAllByRole("button")) await fireEvent.click(button);
    expect(opened).toEqual(Array(screen.getAllByRole("button").length).fill("bfc-pn69"));
  });
});

const question = { ...ref, id: "01Q", author: { name: "First mate", email: "ada@example.com" }, at: "", to: ["ada@example.com"], ref: "", body: "Count the limit per user or per repository?", options: ["Per user", "Per repository"], recommended: "Per user", grill: true };
function decider(submitted: string[] = []) {
  const calls: string[] = [];
  const decide = {
    submitted,
    answer: async (id: string, body: string) => { calls.push(`answer ${id} ${body}`); },
    skip: async (id: string) => { calls.push(`skip ${id}`); },
    submit: async (id: string) => { calls.push(`submit ${id}`); },
    approve: async (id: string) => { calls.push(`approve ${id}`); },
  };
  return { calls, decide };
}
describe("issue #265 deciding in the Inbox", () => {
  // AC-1: options are choices, the recommended one marked, none picked; one
  // click records the option, the field the developer's own words.
  it("records an option or an own answer of a Question", async () => {
    const { calls, decide } = decider();
    render(Inbox, { inbox: { ...emptyInbox(), questions: [question] }, onOpen: () => {}, decide });
    const choices = within(screen.getByRole("group", { name: "Choices" })).getAllByRole("button");
    expect(choices.map(b => b.textContent?.trim())).toEqual(["Per userrecommended", "Per repository"]);
    for (const b of choices) expect(b.getAttribute("aria-pressed")).toBeNull();
    expect(screen.getByText("Count the limit per user or per repository?")).toBeTruthy();
    expect(screen.getByText("Desktop Inbox · Grill")).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: "Per repository" }));
    const field = screen.getByRole("textbox", { name: "Your own answer" });
    expect((screen.getByRole("button", { name: "Answer" }) as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.input(field, { target: { value: "Per organization" } });
    await fireEvent.click(screen.getByRole("button", { name: "Answer" }));
    expect(calls).toEqual(["answer 01Q Per repository", "answer 01Q Per organization"]);
  });
  // AC-1: Skip records a skip, and shows only on a Grill Question; a
  // Question without options has only the field.
  it("offers Skip only on a Grill Question", async () => {
    const { calls, decide } = decider();
    const plain = { ...question, author: { name: "Ben", email: "ben@example.com" }, id: "01P", options: [], recommended: "", grill: false, body: "Refunds too?" };
    render(Inbox, { inbox: { ...emptyInbox(), questions: [question, plain] }, onOpen: () => {}, decide });
    const [grill, other] = screen.getAllByRole("group", { name: "Question in bfc-pn69" });
    expect(within(other).queryByRole("button", { name: "Skip" })).toBeNull();
    expect(within(other).queryByRole("group", { name: "Choices" })).toBeNull();
    expect(within(other).getByText("Desktop Inbox · from Ben")).toBeTruthy();
    await fireEvent.click(within(grill).getByRole("button", { name: "Skip" }));
    expect(calls).toEqual(["skip 01Q"]);
  });
  // AC-1: bfc's refusal stays on the item.
  it("shows a refusal on the item", async () => {
    const { decide } = decider();
    decide.answer = async () => { throw new Error("01Q is already answered or skipped"); };
    render(Inbox, { inbox: { ...emptyInbox(), questions: [question] }, onOpen: () => {}, decide });
    await fireEvent.click(screen.getByRole("button", { name: /^Per user/ }));
    expect((await screen.findByRole("alert")).textContent).toBe("01Q is already answered or skipped");
  });
  // AC-2, AC-4: a draft ready to submit has Submit, which the developer
  // presses; once submitted and in review under Self-approval, the same
  // item offers Approve instead of a Review line.
  it("submits a draft, then approves it on the same item", async () => {
    const { calls, decide } = decider();
    const { rerender } = render(Inbox, { inbox: { ...emptyInbox(), submits: [{ ...ref, approve: false }] }, onOpen: () => {}, decide });
    expect(screen.getAllByRole("heading")[0].textContent?.trim()).toBe("Ready for you (1)");
    await fireEvent.click(screen.getByRole("button", { name: "Submit" }));
    expect(calls).toEqual(["submit bfc-pn69"]);
    await rerender({ inbox: { ...emptyInbox(), reviews: [ref] }, onOpen: () => {}, decide: { ...decide, submitted: ["bfc-pn69"] } });
    const item = screen.getByRole("group", { name: "Approve bfc-pn69" });
    expect(within(item).getByText(/Review/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Submit" })).toBeNull();
    expect(screen.getAllByText("bfc-pn69")).toHaveLength(1);
    await fireEvent.click(within(item).getByRole("button", { name: "Approve" }));
    expect(calls).toEqual(["submit bfc-pn69", "approve bfc-pn69"]);
  });
  // bfc-vxzt AC-9: a draft that bfc lets its author approve offers Approve
  // instead of Submit.
  it("approves an own draft in one step", async () => {
    const { calls, decide } = decider();
    render(Inbox, { inbox: { ...emptyInbox(), submits: [{ ...ref, approve: true }] }, onOpen: () => {}, decide });
    const item = screen.getByRole("group", { name: "Approve bfc-pn69" });
    expect(screen.queryByRole("button", { name: "Submit" })).toBeNull();
    await fireEvent.click(within(item).getByRole("button", { name: "Approve" }));
    expect(calls).toEqual(["approve bfc-pn69"]);
  });
  // AC-2: a plan in review not submitted from its item stays a Review line
  // that opens the plan, where the box takes a note.
  it("keeps other reviews as lines", () => {
    const { decide } = decider();
    render(Inbox, { inbox: { ...emptyInbox(), reviews: [ref] }, onOpen: () => {}, decide });
    expect(screen.queryByRole("button", { name: "Approve" })).toBeNull();
    expect(screen.getByRole("button", { name: /Review/ })).toBeTruthy();
  });
});
