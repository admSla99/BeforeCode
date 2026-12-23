import { beforeEach, describe, expect, it } from "vitest";
import { ben, bfc, calls, emit, resetWindow, settle, showApp, synced, updates } from "../../../test/window";
import { fireEvent, screen, within } from "../../../test/render";

// Plan bfc-5gmf: the window with the plans at the left.
beforeEach(resetWindow);

const list = () => screen.getByRole("navigation", { name: "Plans" });
/** listed is each group with its rows, as they read. */
const listed = () => within(list()).getAllByRole("region").map((g) => [g.getAttribute("aria-label"), ...within(g).getAllByRole("button").map((b) => b.textContent!.trim())]);
const plan = (name: string | RegExp) => within(list()).getByRole("button", { name });
const click = (element: Element) => fireEvent.click(element);
const key = (name: string, element: Element = document.activeElement!) => fireEvent.keyDown(element, { key: name });

describe("the list", () => {
  // AC-1
  it("opens on the conversation with the plans beside it", async () => {
    await showApp();
    expect(plan("First mate").getAttribute("aria-current")).toBe("page");
    expect(listed()).toEqual([["Working", "Exports 0/1 Tasks done"], ["Waits for others", "Imports"]]);
    for (const role of ["tab", "table", "complementary"]) expect(screen.queryByRole(role)).toBeNull();
  });

  it("opens a plan and leads back to the First mate", async () => {
    await showApp();
    await click(plan("Imports"));
    await screen.findByRole("heading", { name: "Imports" });
    expect(calls.Plan).toHaveBeenCalledWith("C:/work/shop", "bfc-bbbb");
    expect(plan("Imports").getAttribute("aria-current")).toBe("page");
    expect(plan("First mate").getAttribute("aria-current")).toBeNull();
    await click(plan("First mate"));
    expect(screen.queryByRole("heading", { name: "Imports", level: 2 })).toBeNull();
    expect(plan("First mate").getAttribute("aria-current")).toBe("page");
  });

  it("counts what waits in the conversation and on a plan", async () => {
    const question = { short_id: "bfc-bbbb", title: "Imports", body: "Which?", author: ben };
    bfc.inbox = { questions: [{ ...question, id: "01A" }, { ...question, id: "01B" }], merges: [{ short_id: "bfc-aaaa", pr: 7 }] };
    await showApp();
    expect(plan(/^First mate/).textContent).toBe("First mate 3 things wait for you");
    expect(plan(/^Imports/).textContent).toBe("Imports 2 open Questions");
  });

  it("follows the work and a sync that brings changes, and keeps the newest", async () => {
    await showApp();
    await emit("work", { repository: "elsewhere", seq: 1e9, viewer: ben, plans: [] });
    expect(listed()).toHaveLength(2);
    const queued = { short_id: "bfc-cccc", title: "Refunds", state: "approved", phase: { name: "queued", message: "", waits_on: [], command: "" }, tasks: [], steps: [] };
    await emit("work", { repository: "C:/work/shop", seq: 1e6, viewer: ben, plans: [queued] });
    expect(listed()).toEqual([["Working", "Refunds Queued"]]);
    await emit("work", { repository: "C:/work/shop", seq: 5, viewer: ben, plans: [] });
    expect(listed()).toEqual([["Working", "Refunds Queued"]]);
    bfc.inbox = { reviews: [{ short_id: "bfc-bbbb", title: "Imports" }] };
    await emit("sync", synced({ changed: true }));
    await settle();
    expect(listed()).toContainEqual(["Waits for you", "Imports"]);
  });

  it("says that bfc is too old for the work and still lists the plans", async () => {
    calls.Work.mockImplementation(() => Promise.reject(new Error('unknown command "work" for "bfc"')));
    await showApp();
    expect(within(list()).getByRole("alert").textContent).toContain("bfc update");
    expect(listed().map(([name]) => name)).toEqual(["Working", "Waits for others"]);
  });

  it("says why a plan did not open and keeps the open one", async () => {
    await showApp();
    await click(plan("Imports"));
    calls.Plan.mockRejectedValueOnce(new Error("no plan bfc-aaaa"));
    await click(plan(/^Exports/));
    expect((await screen.findByRole("alert")).textContent).toBe("no plan bfc-aaaa");
    expect(screen.getByRole("heading", { name: "Imports" })).toBeTruthy();
    expect(calls.StopAnswer).not.toHaveBeenCalled();
    await click(plan("First mate"));
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

// What the window did with the Tasks pane beside an open plan (#294).
describe("an open plan", () => {
  const typed = () => screen.queryAllByDisplayValue("for Imports");

  it("is left when another one opens: its turn of Claude stops and nothing typed stays", async () => {
    await showApp();
    await click(plan("Imports"));
    await fireEvent.input(screen.getByRole("textbox", { name: "Comment" }), { target: { value: "for Imports" } });
    await emit("turn", { plan: "bfc-bbbb", question: "01Q", kind: "started", text: "", error: "" });
    expect(screen.getAllByTitle(/Claude is answering/).length).toBeGreaterThan(0);
    // The same plan again keeps what is typed.
    await click(plan("Imports"));
    await settle();
    expect(typed()).toHaveLength(1);
    expect(calls.StopAnswer).not.toHaveBeenCalled();
    await click(plan(/^Exports/));
    await screen.findByRole("heading", { name: "Exports" });
    expect(calls.StopAnswer).toHaveBeenCalledWith("bfc-bbbb");
    expect([typed().length, screen.queryAllByTitle(/Claude is answering/).length]).toEqual([0, 0]);
  });

  it("stays the one opened last when an older read ends later", async () => {
    await showApp();
    await click(plan("Imports"));
    let late = (_: unknown) => {};
    calls.Plan.mockImplementationOnce(() => new Promise((r) => (late = r)));
    await emit("sync", synced({ changed: true }));
    await settle();
    expect(calls.Plan).toHaveBeenCalledTimes(2);
    await click(plan(/^Exports/));
    await screen.findByRole("heading", { name: "Exports" });
    late({ ...bfc.plans[1], refs: [], messages: [] });
    await settle();
    expect(screen.getByRole("heading", { name: "Exports" })).toBeTruthy();
  });

  it("stays with bfc's reason alone above it when a reload fails, until one works", async () => {
    await showApp();
    await click(plan("Imports"));
    calls.Inbox.mockRejectedValueOnce(new Error("no plans ref"));
    await emit("sync", synced({ changed: true }));
    expect((await screen.findByRole("alert")).textContent).toBe("no plans ref");
    expect(screen.getByRole("heading", { name: "Imports" })).toBeTruthy();
    expect(listed()).toHaveLength(2);
    await emit("sync", synced({ changed: true }));
    await settle();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

// AC-7
describe("the search", () => {
  it("finds a plan done long ago and opens it from the keyboard", async () => {
    bfc.plans.push({ short_id: "bfc-dddd", title: "Old payments", state: "done", last_activity: "2020-01-01T00:00:00Z" });
    await showApp();
    expect(within(list()).queryByText("Old payments")).toBeNull();
    const field = screen.getByRole("searchbox", { name: "Find a plan" });
    field.focus();
    await fireEvent.input(field, { target: { value: "PAY" } });
    expect(listed()).toEqual([["Found", "Old payments Done"]]);
    await key("Enter");
    await screen.findByRole("heading", { name: "Old payments" });
    expect(listed().map(([name]) => name)).toEqual(["Working", "Waits for others"]);
    expect(document.activeElement).toBe(field);
  });

  it("finds a Short ID, says when there is none, and ends with Escape", async () => {
    await showApp();
    const field = screen.getByRole("searchbox", { name: "Find a plan" });
    await fireEvent.input(field, { target: { value: "bbbb" } });
    expect(listed()).toEqual([["Found", "Imports In review"]]);
    await click(plan(/Imports/));
    await screen.findByRole("heading", { name: "Imports" });
    expect(document.activeElement).toBe(field);
    await fireEvent.input(field, { target: { value: "nothing" } });
    expect(within(list()).getByText("No plans found")).toBeTruthy();
    await key("Enter", field);
    await key("Escape", field);
    expect(listed().map(([name]) => name)).toEqual(["Working", "Waits for others"]);
    expect(calls.Plan).toHaveBeenCalledTimes(1);
  });
});

describe("the menu of the repository", () => {
  const button = (name = "shop") => screen.getByRole("button", { name });
  const menu = () => screen.queryByRole("group", { name: "Repository" });
  const inMenu = (name: string | RegExp) => within(menu()!).getByRole("button", { name });

  // AC-8
  it("opens one of the last repositories", async () => {
    bfc.repositories = ["C:/work/shop", "C:/work/web"];
    await showApp();
    expect(calls.RememberRepository).toHaveBeenCalledWith("C:/work/shop");
    await click(button());
    expect(inMenu(/^shop/).getAttribute("aria-current")).toBe("true");
    await click(inMenu(/^web/));
    await settle();
    expect(calls.OpenRepository).toHaveBeenLastCalledWith("C:/work/web");
    expect(button("web")).toBeTruthy();
    expect(menu()).toBeNull();
    expect(calls.RememberRepository).toHaveBeenLastCalledWith("C:/work/web");
  });

  it("says that a repository is gone and keeps the open one", async () => {
    bfc.repositories = ["C:/work/shop", "C:/work/web"];
    await showApp();
    calls.Plans.mockRejectedValueOnce(new Error("C:/work/web is not there any more"));
    await click(button());
    await click(inMenu(/^web/));
    expect(within(menu()!).getByRole("alert").textContent).toBe("C:/work/web is not there any more");
    expect(button()).toBeTruthy();
    expect(listed()).toHaveLength(2);
    expect(calls.OpenRepository).toHaveBeenCalledTimes(1);
  });

  it("opens another folder, and a cancelled choice changes nothing", async () => {
    await showApp();
    calls.ChooseRepository.mockResolvedValueOnce("").mockResolvedValueOnce("/home/ada/web");
    await click(button());
    await click(inMenu("Open repository…"));
    await settle();
    expect(calls.OpenRepository).toHaveBeenCalledTimes(1);
    await click(button());
    await click(inMenu("Open repository…"));
    await settle();
    expect(button("web")).toBeTruthy();
  });

  // AC-9
  it("shows a failed sync as a word, with its reason and Sync now in the menu", async () => {
    await showApp();
    await emit("sync", synced());
    expect(screen.queryByText("Not synced")).toBeNull();
    await emit("sync", synced({ ok: false, error: "could not resolve host github.com" }));
    expect(button("shop Not synced")).toBeTruthy();
    await click(button("shop Not synced"));
    expect(within(menu()!).getByText("sync failed: could not resolve host github.com")).toBeTruthy();
    expect(within(menu()!).getByText("bfc v1.2.3")).toBeTruthy();
    await click(inMenu("Sync now"));
    expect(calls.SyncNow).toHaveBeenCalledWith("C:/work/shop");
    await emit("sync", synced());
    expect(within(menu()!).getByText(/^synced/)).toBeTruthy();
    // Reading goes on.
    await click(plan("Imports"));
    expect(await screen.findByRole("heading", { name: "Imports" })).toBeTruthy();
  });

  it("says when nobody else works on the plans", async () => {
    bfc.inbox = { work: { alone: true } };
    await showApp();
    await click(button());
    expect(within(menu()!).getByText("Working alone")).toBeTruthy();
    bfc.inbox = {};
    await emit("sync", synced({ changed: true }));
    await settle();
    expect(within(menu()!).queryByText("Working alone")).toBeNull();
  });

  // AC-14
  it("closes with Escape and gives the focus back, and with a click elsewhere", async () => {
    await showApp();
    await click(button());
    inMenu("Sync now").focus();
    await key("Escape");
    expect(menu()).toBeNull();
    expect(document.activeElement).toBe(button());
    await click(button());
    await fireEvent(document.body, new MouseEvent("pointerdown", { bubbles: true }));
    expect(menu()).toBeNull();
  });
});

// AC-12
describe("without content", () => {
  it("says where to get bfc", async () => {
    bfc.status = { found: false, version: "", error: "bfc was not found on PATH.", installURL: "https://example.com/install" };
    await showApp();
    expect(screen.getByRole("alert").textContent).toContain("bfc was not found on PATH.");
    expect(screen.getByRole("link").getAttribute("href")).toBe("https://example.com/install");
    expect(screen.queryAllByRole("button")).toEqual([]);
  });

  it("offers to open a repository when there is none", async () => {
    Object.assign(bfc, { last: "", repositories: [] });
    await showApp();
    expect(screen.getByRole("heading", { name: "Open a repository to begin" })).toBeTruthy();
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Open repository…"]);
    calls.ChooseRepository.mockResolvedValueOnce("C:/work/shop");
    await click(screen.getByRole("button"));
    await settle();
    expect(listed()).toHaveLength(2);
  });

  it("shows bfc's text for a folder that is no clone, and does not offer it again", async () => {
    calls.Plans.mockRejectedValue(new Error("not a git repository"));
    await showApp();
    const page = within(screen.getByRole("main"));
    expect(page.getByRole("alert").textContent).toBe("not a git repository");
    expect(page.getAllByRole("button").map((b) => b.textContent)).toEqual(["Open repository…"]);
    expect(calls.RememberRepository).not.toHaveBeenCalled();
  });
});

it("tells the app when the window has the focus", async () => {
  await showApp();
  await fireEvent(window, new Event("blur"));
  expect(calls.SetFocused).toHaveBeenLastCalledWith(false);
  await fireEvent(window, new Event("focus"));
  expect(calls.SetFocused).toHaveBeenLastCalledWith(true);
});

// Plan bfc-efwv T-2: one click installs a new version, running turns are named
// before the restart and a failure offers the release page.
describe("an update", () => {
  it("is offered under the list, shows its progress and names what the restart ends", async () => {
    const update = updates({ phase: "available" });
    await showApp();
    await click(plan("Imports"));
    expect(update.InstallUpdate).not.toHaveBeenCalled();
    await click(screen.getByRole("button", { name: "Update to 2.0.0 and restart" }));
    expect(update.InstallUpdate).toHaveBeenCalledOnce();
    await update.say({ phase: "downloading", percent: 45 });
    expect(screen.getByRole("progressbar").getAttribute("value")).toBe("45");
    expect(screen.queryByRole("button", { name: /Update to/ })).toBeNull();
    await update.say({ phase: "ready", running: ["Claude's answer on bfc-bbbb"] });
    expect(screen.getByRole("region", { name: "Update" }).textContent).toContain("Restarting ends Claude's answer on bfc-bbbb.");
    expect(update.RestartToUpdate).not.toHaveBeenCalled();
    await click(screen.getByRole("button", { name: "Restart now" }));
    expect(update.RestartToUpdate).toHaveBeenCalledOnce();
    await update.say({ phase: "available", error: "sha512 checksum mismatch" });
    expect(screen.getByRole("alert").textContent).toContain("sha512 checksum mismatch");
    expect(screen.getByRole("link", { name: "Release page" }).getAttribute("href")).toBe("https://example.com/releases");
    expect(screen.getByRole("button", { name: "Update to 2.0.0 and restart" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Imports" })).toBeTruthy();
  });

  it("is offered without a repository too, and shows nothing while there is none", async () => {
    Object.assign(bfc, { last: "", repositories: [] });
    const update = updates({ phase: "none" });
    await showApp();
    expect(update.Update).toHaveBeenCalled();
    expect(screen.queryByRole("region", { name: "Update" })).toBeNull();
    await update.say({ phase: "available" });
    expect(screen.getByRole("button", { name: "Update to 2.0.0 and restart" })).toBeTruthy();
  });
});
