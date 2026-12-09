import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/svelte";
import ApproveBox from "./ApproveBox.svelte";
import type { Action, PlanDetail } from "./api";

function plan(state: string, approve: Action | null): PlanDetail {
  return {
    id: "01", short_id: "bfc-1aaa", title: "Pay", state, author: { name: "Ada", email: "ada@example.com" }, labels: [], created: null,
    last_activity: "", approvals: 0, required_approvals: 1, intent: "", plan: "", acceptance_criteria: [], refs: [], messages: [], approvers: [],
    actions: approve ? [{ name: "comment", allowed: true, reason: "" }, approve] : [], viewer: { name: "Ben Bitdiddle", email: "ben@example.com" },
  };
}

describe("ApproveBox", () => {
  // AC-1: the box with the viewer's identity; approving with a note.
  it("approves with a note", async () => {
    const onapprove = vi.fn(async () => {});
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onapprove });
    expect(screen.getByText("Approving as Ben Bitdiddle <ben@example.com>")).toBeTruthy();
    await fireEvent.input(screen.getByRole("textbox", { name: "Note" }), { target: { value: " Looks good. " } });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onapprove).toHaveBeenCalledWith("Looks good.");
  });

  // AC-3: an empty note approves without one.
  it("approves without a note", async () => {
    const onapprove = vi.fn(async () => {});
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onapprove });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onapprove).toHaveBeenCalledWith("");
  });

  // AC-4, AC-5: not allowed: the reason, no button.
  it("shows the reason when the viewer may not approve", () => {
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: false, reason: "bfc-1aaa has 1 open Question: 01Q" }), onapprove: vi.fn() });
    expect(screen.queryByRole("button", { name: "Approve" })).toBeNull();
    expect(screen.getByRole("note").textContent).toContain("1 open Question");
  });

  it("shows nothing outside review or inside an agent", () => {
    const { container } = render(ApproveBox, { plan: plan("draft", { name: "approve", allowed: false, reason: "not in review" }), onapprove: vi.fn() });
    expect(container.textContent?.trim()).toBe("");
    const other = render(ApproveBox, { plan: plan("in-review", null), onapprove: vi.fn() });
    expect(other.container.textContent?.trim()).toBe("");
  });

  // AC-6: a refusal shows in the box and the note stays.
  it("keeps the note when bfc refuses", async () => {
    const onapprove = vi.fn(async () => { throw new Error("plan.md changed since it was loaded"); });
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onapprove });
    const note = screen.getByRole("textbox", { name: "Note" }) as HTMLTextAreaElement;
    await fireEvent.input(note, { target: { value: "Fine." } });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect((await screen.findByRole("alert")).textContent).toContain("changed since");
    expect(note.value).toBe("Fine.");
  });
});
