// The line of the crewmates (#322): it starts at the First mate and branches
// along the after: lines of the Tasks. This module says where each Task and
// each piece of the line goes; it knows no React and no colors.
//
// A Task is in the column after the last Task it waits for. A line that passes
// columns goes through a place of its own in each of them, so that it never
// runs through a Task. In a column a Task takes the lane of one it waits for,
// unless other lines both leave and reach it there, else a lane that no line
// leaves; then two lines share a way only when they leave or reach the same
// Task.

/** LineTask is a Task as the line needs it. waits says that it has only a small mark: nothing of it has begun. */
export interface LineTask {
  id: string;
  after: string[];
  waits: boolean;
}

/** The First mate, where every line begins. */
export const startID = "";

interface Place {
  id: string;
  column: number;
  lane: number;
}

/** Hop is a piece of the line between two columns that follow each other. */
interface Hop {
  from: Place;
  to: Place;
}

/** lanes gives each Task its column and lane, and each line its hops. */
export function lanes(tasks: LineTask[]): { nodes: Place[]; ways: { from: string; to: string; hops: Hop[] }[] } {
  const known = new Map(tasks.map((t) => [t.id, t]));
  const prerequisites = new Map(tasks.map((t) => [t.id, [...new Set(t.after)].filter((id) => known.has(id) && id !== t.id)]));

  const columns = new Map<string, number>([[startID, 0]]);
  const columnOf = (id: string, open: Set<string>): number => {
    const found = columns.get(id);
    if (found !== undefined) return found;
    if (open.has(id)) return 0; // a circle, which bfc refuses
    open.add(id);
    const column = 1 + Math.max(0, ...prerequisites.get(id)!.map((p) => columnOf(p, open)));
    open.delete(id);
    columns.set(id, column);
    return column;
  };
  for (const t of tasks) columnOf(t.id, new Set());
  const column = (id: string) => columns.get(id)!;

  // What each Task waits for that is before it; the First mate for none.
  const parents = new Map(
    tasks.map((t) => {
      const before = prerequisites.get(t.id)!.filter((p) => column(p) < column(t.id));
      return [t.id, before.length ? before : [startID]];
    }),
  );
  // How far the line of each goes: to the column of the last that waits for it.
  const reach = new Map<string, number>();
  for (const [id, from] of parents) for (const p of from) reach.set(p, Math.max(reach.get(p) ?? 0, column(id)));

  const last = Math.max(0, ...tasks.map((t) => column(t.id)));
  const nodes = new Map<string, Place>();
  /** Where the line of an id is in each column from its own to the last it passes. */
  const passes = new Map<string, Place[]>([[startID, [{ id: startID, column: 0, lane: 0 }]]]);
  const at = (id: string, col: number) => passes.get(id)![col - passes.get(id)![0].column];

  for (let col = 1; col <= last; col++) {
    const taken = new Set<number>();
    /** The lanes that a line leaves from the column before, with whose it is. */
    const leaving = new Map([...passes].filter(([id, places]) => (reach.get(id) ?? 0) >= col && places.at(-1)!.column === col - 1).map(([id, places]) => [places.at(-1)!.lane, id]));
    const here = tasks.filter((t) => column(t.id) === col);
    const passing = [...passes.keys()].filter((id) => (reach.get(id) ?? 0) > col);
    /** How many lines the one of p becomes here. */
    const branches = (p: string) => here.filter((t) => parents.get(t.id)!.includes(p)).length + (passing.includes(p) ? 1 : 0);
    const place = (id: string, from: string[]): Place => {
      const own = from.filter((p) => from.length === 1 || branches(p) === 1).map((p) => at(p, col - 1).lane);
      let lane = own.find((l) => !taken.has(l));
      if (lane === undefined) for (lane = 0; taken.has(lane) || leaving.has(lane); ) lane++;
      taken.add(lane);
      return { id, column: col, lane };
    };
    for (const t of here) nodes.set(t.id, place(t.id, parents.get(t.id)!));
    for (const id of passing) passes.get(id)!.push(place(id, [id]));
    for (const t of here) passes.set(t.id, [nodes.get(t.id)!]);
  }

  const ways = tasks.flatMap((t) =>
    parents.get(t.id)!.map((p) => {
      const line = [...passes.get(p)!.filter((x) => x.column < column(t.id)), nodes.get(t.id)!];
      return { from: p, to: t.id, hops: line.slice(1).map((to, i) => ({ from: line[i], to })) };
    }),
  );
  return { nodes: [...nodes.values()].sort((a, b) => a.column - b.column || a.lane - b.lane), ways };
}

export type Point = [x: number, y: number];

/** Box is where a mark and the text under it go. */
export interface Box {
  id: string;
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface Edge {
  from: string;
  to: string;
  points: Point[];
}

/** The sizes of the drawing, in pixels. */
export const sizes = {
  /** The mark of a Task, and how far into it the line reaches at a small one. */
  mark: 24,
  small: 8,
  /** The First mate's column, a Task's at least, and a lane with the room under it. */
  start: 64,
  task: 112,
  text: 80,
  lane: 92,
  /** The room for a line between two columns, and for each more beside it. */
  gap: 24,
  track: 6,
};

/** draw gives every Task its box and every line its points in width pixels; a plan with many columns is wider. */
export function draw(tasks: LineTask[], width: number) {
  const { nodes, ways } = lanes(tasks);
  const last = Math.max(0, ...nodes.map((n) => n.column));
  const small = new Set(tasks.filter((t) => t.waits).map((t) => t.id));

  // The lines that go up or down between two columns, each with its track:
  // two whose ways meet are beside each other.
  const key = (p: Place) => `${p.column}/${p.lane}`;
  const tracks = new Map<string, number>();
  const gaps: number[] = [0];
  for (let col = 1; col <= last; col++) {
    const spans = new Map<string, [number, number]>();
    for (const { from, to } of ways.flatMap((w) => w.hops)) {
      if (to.column !== col) continue;
      const [low, high] = spans.get(key(from)) ?? [from.lane, from.lane];
      spans.set(key(from), [Math.min(low, to.lane), Math.max(high, to.lane)]);
    }
    const rows: [number, number][][] = [];
    for (const [from, span] of [...spans].filter(([, [low, high]]) => low !== high)) {
      let row = rows.findIndex((r) => r.every(([low, high]) => span[1] < low || span[0] > high));
      if (row < 0) row = rows.push([]) - 1;
      rows[row].push(span);
      tracks.set(from, row);
    }
    gaps.push(sizes.gap + sizes.track * Math.max(0, rows.length - 1));
  }

  const free = width - sizes.start - gaps.reduce((a, b) => a + b, 0);
  const taskWidth = last ? Math.max(sizes.task, Math.floor(free / last)) : 0;
  const left: number[] = [0];
  for (let col = 1; col <= last; col++) left.push(left[col - 1] + (col === 1 ? sizes.start : taskWidth) + gaps[col]);

  const box = ({ id, column, lane }: Place): Box => ({ id, x: left[column], y: lane * sizes.lane, width: column ? taskWidth : sizes.start, height: sizes.text });
  const middle = (p: Place) => p.lane * sizes.lane + sizes.mark / 2;
  const edges: Edge[] = ways.map(({ from, to, hops }) => {
    const first = hops[0].from;
    const points: Point[] = [[left[first.column] + sizes.mark - (small.has(from) ? sizes.small : 0), middle(first)]];
    for (const { from: a, to: b } of hops) {
      if (a.lane === b.lane) continue;
      const x = left[b.column] - gaps[b.column] + sizes.gap / 2 + sizes.track * tracks.get(key(a))!;
      points.push([x, middle(a)], [x, middle(b)]);
    }
    const end = hops.at(-1)!.to;
    points.push([left[end.column] + (small.has(to) ? sizes.small : 0), middle(end)]);
    return { from, to, points };
  });

  /** way is the line from the First mate to a Task, through the first it waits for each time. */
  const way = (id: string): Point[] => {
    const edge = edges.find((e) => e.to === id);
    return edge ? [...(edge.from === startID ? [] : way(edge.from)), ...edge.points] : [];
  };
  const laneCount = 1 + Math.max(0, ...nodes.map((n) => n.lane), ...ways.flatMap((w) => w.hops.map((h) => h.to.lane)));
  return {
    width: last ? left[last] + taskWidth : sizes.start,
    height: (laneCount - 1) * sizes.lane + sizes.text,
    start: box({ id: startID, column: 0, lane: 0 }),
    nodes: nodes.map(box),
    edges,
    way,
  };
}

/** path is a line through points as an SVG path with round corners. */
export function path(points: Point[], radius = 6): string {
  const corner = (from: Point, to: Point, distance: number): Point => {
    const length = Math.hypot(to[0] - from[0], to[1] - from[1]) || 1;
    const part = Math.min(distance, length / 2) / length;
    return [from[0] + (to[0] - from[0]) * part, from[1] + (to[1] - from[1]) * part];
  };
  const say = ([x, y]: Point) => `${x} ${y}`;
  return points
    .map((p, i) => {
      if (!i) return `M${say(p)}`;
      if (i === points.length - 1) return `L${say(p)}`;
      return `L${say(corner(p, points[i - 1], radius))}Q${say(p)} ${say(corner(p, points[i + 1], radius))}`;
    })
    .join("");
}
