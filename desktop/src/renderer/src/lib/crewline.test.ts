import { describe, expect, it } from "vitest";
import { draw, lanes, path, type LineTask, type Point } from "./crewline";

// Plan bfc-hpc6 AC-14: the line of the crewmates. Nothing here is rendered:
// the places and lines are numbers.
const task = (n: number, ...after: number[]): LineTask => ({ id: `T-${n}`, after: after.map((a) => `T-${a}`), waits: false });

const plans: Record<string, LineTask[]> = {
  "one Task": [task(1)],
  "a chain": [task(1), task(2, 1), task(3, 2)],
  "a fork and a join": [task(1), task(2, 1), task(3, 1), task(4, 2, 3)],
  "a line past two columns": [task(1), task(2, 1), task(3, 2), task(4, 1, 3), task(5, 1)],
  "crossed prerequisites": [task(1), task(2), task(3, 2), task(4, 1), task(5, 1, 2), task(6, 3, 5)],
  "every one after every one": [task(1), task(2), task(3), task(4, 1, 2, 3), task(5, 1, 2, 3), task(6, 1, 2, 3)],
  "eight lanes": [1, 2, 3, 4, 5, 6, 7, 8].map((n) => task(n)).concat([task(9, 1, 2), task(10, 3, 8), task(11, 5), task(12, 9, 10, 11)]),
  "twelve in a chain with shortcuts": Array.from({ length: 12 }, (_, i) => (i > 2 ? task(i + 1, i, i - 2) : i ? task(i + 1, i) : task(1))),
  "twelve Tasks": [task(1), task(2, 1), task(3, 1), task(4, 1), task(5, 2), task(6, 3), task(7, 4), task(8, 5, 6), task(9, 7), task(10, 1), task(11, 8, 9), task(12, 11, 10)],
};

type Segment = [Point, Point];
const segments = (points: Point[]): Segment[] => points.slice(1).map((p, i) => [points[i], p]);

/** overlap says whether two segments of one direction lie on each other for more than a point. */
function overlap([a, b]: Segment, [c, d]: Segment): boolean {
  for (const [along, across] of [
    [0, 1],
    [1, 0],
  ]) {
    if (a[across] !== b[across] || c[across] !== d[across] || Math.abs(a[across] - c[across]) >= 3) continue;
    const [from, to] = [Math.max(Math.min(a[along], b[along]), Math.min(c[along], d[along])), Math.min(Math.max(a[along], b[along]), Math.max(c[along], d[along]))];
    if (to - from > 1) return true;
  }
  return false;
}

/** check fails when a text or a line lies over another. */
function check(tasks: LineTask[], width: number): void {
  const { nodes, edges, start, ...size } = draw(tasks, width);
  expect(nodes.map((n) => n.id).sort()).toEqual(tasks.map((t) => t.id).sort());
  expect(edges).toHaveLength(tasks.reduce((n, t) => n + Math.max(1, t.after.length), 0));

  // The texts: each in its own box, inside the drawing.
  const boxes = [start, ...nodes];
  for (const [i, a] of boxes.entries()) {
    expect([a.x >= 0, a.y >= 0, a.x + a.width <= size.width, a.y + a.height <= size.height]).toEqual([true, true, true, true]);
    for (const b of boxes.slice(i + 1)) {
      expect(a.x + a.width <= b.x || b.x + b.width <= a.x || a.y + a.height <= b.y || b.y + b.height <= a.y, `${a.id} over ${b.id}`).toBe(true);
    }
  }
  // A line touches the boxes of its two ends only, at the mark.
  for (const e of edges) {
    for (const [a, b] of segments(e.points)) {
      expect(a[0] === b[0] || a[1] === b[1]).toBe(true);
      for (const box of boxes) {
        const inside = Math.max(a[0], b[0]) > box.x && Math.min(a[0], b[0]) < box.x + box.width && Math.max(a[1], b[1]) > box.y && Math.min(a[1], b[1]) < box.y + box.height;
        if (inside && box.id !== e.from && box.id !== e.to) throw new Error(`${e.from} to ${e.to} runs over ${box.id}`);
      }
    }
  }
  // Two lines share a way only when they leave or reach the same Task.
  for (const [i, e] of edges.entries()) {
    for (const f of edges.slice(i + 1)) {
      if (e.from === f.from || e.to === f.to) continue;
      for (const s of segments(e.points)) for (const t of segments(f.points)) if (overlap(s, t)) throw new Error(`${e.from} to ${e.to} lies on ${f.from} to ${f.to}`);
    }
  }
}

describe.each(Object.entries(plans))("%s", (_, tasks) => {
  it.each([420, 600, 900])("has no text and no line over another in %i pixels", (width) => check(tasks, width));
});

it("has none over another in 500 plans of any form", () => {
  let seed = 7;
  const random = (n: number) => (seed = (seed * 48271) % 2147483647) % n;
  for (let i = 0; i < 500; i++) {
    const tasks = Array.from({ length: 1 + random(12) }, (_, t) => task(t + 1, ...Array.from({ length: random(4) }, () => 1 + random(t + 1)).filter((p) => p <= t)));
    try {
      check(tasks.map((t) => ({ ...t, after: [...new Set(t.after)] })), 600);
    } catch (e) {
      throw new Error(`${tasks.map((t) => `${t.id} after ${t.after.join(", ") || "none"}`).join("; ")}: ${(e as Error).message}`);
    }
  }
});

it("puts each Task after those it waits for, and the first one on the lane of the line", () => {
  const at = Object.fromEntries(lanes(plans["a fork and a join"]).nodes.map((n) => [n.id, [n.column, n.lane]]));
  expect(at).toEqual({ "T-1": [1, 0], "T-2": [2, 0], "T-3": [2, 1], "T-4": [3, 0] });
});

it("keeps eight lanes for eight Tasks that wait for nothing", () => {
  const { nodes } = lanes(plans["eight lanes"]);
  expect(Math.max(...nodes.map((n) => n.lane))).toBe(7);
});

it("draws a Task that names one the plan does not have, or itself in a circle", () => {
  expect(draw([task(1, 9), task(2, 3), task(3, 2)], 600).nodes).toHaveLength(3);
});

it("leads a mark from the First mate to a Task along the line", () => {
  const drawn = draw(plans["a chain"], 600);
  const way = drawn.way("T-3");
  expect(way[0]).toEqual(drawn.edges.find((e) => e.to === "T-1")!.points[0]);
  expect(way.at(-1)).toEqual(drawn.edges.find((e) => e.to === "T-3")!.points.at(-1));
});

it("rounds the corners of a line", () => {
  expect(path([[0, 0], [20, 0], [20, 30], [40, 30]])).toBe("M0 0L14 0Q20 0 20 6L20 24Q20 30 26 30L40 30");
  expect(path([[0, 5], [9, 5]])).toBe("M0 5L9 5");
});
