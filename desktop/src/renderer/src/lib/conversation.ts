// The conversation with the First mate (#330): the finished turns of bfc
// firstmate log, the messages that run or wait in the app, and the cards for
// what the developer decides there.
import type { CrewLimit, FirstmateTurn, InboxData, InboxQuestion } from "@shared/types";
import type { Exchange } from "./firstmate";

/** Item is a message of the developer with what came of it, or a wake, which has no message. */
export interface Item {
  key: string;
  at: string;
  message: string;
  reply: string;
  error: string;
  /** What the First mate said and ran before its reply. */
  did: string[];
  state: "done" | "failed" | "stopped" | "working" | "queued";
}

/** What bfc firstmate wake writes in the log in place of a message (cmd/bfc/firstmate.go). */
export const wakeMessage = "Continue from the changes in my plans; answer only what needs my attention.";

/** What bfc writes when a turn was interrupted: by Stop, or by closing the window. */
const interrupted = "context canceled";

function fromLog(turn: FirstmateTurn, i: number): Item {
  return {
    key: `turn ${i}`,
    at: turn.at,
    message: turn.message === wakeMessage ? "" : turn.message,
    reply: turn.reply,
    error: turn.error === interrupted ? "" : turn.error,
    did: turn.events.filter((e) => e.kind === "text" || e.kind === "tool_use").map((e) => (e.kind === "tool_use" ? `ran ${e.tool}` : e.text)),
    state: turn.error === interrupted ? "stopped" : turn.error ? "failed" : "done",
  };
}

const fromApp = (x: Exchange): Item => ({ key: `message ${x.id}`, at: x.at, message: x.message, reply: x.reply, error: x.error, did: [], state: x.status === "answered" ? "done" : x.status });

/**
 * conversation is the log with the exchanges of the app that it does not have.
 * A turn of the log belongs to the last exchange with its message whose run
 * began before it; bfc and the app read the same clock. One that ended without
 * a turn in the log, such as one stopped on Windows, stays at its place, and
 * one that waits comes last.
 */
export function conversation(turns: FirstmateTurn[], exchanges: Exchange[]): Item[] {
  const items = turns.map(fromLog);
  const ran = exchanges.filter((x) => x.status !== "queued").toSorted((a, b) => Date.parse(b.at) - Date.parse(a.at));
  const logged = new Set(turns.map((t) => ran.find((x) => t.message === (x.wake ? wakeMessage : x.message) && Date.parse(t.at) >= Date.parse(x.at))));
  const left = exchanges.filter((x) => !logged.has(x));
  const last = left.filter((x) => x.status === "queued" || x.status === "working").map(fromApp);
  const ended = left.filter((x) => x.status !== "queued" && x.status !== "working").map(fromApp);
  for (const item of ended) {
    const next = items.findIndex((other) => Date.parse(other.at) > Date.parse(item.at));
    items.splice(next < 0 ? items.length : next, 0, item);
  }
  return [...items, ...last];
}

/** oldestFirst is the order of the Questions. */
export const oldestFirst = (a: InboxQuestion, b: InboxQuestion) => (a.at || a.id).localeCompare(b.at || b.id);

/**
 * cardsOf is what the developer decides in the conversation, the oldest
 * Question first. The limit of the subscription is one card, however many
 * crewmates wait at it, and none when auto resume goes on by itself (#323).
 */
export function cardsOf(inbox: InboxData | null, crewLimit: CrewLimit | null = null) {
  const limit = crewLimit?.auto_resume ? null : crewLimit;
  const { questions = [], merges = [], findings = [] } = inbox ?? {};
  return { questions: questions.toSorted(oldestFirst), merges, findings, limit, count: questions.length + merges.length + findings.length + (limit ? 1 : 0) };
}
