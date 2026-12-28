import { describe, expect, it } from "vitest";
import * as decode from "@shared/decode";
import { duration, stepWords, taskWords } from "./work";

// The words of Tasks and steps, from the tests of the Tasks pane (#294).
const now = new Date("2026-12-22T12:00:00Z");

it("tells a duration in one unit", () => {
  const ago = (min: number) => duration(new Date(now.getTime() - min * 60000).toISOString(), now);
  expect([ago(-5), ago(0), ago(59), ago(60), ago(47 * 60), ago(48 * 60)]).toEqual(["under 1 min", "under 1 min", "59 min", "1 h", "47 h", "2 days"]);
});

it("says a Paused Task with its last holder", () => {
  const [plan] = decode.work({ plans: [{ tasks: [{ id: "T-1", state: "paused", holder: { name: "Ben", email: "ben@example.com" }, since: "2026-12-22T11:00:00Z" }] }] }).plans;
  expect(taskWords(plan.tasks[0], { name: "Ada", email: "ada@example.com" }, now)).toBe("Paused · Ben · 1 h");
});

describe("a Change review", () => {
  it.each([
    ["passed", "pass", "Passed"],
    ["blocked", "blocking", "Blocked"],
    ["blocked", "failed", "Failed"],
  ])("that is %s with the verdict %s is %s", (state, verdict, want) => {
    expect(stepWords({ step: "change-review", state, round: 1, verdict, number: 0 })).toBe(want);
  });
});

// Plan bfc-8dfc (#323): a Task that waits is not at work, whatever its Claim says.
it("says of a Queued Task why it waits", () => {
  const { tasks } = decode.work({ plans: [{ tasks: [{ id: "T-1", state: "open", queued: { reason: "room" } }, { id: "T-2", state: "claimed", queued: { reason: "limit" } }] }] }).plans[0];
  expect(tasks.map((t) => taskWords(t, { name: "", email: "" }, new Date()))).toEqual(["Queued for room", "Queued at the limit"]);
});
