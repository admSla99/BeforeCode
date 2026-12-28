// The list of plans at the left of the window (#330): which group a plan is
// in, the one short word its row says, and the search. bfc decides the Plan
// phase and what waits for the developer; nothing here works it out again.
import type { InboxData, Person, Plan, Work, WorkPlan } from "@shared/types";
import { completed, waitsOn } from "./work";

export type GroupId = "working" | "you" | "others" | "drafts" | "done";

/** PlanRow is a plan in the list. word is a number or one word, "" for none; need says that it waits for the developer. */
export interface PlanRow {
  short_id: string;
  title: string;
  word: string;
  need: boolean;
}

export interface PlanGroup {
  id: GroupId;
  title: string;
  rows: PlanRow[];
}

const titles: Record<GroupId, string> = { working: "Working", you: "Waits for you", others: "Waits for others", drafts: "Drafts", done: "Done" };

/** What the list shows, each part null or empty until bfc has answered. */
export interface PlanSources {
  work: Work | null;
  plans: Plan[];
  inbox: InboxData | null;
}

/** How long a done plan stays in the list, as in bfc work. */
const doneDays = 7;

/** groupOf is the one rule for the group of a plan; waits says that the Inbox has an item of it. */
function groupOf({ state, phase }: Pick<WorkPlan, "state" | "phase">, viewer: Person, waits: boolean): GroupId {
  if (state === "done") return "done";
  // What waits at the limit of the subscription is one card for all plans (#323).
  if (waits || (phase?.name !== "queued" && waitsOn({ phase }, viewer))) return "you";
  if (phase ? ["working", "reviewing", "queued", "stuck"].includes(phase.name) : state === "in-progress") return "working";
  return state === "draft" ? "drafts" : "others";
}

/**
 * planGroups lists each plan once, in bfc's order, under the first group that
 * fits; an empty group is left out. A bfc without bfc work leaves its plans to
 * bfc list, and a plan that the Inbox names before the work does is added.
 */
export function planGroups({ work, plans, inbox }: PlanSources, now: Date): PlanGroup[] {
  const questions = new Map<string, number>();
  for (const q of inbox?.questions ?? []) questions.set(q.short_id, (questions.get(q.short_id) ?? 0) + 1);
  const waiting = new Set(inbox ? [...inbox.questions, ...inbox.findings, ...inbox.reviews, ...inbox.submits, ...inbox.merges, ...inbox.blocked].map((x) => x.short_id) : []);

  const bare = (p: Plan): WorkPlan => ({ short_id: p.short_id, title: p.title, state: p.state, phase: null, tasks: [], steps: [] });
  const recent = (p: Plan) => p.state !== "done" || now.getTime() - Date.parse(p.last_activity) < doneDays * 24 * 3600_000;
  const known = new Set(work?.plans.map((p) => p.short_id));
  const listed = work ? [...work.plans, ...plans.filter((p) => !known.has(p.short_id) && p.state !== "done" && waiting.has(p.short_id)).map(bare)] : plans.filter(recent).map(bare);

  const viewer = work?.viewer ?? inbox?.identity ?? { name: "", email: "" };
  const rows: Record<GroupId, PlanRow[]> = { working: [], you: [], others: [], drafts: [], done: [] };
  for (const plan of listed) {
    const asked = questions.get(plan.short_id) ?? 0;
    const group = groupOf(plan, viewer, waiting.has(plan.short_id));
    const word =
      group === "done" ? "" : asked ? String(asked) : plan.phase?.name === "queued" ? "Queued" : plan.state === "in-progress" && plan.tasks.length ? completed(plan) : "";
    rows[group].push({ short_id: plan.short_id, title: plan.title, word, need: group === "you" && asked > 0 });
  }
  return (Object.keys(titles) as GroupId[]).filter((id) => rows[id].length).map((id) => ({ id, title: titles[id], rows: rows[id] }));
}

/** stateWord is the state of a plan in the search, which has done ones of any age. */
export const stateWord = ({ state }: Pick<Plan, "state">): string => ({ draft: "Draft", "in-review": "In review", approved: "Approved", "in-progress": "In progress", done: "Done" })[state] ?? state;

/** searchPlans finds plans by a part of their title or Short ID, in bfc's order. */
export function searchPlans(plans: Plan[], query: string): Plan[] {
  const part = query.trim().toLowerCase();
  return plans.filter((p) => p.title.toLowerCase().includes(part) || p.short_id.toLowerCase().includes(part));
}
