import * as decode from "@shared/decode";
import type { FirstmateEvent } from "@shared/types";
import type { Bfc } from "./bfc";
import type { Emit } from "./emit";

const closing = "the app is closing; the First mate takes no more messages";

interface Job {
  id: number;
  at: string;
  dir: string;
  message: string;
  wake: boolean;
}

export const firstLine = (text: string) => text.trim().split("\n", 1)[0];

/**
 * Firstmate is the one queue every bfc firstmate call of the app goes through:
 * bfc refuses a second turn while one runs in the clone, so the app runs
 * messages and wakes one at a time, in the order they came.
 */
export class Firstmate {
  private queue: Job[] = [];
  /** The turn that runs; turn names it, "" for a wake that shows nothing yet. */
  private running: { stop: AbortController; done: Promise<void>; turn: string } | null = null;
  private draining = false;
  private lastID = 0;
  private closed = false;

  /**
   * wakeAfter is how long, in ms, a wake runs before the window shows the
   * working mark for it: most wakes end at once with {"woke": false}, and a
   * mark that flashed after every sync would say the First mate is busy when
   * it is not.
   */
  constructor(
    private readonly bfc: Bfc,
    private readonly emit: Emit,
    private readonly wakeAfter: number,
  ) {}

  /**
   * send queues a message of the developer for bfc firstmate in dir and
   * returns its ID at once; the window follows it through events.
   */
  send(dir: string, message: string): number {
    if (!message.trim()) throw new Error("give the First mate a message");
    return this.enqueue(dir, message, false);
  }

  /**
   * wake queues bfc firstmate wake unless one is already waiting for its turn
   * in the queue: that one will see whatever changed.
   */
  wake(dir: string): void {
    if (this.closed || this.queue.some((job) => job.wake && job.dir === dir)) return;
    this.enqueue(dir, "", true);
  }

  private enqueue(dir: string, message: string, wake: boolean): number {
    if (this.closed) throw new Error(closing);
    const job = { id: ++this.lastID, at: new Date().toISOString(), dir, message, wake };
    this.queue.push(job);
    // The developer's message shows at once; a wake shows nothing until it
    // has something to say.
    if (!wake) this.report(job, { kind: "queued" });
    if (!this.draining) void this.drain();
    return job.id;
  }

  private report(job: Job, event: Partial<FirstmateEvent> & Pick<FirstmateEvent, "kind">): void {
    this.emit("firstmate", { id: job.id, at: job.at, repository: job.dir, wake: job.wake, message: job.message, reply: "", error: "", ...event });
  }

  /** drain runs the queue until it is empty. */
  private async drain(): Promise<void> {
    this.draining = true;
    let job: Job | undefined;
    while ((job = this.queue.shift())) {
      const stop = new AbortController();
      const running = { stop, done: Promise.resolve(), turn: "" };
      this.running = running;
      running.done = this.run(job, stop.signal, (turn) => (running.turn = turn));
      await running.done;
      this.running = null;
    }
    this.draining = false;
  }

  private async run(job: Job, signal: AbortSignal, name: (turn: string) => void): Promise<void> {
    if (job.wake) job.at = new Date().toISOString();
    // shown says that "started" went out.
    let shown = false;
    const start = () => {
      shown = true;
      name(job.wake ? "the First mate's turn after a change" : `the First mate's turn on "${firstLine(job.message)}"`);
      this.report(job, { kind: "started" });
    };
    let timer: NodeJS.Timeout | undefined;
    if (job.wake) timer = setTimeout(start, this.wakeAfter);
    else start();

    let out = "";
    let failure: unknown;
    try {
      // A turn has no time limit: the developer may stop it, and closing the
      // window does.
      const args = job.wake ? ["firstmate", "wake", "--json"] : ["firstmate", "-m", job.message, "--json"];
      out = await this.bfc.stream(job.dir, args, () => {}, signal);
    } catch (e) {
      failure = e;
    }
    clearTimeout(timer);

    if (signal.aborted) {
      if (shown) this.report(job, { kind: "stopped" });
      return;
    }
    if (failure) return this.report(job, { kind: "failed", error: firstLine(failure instanceof Error ? failure.message : String(failure)) });
    const reply = finalReply(out);
    if (reply !== null) this.report(job, { kind: "answered", reply });
    else if (!job.wake) this.report(job, { kind: "failed", error: "bfc firstmate printed no reply" });
    else if (shown) this.report(job, { kind: "idle" });
  }

  /** turns names what close would end: the turn that shows, and the messages that wait. */
  turns(): string[] {
    const turns = this.running?.turn ? [this.running.turn] : [];
    const waiting = this.queue.filter((job) => !job.wake).length;
    if (waiting) turns.push(`${waiting} message${waiting > 1 ? "s" : ""} waiting for the First mate`);
    return turns;
  }

  /** stop stops the turn that runs, if one does, and waits for its end. A message that waits goes next. */
  async stop(): Promise<void> {
    const running = this.running;
    running?.stop.abort();
    await running?.done;
  }

  /**
   * close is stop for closing the window: it also drops the messages that
   * wait and refuses new ones. A runner the First mate started is a detached
   * process of bfc and keeps going (ADR 0037).
   */
  async close(): Promise<void> {
    this.closed = true;
    this.queue = [];
    await this.stop();
  }

  /** reopen takes messages again, after a close for a restart that did not come. */
  reopen(): void {
    this.closed = false;
  }
}

/**
 * finalReply is the text of the last event of bfc firstmate --json whose kind
 * is reply; a wake that started no turn prints {"woke": false}.
 */
function finalReply(out: string): string | null {
  let reply: string | null = null;
  for (const line of out.split("\n")) {
    try {
      const event = decode.firstmateEvent(JSON.parse(line));
      if (event.kind === "reply") reply = event.text;
    } catch {
      // not an event
    }
  }
  return reply;
}
