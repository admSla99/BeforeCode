import { describe, expect, it } from "vitest";
import * as decode from "@shared/decode";
import { afterOf, atWork, clock, crewmateWords, crewPlans, canStop, dollars, isSpent, limitWords, mayAllow, noWords, questionLine } from "./crew";

// Plan bfc-hpc6: the words of the panel and the sheet.
const ada = { name: "Ada", email: "ada@example.com" };
const now = new Date(2026, 11, 24, 14, 30);
const at = (hour: number, minute: number, day = 24) => new Date(2026, 11, day, hour, minute).toISOString();
const crewmates = (...list: object[]) => decode.crew({ crewmates: list.map((c) => ({ short_id: "bfc-aaaa", title: "Exports", state: "working", ...c })) }).crewmates;
const work = (tasks: object[], phase = "working") => decode.work({ viewer: ada, plans: [{ short_id: "bfc-aaaa", title: "Exports", state: "in-progress", phase: { name: phase, waits_on: phase === "asking" ? [ada] : [] }, tasks }] });

it("reads what a Task waits for as bfc does", () => {
  expect(afterOf("Do it.\nafter: T-1, T-3", "T-4")).toEqual(["T-1", "T-3"]);
  expect(afterOf("Do it.\nafter: none", "T-4")).toEqual([]);
  expect(afterOf("Do it\nand more.", "T-4")).toEqual(["T-4"]);
  expect(afterOf("Do it.", undefined)).toEqual([]);
});

describe("the Tasks of a plan", () => {
  // AC-6: each once, with its state and at work its last step.
  it("have the state of their crewmate, else of the plan", () => {
    const tasks = [
      { id: "T-1", text: "One.\nafter: none", state: "completed" },
      { id: "T-2", text: "Two.\nmore\nafter: T-1", state: "open" },
      { id: "T-3", text: "Three.\nafter: T-1", state: "claimed", holder: { name: "Ben", email: "ben@example.com" } },
      { id: "T-4", text: "Four.", state: "open", waits_for: ["T-3"] },
      { id: "T-5", text: "Five.", state: "paused" },
      { id: "T-6", text: "Six.\nafter: none", state: "open" },
      { id: "T-7", text: "Seven.\nafter: none", state: "claimed" },
    ];
    const crew = crewmates(
      { id: "bfc-aaaa/T-2", task: "T-2", last_entry: { kind: "tool_use", tool: "Edit", input: { file_path: "a/run.go" } } },
      { id: "bfc-aaaa/T-7", task: "T-7", state: "interrupted" },
      { id: "bfc-bbbb/T-1", short_id: "bfc-bbbb", title: "Imports", task: "T-1", text: "Read.\nafter: none", state: "completed" },
    );
    const plans = crewPlans(work(tasks), crew, now);
    expect(plans.map((p) => [p.short_id, p.title, p.working])).toEqual([["bfc-aaaa", "Exports", 1], ["bfc-bbbb", "Imports", 0]]);
    expect(plans[0].tasks.map((t) => [t.id, t.title, t.after.join(), t.mark, t.state, t.step, !!t.crewmate])).toEqual([
      ["T-1", "One.", "", "done", "Done", "", false],
      ["T-2", "Two.", "T-1", "works", "Working", "Edits run.go", true],
      ["T-3", "Three.", "T-1", "stopped", "Claimed by Ben", "", false],
      ["T-4", "Four.", "T-3", "waits", "Waits for T-3", "", false],
      ["T-5", "Five.", "T-4", "stopped", "Paused", "", false],
      ["T-6", "Six.", "", "waits", "Comes next", "", false],
      ["T-7", "Seven.", "", "stopped", "Interrupted", "", true],
    ]);
    expect(plans[1].tasks.map((t) => [t.title, t.state])).toEqual([["Read.", "Done"]]);
  });

  it("need the developer only when the plan waits for their answer", () => {
    const tasks = [{ id: "T-1", text: "One.", state: "paused" }];
    const blocked = crewmates({ task: "T-1", state: "blocked" });
    expect(crewPlans(work(tasks, "asking"), blocked, now)[0].tasks[0]).toMatchObject({ mark: "needs", state: "Waits for your answer" });
    expect(crewPlans(work(tasks), blocked, now)[0].tasks[0]).toMatchObject({ mark: "stopped", state: "Waits for an answer" });
  });

  it("say since when one is quiet", () => {
    const [plan] = crewPlans(null, crewmates({ task: "T-1", text: "One.", quiet: true, last_activity: at(14, 5) }), now);
    expect(plan.tasks[0]).toMatchObject({ mark: "quiet", state: `Quiet since ${clock(at(14, 5), now)}` });
    expect(clock(at(14, 5), now)).toMatch(/^0?2:05|^14:05/);
    expect(clock(at(14, 5, 23), now)).toContain("23");
  });
});

it("says who works, for how long and how it ended", () => {
  const words = (c: object) => crewmateWords(crewmates({ task: "T-2", model: "opus", start: at(14, 26), ...c })[0], now);
  expect(words({})).toBe("Crewmate on T-2 with opus. At work for 4 min.");
  expect(words({ quiet: true, last_activity: at(14, 5), start: at(13, 0) })).toBe(`Crewmate on T-2 with opus. Quiet since ${clock(at(14, 5), now)}, still at work for 1 h.`);
  expect(words({ state: "completed", end: at(14, 28), model: null })).toBe(`Crewmate on T-2. Done. Its session ended ${clock(at(14, 28), now)} after 2 min.`);
  expect(words({ state: "paused", start: null })).toBe("Crewmate on T-2 with opus. Paused. Its session ended.");
  expect(words({ state: "interrupted" })).toBe("Crewmate on T-2 with opus. Interrupted. It goes on when the runner starts again.");
  expect(words({ state: "stopped", stopped_by: "developer" })).toBe("Crewmate on T-2 with opus. Stopped by you. Its work is kept, and it goes on when you say something to it.");
  expect([atWork(1), atWork(3)]).toEqual(["1 crewmate at work", "3 crewmates at work"]);
  expect([atWork(0), atWork(2, 1), atWork(0, 2)]).toEqual(["No crewmate at work", "2 crewmates at work, 1 stopped", "2 crewmates stopped"]);
  expect([atWork(1, 0, 1), atWork(2, 1, 1), atWork(0, 0, 1)]).toEqual(["1 crewmate at work, 1 stuck", "2 crewmates at work, 1 stopped, 1 stuck", "1 crewmate stuck"]);
  expect(words({ state: "stuck" })).toBe("Crewmate on T-2 with opus. Waits for the First mate. It cannot go on; its work is kept, and it goes on when you say something to it.");
});

// Plan bfc-1716 (#326): a question in one line, and the cost limit of every crewmate.
describe("a question and the cost limit", () => {
  const cost = (spent: number, limit: number | null = 5) => ({ spent, limit, allow: limit && 5 });
  const question = (over: object) => decode.crew({ crewmates: [], questions: [{ id: "crew-ab12", goal: "Why?", words: "x", state: "working", cost: cost(1), ...over }] }).questions![0];

  it("has its state, and at work its last step", () => {
    const line = (over: object) => {
      const { mark, state } = questionLine(question(over), now);
      return [mark, state];
    };
    expect(line({})).toEqual(["works", "Working"]);
    expect(line({ last_entry: { kind: "tool_use", tool: "Bash", input: { command: "go test" } } })).toEqual(["works", "Runs go test"]);
    expect(line({ quiet: true, last_activity: at(14, 5) })).toEqual(["quiet", `Quiet since ${clock(at(14, 5), now)}`]);
    expect(line({ state: "answered" })).toEqual(["done", "Answered"]);
    expect(line({ state: "stuck" })).toEqual(["stopped", "Stuck"]);
    expect(line({ state: "interrupted" })).toEqual(["stopped", "Interrupted"]);
    expect(line({ state: "stopped", stopped_by: "developer" })).toEqual(["needs", "Stopped by you"]);
    expect(line({ state: "stopped", stopped_by: "limit", cost: cost(5.02) })).toEqual(["needs", "At its cost limit, $5.02 of $5.00"]);
  });

  it("takes no words while nothing is left, and offers the limit once more", () => {
    const spent = question({ state: "stopped", stopped_by: "limit", cost: cost(5.02) });
    expect([isSpent(spent), mayAllow(spent), noWords(spent) !== ""]).toEqual([true, 5, true]);
    // The developer raised the limit since: words start it, and so does the button.
    const raised = question({ state: "stopped", stopped_by: "limit", cost: cost(5.02, 9) });
    expect([isSpent(raised), mayAllow(raised), noWords(raised)]).toEqual([false, 5, ""]);
    const none = question({ state: "stopped", stopped_by: "limit", cost: cost(5.02, null) });
    expect([isSpent(none), mayAllow(none), noWords(none)]).toEqual([false, 0, ""]);
    expect(mayAllow(question({ state: "answered" }))).toBe(0);
    expect(mayAllow(question({ cost: cost(6) }))).toBe(0); // it works on what its process got
    const [task] = crewmates({ task: "T-1", text: "One.", state: "stopped", stopped_by: "limit", cost: cost(5.02) });
    expect(crewPlans(null, [task], now)[0].tasks[0]).toMatchObject({ mark: "needs", state: "At its cost limit, $5.02 of $5.00" });
    expect(crewmateWords(task, now)).toBe("Crewmate on T-1. At its cost limit, $5.02 of $5.00. Its work is kept, and it goes on when you allow more.");
    expect(mayAllow(task)).toBe(5);
    expect(mayAllow(crewmates({ task: "T-1", state: "completed", cost: cost(9) })[0])).toBe(0);
  });

  it("writes dollars as bfc does", () => {
    expect([5, 0.05, 0.0012, 0, 12.345].map(dollars)).toEqual(["$5.00", "$0.05", "$0.0012", "$0.00", "$12.35"]);
    expect(atWork(1, 0, 0, 2, 1)).toBe("1 crewmate at work, 1 interrupted, 2 answered");
  });
});

// Plan bfc-8dfc AC-15 (#323).
describe("what is Queued", () => {
  const limited = (over: object = {}) => ({ state: "queued", stopped_by: null, wait: { reason: "limit", since: at(13, 0), ...over } });
  const room = { state: "queued", stopped_by: null, wait: { reason: "room", since: at(14, 0) } };

  it("says why, small when it has not begun, and never as waiting for the developer", () => {
    const crew = crewmates({ task: "T-1", text: "One.", ...room }, { task: "T-2", text: "Two.", start: at(13, 0), ...room }, { task: "T-3", text: "Three.", start: at(13, 0), ...limited() });
    const [plan] = crewPlans(null, crew, now);
    expect(plan.queued).toBe(3);
    expect(plan.tasks.map((t) => [t.mark, t.state, t.waits])).toEqual([["waits", "Queued for room", true], ["stopped", "Queued for room", false], ["stopped", "Queued at the limit", false]]);
    const question = decode.crew({ questions: [{ id: "crew-ab12", goal: "Why?", ...room }] }).questions![0];
    expect(questionLine(question, now)).toMatchObject({ mark: "waits", state: "Queued for room" });
    expect([...crew, question].map(canStop)).toEqual([false, true, true, true]);
    expect(atWork(2, 1, 0, 0, 0, 3)).toBe("2 crewmates at work, 3 queued, 1 stopped");
  });

  it("names the reset in the time of this computer", () => {
    const words = (c: object) => crewmateWords(crewmates({ task: "T-1", ...c })[0], now);
    expect(words(room)).toBe("Crewmate on T-1. Queued. It waits for room on this computer and starts by itself.");
    expect(words(limited())).toBe("Crewmate on T-1. Queued at the limit of the Claude subscription. Its work is kept.");
    expect(words(limited({ reset: at(18, 0) }))).toBe(`Crewmate on T-1. Queued at the limit of the Claude subscription, which resets at ${clock(at(18, 0), now)}. Its work is kept.`);
    expect(words({ state: "stopped", stopped_by: "spend" })).toBe("Crewmate on T-1. Out of credits or at a spending cap. Its work is kept, and it goes on when you say something to it.");
  });

  it("says what comes next after the limit", () => {
    const say = (over: object) => {
      const { limit, next } = limitWords(decode.crew({ limit: { waiting: ["bfc-aaaa/T-1"], ...over } }).limit!, now);
      return `${limit} ${next}`;
    };
    expect(say({})).toBe("At the limit of the Claude subscription. 1 waits until you resume.");
    expect(say({ reset: at(18, 0), waiting: ["a", "b"] })).toBe(`At the limit of the Claude subscription, which resets at ${clock(at(18, 0), now)}. 2 wait until you resume.`);
    expect(say({ reset: at(9, 0) })).toContain(`which reset at ${clock(at(9, 0), now)}.`);
    expect(say({ auto_resume: true, next: at(15, 0) })).toBe(`At the limit of the Claude subscription. Tries again at ${clock(at(15, 0), now)}.`);
    expect(say({ auto_resume: true })).toContain("Tries again now.");
  });
});
