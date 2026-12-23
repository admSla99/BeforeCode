import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "../../../../test/render";
import { PlanView } from "./PlanView";
import { Outline } from "./Outline";
import type { PlanDetail } from "@shared/types";

function detail(over: Partial<PlanDetail> = {}): PlanDetail {
  return {
    id: "01", short_id: "bfc-1aaa", title: "Payments via Stripe", state: "in-review",
    author: { name: "Ada Lovelace", email: "ada@example.com" }, labels: [], created: "2026-11-16T21:30:00Z",
    last_activity: "", approvals: 0, required_approvals: 1,
    intent: "---\ntitle: Payments via Stripe\nlabels: [pay]\n---\n\n## Problem\n\nCards fail.\n",
    plan: "## Context\n\nStripe.\n\n## Acceptance criteria\n\n- AC-1: It works.\n\nSee [docs](https://example.com/docs).\n",
    acceptance_criteria: ["AC-1"], refs: [], messages: [], approvers: [], approvals_in_words: [], actions: [], viewer: { name: "Ben", email: "ben@example.com" },
    ...over,
  };
}

const noop = () => {};

describe("PlanView", () => {
  // AC-2: created date, title, state and author.
  it("shows the header", () => {
    render(PlanView, { plan: detail(), onBack: noop, openURL: noop });
    expect(screen.getByRole("heading", { name: "Payments via Stripe" })).toBeTruthy();
    expect(screen.getByText("in-review")).toBeTruthy();
    expect(screen.getByText(/by Ada Lovelace/)).toBeTruthy();
    expect(screen.getByText(/created .*2026/)).toBeTruthy();
    expect(screen.queryByText("(You)")).toBeNull();
  });

  it("marks the author as You", () => {
    render(PlanView, { plan: detail({ viewer: { name: "Ada", email: "ADA@example.com" } }), onBack: noop, openURL: noop });
    expect(screen.getByText("(You)")).toBeTruthy();
  });

  // AC-3: Plan document first, Intent through the switch, without its
  // front matter.
  it("switches between the Plan document and the Intent", async () => {
    const { container } = render(PlanView, { plan: detail(), onBack: noop, openURL: noop });
    const doc = container.querySelector("article")!;
    expect(doc.querySelector("#context")).toBeTruthy();
    expect(doc.querySelector("li.criterion#AC-1")).toBeTruthy();
    await fireEvent.click(screen.getByRole("tab", { name: "Intent" }));
    expect(doc.querySelector("#problem")).toBeTruthy();
    expect(doc.textContent).toContain("Cards fail.");
    expect(doc.textContent).not.toContain("labels:");
    expect(doc.textContent).not.toContain("title: Payments");
  });

  // AC-4: without plan.md only the Intent.
  it("opens on the Intent without plan.md", () => {
    const { container } = render(PlanView, { plan: detail({ plan: null }), onBack: noop, openURL: noop });
    expect(screen.queryByRole("tab", { name: "Plan document" })).toBeNull();
    expect(container.querySelector("article #problem")).toBeTruthy();
  });

  // AC-6: links open in the system browser.
  it("opens links in the system browser", async () => {
    const openURL = vi.fn();
    render(PlanView, { plan: detail(), onBack: noop, openURL });
    await fireEvent.click(screen.getByText("docs"));
    expect(openURL).toHaveBeenCalledWith("https://example.com/docs");
  });

  it("goes back to the list", async () => {
    const onBack = vi.fn();
    render(PlanView, { plan: detail(), onBack, openURL: noop });
    await fireEvent.click(screen.getByRole("button", { name: "Back to the First mate" }));
    expect(onBack).toHaveBeenCalled();
  });

  // AC-7: the outline lists the headings in order and scrolls on click.
  it("lists the headings and scrolls to one", async () => {
    const scrolled: string[] = [];
    Element.prototype.scrollIntoView = function (this: Element) { scrolled.push(this.id); };
    render(PlanView, { plan: detail(), onBack: noop, openURL: noop });
    const outline = screen.getByRole("navigation", { name: "Outline" });
    const links = Array.from(outline.querySelectorAll("a"));
    expect(links.map((a) => a.textContent)).toEqual(["Context", "Acceptance criteria"]);
    await fireEvent.click(links[1]);
    expect(scrolled).toEqual(["acceptance-criteria"]);
    expect(links[1].classList.contains("active")).toBe(true);
  });
});

describe("Outline", () => {
  // AC-7: the active entry is highlighted.
  it("highlights the active heading", () => {
    const headings = [{ level: 2, text: "A", id: "a" }, { level: 3, text: "B", id: "b" }];
    render(Outline, { headings, active: "b", onSelect: noop });
    expect(screen.getByText("B").getAttribute("aria-current")).toBe("location");
    expect(screen.getByText("A").getAttribute("aria-current")).toBeNull();
  });
});

describe("PlanView discussion", () => {
  // AC-4: "Comment on this" on a heading pre-fills its ref; AC-7 markers.
  it("comments on a heading and counts its Messages", async () => {
    const onSend = vi.fn(async () => {});
    const refs = [{ label: "## Context", ref: "plan.md#context" }, { label: "## Acceptance criteria", ref: "plan.md#acceptance-criteria" }, { label: "AC-1: It works.", ref: "plan.md#AC-1" }];
    const msg = { id: "01A", author: { name: "Ben", email: "ben@example.com" }, at: "2026-12-09T09:00:00Z", agent: "", to: [], reply_to: "", ref: "plan.md#context", options: [], recommended: null, skipped: false, body: "Hm.", answered: null, skipped_by: null };
    const { container } = render(PlanView, { plan: detail({ refs, messages: [msg] }), onBack: noop, openURL: noop, onSend });
    await new Promise((r) => setTimeout(r, 0));
    expect(container.querySelector("#context .msg-count")?.textContent).toBe("1");
    await fireEvent.click(container.querySelector('#AC-1 [data-comment-ref]')!);
    expect(screen.getByText("AC-1: It works.", { selector: ".mono" })).toBeTruthy();
    const boxes = screen.getAllByRole("textbox", { name: "Comment" });
    await fireEvent.input(boxes[boxes.length - 1], { target: { value: "Criterion is vague." } });
    await fireEvent.click(screen.getByRole("button", { name: "Comment" }));
    expect(onSend).toHaveBeenCalledWith("plan.md#AC-1", "Criterion is vague.", []);
  });
});

describe("PlanView approval", () => {
  // bfc-gq0j AC-1: the header shows the state and the approval count.
  it("shows the approvals in the header", () => {
    render(PlanView, { plan: detail({ state: "approved", approvals: 1, required_approvals: 1 }), onBack: noop, openURL: noop });
    expect(screen.getByText("approved")).toBeTruthy();
    expect(screen.getByText("1 of 1 approvals")).toBeTruthy();
  });
});
