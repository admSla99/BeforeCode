import type { Person, Work, WorkPlan, WorkStep, WorkTask } from "@shared/types";

// The rules of the Tasks pane: which group a plan is in and the words it is
// told in. bfc decides the Plan phase; nothing here works it out again.

export type Group = "you" | "working" | "queued" | "others" | "backlog" | "done";

/** The groups in the order the pane shows them. */
export const groups: { id: Group; title: string; folded: boolean }[] = [
  { id: "you", title: "Waits for you", folded: false },
  { id: "working", title: "Working", folded: false },
  { id: "queued", title: "Queued", folded: false },
  { id: "others", title: "Waits for others", folded: false },
  { id: "backlog", title: "Backlog", folded: true },
  { id: "done", title: "Done · 7 days", folded: true },
];

const same = (a: Person, b: Person) => a.email.toLowerCase() === b.email.toLowerCase();

/** groupOf is the one rule for the group of a plan. */
export function groupOf(plan: WorkPlan, viewer: Person): Group {
  if (plan.state === "done") return "done";
  const phase = plan.phase;
  if (!phase) return "backlog";
  if (phase.name === "working" || phase.name === "reviewing") return "working";
  if (phase.name === "queued") return "queued";
  // Nobody has started it; one in progress that is ready has stalled.
  if (phase.name === "ready" && plan.state === "approved") return "backlog";
  return waitsOn(plan, viewer) ? "you" : "others";
}

/** waitsOn says whether the plan waits for this person, as bfc decided. */
export const waitsOn = (plan: Pick<WorkPlan, "phase">, person: Person): boolean => !!plan.phase?.waits_on.some((p) => same(p, person));

/** plansOf are the plans of a group in bfc's order. */
export function plansOf(work: Work | null, group: Group): WorkPlan[] {
  return (work?.plans ?? []).filter((p) => groupOf(p, work!.viewer) === group);
}

/** stateWords says the state of a plan that nobody works on yet. */
export function stateWords(plan: WorkPlan): string {
  return { draft: "Draft", "in-review": "In review", approved: "Approved, not started" }[plan.state] ?? plan.state;
}

const nameOf = (p: Person, viewer: Person) => (same(p, viewer) ? "you" : p.name || p.email);

/** waitsFor names the people a plan of someone else waits for. */
export function waitsFor(plan: WorkPlan, viewer: Person): string {
  return (plan.phase?.waits_on ?? []).map((p) => nameOf(p, viewer)).join(", ");
}

/** completed is the number of completed Tasks of all; steps do not count. */
export function completed(plan: WorkPlan): string {
  const tasks = plan.tasks ?? [];
  return `${tasks.filter((t) => t.state === "completed").length}/${tasks.length}`;
}

/** duration is how long ago since was, in one unit. */
export function duration(since: string, now: Date): string {
  const min = Math.floor(Math.max(0, now.getTime() - new Date(since).getTime()) / 60000);
  if (min < 1) return "under 1 min";
  if (min < 60) return `${min} min`;
  if (min < 48 * 60) return `${Math.floor(min / 60)} h`;
  return `${Math.floor(min / (24 * 60))} days`;
}

/** taskWords says who holds the Task and for how long, or what it waits for. */
export function taskWords(task: WorkTask, viewer: Person, now: Date): string {
  const words = [{ claimed: "Working", paused: "Paused", completed: "Completed", open: "Open" }[task.state] ?? task.state];
  if (task.holder) words.push(nameOf(task.holder, viewer) + (task.agent ? ` (${task.agent})` : ""));
  if (task.since) words.push(duration(task.since, now));
  if (task.waits_for?.length) words.push(`Waits for ${task.waits_for.join(", ")}`);
  return words.join(" · ");
}

/** stepTitle is the row of a step after the last Task. */
export function stepTitle(step: WorkStep): string {
  if (step.step === "change-review") return `Change review · round ${step.round}`;
  return step.number ? `Pull request #${step.number}` : "Pull request";
}

/** stepWords is the state of a step in words. */
export function stepWords(step: WorkStep): string {
  if (step.verdict === "failed") return "Failed";
  return { working: "Working", passed: "Passed", blocked: "Blocked", open: "Open", merged: "Merged" }[step.state] ?? step.state;
}
