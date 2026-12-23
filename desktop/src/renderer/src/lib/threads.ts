import type { Message, Ref } from "@shared/types";

/** A Message with the replies to it, as the Discussion nests them. */
export interface Node {
  message: Message;
  replies: Node[];
}

/**
 * threads nests the Messages of bfc show --json (oldest first) as the
 * TUI's Discussion does: each Thread in the order of its first Message,
 * each reply under the Message it replies to. A reply to a Message that is
 * not there starts a Thread of its own, so every Message shows once.
 */
export function threads(messages: Message[]): Node[] {
  const nodes = new Map<string, Node>();
  for (const m of messages) nodes.set(m.id, { message: m, replies: [] });
  const roots: Node[] = [];
  for (const m of messages) {
    const node = nodes.get(m.id)!;
    const parent = m.reply_to ? nodes.get(m.reply_to) : undefined;
    if (parent && parent !== node) parent.replies.push(node);
    else roots.push(node);
  }
  return roots;
}

export type RefState = "none" | "current" | "stale" | "other";

/**
 * refState says whether a Message's ref can be shown in the document:
 * current when the plan has it now (refs of bfc show --json, plus the
 * whole plan.md), stale when it names a part of plan.md that is gone,
 * other for a ref the document cannot show, such as a check.
 */
export function refState(ref: string, refs: Ref[]): RefState {
  if (!ref) return "none";
  if (ref === "plan.md" || refs.some((r) => r.ref === ref)) return "current";
  if (ref.startsWith("plan.md#") || ref === "intent.md") return "stale";
  return "other";
}

/** refLabel is the label of ref in refs, else the ref itself. */
export function refLabel(ref: string, refs: Ref[]): string {
  return refs.find((r) => r.ref === ref)?.label ?? ref;
}

/** counts is the number of Messages on each ref. */
export function counts(messages: Message[]): Map<string, number> {
  const out = new Map<string, number>();
  for (const m of messages) if (m.ref) out.set(m.ref, (out.get(m.ref) ?? 0) + 1);
  return out;
}

/** status of a Question: open, answered or skipped; "" for a comment. */
export function questionStatus(m: Message): "" | "open" | "answered" | "skipped" {
  if (!m.to || m.to.length === 0) return "";
  if (m.skipped_by) return "skipped";
  return m.answered ? "answered" : "open";
}

/** ago is a short relative time such as "5 min ago". */
export function ago(at: string, now: Date = new Date()): string {
  const s = Math.max(0, Math.round((now.getTime() - new Date(at).getTime()) / 1000));
  if (s < 60) return "just now";
  if (s < 3600) return `${Math.floor(s / 60)} min ago`;
  if (s < 86400) return `${Math.floor(s / 3600)} h ago`;
  const d = Math.floor(s / 86400);
  return d === 1 ? "yesterday" : `${d} days ago`;
}

/** addressees splits an "Ask" field into addresses. */
export function addressees(field: string): string[] {
  return field.split(/[\s,;]+/).map((a) => a.trim()).filter(Boolean);
}
