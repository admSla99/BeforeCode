import { describe, expect, it } from "vitest";
import type { FirstmateEvent } from "@shared/types";
import { applyFirstmate, working, type Exchange } from "./firstmate";

const ev = (kind: FirstmateEvent["kind"], id: number, over: Partial<FirstmateEvent> = {}): FirstmateEvent => ({ id, at: "", repository: "repo", kind, wake: false, message: "", reply: "", error: "", ...over });

describe("applyFirstmate (#264 AC-2)", () => {
  it("follows a message from queued to its reply", () => {
    let l: Exchange[] = [];
    l = applyFirstmate(l, ev("queued", 1, { message: "Plan the export" }));
    expect(l).toMatchObject([{ id: 1, message: "Plan the export", status: "queued" }]);
    l = applyFirstmate(l, ev("started", 1, { message: "Plan the export" }));
    expect(working(l)).toBe(true);
    l = applyFirstmate(l, ev("answered", 1, { message: "Plan the export", reply: "Done: bfc-1aaa." }));
    expect(l).toMatchObject([{ status: "answered", reply: "Done: bfc-1aaa." }]);
    expect(working(l)).toBe(false);
  });
  it("shows a wake only when it has something to say", () => {
    let l = applyFirstmate([], ev("started", 2, { wake: true }));
    expect(l).toHaveLength(1);
    expect(applyFirstmate(l, ev("idle", 2, { wake: true }))).toEqual([]);
    l = applyFirstmate([], ev("answered", 3, { wake: true, reply: "Ana answered." }));
    expect(l).toMatchObject([{ wake: true, message: "", status: "answered", reply: "Ana answered." }]);
  });
});
