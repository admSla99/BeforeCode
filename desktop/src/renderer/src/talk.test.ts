import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada, ben, bfc, calls, emit, firstmate, resetWindow, settle, showApp } from "../../../test/window";
import { fireEvent, screen, within } from "../../../test/render";
import { wakeMessage } from "./lib/conversation";

// Plan bfc-5gmf: the conversation with the First mate as the start screen.
beforeEach(resetWindow);
afterEach(() => vi.restoreAllMocks());

const talk = () => screen.getByRole("log", { name: "Conversation with the First mate" });
const said = () => within(talk()).queryAllByRole("article").map((a) => [...a.querySelectorAll("p")].map((p) => p.textContent).filter((t) => !/\d{4}/.test(t!)).join(" / "));
const box = () => screen.getByRole("textbox", { name: "Message to the First mate" }) as HTMLTextAreaElement;
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const turn = (n: number, over: object = {}) => ({ at: new Date(Date.UTC(2026, 11, 1, 0, n)).toISOString(), message: `message ${n}`, reply: `reply ${n}`, ...over });
async function send(text: string) {
  await fireEvent.input(box(), { target: { value: text } });
  await fireEvent.keyDown(box(), { key: "Enter" });
}

// AC-5
describe("the conversation", () => {
  it("shows the log in its order, with what the First mate did in a fold", async () => {
    bfc.log = [turn(1, { events: [{ kind: "text", text: "Thinking." }, { kind: "tool_use", tool: "Bash" }, { kind: "result", text: "reply 1" }] }), turn(2, { reply: "", error: "rate limited" })];
    await showApp();
    expect(said()).toEqual(["message 1 / reply 1", "message 2"]);
    expect(within(talk()).getByRole("alert").textContent).toBe("rate limited");
    const fold = talk().querySelector("details")!;
    expect(fold.open).toBe(false);
    expect(fold.querySelector("summary")!.textContent).toMatch(/2026.* · 2 steps$/);
    expect([...fold.querySelectorAll("li")].map((li) => li.textContent)).toEqual(["Thinking.", "ran Bash"]);
  });

  it("sends the text exactly as typed, shows it at once and then its reply once", async () => {
    bfc.log = [turn(1)];
    await showApp();
    await fireEvent.input(box(), { target: { value: "  Plan an export\nas CSV " } });
    await fireEvent.keyDown(box(), { key: "Enter", shiftKey: true });
    expect(calls.SendToFirstmate).not.toHaveBeenCalled();
    await fireEvent.keyDown(box(), { key: "Enter" });
    const message = "  Plan an export\nas CSV ";
    expect(calls.SendToFirstmate).toHaveBeenCalledWith("C:/work/shop", message);
    expect(box().value).toBe("");
    await emit("firstmate", firstmate("queued", 1, { message }));
    expect(said()).toEqual(["message 1 / reply 1", `${message} / Waits for its turn`]);
    await emit("firstmate", firstmate("started", 1, { message }));
    expect(screen.getByText("First mate is working…")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Send" })).toBeNull();
    bfc.log = [turn(1), { at: new Date(Date.now() + 1000).toISOString(), message, reply: "Drafted bfc-cccc." }];
    calls.Inbox.mockClear();
    await emit("firstmate", firstmate("answered", 1, { message, reply: "Drafted bfc-cccc." }));
    await settle();
    expect(said()).toEqual(["message 1 / reply 1", `${message} / Drafted bfc-cccc.`]);
    expect(screen.queryByText("First mate is working…")).toBeNull();
    expect(calls.Inbox).toHaveBeenCalled(); // a turn may have written plans
  });

  it("stops the running turn only, and a message sent meanwhile goes next", async () => {
    await showApp();
    await emit("firstmate", firstmate("started", 1, { message: "one" }));
    await send("two");
    expect(calls.SendToFirstmate).toHaveBeenCalledWith("C:/work/shop", "two");
    await emit("firstmate", firstmate("queued", 2, { message: "two" }));
    expect(screen.getByText("First mate is working… 1 message waits.")).toBeTruthy();
    await fireEvent.click(button("Stop the First mate"));
    expect(calls.StopFirstmate).toHaveBeenCalledOnce();
    await emit("firstmate", firstmate("stopped", 1, { message: "one" }));
    await emit("firstmate", firstmate("started", 2, { message: "two" }));
    await settle();
    expect(said()).toEqual(["one / Stopped.", "two"]);
    expect(button("Stop the First mate")).toBeTruthy();
  });

  it("shows a wake only when it has something to say, and nothing of another repository", async () => {
    await showApp();
    await emit("firstmate", firstmate("started", 1, { wake: true }));
    expect(said()).toEqual([]);
    expect(screen.getByText("First mate is working…")).toBeTruthy();
    await emit("firstmate", firstmate("idle", 1, { wake: true }));
    expect(screen.queryByText("First mate is working…")).toBeNull();
    await emit("firstmate", firstmate("answered", 2, { wake: true, reply: "Ben answered." }));
    await emit("firstmate", firstmate("started", 9, { repository: "elsewhere", message: "other" }));
    expect(said()).toEqual(["Ben answered."]);
  });

  // The window hears of a wake about a second after its turn began.
  it("shows the reply of a wake once when the log has it too", async () => {
    await showApp();
    const began = Date.now() - 900;
    const event = (kind: string, over: object = {}) => firstmate(kind, 1, { wake: true, at: new Date(began).toISOString(), ...over });
    await emit("firstmate", event("started"));
    bfc.log = [{ at: new Date(began + 200).toISOString(), message: wakeMessage, reply: "Ben answered." }];
    await emit("firstmate", event("answered", { reply: "Ben answered." }));
    await settle();
    expect(said()).toEqual(["Ben answered."]);
  });

  it("gives the focus to the text box after Stop, whose button goes", async () => {
    await showApp();
    await emit("firstmate", firstmate("started", 1, { message: "one" }));
    button("Stop the First mate").focus();
    await fireEvent.click(button("Stop the First mate"));
    await emit("firstmate", firstmate("stopped", 1, { message: "one" }));
    expect(document.activeElement).toBe(box());
  });

  it("keeps the text and says why when it was not sent", async () => {
    calls.SendToFirstmate.mockRejectedValue(new Error("the app is closing"));
    await showApp();
    await send(" hello ");
    expect((await screen.findByRole("alert")).textContent).toBe("the app is closing");
    expect(box().value).toBe(" hello ");
    await send("   ");
    expect(calls.SendToFirstmate).toHaveBeenCalledOnce();
  });

  it("says when the log cannot be read, and the cards still show", async () => {
    calls.FirstmateLog.mockRejectedValue(new Error("the log is broken"));
    bfc.inbox = { merges: [{ short_id: "bfc-aaaa", title: "Exports", pr: 7 }] };
    await showApp();
    expect(screen.getByRole("alert").textContent).toBe("the log is broken");
    expect(screen.getByRole("group", { name: "Pull request #7" })).toBeTruthy();
  });

  // The text box is on every page; sending leads to the conversation.
  it("sends from a plan and shows the conversation", async () => {
    await showApp();
    await fireEvent.click(button("Imports"));
    await screen.findByRole("heading", { name: "Imports" });
    await send("Why this way?");
    await settle();
    expect(calls.SendToFirstmate).toHaveBeenCalledWith("C:/work/shop", "Why this way?");
    expect(button("First mate").getAttribute("aria-current")).toBe("page");
    expect(document.activeElement).toBe(box());
  });

  // AC-12
  it("says what to do without plans, with the text box ready", async () => {
    Object.assign(bfc, { plans: [], work: { viewer: ada, plans: [] } });
    await showApp();
    expect(screen.getByRole("heading", { name: "No plans yet" })).toBeTruthy();
    expect(document.activeElement).toBe(box());
  });
});

// AC-6; jsdom lays nothing out, so here each turn is 100 high in a window of 400.
describe("a long conversation", () => {
  const scroller = () => talk().closest<HTMLElement>(".overflow-y-auto")!;
  beforeEach(() => {
    const height = (el: Element) => el.querySelectorAll("article").length * 100;
    vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (this: Element) {
      return height(this);
    });
    vi.spyOn(Element.prototype, "clientHeight", "get").mockReturnValue(400);
    bfc.log = Array.from({ length: 500 }, (_, i) => turn(i + 1));
  });
  const scrollTo = async (top: number) => {
    scroller().scrollTop = top;
    await fireEvent(scroller(), new Event("scroll"));
  };

  it("opens at its end with the last 50 turns and shows earlier ones in place", async () => {
    await showApp();
    expect(said()).toHaveLength(50);
    expect(said().at(-1)).toBe("message 500 / reply 500");
    expect(scroller().scrollTop).toBe(5000);
    await scrollTo(20);
    await fireEvent.click(button("Show earlier messages"));
    expect(said()).toHaveLength(100);
    expect(said()[0]).toBe("message 401 / reply 401");
    expect(scroller().scrollTop).toBe(5020);
  });

  it("follows its end, but not while one reads above it", async () => {
    await showApp();
    await scrollTo(4590);
    await emit("firstmate", firstmate("answered", 1, { wake: true, reply: "News." }));
    expect(scroller().scrollTop).toBe(5000);
    await scrollTo(1000);
    await emit("firstmate", firstmate("answered", 2, { wake: true, reply: "More." }));
    await settle();
    expect(scroller().scrollTop).toBe(1000);
    await emit("firstmate", firstmate("queued", 3, { message: "mine" }));
    expect(scroller().scrollTop).toBe(5000);
  });
});

const question = (id: string, over: object = {}) => ({ short_id: "bfc-bbbb", title: "Imports", id, at: `2026-12-2${id.at(-1)}T10:00:00Z`, body: `Question ${id}?`, author: ben, options: ["Per user", " Per repository"], recommended: "Per user", grill: true, ...over });
const cards = (name: string | RegExp) => screen.queryAllByRole("group", { name });

// AC-4
describe("a Question", () => {
  it("records exactly the option that is clicked", async () => {
    bfc.inbox = { questions: [question("01")] };
    await showApp();
    const [card] = cards("Question on Imports");
    const choices = within(within(card).getByRole("group", { name: "Choices" })).getAllByRole("button");
    expect(choices.map((b) => b.textContent)).toEqual(["Per user Recommended", " Per repository"]);
    for (const b of choices) expect(b.getAttribute("aria-pressed")).toBeNull();
    bfc.inbox = {};
    await fireEvent.click(choices[1]);
    expect(calls.AnswerQuestion).toHaveBeenCalledWith("C:/work/shop", "01", " Per repository");
    await settle();
    expect(cards(/^Question/)).toEqual([]);
  });

  it("records an own answer word for word", async () => {
    bfc.inbox = { questions: [question("01", { options: [], recommended: "" })] };
    await showApp();
    expect(screen.queryByRole("group", { name: "Choices" })).toBeNull();
    const field = screen.getByRole("textbox", { name: "Your own answer" });
    expect((button("Answer") as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.input(field, { target: { value: " Per  organization " } });
    await fireEvent.click(button("Answer"));
    expect(calls.AnswerQuestion).toHaveBeenCalledWith("C:/work/shop", "01", " Per  organization ");
  });

  it("offers Skip only on a Question of a Grill, and says who asked another one", async () => {
    bfc.inbox = { questions: [question("01")] };
    await showApp();
    expect(cards("Question on Imports")[0].textContent).toContain("Imports· Grill");
    await fireEvent.click(button("Skip"));
    expect(calls.SkipQuestion).toHaveBeenCalledWith("C:/work/shop", "01");
    bfc.inbox = { questions: [question("02", { grill: false })] };
    await emit("firstmate", firstmate("answered", 1, { wake: true, reply: "" }));
    await settle();
    expect(cards("Question on Imports")[0].textContent).toContain("Imports· from Ben");
    expect(screen.queryByRole("button", { name: "Skip" })).toBeNull();
  });

  it("stays with bfc's reason and what was typed when bfc refuses", async () => {
    bfc.inbox = { questions: [question("01")] };
    calls.AnswerQuestion.mockRejectedValue(new Error("01 is already answered or skipped"));
    await showApp();
    const field = screen.getByRole("textbox", { name: "Your own answer" }) as HTMLInputElement;
    await fireEvent.input(field, { target: { value: "Both" } });
    await fireEvent.click(button("Answer"));
    expect((await screen.findByRole("alert")).textContent).toBe("01 is already answered or skipped");
    expect(field.value).toBe("Both");
  });

  it("stays after a refusal when another clone answered it, until it is dismissed", async () => {
    bfc.inbox = { questions: [question("01")] };
    calls.AnswerQuestion.mockImplementation(() => {
      bfc.inbox = {};
      return Promise.reject(new Error("01 is already answered or skipped"));
    });
    await showApp();
    await fireEvent.input(screen.getByRole("textbox", { name: "Your own answer" }), { target: { value: "Both" } });
    await fireEvent.click(button("Answer"));
    await settle();
    expect(screen.getByRole("alert").textContent).toBe("01 is already answered or skipped");
    expect(screen.getByDisplayValue("Both")).toBeTruthy();
    expect(document.activeElement).not.toBe(box());
    await fireEvent.click(button("Dismiss"));
    expect(cards(/^Question/)).toEqual([]);
  });

  it("keeps what was typed when it becomes the oldest", async () => {
    bfc.inbox = { questions: [question("01"), question("02")] };
    await showApp();
    await fireEvent.click(button("1 more Question follows"));
    await fireEvent.input(within(cards(/^Question/)[1]).getByRole("textbox"), { target: { value: "Both" } });
    bfc.inbox = { questions: [question("02")] };
    await emit("firstmate", firstmate("answered", 1, { wake: true, reply: "" }));
    await settle();
    expect(cards(/^Question/)).toHaveLength(1);
    expect(screen.getByDisplayValue("Both")).toBeTruthy();
  });

  it("opens the oldest, says how many follow and shows them on a click", async () => {
    bfc.inbox = { questions: [question("03"), question("01"), question("02")] };
    await showApp();
    expect(cards("Question on Imports").map((c) => /Question \d+/.exec(c.textContent!)![0])).toEqual(["Question 01"]);
    await fireEvent.click(button("2 more Questions follow"));
    expect(cards("Question on Imports").map((c) => /Question \d+/.exec(c.textContent!)![0])).toEqual(["Question 01", "Question 02", "Question 03"]);
    // AC-14: the card that had the focus goes, and the next one is a Tab away.
    bfc.inbox = { questions: [question("02"), question("03")] };
    await fireEvent.click(within(cards("Question on Imports")[0]).getByRole("button", { name: /^Per user/ }));
    await settle();
    const region = screen.getByRole("region", { name: "For you to decide" });
    expect(document.activeElement).toBe(region);
    expect(region.className).not.toContain("outline-none");
    // After the last one the text box is next.
    bfc.inbox = {};
    await fireEvent.click(within(cards("Question on Imports")[0]).getByRole("button", { name: "Skip" }));
    await settle();
    expect(document.activeElement).toBe(box());
  });
});

// AC-3: each kind of item of the Inbox, from the first screen, in at most two clicks.
describe("what waits for the developer", () => {
  it("leads to a pull request to merge in the browser", async () => {
    bfc.inbox = { merges: [{ short_id: "bfc-aaaa", title: "Exports", pr: 7 }] };
    calls.RepositoryURL.mockResolvedValue("https://github.com/ada/shop");
    await showApp();
    await fireEvent.click(button("Open on GitHub"));
    await settle();
    expect(calls.OpenURL).toHaveBeenCalledWith("https://github.com/ada/shop/pull/7");
    calls.RepositoryURL.mockRejectedValue(new Error("This clone has no remote origin on GitHub."));
    await fireEvent.click(button("Open on GitHub"));
    expect((await screen.findByRole("alert")).textContent).toBe("This clone has no remote origin on GitHub.");
  });

  it("leads from a Finding to its plan and says where it is accepted", async () => {
    bfc.inbox = { findings: [{ short_id: "bfc-aaaa", title: "Exports", pr: 7, criterion: "AC-1" }, { short_id: "bfc-aaaa", title: "Exports", pr: 7, out_of_scope: "a new flag" }] };
    await showApp();
    const [first, second] = cards("Finding on pull request #7");
    expect(first.textContent).toContain("Pull request #7 does not meet AC-1.");
    expect(first.textContent).toContain("accept the Finding in the TUI");
    expect(second.textContent).toContain("out of scope: a new flag");
    await fireEvent.click(within(first).getByRole("button", { name: "Open Exports" }));
    expect(await screen.findByRole("heading", { name: "Exports" })).toBeTruthy();
  });

  it.each([
    ["submits", "submit", "Submit", "draft", "Submit"],
    ["reviews", "approve", "Approve", "in-review", "Approve"],
  ] as const)("takes a plan in %s on its page", async (kind, action, name, state, call) => {
    bfc.plans[1] = { short_id: "bfc-bbbb", title: "Imports", state };
    bfc.work = { viewer: ada, plans: bfc.plans };
    bfc.inbox = { [kind]: [{ short_id: "bfc-bbbb", title: "Imports" }] };
    bfc.detail = { actions: [{ name: action, allowed: true }] };
    await showApp();
    const waiting = screen.getByRole("region", { name: "Waits for you" });
    await fireEvent.click(within(waiting).getByRole("button", { name: "Imports" }));
    calls.Inbox.mockClear();
    await fireEvent.click(await screen.findByRole("button", { name }));
    expect(calls[call].mock.lastCall).toEqual(["C:/work/shop", "bfc-bbbb", ...(call === "Approve" ? [""] : [])]);
    expect(calls.Inbox).toHaveBeenCalled();
  });

  it("shows bfc's refusal of a Gate on the plan's page, and nothing before it", async () => {
    const refusal = 'bfc-bbbb cannot be submitted; fix plan.md with bfc edit bfc-bbbb:\n  plan.md missing section "## Approach"';
    bfc.detail = { state: "draft", actions: [{ name: "submit", allowed: true }] };
    calls.Submit.mockRejectedValue(new Error(refusal));
    await showApp();
    await fireEvent.click(button("Imports"));
    await fireEvent.click(await screen.findByRole("button", { name: "Submit" }));
    expect((await screen.findByRole("alert")).textContent).toBe(refusal);
  });
});

// Plan bfc-zveg AC-3: an sr-only text is absolute. In a scrolling box that is
// not its containing block it is not clipped and makes the window scroll.
describe("a scrolling box", () => {
  const containingBlock = (el: Element) => el.parentElement!.closest(".relative, .absolute, .fixed, .sticky");

  it.each([
    ["the conversation", () => talk().closest(".overflow-y-auto")!],
    ["the list of plans", () => screen.getByRole("navigation", { name: "Plans" })],
  ])("holds the text for a screen reader of %s", async (_, scroller) => {
    bfc.log = [turn(1)];
    await showApp();
    const hidden = [...scroller().querySelectorAll(".sr-only")];
    expect(hidden.length).toBeGreaterThan(0);
    for (const el of hidden) expect(containingBlock(el)).toBe(scroller());
  });
});
