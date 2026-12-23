import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, within } from "../../../../test/render";
import { Discussion } from "./Discussion";
import { Composer } from "./Composer";
import { messages, refs } from "@/lib/discussion.fixture";
import { syncText } from "@/lib/sync";

const ok = async () => {};
const idle = { turn: null, answer: ok, stop: ok, askAgain: ok };

describe("Discussion", () => {
  // AC-1, AC-2: every Message with author, `to`, ref, status and options.
  it("shows the Threads", () => {
    const { container } = render(Discussion, { messages, refs, onRef: () => {}, onSend: ok, onReply: ok, claude: idle, onAskClaude: ok });
    expect(container.querySelectorAll(".message")).toHaveLength(messages.length);
    const first = container.querySelector('[data-id="01A"]') as HTMLElement;
    expect(within(first).getAllByText("Ben Bitdiddle")[0]).toBeTruthy();
    expect(first.textContent).toContain("to ada@example.com");
    expect(first.querySelector('[data-id="01C"] [data-id="01D"]')).toBeTruthy();
    expect(first.querySelector(".status-answered")).toBeTruthy();
    const grill = container.querySelector('[data-id="01B"]') as HTMLElement;
    expect(grill.querySelector(".status-open")).toBeTruthy();
    expect(grill.querySelector(".recommended")?.textContent).toContain("EUR");
    expect(container.querySelector('[data-id="01G"] .status-skipped')).toBeTruthy();
    expect(screen.getByText("AI · claude-code")).toBeTruthy();
    expect(container.querySelector('[data-id="01C"] strong:not(.head strong)')?.textContent ?? container.querySelector('[data-id="01C"] .body')?.innerHTML).toContain("cards");
  });

  // AC-3
  it("explains itself without Messages", () => {
    render(Discussion, { messages: [], refs, onRef: () => {}, onSend: ok, onReply: ok, claude: idle, onAskClaude: ok });
    expect(screen.getByText(/Discuss this plan with your team/)).toBeTruthy();
  });

  // AC-7: a chip shows its part; a stale one is marked and does nothing.
  it("follows ref chips", async () => {
    const onRef = vi.fn();
    render(Discussion, { messages, refs, onRef, onSend: ok, onReply: ok, claude: idle, onAskClaude: ok });
    await fireEvent.click(screen.getByRole("button", { name: "## Context" }));
    expect(onRef).toHaveBeenCalledWith("plan.md#context");
    const stale = screen.getByText(/plan\.md#rollout/).closest("button")!;
    expect(stale.textContent).toContain("(stale)");
    expect(stale.hasAttribute("disabled")).toBe(true);
  });

  // AC-4: a comment on the selected part; AC-5: a reply.
  it("comments on the selected part and replies", async () => {
    const onSend = vi.fn(ok);
    const onReply = vi.fn(ok);
    render(Discussion, { messages, refs, selectedRef: "plan.md#AC-1", onRef: () => {}, onSend, onReply, claude: idle, onAskClaude: ok });
    expect(screen.getByText("AC-1: It works.")).toBeTruthy();
    const boxes = screen.getAllByRole("textbox", { name: "Comment" });
    await fireEvent.input(boxes[boxes.length - 1], { target: { value: "Nice." } });
    await fireEvent.click(screen.getByRole("button", { name: "Comment" }));
    expect(onSend).toHaveBeenCalledWith("plan.md#AC-1", "Nice.", []);

    await fireEvent.click(screen.getAllByRole("button", { name: "Reply" })[0]);
    await fireEvent.input(screen.getByRole("textbox", { name: "Reply" }), { target: { value: "Yes." } });
    await fireEvent.input(screen.getAllByRole("textbox", { name: "Ask" })[0], { target: { value: "ben@example.com" } });
    await fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    expect(onReply).toHaveBeenCalledWith("01A", "Yes.", ["ben@example.com"]);
  });
});

describe("Composer", () => {
  // AC-9: bfc's error under the box, the text kept.
  it("keeps the text and shows the error", async () => {
    const onSubmit = vi.fn(async () => { throw new Error('--to "bob" is neither an email address nor ai'); });
    render(Composer, { placeholder: "Comment", onSubmit });
    const box = screen.getByRole("textbox", { name: "Comment" }) as HTMLTextAreaElement;
    await fireEvent.input(box, { target: { value: "Hello" } });
    await fireEvent.click(screen.getByRole("button", { name: "Comment" }));
    expect((await screen.findByRole("alert")).textContent).toContain("neither an email address");
    expect(box.value).toBe("Hello");
  });
});

describe("syncText", () => {
  // AC-8: a failed sync is shown.
  it("shows the age or the error", () => {
    const now = new Date("2026-12-09T10:00:10Z");
    expect(syncText({ repository: "r", ok: true, changed: false, error: "", conflict: false, at: "2026-12-09T10:00:00Z" }, now)).toBe("synced 10 s ago");
    expect(syncText({ repository: "r", ok: false, changed: false, error: "cannot fetch", conflict: false, at: "" }, now)).toBe("sync failed: cannot fetch");
    expect(syncText(null)).toBe("");
  });
});
