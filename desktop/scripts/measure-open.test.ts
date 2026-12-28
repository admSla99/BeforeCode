import { describe, expect, it } from "vitest";
import { largest, median, planSizes } from "./measure-open.mjs";

// AC-4: the times are those of the largest plan and of the largest plan
// in-progress.
describe("the plans that are measured", () => {
  const listing = [
    "100644 blob aaa     10\tformat-version",
    "100644 blob bbb    300\tplans/BIG/plan.md",
    "100644 blob ccc    300\tplans/BIG/events/1.yaml",
    "100644 blob ddd    100\tplans/RUNNING/plan.md",
    "100644 blob eee     50\tplans/SMALL/plan.md",
  ].join("\n");
  const big = { id: "BIG", state: "done" };
  const running = { id: "RUNNING", state: "in-progress" };
  const small = { id: "SMALL", state: "in-progress" };

  it("sums the files of each plan", () => {
    expect(planSizes(listing)).toEqual(
      new Map([
        ["BIG", 600],
        ["RUNNING", 100],
        ["SMALL", 50],
      ]),
    );
  });

  it("takes the largest one and the largest one in-progress", () => {
    expect(largest([small, running, big], planSizes(listing))).toEqual([big, running]);
  });

  it("takes a largest plan that is in-progress once", () => {
    expect(largest([small, running], planSizes(listing))).toEqual([running]);
  });

  it("does not go on without a plan in-progress", () => {
    expect(() => largest([big], planSizes(listing))).toThrow("no plan is in-progress");
  });
});

it("takes the median of the runs", () => {
  expect(median([5, 1, 3])).toBe(3);
  expect(median([4, 1, 3, 2])).toBe(2.5);
});
