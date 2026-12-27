import type { CrewWait, Person, WorkPlan, WorkStep, WorkTask } from "@shared/types";

// The words for what goes on with a plan, its Tasks and the steps after them.
// bfc decides the Plan phase; nothing here works it out again.

const same = (a: Person, b: Person) => a.email.toLowerCase() === b.email.toLowerCase();

/** waitsOn says whether the plan waits for this person, as bfc decided. */
export const waitsOn = (plan: Pick<WorkPlan, "phase">, person: Person): boolean => !!plan.phase?.waits_on.some((p) => same(p, person));

/** nameOf is a person as the views call them. */
export const nameOf = (p: Person, viewer: Person) => (same(p, viewer) ? "you" : p.name || p.email);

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

/** queuedWords is why a crewmate is Queued, short enough for the line of the Tasks. */
export const queuedWords = (wait: CrewWait | undefined): string => (wait?.reason === "limit" ? "Queued at the limit" : "Queued for room");

/** taskWords says who holds the Task and for how long, or what it waits for. */
export function taskWords(task: WorkTask, viewer: Person, now: Date): string {
  const words = [task.queued ? queuedWords(task.queued) : ({ claimed: "Working", paused: "Paused", completed: "Completed", open: "Open" }[task.state] ?? task.state)];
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
