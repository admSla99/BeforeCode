import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "../../../../test/render";
import { FirstmateBox } from "./FirstmateBox";
import { Conversation } from "./Conversation";
import { Inbox } from "./Inbox";
import { applyFirstmate, working, type Exchange } from "@/lib/firstmate";
import type { FirstmateEvent } from "@shared/types";

afterEach(cleanup);
const ev = (kind: FirstmateEvent["kind"], id: number, over: Partial<FirstmateEvent> = {}): FirstmateEvent => ({ id, repository: "repo", kind, wake: false, message: "", reply: "", error: "", ...over });
const ok = async () => {};
const emptyInbox = () => ({ identity: { name: "Ada", email: "ada@example.com" }, findings: [], reviews: [], submits: [], merges: [], blocked: [], questions: [], work: { yours: [], ready: [], paused: [], alone: true } });

describe("applyFirstmate (#264 AC-2)", () => {
  it("follows a message from queued to its reply", () => {
    let l: Exchange[] = [];
    l = applyFirstmate(l, ev("queued", 1, { message: "Plan the export" }));
    expect(l).toMatchObject([{ id: 1, message: "Plan the export", status: "queued" }]);
    l = applyFirstmate(l, ev("started", 1, { message: "Plan the export" }));
    expect(working(l)).toBe(true);
    l = applyFirstmate(l, ev("answered", 1, { message: "Plan the export", reply: "Done: bfc-1aaa." }));
    expect(l).toMatchObject([{ status: "answered", reply: "Done: bfc-1aaa." }]);
    expect(working(l)).toBe(false);
  });
  it("shows a wake only when it has something to say", () => {
    let l = applyFirstmate([], ev("started", 2, { wake: true }));
    expect(l).toHaveLength(1);
    expect(applyFirstmate(l, ev("idle", 2, { wake: true }))).toEqual([]);
    l = applyFirstmate([], ev("answered", 3, { wake: true, reply: "Ana answered." }));
    expect(l).toMatchObject([{ wake: true, message: "", status: "answered", reply: "Ana answered." }]);
  });
});

describe("FirstmateBox", () => {
  // #264 AC-1: Enter sends the text, Shift+Enter does not.
  it("sends on Enter and clears the box", async () => {
    const onSend = vi.fn(ok);
    render(FirstmateBox, { exchanges: [], onSend, onStop: ok });
    const box = screen.getByRole("textbox", { name: "Message to the First mate" }) as HTMLTextAreaElement;
    await fireEvent.input(box, { target: { value: "Add an export" } });
    await fireEvent.keyDown(box, { key: "Enter", shiftKey: true });
    expect(onSend).not.toHaveBeenCalled();
    await fireEvent.keyDown(box, { key: "Enter" });
    expect(onSend).toHaveBeenCalledWith("Add an export");
    expect(box.value).toBe("");
    await fireEvent.keyDown(box, { key: "Enter" });
    expect(onSend).toHaveBeenCalledTimes(1);
  });

  it("keeps the text and says why when sending fails", async () => {
    render(FirstmateBox, { exchanges: [], onSend: async () => { throw new Error("the app is closing"); }, onStop: ok });
    const box = screen.getByRole("textbox") as HTMLTextAreaElement;
    await fireEvent.input(box, { target: { value: "hello" } });
    await fireEvent.keyDown(box, { key: "Enter" });
    expect((await screen.findByRole("alert")).textContent).toContain("the app is closing");
    expect(box.value).toBe("hello");
  });

  // #264 AC-2 and the Stop answer: the message at once, the reply under it
  // when the turn ends, and only a mark with Stop while it runs.
  it("shows the message with a working mark and Stop, then the reply", async () => {
    const onStop = vi.fn(ok);
    const running: Exchange = { id: 1, at: "", message: "Add an export", wake: false, status: "working", reply: "", error: "" };
    const { rerender } = render(FirstmateBox, { exchanges: [running], onSend: ok, onStop });
    expect(screen.getByText("Add an export")).toBeTruthy();
    expect(screen.getByRole("status").textContent).toContain("First mate is working");
    await fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    expect(onStop).toHaveBeenCalled();
    await rerender({ exchanges: [{ ...running, status: "answered", reply: "Started bfc-1aaa." }], onSend: ok, onStop });
    expect(screen.getByText("Started bfc-1aaa.")).toBeTruthy();
    expect(screen.getByText("Add an export")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Stop" })).toBeNull();
  });

  // Answer 1: only the latest exchange stays on the Inbox.
  it("shows only the latest exchange", () => {
    const x = (id: number, message: string): Exchange => ({ id, at: "", message, wake: false, status: "answered", reply: `re: ${message}`, error: "" });
    render(FirstmateBox, { exchanges: [x(1, "old one"), x(2, "new one")], onSend: ok, onStop: ok });
    expect(screen.getByText("re: new one")).toBeTruthy();
    expect(screen.queryByText("old one")).toBeNull();
    expect(screen.queryByText("re: old one")).toBeNull();
  });

  it("shows the first line of a failed turn and a queued message", () => {
    const failed: Exchange = { id: 1, at: "", message: "hi", wake: false, status: "failed", reply: "", error: "a First mate turn is running in this clone" };
    render(FirstmateBox, { exchanges: [failed], onSend: ok, onStop: ok });
    expect(screen.getByRole("alert").textContent).toBe("a First mate turn is running in this clone");
    cleanup();
    render(FirstmateBox, { exchanges: [{ ...failed, status: "queued", error: "" }], onSend: ok, onStop: ok });
    expect(screen.getByText("Waiting for its turn…")).toBeTruthy();
  });

  it("is the first thing on the Inbox, above Ready for you", () => {
    render(Inbox, { inbox: emptyInbox(), onOpen: () => {}, firstmate: { exchanges: [], onSend: ok, onStop: ok } });
    const box = screen.getByRole("textbox", { name: "Message to the First mate" });
    const ready = screen.getByRole("heading", { name: /Ready for you/ });
    expect(box.compareDocumentPosition(ready) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});

describe("Conversation (#264 AC-3)", () => {
  it("lists the log with what the First mate did in a fold", () => {
    const turns = [
      { at: "2026-12-20T10:00:00Z", message: "hi", reply: "Hello.", error: "", events: [{ kind: "text", text: "Thinking.", tool: "" }, { kind: "tool_use", text: "", tool: "Bash" }, { kind: "result", text: "Hello.", tool: "" }] },
      { at: "2026-12-20T10:05:00Z", message: "again", reply: "", error: "rate limited", events: [] },
    ];
    render(Conversation, { turns });
    expect(screen.getByText("hi")).toBeTruthy();
    expect(screen.getByText("Hello.", { selector: "p" })).toBeTruthy();
    expect(screen.getByText("Thinking.")).toBeTruthy();
    expect(screen.getByText("ran Bash")).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe("rate limited");
    expect(screen.getAllByText("What it did")).toHaveLength(1);
  });
  it("says when there is nothing yet", () => {
    render(Conversation, { turns: [] });
    expect(screen.getByText(/No conversation yet/)).toBeTruthy();
  });
});
