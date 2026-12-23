import { beforeEach, expect, it, onTestFinished, vi } from "vitest";
import { callNames, type Bridge, type CallName, type EventName } from "@shared/api";
import * as decode from "@shared/decode";
import type { UpdateState } from "@shared/update";
import { act, fireEvent, render, screen, waitFor } from "../../../test/render";
import { App } from "./OldApp";

// The cases of App.test.ts of the old app. The window talks to a bridge in
// place of the preload script; as in the app, answers of bfc come decoded and
// an error comes as a value.
const mocks = { inbox: vi.fn(), plan: vi.fn(), submit: vi.fn(), send: vi.fn(), stop: vi.fn(), log: vi.fn(), work: vi.fn(), paneOpen: vi.fn(), setPaneOpen: vi.fn(), copy: vi.fn(), choose: vi.fn(), stopAnswer: vi.fn(), focused: vi.fn(), openURL: vi.fn() };
const events = new Map<EventName, (data: never) => void>();

/** emit sends the window an event of the main process. */
const emit = (name: EventName, data: unknown) => act(async () => events.get(name)!(data as never));

const answers: Partial<Record<CallName, (...args: never[]) => unknown>> = {
  Bfc: () => ({ found: true, version: "dev", error: "", installURL: "" }),
  LastRepository: () => "repo",
  Plans: () => decode.plans([{ short_id: "bfc-pn69", title: "Desktop Inbox", state: "draft", author: { name: "Ada", email: "ada@example.com" } }]),
  Inbox: async (dir) => decode.inbox(await mocks.inbox(dir)),
  Plan: async (dir, id) => decode.planDetail(await mocks.plan(dir, id)),
  Work: async (dir) => decode.work(await mocks.work(dir)),
  FirstmateLog: async (dir) => decode.firstmateLog(await mocks.log(dir)),
  StopAnswer: mocks.stopAnswer,
  Submit: mocks.submit,
  SendToFirstmate: mocks.send,
  StopFirstmate: mocks.stop,
  TasksPaneOpen: mocks.paneOpen,
  SetTasksPaneOpen: mocks.setPaneOpen,
  ChooseRepository: mocks.choose,
  CopyText: mocks.copy,
  OpenURL: mocks.openURL,
  SetFocused: mocks.focused,
};
window.bfc = {
  calls: Object.fromEntries(
    callNames.map((name) => [
      name,
      async (...args: never[]) => {
        try {
          return { ok: true, value: await answers[name]?.(...args) };
        } catch (e) {
          return { ok: false, error: (e as Error).message };
        }
      },
    ]),
  ),
  on: (name: EventName, listener: (data: never) => void) => {
    events.set(name, listener);
    return () => events.delete(name);
  },
} as unknown as Bridge;

const empty = () => ({ identity: { name: "Ada", email: "ada@example.com" }, findings: [], reviews: [], questions: [], merges: [], work: { yours: [], ready: [], paused: [], alone: true } });
beforeEach(() => {
  events.clear();
  for (const mock of Object.values(mocks)) mock.mockReset();
  mocks.log.mockResolvedValue([]);
  mocks.work.mockResolvedValue({ repository: "repo", seq: 1, viewer: { name: "Ada", email: "ada@example.com" }, plans: [] });
  mocks.paneOpen.mockResolvedValue(true);
  window.innerWidth = 1600;
  mocks.inbox.mockResolvedValue({ ...empty(), reviews: [{ plan: "01", short_id: "bfc-pn69", title: "Desktop Inbox" }] });
  mocks.plan.mockResolvedValue({ id: "01", short_id: "bfc-pn69", title: "Desktop Inbox", state: "draft", author: { name: "Ada", email: "ada@example.com" }, viewer: { name: "Ada", email: "ada@example.com" }, labels: [], intent: "## Problem\n\nShow work", plan: "## Context\n\nOpen Inbox", refs: [], messages: [], actions: [{ name: "submit", allowed: true }], approvers: [], approvals: 0, required_approvals: 1, acceptance_criteria: [], last_activity: "" });
});
// Issue #276 AC-3, AC-4 and AC-5: default screen, navigation and changed-sync refresh.
it("opens on Inbox, returns to the originating tab and reloads changed syncs", async () => {
  render(App, {});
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
  await emit("sync", changedSync());
  await screen.findByRole("heading", { name: "Ready for you (nothing ready)" });
  expect(mocks.inbox).toHaveBeenCalledWith("repo");
});
// Issue #276 AC-5: an app write refreshes Inbox before returning from the plan.
it("reloads Inbox after submitting a plan", async () => {
  render(App, {});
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

const fm = (kind: string, id: number, over: Record<string, unknown> = {}) => ({ id, repository: "repo", kind, wake: false, message: "", reply: "", error: "", ...over });
// #264 AC-1, AC-2, AC-3: the box sends through the service, the events of the
// queue show the message and then the reply, and the conversation tab lists the log.
it("talks to the First mate on the Inbox and lists the conversation", async () => {
  render(App, {});
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  const box = screen.getByRole("textbox", { name: "Message to the First mate" });
  await fireEvent.input(box, { target: { value: "Plan an export" } });
  await fireEvent.keyDown(box, { key: "Enter" });
  expect(mocks.send).toHaveBeenCalledWith("repo", "Plan an export");

  const on = (event: unknown) => emit("firstmate", event);
  await on(fm("queued", 1, { message: "Plan an export" }));
  await on(fm("started", 1, { message: "Plan an export" }));
  await screen.findByText("Plan an export");
  expect(screen.getByText(/First mate is working/)).toBeTruthy();
  await on(fm("started", 9, { repository: "elsewhere", message: "other repo" }));
  expect(screen.queryByText("other repo")).toBeNull();
  mocks.inbox.mockClear();
  await on(fm("answered", 1, { message: "Plan an export", reply: "Drafted bfc-1aaa." }));
  await screen.findByText("Drafted bfc-1aaa.");
  await waitFor(() => expect(mocks.inbox).toHaveBeenCalled());

  mocks.log.mockResolvedValue([{ at: "2026-12-20T10:00:00Z", message: "Plan an export", reply: "Drafted bfc-1aaa.", error: "", events: [] }]);
  await fireEvent.click(screen.getByRole("button", { name: "Conversation" }));
  await waitFor(() => expect(mocks.log).toHaveBeenCalledWith("repo"));
  await screen.findByText("Drafted bfc-1aaa.", { selector: "p" });
  await fireEvent.click(screen.getByRole("button", { name: "Inbox" }));
  expect(screen.getByRole("textbox", { name: "Message to the First mate" })).toBeTruthy();
});

// #294, plan bfc-2rt2: the Tasks pane beside every view.
const ada = { name: "Ada", email: "ada@example.com" };
const mergeWork = (over: Record<string, unknown> = {}) => ({ repository: "repo", seq: 1, viewer: ada, plans: [
  { short_id: "bfc-aaaa", title: "Exports", state: "in-progress", phase: { name: "no-pull-request", message: "No pull request.", waits_on: [ada], command: "bfc run bfc-aaaa --background" }, tasks: [], steps: [] },
  { short_id: "bfc-bbbb", title: "Imports", state: "in-progress", phase: { name: "working", message: "In progress.", waits_on: [], command: "" }, tasks: [], steps: [] },
], ...over });
const pane = () => screen.queryByRole("complementary", { name: "Tasks" });
const rail = () => screen.queryByRole("button", { name: "Show the Tasks pane: 1 waiting for you, 1 working" });
const changedSync = () => ({ repository: "repo", ok: true, changed: true, error: "", conflict: false, at: new Date().toISOString() });
const resize = async (w: number) => { window.innerWidth = w; await fireEvent(window, new Event("resize")); };

// AC-8: the pane is beside the Inbox, the plan list, the conversation and an
// open plan; a click opens the plan and Copy puts its command on the clipboard.
it("shows the Tasks pane beside every view", async () => {
  mocks.work.mockResolvedValue(mergeWork());
  render(App, {});
  await screen.findByRole("button", { name: /bfc-aaaa Exports/ });
  expect(mocks.work).toHaveBeenCalledWith("repo");
  for (const tab of ["Plans", "Conversation", "Inbox"]) {
    await fireEvent.click(screen.getByRole("button", { name: tab }));
    expect(pane()).toBeTruthy();
  }
  await fireEvent.click(screen.getByRole("button", { name: "Copy bfc run bfc-aaaa --background" }));
  expect(mocks.copy).toHaveBeenCalledWith("bfc run bfc-aaaa --background");
  await fireEvent.click(screen.getByRole("button", { name: /bfc-aaaa Exports/ }));
  await screen.findByRole("button", { name: /Back/ });
  expect(mocks.plan).toHaveBeenCalledWith("repo", "bfc-aaaa");
  expect(pane()).toBeTruthy();
});

// AC-9: Hide leaves the rail with the two numbers, a click on it opens the
// pane, and both are kept.
it("hides the Tasks pane as a rail and keeps the choice", async () => {
  mocks.work.mockResolvedValue(mergeWork());
  render(App, {});
  await screen.findByRole("button", { name: /bfc-aaaa Exports/ });
  await fireEvent.click(screen.getByRole("button", { name: "Hide" }));
  expect(pane()).toBeNull();
  expect(mocks.setPaneOpen).toHaveBeenLastCalledWith(false);
  await fireEvent.click(rail()!);
  expect(pane()).toBeTruthy();
  expect(rail()).toBeNull();
  expect(mocks.setPaneOpen).toHaveBeenLastCalledWith(true);
});

it("starts with the rail when the pane was left hidden", async () => {
  mocks.work.mockResolvedValue(mergeWork());
  mocks.paneOpen.mockResolvedValue(false);
  render(App, {});
  await waitFor(() => expect(rail()).toBeTruthy());
  expect(pane()).toBeNull();
});

// AC-9: below 1400 pixels with a plan open the pane starts as the rail,
// opens over the content and closes with Escape; the kept choice stays.
it("opens the Tasks pane over a plan in a narrow window", async () => {
  mocks.work.mockResolvedValue(mergeWork());
  render(App, {});
  await screen.findByRole("button", { name: /bfc-aaaa Exports/ });
  await resize(1399);
  expect(pane()).toBeTruthy(); // no plan is open
  await fireEvent.click(screen.getByRole("button", { name: /bfc-aaaa Exports/ }));
  await screen.findByRole("button", { name: /Back/ });
  expect(pane()).toBeNull();
  await fireEvent.click(rail()!);
  expect(pane()!.classList.contains("over")).toBe(true);
  await fireEvent.keyDown(window, { key: "Escape" });
  expect(pane()).toBeNull();
  await resize(1400);
  expect(pane()!.classList.contains("over")).toBe(false);
  await resize(1399);
  expect(pane()).toBeNull();
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  expect(pane()).toBeTruthy();
  expect(mocks.setPaneOpen).not.toHaveBeenCalled();
});

// The pane reloads with the app, never goes back to an older answer, and a
// bfc without the command leaves the rest of the app alone.
it("keeps the newest work and shows a failure only in the pane", async () => {
  mocks.work.mockResolvedValue(mergeWork({ seq: 5 }));
  render(App, {});
  await screen.findByRole("button", { name: /bfc-aaaa Exports/ });
  const changed = () => emit("sync", changedSync());
  mocks.work.mockResolvedValue(mergeWork({ seq: 4, plans: [] }));
  await changed();
  await waitFor(() => expect(mocks.work).toHaveBeenCalledTimes(2));
  await new Promise((r) => setTimeout(r));
  expect(screen.getByRole("button", { name: /bfc-aaaa Exports/ })).toBeTruthy();
  mocks.work.mockRejectedValue(new Error('unknown command "work" for "bfc"'));
  await changed();
  expect((await screen.findByRole("alert")).textContent).toContain("bfc update");
  expect(screen.getByRole("heading", { name: "Ready for you (1)" })).toBeTruthy();
});

// AC-10: a change the loop saw shows without a sync and without a click; the
// answer of another repository does not.
it("follows the work event", async () => {
  mocks.work.mockResolvedValue(mergeWork());
  render(App, {});
  await screen.findByRole("button", { name: /bfc-aaaa Exports/ });
  const on = (event: unknown) => emit("work", event);
  await on(mergeWork({ repository: "elsewhere", seq: 8, plans: [] }));
  await on(mergeWork({ seq: 2, plans: [{ short_id: "bfc-cccc", title: "Refunds", state: "approved", phase: { name: "queued", message: "Next.", waits_on: [], command: "" }, tasks: [], steps: [] }] }));
  await screen.findByRole("button", { name: /bfc-cccc Refunds/ });
  expect(screen.queryByRole("button", { name: /bfc-aaaa Exports/ })).toBeNull();
  expect(mocks.work).toHaveBeenCalledTimes(1);
});

// AC-8: a click in the pane while a plan is open leaves that plan as going
// back does: its Claude turn stops, and nothing typed or running on it is
// left on the next one.
const detail = (short_id: string, title: string) => ({ id: short_id, short_id, title, state: "in-review", author: { name: "Ben", email: "ben@example.com" }, viewer: ada, labels: [], intent: "## Problem", plan: "## Context\n\nText", refs: [], messages: [], actions: [{ name: "approve", allowed: true }], approvers: [], approvals: 0, required_approvals: 1, acceptance_criteria: [], last_activity: "" });
async function openExports() {
  mocks.work.mockResolvedValue(mergeWork());
  mocks.plan.mockImplementation(async (_: string, id: string) => detail(id, id === "bfc-aaaa" ? "Exports" : "Imports"));
  render(App, {});
  await fireEvent.click(await screen.findByRole("button", { name: /bfc-aaaa Exports/ }));
  await screen.findByRole("heading", { name: "Exports" });
}

it("leaves the open plan when the pane opens another", async () => {
  await openExports();
  for (const box of screen.getAllByRole("textbox")) await fireEvent.input(box, { target: { value: "for Exports" } });
  await emit("turn", { plan: "bfc-aaaa", question: "01Q", kind: "started", text: "", error: "" });
  await screen.findAllByTitle(/Claude is answering/);

  // The same plan again keeps what is typed.
  await fireEvent.click(screen.getByRole("button", { name: /bfc-aaaa Exports/ }));
  await new Promise((r) => setTimeout(r));
  expect(screen.getAllByDisplayValue("for Exports").length).toBeGreaterThan(0);
  expect(mocks.stopAnswer).not.toHaveBeenCalled();

  await fireEvent.click(screen.getByRole("button", { name: /bfc-bbbb Imports/ }));
  await screen.findByRole("heading", { name: "Imports" });
  expect(mocks.stopAnswer).toHaveBeenCalledWith("bfc-aaaa");
  expect(screen.queryAllByDisplayValue("for Exports")).toEqual([]);
  expect(screen.queryAllByTitle(/Claude is answering/)).toEqual([]);
});

// A reload of the plan that was open must not bring it back.
it("keeps the plan opened last when an older read ends later", async () => {
  await openExports();
  let late = (_: unknown) => {};
  mocks.plan.mockImplementationOnce(() => new Promise((r) => (late = r)));
  await emit("sync", changedSync());
  await waitFor(() => expect(mocks.plan).toHaveBeenCalledTimes(2));
  await fireEvent.click(screen.getByRole("button", { name: /bfc-bbbb Imports/ }));
  await screen.findByRole("heading", { name: "Imports" });
  late(detail("bfc-aaaa", "Exports"));
  await new Promise((r) => setTimeout(r));
  expect(screen.getByRole("heading", { name: "Imports" })).toBeTruthy();
});

it("says in the pane why another plan did not open", async () => {
  await openExports();
  mocks.plan.mockRejectedValueOnce(new Error("no plan bfc-bbbb"));
  await fireEvent.click(screen.getByRole("button", { name: /bfc-bbbb Imports/ }));
  expect((await screen.findByRole("alert")).textContent).toContain("no plan bfc-bbbb");
  expect(screen.getByRole("heading", { name: "Exports" })).toBeTruthy();
  expect(mocks.stopAnswer).not.toHaveBeenCalled();
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  expect(screen.queryByRole("alert")).toBeNull();
});

// AC-4: the window shows bfc's text alone, in every place.
it("shows a refusal of bfc without words before it", async () => {
  const refusal = "bfc-pn69 cannot be submitted; fix plan.md with bfc edit bfc-pn69:\n  plan.md missing section \"## Approach\"";
  mocks.submit.mockRejectedValue(new Error(refusal));
  render(App, {});
  await fireEvent.click(await screen.findByRole("button", { name: /Review.*bfc-pn69/ }));
  await fireEvent.click(await screen.findByRole("button", { name: "Submit" }));
  expect((await screen.findByRole("alert")).textContent).toBe(refusal);
  await fireEvent.click(screen.getByRole("button", { name: /Back/ }));
  mocks.inbox.mockRejectedValue(new Error("no plans ref"));
  await emit("sync", changedSync());
  expect((await screen.findByRole("alert")).textContent).toBe("no plans ref");
});

it("tells the app when the window has the focus", async () => {
  render(App, {});
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  await fireEvent(window, new Event("blur"));
  expect(mocks.focused).toHaveBeenLastCalledWith(false);
  await fireEvent(window, new Event("focus"));
  expect(mocks.focused).toHaveBeenLastCalledWith(true);
});

// Plan bfc-efwv T-2: a new version shows a button in every view, one click
// installs it, progress shows, running turns are named before the restart and
// a failure offers the release page.
const upToDate = { phase: "none" as const, version: "", percent: 0, error: "", running: [], releaseURL: "https://example.com/releases" };
function updates(state: object) {
  let tell = (_: UpdateState) => {};
  const bridge = {
    Update: vi.fn(async (): Promise<UpdateState> => ({ ...upToDate, ...state })),
    InstallUpdate: vi.fn(async () => {}),
    RestartToUpdate: vi.fn(async () => {}),
    on: (listener: (state: UpdateState) => void) => ((tell = listener), () => {}),
  };
  window.updates = bridge;
  onTestFinished(() => void delete window.updates);
  return { ...bridge, say: (change: Partial<UpdateState>) => act(async () => tell({ ...upToDate, version: "2.0.0", ...change })) };
}

it("offers an update, shows its progress and names what the restart ends", async () => {
  const update = updates({ phase: "available", version: "2.0.0" });
  render(App, {});
  const button = await screen.findByRole("button", { name: "Update to 2.0.0 and restart" });
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  await fireEvent.click(screen.getByRole("button", { name: /Review.*bfc-pn69/ }));
  await screen.findByRole("button", { name: /Back/ });
  expect(update.InstallUpdate).not.toHaveBeenCalled();
  await fireEvent.click(button);
  expect(update.InstallUpdate).toHaveBeenCalledOnce();

  await update.say({ phase: "downloading", percent: 45 });
  expect(screen.getByRole("progressbar").getAttribute("value")).toBe("45");
  expect(screen.queryByRole("button", { name: /Update to/ })).toBeNull();

  await update.say({ phase: "ready", running: ["Claude's answer on bfc-pn69"] });
  expect(screen.getByRole("region", { name: "Update" }).textContent).toContain("Restarting ends Claude's answer on bfc-pn69.");
  expect(update.RestartToUpdate).not.toHaveBeenCalled();
  await fireEvent.click(screen.getByRole("button", { name: "Restart now" }));
  expect(update.RestartToUpdate).toHaveBeenCalledOnce();

  await update.say({ phase: "available", error: "sha512 checksum mismatch" });
  expect(screen.getByRole("alert").textContent).toContain("sha512 checksum mismatch");
  expect(screen.getByRole("link", { name: "Release page" }).getAttribute("href")).toBe("https://example.com/releases");
  expect(screen.getByRole("button", { name: "Update to 2.0.0 and restart" })).toBeTruthy();
  expect(screen.getByRole("button", { name: /Back/ })).toBeTruthy();
});

it("shows nothing about updates while there is none", async () => {
  const update = updates({});
  render(App, {});
  await screen.findByRole("heading", { name: "Ready for you (1)" });
  expect(update.Update).toHaveBeenCalled();
  expect(screen.queryByRole("region", { name: "Update" })).toBeNull();
});
