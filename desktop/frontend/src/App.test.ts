import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import App from "./App.svelte";

const mocks = vi.hoisted(() => ({ events: new Map<string, (ev: any) => void>(), inbox: vi.fn(), plan: vi.fn(), submit: vi.fn(), send: vi.fn(), stop: vi.fn(), log: vi.fn() }));
vi.mock("@wailsio/runtime", () => ({ Events: { On: (name: string, cb: (ev: any) => void) => mocks.events.set(name, cb) } }));
vi.mock("./lib/api", () => ({ openURL: () => {}, Service: {
  Bfc: async () => ({ found: true, version: "dev" }), LastRepository: async () => "repo", OpenRepository: async () => {}, SetFocused: async () => {},
  Plans: async () => [{ short_id: "bfc-pn69", title: "Desktop Inbox", state: "draft", author: { name: "Ada", email: "ada@example.com" }, labels: [], last_activity: "" }],
  Inbox: mocks.inbox, Plan: mocks.plan, StopAnswer: async () => {}, Submit: mocks.submit, SendToFirstmate: mocks.send, StopFirstmate: mocks.stop, FirstmateLog: mocks.log,
} }));
const empty = () => ({ identity: { name: "Ada", email: "ada@example.com" }, findings: [], reviews: [], questions: [], merges: [], work: { yours: [], ready: [], paused: [], alone: true } });
beforeEach(() => {
  mocks.events.clear(); mocks.inbox.mockReset(); mocks.plan.mockReset(); mocks.submit.mockReset(); mocks.send.mockReset(); mocks.stop.mockReset(); mocks.log.mockReset();
  mocks.log.mockResolvedValue([]);
  mocks.inbox.mockResolvedValue({ ...empty(), reviews: [{ plan: "01", short_id: "bfc-pn69", title: "Desktop Inbox" }] });
  mocks.plan.mockResolvedValue({ id: "01", short_id: "bfc-pn69", title: "Desktop Inbox", state: "draft", author: { name: "Ada", email: "ada@example.com" }, viewer: { name: "Ada", email: "ada@example.com" }, labels: [], intent: "## Problem\n\nShow work", plan: "## Context\n\nOpen Inbox", refs: [], messages: [], actions: [{ name: "submit", allowed: true }], approvers: [], approvals: 0, required_approvals: 1, acceptance_criteria: [], last_activity: "" });
});
afterEach(cleanup);
// Issue #276 AC-3, AC-4 and AC-5: default screen, navigation and changed-sync refresh.
it("opens on Inbox, returns to the originating tab and reloads changed syncs", async () => {
  render(App);
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  await fireEvent.click(screen.getByRole("button", { name: /Review.*bfc-pn69.*Desktop Inbox/ }));
  await screen.findByRole("button", { name: /Back/ });
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  expect(screen.getByRole("heading", { name: "Ready for you (1)" })).toBeTruthy();
  await fireEvent.click(screen.getByRole("button", { name: "Plans" }));
  await fireEvent.click(screen.getByText("Desktop Inbox"));
  await screen.findByRole("button", { name: /Back/ });
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  expect(screen.getByRole("table")).toBeTruthy();
  await fireEvent.click(screen.getByRole("button", { name: "Inbox" }));
  mocks.inbox.mockResolvedValue(empty());
  mocks.events.get("sync")!({ data: { repository: "repo", changed: true, at: new Date().toISOString() } });
  await screen.findByRole("heading", { name: "Ready for you (nothing ready)" });
  expect(mocks.inbox).toHaveBeenCalledWith("repo");
});
// Issue #276 AC-5: an app write refreshes Inbox before returning from the plan.
it("reloads Inbox after submitting a plan", async () => {
  render(App);
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  await fireEvent.click(screen.getByRole("button", { name: /Review.*bfc-pn69.*Desktop Inbox/ }));
  await screen.findByRole("button", { name: /Submit/ });
  mocks.inbox.mockResolvedValue(empty());
  await fireEvent.click(screen.getByRole("button", { name: /Submit/ }));
  await waitFor(() => expect(mocks.submit).toHaveBeenCalledWith("repo", "bfc-pn69"));
  await waitFor(() => expect(mocks.inbox).toHaveBeenCalledTimes(2));
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  expect(screen.getByRole("heading", { name: "Ready for you (nothing ready)" })).toBeTruthy();
});

const fm = (kind: string, id: number, over: Record<string, unknown> = {}) => ({ data: { id, repository: "repo", kind, wake: false, message: "", reply: "", error: "", ...over } });
// #264 AC-1, AC-2, AC-3: the box sends through the service, the events of the
// queue show the message and then the reply, and the conversation tab lists the log.
it("talks to the First mate on the Inbox and lists the conversation", async () => {
  render(App);
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  const box = screen.getByRole("textbox", { name: "Message to the First mate" });
  await fireEvent.input(box, { target: { value: "Plan an export" } });
  await fireEvent.keyDown(box, { key: "Enter" });
  expect(mocks.send).toHaveBeenCalledWith("repo", "Plan an export");

  const on = mocks.events.get("firstmate")!;
  on(fm("queued", 1, { message: "Plan an export" }));
  on(fm("started", 1, { message: "Plan an export" }));
  await screen.findByText("Plan an export");
  expect(screen.getByText(/First mate is working/)).toBeTruthy();
  on(fm("started", 9, { repository: "elsewhere", message: "other repo" }));
  expect(screen.queryByText("other repo")).toBeNull();
  mocks.inbox.mockClear();
  on(fm("answered", 1, { message: "Plan an export", reply: "Drafted bfc-1aaa." }));
  await screen.findByText("Drafted bfc-1aaa.");
  await waitFor(() => expect(mocks.inbox).toHaveBeenCalled());

  mocks.log.mockResolvedValue([{ at: "2026-12-20T10:00:00Z", message: "Plan an export", reply: "Drafted bfc-1aaa.", error: "", events: [] }]);
  await fireEvent.click(screen.getByRole("button", { name: "Conversation" }));
  await waitFor(() => expect(mocks.log).toHaveBeenCalledWith("repo"));
  await screen.findByText("Drafted bfc-1aaa.", { selector: "p" });
  await fireEvent.click(screen.getByRole("button", { name: "Inbox" }));
  expect(screen.getByRole("textbox", { name: "Message to the First mate" })).toBeTruthy();
});
