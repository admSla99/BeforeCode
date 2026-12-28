import { describe, expect, it } from "vitest";
import * as decode from "@shared/decode";
import type { Person } from "@shared/types";
import { planGroups, searchPlans } from "./plans";

const ada: Person = { name: "Ada", email: "ada@example.com" };
const ben: Person = { name: "Ben", email: "ben@example.com" };
const now = new Date("2026-12-23T12:00:00Z");

const phase = (name: string, waits_on: Person[] = []) => ({ name, message: "", waits_on, command: "" });
const work = (...plans: object[]) => decode.work({ viewer: ada, plans });
const inbox = (over: object = {}) => decode.inbox({ identity: ada, ...over });
const ref = (short_id: string) => ({ plan: short_id, short_id, title: short_id });

/** groupsOf is the group and the word of each plan. */
const groupsOf = (from: Parameters<typeof planGroups>[0]) => Object.fromEntries(planGroups(from, now).flatMap((g) => g.rows.map((r) => [r.short_id, g.id + (r.word && ` ${r.word}`)])));

// Plan bfc-5gmf AC-2: one plan for each Plan phase and each kind of Inbox item.
describe("planGroups", () => {
  it.each(["asking", "findings", "merged", "review-blocked", "merge", "stopped", "no-pull-request", "ready"])("puts the phase %s where the plan waits", (name) => {
    const plans = work({ short_id: "mine", state: "in-progress", phase: phase(name, [{ name: "", email: "ADA@example.com" }]) }, { short_id: "bens", state: "in-progress", phase: phase(name, [ben]) });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox() })).toEqual({ mine: "you", bens: "others" });
  });

  it("puts an approved plan that nobody started before its author", () => {
    const plans = work({ short_id: "mine", state: "approved", phase: phase("ready", [ada]) }, { short_id: "bens", state: "approved", phase: phase("ready", [ben]) });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox() })).toEqual({ mine: "you", bens: "others" });
  });

  // Plan bfc-g5ya: a stuck crewmate waits for the First mate, not for a person.
  it("puts a plan with a stuck crewmate where it is worked on", () => {
    expect(groupsOf({ work: work({ short_id: "a", state: "in-progress", phase: phase("stuck") }), plans: [], inbox: inbox() })).toEqual({ a: "working" });
  });

  it("knows what is worked on, also when it is queued", () => {
    const plans = work(...["working", "reviewing", "queued"].map((name) => ({ short_id: name, state: "in-progress", phase: phase(name) })));
    expect(groupsOf({ work: plans, plans: [], inbox: inbox() })).toEqual({ working: "working", reviewing: "working", queued: "working Queued" });
  });

  // Plan bfc-8dfc AC-15: the limit is one card, not one item for each plan.
  it("does not put the plans that wait at the limit before the developer, but one with a Question", () => {
    const plans = work({ short_id: "a", state: "in-progress", phase: phase("queued", [ada]) }, { short_id: "b", state: "in-progress", phase: phase("queued", [ada]) });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox({ questions: [ref("b")] }) })).toEqual({ a: "working Queued", b: "you 1" });
  });

  it.each(["questions", "findings", "reviews", "submits", "merges", "blocked"])("puts a plan with an item in %s before the developer, whatever its phase", (kind) => {
    const plans = work({ short_id: "a", state: "in-progress", phase: phase("working") }, { short_id: "b", state: "in-progress", phase: phase("working") });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox({ [kind]: [ref("a")] }) })).toEqual({ a: kind === "questions" ? "you 1" : "you", b: "working" });
  });

  it("puts a draft under Drafts unless it has a Question for the viewer or waits for its submit", () => {
    const plans = work(...["asks", "ready", "rests"].map((short_id) => ({ short_id, state: "draft" })), { short_id: "review", state: "in-review" });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox({ questions: [ref("asks"), ref("asks")], submits: [ref("ready")] }) })).toEqual({ asks: "you 2", ready: "you", rests: "drafts", review: "others" });
  });

  it("puts a done plan under Done, whatever else it has", () => {
    expect(groupsOf({ work: work({ short_id: "a", state: "done" }), plans: [], inbox: inbox({ findings: [ref("a")] }) })).toEqual({ a: "done" });
  });

  // AC-1: no plan is in two groups; the groups come in one order, without empty ones.
  it("lists each plan once, in the order of the groups", () => {
    const plans = work({ short_id: "d", state: "draft" }, { short_id: "x", state: "done" }, { short_id: "o", state: "in-review" }, { short_id: "y", state: "in-review" }, { short_id: "w", state: "in-progress", phase: phase("working") });
    const all = decode.plans(["d", "x", "o", "y", "w"].map((short_id) => ({ short_id, state: "draft" })));
    const groups = planGroups({ work: plans, plans: all, inbox: inbox({ reviews: [ref("y")], questions: [ref("y")] }) }, now);
    expect(groups.map((g) => [g.title, g.rows.map((r) => r.short_id)])).toEqual([["Working", ["w"]], ["Waits for you", ["y"]], ["Waits for others", ["o"]], ["Drafts", ["d"]], ["Done", ["x"]]]);
    expect(planGroups({ work: work(), plans: [], inbox: null }, now)).toEqual([]);
  });

  it("says how many Tasks are done once a plan is started", () => {
    const tasks = [{ id: "T-1", state: "completed" }, { id: "T-2", state: "claimed" }];
    const plans = work({ short_id: "a", state: "in-progress", phase: phase("working"), tasks }, { short_id: "b", state: "draft", tasks }, { short_id: "c", state: "done", tasks });
    expect(groupsOf({ work: plans, plans: [], inbox: inbox() })).toEqual({ a: "working 1/2", b: "drafts", c: "done" });
  });

  it("marks only the number of Questions as what waits", () => {
    const plans = work({ short_id: "a", state: "draft" }, { short_id: "b", state: "in-progress", phase: phase("merge", [ada]), tasks: [{ id: "T-1", state: "completed" }] });
    const [you] = planGroups({ work: plans, plans: [], inbox: inbox({ questions: [ref("a")] }) }, now);
    expect(you.rows.map((r) => [r.word, r.need])).toEqual([["1", true], ["1/1", false]]);
  });

  // A bfc too old for bfc work: the list and the Inbox still say the most.
  it("does with bfc list alone", () => {
    const plans = decode.plans([
      { short_id: "p", state: "in-progress", last_activity: "2026-12-01T10:00:00Z" },
      { short_id: "r", state: "in-review" },
      { short_id: "d", state: "draft" },
      { short_id: "new", state: "done", last_activity: "2026-12-20T10:00:00Z" },
      { short_id: "old", state: "done", last_activity: "2026-12-01T10:00:00Z" },
    ]);
    expect(groupsOf({ work: null, plans, inbox: inbox({ reviews: [ref("r")] }) })).toEqual({ p: "working", r: "you", d: "drafts", new: "done" });
  });

  // The list and the Inbox may come before or after the work.
  it("adds a plan of the Inbox that the work does not have yet", () => {
    const plans = decode.plans([{ short_id: "late", title: "Late", state: "in-review" }, { short_id: "old", state: "done" }]);
    expect(groupsOf({ work: work(), plans, inbox: inbox({ reviews: [ref("late")], findings: [ref("old")] }) })).toEqual({ late: "you" });
  });
});

// AC-7
describe("searchPlans", () => {
  const plans = decode.plans([
    { short_id: "bfc-2bbb", title: "Payments via Stripe", state: "done", last_activity: "2025-01-01T00:00:00Z" },
    { short_id: "bfc-1aaa", title: "Refunds", state: "draft" },
  ]);
  const found = (query: string) => searchPlans(plans, query).map((p) => p.short_id);

  it("finds a plan by a part of its title or by its Short ID, also one done long ago", () => {
    expect(found("via str")).toEqual(["bfc-2bbb"]);
    expect(found(" REFUND ")).toEqual(["bfc-1aaa"]);
    expect(found("bfc-2bbb")).toEqual(["bfc-2bbb"]);
    expect(found("1aaa")).toEqual(["bfc-1aaa"]);
    expect(found("bfc")).toEqual(["bfc-2bbb", "bfc-1aaa"]);
    expect(found("nothing")).toEqual([]);
  });
});
