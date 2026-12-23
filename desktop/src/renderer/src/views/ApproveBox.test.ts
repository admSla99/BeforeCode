import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "../../../../test/render";
import { ApproveBox } from "./ApproveBox";
import type { Action, PlanDetail } from "@shared/types";

const ada = { name: "Ada", email: "ada@example.com" };

function plan(state: string, approve: Action | null, viewer = { name: "Ben Bitdiddle", email: "ben@example.com" }): PlanDetail {
  return {
    id: "01", short_id: "bfc-1aaa", title: "Pay", state, author: ada, labels: [], created: null,
    last_activity: "", approvals: 0, required_approvals: 1, intent: "", plan: "", acceptance_criteria: [], refs: [], messages: [], approvers: [], approvals_in_words: [],
    actions: approve ? [{ name: "comment", allowed: true, reason: "" }, approve] : [], viewer,
  };
}

describe("ApproveBox", () => {
  // AC-1: the box with the viewer's identity; approving with a note.
  it("approves with a note", async () => {
    const onApprove = vi.fn(async () => {});
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onApprove });
    expect(screen.getByText("Approving as Ben Bitdiddle <ben@example.com>")).toBeTruthy();
    await fireEvent.input(screen.getByRole("textbox", { name: "Note" }), { target: { value: " Looks good. " } });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onApprove).toHaveBeenCalledWith("Looks good.");
  });

  // AC-3: an empty note approves without one.
  it("approves without a note", async () => {
    const onApprove = vi.fn(async () => {});
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onApprove });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onApprove).toHaveBeenCalledWith("");
  });

  // AC-4, AC-5: not allowed: the reason, no button.
  it("shows the reason when the viewer may not approve", () => {
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: false, reason: "bfc-1aaa has 1 open Question: 01Q" }), onApprove: vi.fn() });
    expect(screen.queryByRole("button", { name: "Approve" })).toBeNull();
    expect(screen.getByRole("note").textContent).toContain("1 open Question");
  });

  it("shows nothing outside review or inside an agent", () => {
    const { container } = render(ApproveBox, { plan: plan("draft", { name: "approve", allowed: false, reason: "not in review" }), onApprove: vi.fn() });
    expect(container.textContent?.trim()).toBe("");
    const other = render(ApproveBox, { plan: plan("in-review", null), onApprove: vi.fn() });
    expect(other.container.textContent?.trim()).toBe("");
  });

  // AC-6: a refusal shows in the box and the note stays.
  it("keeps the note when bfc refuses", async () => {
    const onApprove = vi.fn(async () => { throw new Error("plan.md changed since it was loaded"); });
    render(ApproveBox, { plan: plan("in-review", { name: "approve", allowed: true, reason: "" }), onApprove });
    const note = screen.getByRole("textbox", { name: "Note" }) as HTMLTextAreaElement;
    await fireEvent.input(note, { target: { value: "Fine." } });
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect((await screen.findByRole("alert")).textContent).toContain("changed since");
    expect(note.value).toBe("Fine.");
  });

  // bfc-hctm AC-1: the author submits an allowed draft.
  it("submits a draft", async () => {
    const onSubmit = vi.fn(async () => {});
    render(ApproveBox, { plan: plan("draft", { name: "submit", allowed: true, reason: "" }, ada), onApprove: vi.fn(), onSubmit });
    expect(screen.getByText("Submit for review")).toBeTruthy();
    expect(screen.getByText(/Approvals the review needs come from the repository's config/)).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: "Submit" }));
    expect(onSubmit).toHaveBeenCalledOnce();
  });

  // bfc-hctm AC-2: the author of a draft bfc refuses sees bfc's reason, with
  // the problems of plan.md, and no button.
  it("shows the author why a draft cannot be submitted", () => {
    const reason = 'bfc-1aaa cannot be submitted; fix plan.md with bfc edit bfc-1aaa:\n  plan.md missing section "## Approach"';
    render(ApproveBox, { plan: plan("draft", { name: "submit", allowed: false, reason }, { name: "Ada", email: "ADA@example.com" }), onApprove: vi.fn(), onSubmit: vi.fn() });
    expect(screen.queryByRole("button", { name: "Submit" })).toBeNull();
    expect(screen.getByRole("note").textContent).toContain('missing section "## Approach"');
  });

  // bfc-hctm AC-3: other viewers of a draft see no submit part.
  it("shows nothing to a viewer who is not the author of a draft", () => {
    const { container } = render(ApproveBox, { plan: plan("draft", { name: "submit", allowed: false, reason: "only the plan author (ada@example.com) can submit bfc-1aaa" }), onApprove: vi.fn(), onSubmit: vi.fn() });
    expect(container.textContent?.trim()).toBe("");
  });

  // bfc-hctm: an error of bfc stays in the box.
  it("shows bfc's error when the submit fails", async () => {
    const onSubmit = vi.fn(async () => { throw new Error("bfc-1aaa has no plan.md yet"); });
    render(ApproveBox, { plan: plan("draft", { name: "submit", allowed: true, reason: "" }, ada), onApprove: vi.fn(), onSubmit });
    await fireEvent.click(screen.getByRole("button", { name: "Submit" }));
    expect((await screen.findByRole("alert")).textContent).toContain("no plan.md yet");
  });

  // bfc-hctm AC-6: no withdraw, close or done, even when bfc allows them.
  it("offers no withdraw, close or done", () => {
    const p = plan("in-review", { name: "approve", allowed: true, reason: "" }, ada);
    p.actions = [...(p.actions ?? []), { name: "withdraw", allowed: true, reason: "" }, { name: "close", allowed: true, reason: "" }, { name: "done", allowed: true, reason: "" }];
    render(ApproveBox, { plan: p, onApprove: vi.fn(), onSubmit: vi.fn() });
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Approve"]);
  });

  // bfc-vxzt AC-9: where bfc allows it, one Approve takes the author's own
  // draft, and Submit is not offered beside it.
  it("approves an own draft in one step", async () => {
    const onApprove = vi.fn(async () => {});
    const p = plan("draft", { name: "approve", allowed: true, reason: "" }, ada);
    p.actions = [{ name: "submit", allowed: true, reason: "" }, ...(p.actions ?? [])];
    render(ApproveBox, { plan: p, onApprove, onSubmit: vi.fn() });
    expect(screen.queryByRole("button", { name: "Submit" })).toBeNull();
    expect(screen.getByText(/Approve submits the draft too/)).toBeTruthy();
    await fireEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(onApprove).toHaveBeenCalledWith("");
  });

  // bfc-vxzt AC-13: an Approval in words shows who gave it, the harness and
  // the words; one a person pressed shows nothing more.
  it("shows the words of an Approval", () => {
    const p = { ...plan("approved", null), approvals_in_words: [{ email: "ada@example.com", agent: "claude-code", words: "Approve <b>it</b>." }] };
    const { container } = render(ApproveBox, { plan: p, onApprove: vi.fn() });
    expect(screen.getByRole("note", { name: "Approved in words" }).textContent).toContain("Approved by ada@example.com through claude-code: Approve <b>it</b>.");
    expect(container.querySelector("b")).toBeNull();
    const pressed = render(ApproveBox, { plan: plan("approved", null), onApprove: vi.fn() });
    expect(pressed.container.textContent?.trim()).toBe("");
  });
});
