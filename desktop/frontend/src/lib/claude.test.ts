import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/svelte";
import { applyTurn, nearestRef, quoteBody, type ClaudeActions, type Turn } from "./claude";
import { render as renderMarkdown } from "./markdown";
import Discussion from "./Discussion.svelte";
import PlanView from "./PlanView.svelte";
import type { Message, PlanDetail, TurnEvent } from "./api";

const ok = async () => {};
const ev = (kind: string, over: Partial<TurnEvent> = {}): TurnEvent => ({ plan: "bfc-1aaa", question: "01Q", kind, text: "", error: "", missingClaude: false, installURL: "", reply: null, ...over });

describe("applyTurn", () => {
  // AC-3, AC-4, AC-5
  it("follows a turn", () => {
    let t = applyTurn(null, ev("started"));
    t = applyTurn(t, ev("text", { text: "Reading." }));
    t = applyTurn(t, ev("text", { text: "Writing." }));
    expect(t).toMatchObject({ question: "01Q", status: "running", text: "Reading.\nWriting." });
    expect(applyTurn(t, ev("answered"))).toBeNull();
    expect(applyTurn(t, ev("stopped"))).toBeNull();
    expect(applyTurn(t, ev("failed", { error: "rate limited" }))).toMatchObject({ status: "failed", error: "rate limited" });
  });
});

const refs = [{ label: "## Context", ref: "plan.md#context" }, { label: "## Acceptance criteria", ref: "plan.md#acceptance-criteria" }, { label: "AC-1: It works.", ref: "plan.md#AC-1" }];

describe("quoteBody and nearestRef", () => {
  // AC-2: the selection as a blockquote at the top of the body.
  it("quotes the selection", () => {
    expect(quoteBody("Stripe only.\nNo PayPal.", "Why?")).toBe("> Stripe only.\n> No PayPal.\n\nWhy?");
    expect(quoteBody("  ", "Why?")).toBe("Why?");
  });

  // AC-2: the ref of the nearest heading or criterion above.
  it("finds the heading or criterion above a node", () => {
    const article = document.createElement("article");
    article.innerHTML = renderMarkdown("Intro text.\n\n## Context\n\nCards fail.\n\n## Acceptance criteria\n\n- AC-1: It works well.\n", ["AC-1"]).html;
    const textIn = (s: string) => {
      const walker = document.createTreeWalker(article, NodeFilter.SHOW_TEXT);
      for (let n = walker.nextNode(); n; n = walker.nextNode()) if (n.textContent?.includes(s)) return n;
      throw new Error(s);
    };
    expect(nearestRef(article, textIn("Intro"), "plan", refs)).toBe("");
    expect(nearestRef(article, textIn("Cards fail"), "plan", refs)).toBe("plan.md#context");
    expect(nearestRef(article, textIn("It works well"), "plan", refs)).toBe("plan.md#AC-1");
    expect(nearestRef(article, textIn("Cards fail"), "intent", refs)).toBe("intent.md");
  });
});

const base = { agent: "", to: null, reply_to: "", ref: "", options: [], recommended: null, skipped: false, answered: null, skipped_by: null };
const ada = { name: "Ada", email: "ada@example.com" };
const q: Message = { ...base, id: "01Q", author: ada, at: "2026-12-09T09:00:00Z", to: ["ai"], answered: false, body: "Why?" };
const ai: Message = { ...base, id: "01R", author: ada, at: "2026-12-09T09:01:00Z", agent: "claude-code", reply_to: "01P", body: "Because." };
const asked: Message = { ...base, id: "01P", author: ada, at: "2026-12-09T08:59:00Z", to: ["ai"], answered: true, body: "First?" };

function actions(turn: Turn | null = null): ClaudeActions {
  return { turn, answer: vi.fn(ok), stop: vi.fn(ok), askAgain: vi.fn(ok) };
}

function discussion(claude: ClaudeActions, onaskclaude = vi.fn(ok), askTarget: { ref: string; quote: string } | null = null) {
  return render(Discussion, { messages: [asked, ai, q], refs, onref: () => {}, onsend: ok, onreply: ok, claude, onaskclaude, askTarget });
}

describe("Discussion with Claude", () => {
  // AC-3: running turn, its text and Stop (AC-4).
  it("shows a running turn and stops it", async () => {
    const c = actions({ question: "01Q", status: "running", text: "Reading the plan.", error: "", missingClaude: false, installURL: "" });
    discussion(c);
    expect(screen.getByText("Claude is answering…")).toBeTruthy();
    expect(screen.getByText("Reading the plan.")).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    expect(c.stop).toHaveBeenCalled();
    // AC-8: one turn per plan: the other actions are disabled.
    expect((screen.getByRole("button", { name: "Ask Claude about the plan" }) as HTMLButtonElement).disabled).toBe(true);
  });

  // AC-5: failure with Retry on the same Question.
  it("retries a failed turn", async () => {
    const c = actions({ question: "01Q", status: "failed", text: "", error: "rate limited", missingClaude: false, installURL: "" });
    discussion(c);
    expect(screen.getByRole("alert").textContent).toContain("rate limited");
    await fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(c.answer).toHaveBeenCalledWith("01Q");
  });

  // AC-6: missing claude says so.
  it("says Claude Code is not installed", () => {
    discussion(actions({ question: "01Q", status: "failed", text: "", error: "x", missingClaude: true, installURL: "https://example.com/claude" }));
    expect(screen.getByRole("alert").textContent).toContain("Claude Code is not installed");
    expect(screen.getByRole("link", { name: "Install Claude Code" }).getAttribute("href")).toBe("https://example.com/claude");
  });

  // AC-7: Answer with Claude on an open Question to ai, Ask Claude again
  // on an AI Message.
  it("answers open Questions and asks again", async () => {
    const c = actions();
    discussion(c);
    await fireEvent.click(screen.getByRole("button", { name: "Answer with Claude" }));
    expect(c.answer).toHaveBeenCalledWith("01Q");
    await fireEvent.click(screen.getByRole("button", { name: "Ask Claude again" }));
    await fireEvent.input(screen.getByRole("textbox", { name: "Ask Claude again" }), { target: { value: "And refunds?" } });
    await fireEvent.click(screen.getByRole("button", { name: "Ask Claude" }));
    expect(c.askAgain).toHaveBeenCalledWith("01R", "And refunds?");
  });

  // AC-1, AC-2: the question box sends the ref and the quoted body.
  it("asks Claude about the selected part", async () => {
    const onaskclaude = vi.fn(ok);
    discussion(actions(), onaskclaude, { ref: "plan.md#context", quote: "Cards fail." });
    expect(screen.getByText("## Context")).toBeTruthy();
    await fireEvent.input(screen.getByRole("textbox", { name: "Your question to Claude" }), { target: { value: "Why?" } });
    await fireEvent.click(screen.getByRole("button", { name: "Ask Claude" }));
    expect(onaskclaude).toHaveBeenCalledWith("plan.md#context", "> Cards fail.\n\nWhy?");
  });
});

describe("PlanView Ask Claude", () => {
  // AC-1: Ask Claude on a heading asks about plan.md#<anchor>.
  it("asks about a heading", async () => {
    const onaskclaude = vi.fn(ok);
    const plan: PlanDetail = {
      id: "01", short_id: "bfc-1aaa", title: "Pay", state: "in-review", author: ada, labels: [], created: null, last_activity: "",
      approvals: 0, required_approvals: 1, intent: "## Problem\n", plan: "## Context\n\nCards fail.\n", acceptance_criteria: [],
      refs: [{ label: "## Context", ref: "plan.md#context" }], messages: [], approvers: [], approvals_in_words: [], actions: [], viewer: ada,
    };
    const { container } = render(PlanView, { plan, onback: () => {}, openURL: () => {}, onaskclaude });
    await new Promise((r) => setTimeout(r, 0));
    await fireEvent.click(container.querySelector('#context [data-ask-ref]')!);
    await fireEvent.input(screen.getByRole("textbox", { name: "Your question to Claude" }), { target: { value: "Which cards?" } });
    await fireEvent.click(container.querySelector('.ask-claude button[type="submit"]')!);
    expect(onaskclaude).toHaveBeenCalledWith("plan.md#context", "Which cards?");
  });
});
