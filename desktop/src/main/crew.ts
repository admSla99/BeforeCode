import * as decode from "@shared/decode";
import type { Crew } from "@shared/types";
import type { Bfc } from "./bfc";
import type { Emit } from "./emit";

/** What a bfc without crew says: it reads the flags before the command. */
const olderBfc = /^unknown (flag: --json|command "crew)/;

/** The states of a crewmate whose report is for the First mate now: it waits, or its Task was given back. */
const waits = new Set(["stuck", "paused", "blocked"]);

/** The reports that wait for the developer: the First mate can do nothing about its cost limit and a spending cap. */
const forDeveloper = new Set(["limit", "spend"]);

/** atWork says whether a report can come: a crewmate works, is stuck or is Queued and starts by itself, or the runner is at the steps after the last Task of a plan. */
function atWork({ crewmates, finished, questions, queued, limit }: Crew): boolean {
  if (!finished) return false; // no crewmate of this bfc reports
  if (limit?.auto_resume || queued && [...queued.crewmates, ...queued.questions].some((c) => c.wait?.reason === "room")) return true;
  if (questions?.some((q) => q.state === "working")) return true;
  if (crewmates.some((c) => c.state === "working" || c.state === "stuck")) return true;
  // One that waits for a resume rests, also at a step after its last Task.
  const open = (plan: string) => !finished.some((f) => f.short_id === plan) && !limit?.waiting.some((id) => id.startsWith(`${plan}/`));
  return crewmates.some((c) => open(c.short_id) && c.report && crewmates.every((o) => o.short_id !== c.short_id || o.state === "completed"));
}

export interface CrewReaderOptions {
  /** Whether the window has the focus and shows dir. */
  watched: (dir: string) => boolean;
  /** Wakes the First mate. */
  wake: (dir: string) => void;
  /** How long, in ms, it rests without the focus while nobody is at work. */
  idle: number;
  now: () => number;
}

/**
 * CrewReader looks at the crewmates of the open repository and sends the crew
 * event when they changed (#322). It is apart from WorkReader, because the
 * last activity of a crewmate changes all the time. When a crewmate got stuck
 * or needs a decision, or the runner finished a plan, it wakes the First mate
 * (#325), once for each report and plan, also when that turn fails, and so for
 * a question that was answered or got stuck (#326).
 */
export class CrewReader {
  /** The repository that the rest belongs to. */
  private dir = "";
  /** The last answer of bfc crew status. */
  private last = "";
  /** Set when bfc is older than bfc crew: there is nothing to ask again. */
  private unknown = false;
  private running = false;
  /** When dir opened, which wakes the First mate for all that was there. */
  private opened = 0;
  /** The reports and finished plans that it woke for. */
  private readonly told = new Set<string>();
  /** Whether a report can come, and when it asked last. */
  private busy = false;
  private askedAt = 0;

  constructor(
    private readonly bfc: Bfc,
    private readonly emit: Emit,
    private readonly options: CrewReaderOptions,
  ) {}

  /** open is called when dir opens: the window knows nothing of it yet. */
  open(dir: string): void {
    Object.assign(this, { dir, last: "", unknown: false, busy: false, askedAt: 0, opened: this.options.now() });
    this.told.clear();
  }

  /**
   * check reads this clone alone. A failure is not reported: the window keeps
   * what it shows, and the next check tries again.
   */
  async check(dir: string): Promise<void> {
    if (this.options.watched(dir)) await this.look(dir);
  }

  /** checkAway is check without the focus, less often while nobody is at work. */
  async checkAway(dir: string): Promise<void> {
    if (this.options.watched(dir) || !this.busy && this.options.now() - this.askedAt < this.options.idle) return;
    await this.look(dir);
  }

  private async look(dir: string): Promise<void> {
    if (this.running || this.unknown || dir !== this.dir) return;
    this.running = true;
    this.askedAt = this.options.now();
    try {
      const out = await this.bfc.run(dir, ["crew", "status", "--json"]);
      if (dir !== this.dir || out === this.last) return;
      const crew = decode.crew(JSON.parse(out));
      this.last = out;
      this.busy = atWork(crew);
      this.emit("crew", { repository: dir, crewmates: crew.crewmates, questions: crew.questions, queued: crew.queued, limit: crew.limit });
      if (this.news(crew)) this.options.wake(dir);
    } catch (e) {
      if (dir === this.dir && olderBfc.test((e as Error).message)) this.unknown = true;
    } finally {
      this.running = false;
    }
  }

  /** news says whether something came since dir opened that the First mate was not woken for. */
  private news({ crewmates, finished, questions }: Crew): boolean {
    // The session of a working one goes on for a moment after its report, and
    // no wake is told of it before that ended. So what counts is when the
    // crewmate came to rest, its last activity, not when it reported.
    const reports = crewmates.flatMap((c) => (waits.has(c.state) && c.report && c.report.kind !== "done" && !forDeveloper.has(c.report.kind) ? [{ key: c.report.id, at: c.last_activity }] : []));
    const answers = (questions ?? []).flatMap((q) => ((q.state === "answered" || q.state === "stuck") && q.report ? [{ key: q.report.id, at: q.last_activity }] : []));
    const plans = (finished ?? []).map((f) => ({ key: f.short_id, at: f.at }));
    // bfc says both times in whole seconds.
    const fresh = [...reports, ...answers, ...plans].filter((x) => (x.at === null || Date.parse(x.at) + 999 >= this.opened) && !this.told.has(x.key));
    for (const x of fresh) this.told.add(x.key);
    return fresh.length > 0;
  }
}
