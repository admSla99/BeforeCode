// What the panel of the crewmates and the sheet with a session say (#322).
// bfc decides who is a crewmate and its state; the plan and its after: lines
// come from bfc work.
import type { Crewmate, Person, Work, WorkPlan, WorkTask } from "@shared/types";
import type { LineTask } from "./crewline";
import { entryWords } from "./steps";
import { duration, nameOf, waitsOn } from "./work";

/** Mark is the form of a Task on the line; the words under it say the same. */
export type Mark = "waits" | "works" | "quiet" | "needs" | "stopped" | "done";

/** CrewTask is a Task on the line. */
export interface CrewTask extends LineTask {
  title: string;
  mark: Mark;
  /** The state in a word or two, and for one at work its last step. */
  state: string;
  step: string;
  /** Its session in this clone, null when it has none. */
  crewmate: Crewmate | null;
}

export interface CrewPlan {
  short_id: string;
  title: string;
  /** How many crewmates are at work on it. */
  working: number;
  tasks: CrewTask[];
}

const works = (c: Crewmate | null | undefined) => c?.state === "working";

/** titleOf is the first line of a Task. */
export const titleOf = (text: string): string => text.split("\n")[0].trim();

/** afterOf are the Tasks that a Task waits for: those of its after: line, else the one above it (ADR 0038). */
export function afterOf(text: string, above: string | undefined): string[] {
  const line = /^\s*after:(.*)$/m.exec(text)?.[1].trim();
  if (line === undefined) return above ? [above] : [];
  return line === "none" ? [] : line.split(",").map((id) => id.trim()).filter(Boolean);
}

/** clock is a time of today as hours and minutes, else with its day. */
export function clock(at: string, now: Date): string {
  const date = new Date(at);
  const time = date.toLocaleTimeString(undefined, { timeStyle: "short" });
  return date.toDateString() === now.toDateString() ? time : `${date.toLocaleDateString(undefined, { dateStyle: "medium" })}, ${time}`;
}

const quietWords = (c: Crewmate, now: Date) => (c.last_activity ? `Quiet since ${clock(c.last_activity, now)}` : "Quiet");

/** stateOf is the mark and the state of a Task; a crewmate knows it better than the plan, which is read less often. */
function stateOf(task: WorkTask, crewmate: Crewmate | null, viewer: Person, mine: boolean, now: Date): Pick<CrewTask, "mark" | "state" | "step"> {
  const is = (mark: Mark, state: string, step = "") => ({ mark, state, step });
  switch (crewmate?.state ?? task.state) {
    case "working": {
      const step = crewmate!.last_entry ? entryWords(crewmate!.last_entry) : "";
      return crewmate!.quiet ? is("quiet", quietWords(crewmate!, now), step) : is("works", "Working", step);
    }
    case "claimed":
      return is("stopped", task.holder ? `Claimed by ${nameOf(task.holder, viewer)}` : "Claimed");
    case "interrupted":
      return is("stopped", "Interrupted");
    case "paused":
      return is("stopped", "Paused");
    case "blocked":
      return mine ? is("needs", "Waits for your answer") : is("stopped", "Waits for an answer");
    case "completed":
      return is("done", "Done");
    default:
      return is("waits", task.waits_for.length ? `Waits for ${task.waits_for.join(", ")}` : "Comes next");
  }
}

/** crewPlans are the plans that have a crewmate of this clone, each with its Tasks in the plan's order. */
export function crewPlans(work: Work | null, crewmates: Crewmate[], now: Date): CrewPlan[] {
  const viewer = work?.viewer ?? { name: "", email: "" };
  return [...new Set(crewmates.map((c) => c.short_id))].map((short_id) => {
    const own = new Map(crewmates.filter((c) => c.short_id === short_id).map((c) => [c.task, c]));
    const plan: WorkPlan | undefined = work?.plans.find((p) => p.short_id === short_id);
    // The work may not be read yet; then the crewmates are all there is.
    const tasks: WorkTask[] = plan?.tasks.length ? plan.tasks : [...own.values()].map((c) => ({ id: c.task, text: c.text, state: c.state, holder: null, agent: "", since: null, waits_for: [] }));
    const mine = !!plan && plan.phase?.name === "asking" && waitsOn(plan, viewer);
    return {
      short_id,
      title: plan?.title ?? [...own.values()][0].title,
      working: [...own.values()].filter(works).length,
      tasks: tasks.map((task, i) => {
        const crewmate = own.get(task.id) ?? null;
        const state = stateOf(task, crewmate, viewer, mine, now);
        return { id: task.id, after: afterOf(task.text, tasks[i - 1]?.id), waits: state.mark === "waits", title: titleOf(task.text), crewmate, ...state };
      }),
    };
  });
}

/** atWork says how many crewmates work. */
export const atWork = (count: number): string => (count === 1 ? "1 crewmate at work" : `${count} crewmates at work`);

/** crewmateWords is the line under the title of a session: who, its state and for how long. */
export function crewmateWords(c: Crewmate, now: Date): string {
  const ran = c.start && c.end ? ` after ${duration(c.start, new Date(c.end))}` : "";
  const ended = c.end ? `. Its session ended ${clock(c.end, now)}${ran}` : ". Its session ended";
  const running = c.start ? ` for ${duration(c.start, now)}` : "";
  const state = {
    working: c.quiet ? `${quietWords(c, now)}, still at work${running}` : `At work${running}`,
    interrupted: "Interrupted. It goes on when the runner starts again",
    paused: `Paused${ended}`,
    blocked: `Waits for an answer${ended}`,
    completed: `Done${ended}`,
  }[c.state];
  return `Crewmate on ${c.task}${c.model ? ` with ${c.model}` : ""}. ${state ?? c.state}.`;
}
