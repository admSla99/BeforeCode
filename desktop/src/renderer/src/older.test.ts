import { expect, it } from "vitest";
import * as decode from "@shared/decode";
import { act, fireEvent, render, screen } from "../../../test/render";
import { cardsOf, conversation } from "./lib/conversation";
import { planGroups } from "./lib/plans";
import { ApproveBox } from "./views/ApproveBox";
import { QuestionCard } from "./views/Cards";
import { PlanView } from "./views/PlanView";
import { Talk } from "./views/Talk";

// AC-3: an answer of an older bfc without its optional fields goes through the
// decoder and shows what the old app showed.
const nothing = () => {};
const ok = async () => {};

it("shows a plan with only its Short ID and documents", async () => {
  const { container } = render(PlanView, { plan: decode.planDetail({ short_id: "bfc-1aaa", title: "Pay", state: "in-review", plan: "## Context\n", messages: [{ id: "01A", body: "Hm." }] }), onBack: nothing, openURL: nothing });
  expect(screen.getByText("0 of 0 approvals")).toBeTruthy();
  expect(screen.queryByText("(You)")).toBeNull();
  expect(screen.queryByText(/^created/)).toBeNull();
  expect(container.querySelector(".message")?.textContent).toContain("Hm.");
  expect(container.querySelector("article h2")?.textContent).toBe("Context");
  await fireEvent.click(screen.getByRole("tab", { name: "Intent" }));
  expect(container.querySelector("article")?.textContent).toBe("");
});

it("shows a plan without actions and without plan.md", () => {
  const plan = decode.planDetail({ short_id: "bfc-1aaa", state: "draft", intent: "## Problem\n" });
  expect(render(ApproveBox, { plan, onApprove: ok }).container.textContent).toBe("");
  render(PlanView, { plan, onBack: nothing, openURL: nothing });
  expect(screen.queryByRole("tab", { name: "Plan document" })).toBeNull();
});

it("shows a Question without options and grill, and an empty Inbox", () => {
  const { questions } = cardsOf(decode.inbox({ questions: [{ id: "01Q", short_id: "bfc-1aaa", title: "Pay", body: "Which cards?", author: { email: "ben@example.com" } }] }));
  render(QuestionCard, { question: questions[0], onOpen: nothing, onAnswer: ok, onSkip: ok });
  expect(screen.getByText("· from ben@example.com")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Skip" })).toBeNull();
  expect(screen.queryByRole("group", { name: "Choices" })).toBeNull();
  expect(cardsOf(decode.inbox(null)).count).toBe(0);
});

it("shows work, plans and turns without their lists", () => {
  const work = decode.work({ plans: [{ short_id: "bfc-1aaa", title: "Pay", state: "in-progress", phase: { name: "working", message: "In progress." } }, { short_id: "bfc-2bbb", phase: { name: "merge" } }] });
  expect(planGroups({ work, plans: decode.plans([{ short_id: "bfc-3ccc" }]), inbox: decode.inbox(null) }, new Date()).map((g) => g.title)).toEqual(["Working", "Waits for others"]);
  render(PlanView, { plan: decode.planDetail({ short_id: "bfc-1aaa" }), work: work.plans[0], onBack: nothing, openURL: nothing });
  expect(screen.getByText("In progress.")).toBeTruthy();
  expect(screen.queryByRole("list", { name: "Tasks" })).toBeNull();
  render(Talk, { items: conversation(decode.firstmateLog([{ message: "hi" }]), []), cards: cardsOf(null), plans: true, onOpen: nothing, onAnswer: ok, onSkip: ok, onPullRequest: ok, onResume: ok, now: new Date() });
  expect(screen.getByText("hi")).toBeTruthy();
  expect(screen.queryByRole("list", { name: "What it did" })).toBeNull();
});

// What React must keep that Svelte kept by itself: the document stays as it is
// when a reload brings the same text, and its counts follow the Messages.
it("keeps the document and updates its counts on a reload", async () => {
  const plan = (messages: object[]) => decode.planDetail({ short_id: "bfc-1aaa", state: "draft", plan: "## Context\n\nCards fail.\n", refs: [{ label: "## Context", ref: "plan.md#context" }], messages });
  const props = { onBack: nothing, openURL: nothing };
  const { container, rerender } = render(PlanView, { plan: plan([]), ...props });
  const heading = container.querySelector("#context")!;
  expect(heading.querySelector(".msg-count")).toBeNull();
  await act(async () => rerender({ plan: plan([{ id: "01A", ref: "plan.md#context" }, { id: "01B", ref: "plan.md#context" }]), ...props }));
  expect(container.querySelector("#context")).toBe(heading);
  expect(heading.querySelector(".msg-count")?.textContent).toBe("2");
  expect(heading.querySelectorAll("[data-comment-ref]")).toHaveLength(1);
});

it("asks Claude about the selected text", async () => {
  const plan = decode.planDetail({ short_id: "bfc-1aaa", state: "draft", plan: "## Context\n\nCards fail.\n", refs: [{ label: "## Context", ref: "plan.md#context" }] });
  const { container } = render(PlanView, { plan, onBack: nothing, openURL: nothing });
  // jsdom lays nothing out.
  Range.prototype.getBoundingClientRect = () => new DOMRect();
  window.getSelection()!.selectAllChildren(container.querySelector("article p")!);
  await fireEvent(container.querySelector("article p")!, new MouseEvent("mouseup", { bubbles: true }));
  await fireEvent.click(container.querySelector("article button.absolute")!);
  expect(container.querySelector("blockquote")?.textContent).toBe("Cards fail.");
  expect(container.querySelector(".ask-claude .mono")?.textContent).toBe("## Context");
});
