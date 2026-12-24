import type { FirstmateEvent } from "@shared/types";

/**
 * One message of the developer and what came of it, or a wake's reply,
 * which has no message above it.
 */
export interface Exchange {
  id: number;
  /** When its run began, or when it came while it waits. */
  at: string;
  message: string;
  wake: boolean;
  status: "queued" | "working" | "answered" | "failed" | "stopped";
  reply: string;
  error: string;
}

const kept = 20;

/** applyFirstmate folds an event of the First mate queue into the exchanges. */
export function applyFirstmate(list: Exchange[], ev: FirstmateEvent): Exchange[] {
  if (ev.kind === "idle") return list.filter((x) => x.id !== ev.id);
  const known = list.some((x) => x.id === ev.id);
  const base: Exchange = { id: ev.id, at: ev.at, message: ev.message, wake: ev.wake, status: "queued", reply: "", error: "" };
  const status = { queued: "queued", started: "working", answered: "answered", failed: "failed", stopped: "stopped" }[ev.kind] as Exchange["status"] | undefined;
  if (!status) return list;
  const next = { ...(list.find((x) => x.id === ev.id) ?? base), at: ev.at, status, reply: ev.reply, error: ev.error };
  const out = known ? list.map((x) => (x.id === ev.id ? next : x)) : [...list, next];
  return out.slice(-kept);
}

/** working says whether a turn of the First mate runs now. */
export function working(list: Exchange[]): boolean {
  return list.some((x) => x.status === "working");
}
