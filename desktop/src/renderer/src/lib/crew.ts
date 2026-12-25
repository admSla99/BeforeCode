// What the panel of the crewmates and the sheet with a session say (#322).
// bfc decides who is a crewmate and its state; the plan and its after: lines
// come from bfc work.
import type { Crewmate, CrewEntry, CrewWords, Person, Work, WorkPlan, WorkTask } from "@shared/types";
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
  /** How many crewmates are at work on it, and how many are stopped and wait for the developer, and how many are stuck and wait for the First mate. */
  working: number;
  stopped: number;
  stuck: number;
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

/** speaker names who said words to a crewmate or stopped it. */
export const speaker = (from: string | null | undefined): string => (from === "firstmate" ? "First mate" : "You");

const stoppedWords = (c: Crewmate) => `Stopped by ${c.stopped_by === "firstmate" ? "the First mate" : "you"}`;

const stuckWords = "Waits for the First mate";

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
    case "stopped":
      return is("needs", stoppedWords(crewmate!));
    case "stuck":
      return is("stopped", stuckWords);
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
      stopped: [...own.values()].filter((c) => c.state === "stopped").length,
      stuck: [...own.values()].filter((c) => c.state === "stuck").length,
      tasks: tasks.map((task, i) => {
        const crewmate = own.get(task.id) ?? null;
        const state = stateOf(task, crewmate, viewer, mine, now);
        return { id: task.id, after: afterOf(task.text, tasks[i - 1]?.id), waits: state.mark === "waits", title: titleOf(task.text), crewmate, ...state };
      }),
    };
  });
}

/** atWork says how many crewmates work, and how many are stopped or stuck. */
export function atWork(working: number, stopped = 0, stuck = 0): string {
  const parts = [[working, "at work"] as const, [stopped, "stopped"] as const, [stuck, "stuck"] as const].filter(([count]) => count);
  if (!parts.length) return "No crewmate at work";
  return parts.map(([count, what], i) => `${count}${i ? "" : count === 1 ? " crewmate" : " crewmates"} ${what}`).join(", ");
}

/** canSteer says whether bfc can say something to a crewmate and stop it. */
export const canSteer = (c: Crewmate): boolean => c.stopped_by !== undefined;

/** noWords says why a crewmate takes no words, "" when it does. */
export const noWords = (c: Crewmate): string =>
  ({
    completed: "This crewmate is done and its work is merged. For something else, edit the plan.",
    blocked: "This crewmate waits for the answer to its question. The answer belongs in the plan.",
  })[c.state] ?? "";

/** Sent are words that the developer sent from the open sheet. */
export interface Sent {
  key: number;
  text: string;
  /** Their ID, "" until bfc says it, which may take longer than the crewmate needs to read them. */
  id: string;
  /** The IDs of all words that were there when they were sent. */
  before: ReadonlySet<string>;
}

/** wordsIn are the IDs of the words in a session. */
export const wordsIn = (entries: CrewEntry[], unread: CrewWords[]): Set<string> => new Set([...entries, ...unread].flatMap((w) => w.id || []));

/**
 * unreadWords are the words that a crewmate has not read: those bfc knows, and
 * those just sent that bfc has not named yet. Each is there once, and not any
 * more when the session has it.
 */
export function unreadWords(entries: CrewEntry[], unread: CrewWords[], sent: Sent[]): { key: string; from: string; text: string }[] {
  const known = [...entries.flatMap((e) => (e.kind === "words" && e.id ? [{ id: e.id, from: e.from, text: e.text }] : [])), ...unread];
  const taken = new Set(sent.map((s) => s.id));
  const found = sent.map((s) => {
    if (s.id) return known.some((w) => w.id === s.id);
    const same = known.find((w) => !taken.has(w.id) && !s.before.has(w.id) && w.from !== "firstmate" && w.text === s.text);
    if (same) taken.add(same.id);
    return !!same;
  });
  const read = new Set(entries.map((e) => e.id));
  return [...unread.filter((w) => !read.has(w.id)).map((w) => ({ key: w.id, from: w.from, text: w.text })), ...sent.filter((_, i) => !found[i]).map((s) => ({ key: `sent ${s.key}`, from: "developer", text: s.text }))];
}

/** crewmateWords is the line under the title of a session: who, its state and for how long. */
export function crewmateWords(c: Crewmate, now: Date): string {
  const ran = c.start && c.end ? ` after ${duration(c.start, new Date(c.end))}` : "";
  const ended = c.end ? `. Its session ended ${clock(c.end, now)}${ran}` : ". Its session ended";
  const running = c.start ? ` for ${duration(c.start, now)}` : "";
  const state = {
    working: c.quiet ? `${quietWords(c, now)}, still at work${running}` : `At work${running}`,
    stopped: `${stoppedWords(c)}. Its work is kept, and it goes on when you say something to it`,
    stuck: `${stuckWords}. It cannot go on; its work is kept, and it goes on when you say something to it`,
    interrupted: "Interrupted. It goes on when the runner starts again",
    paused: `Paused${ended}`,
    blocked: `Waits for an answer${ended}`,
    completed: `Done${ended}`,
  }[c.state];
  return `Crewmate on ${c.task}${c.model ? ` with ${c.model}` : ""}. ${state ?? c.state}.`;
}
