import * as decode from "@shared/decode";
import type { TurnEvent } from "@shared/types";
import { NotFoundError, type Bfc } from "./bfc";
import type { Emit } from "./emit";

/** Where to get Claude Code when it is missing. */
export const claudeInstallURL = "https://docs.anthropic.com/en/docs/claude-code/overview";

const turnRunning = "another Question on this plan is being answered by Claude; wait for it or stop it";

interface Turn {
  question: string;
  stop: AbortController;
  done: Promise<void>;
}

/** Turns runs the turns of Claude on Questions, at most one per plan. */
export class Turns {
  private readonly running = new Map<string, Turn>();
  private closed = false;

  /** answered is called after a reply was written, to share it. */
  constructor(
    private readonly bfc: Bfc,
    private readonly emit: Emit,
    private readonly answered: (dir: string) => Promise<unknown>,
  ) {}

  /** answering is the Question Claude is answering on the plan, or "". */
  answering(plan: string): string {
    return this.running.get(plan)?.question ?? "";
  }

  /** plans are the plans that a turn runs on. */
  plans(): string[] {
    return [...this.running.keys()];
  }

  /** reopen starts turns again, after a close for a restart that did not come. */
  reopen(): void {
    this.closed = false;
  }

  /** checkFree throws while a turn runs on the plan, and when the app closes. */
  checkFree(plan: string): void {
    if (this.running.has(plan)) throw new Error(turnRunning);
    if (this.closed) throw new Error("the app is closing; Claude answers no more Questions");
  }

  /**
   * start runs bfc answer on an open Question to ai of the plan in the
   * background: it reports the agent's lines, then the reply or the error.
   */
  start(dir: string, plan: string, question: string): void {
    this.checkFree(plan);
    const stop = new AbortController();
    const send = (event: Partial<TurnEvent> & Pick<TurnEvent, "kind">) =>
      this.emit("turn", { plan, question, text: "", error: "", missingClaude: false, installURL: "", reply: null, ...event });
    const turn: Turn = { question, stop, done: Promise.resolve() };
    this.running.set(plan, turn);
    send({ kind: "started" });
    turn.done = this.run(dir, plan, question, stop.signal, send);
  }

  private async run(dir: string, plan: string, question: string, signal: AbortSignal, send: (event: Partial<TurnEvent> & Pick<TurnEvent, "kind">) => void): Promise<void> {
    let out = "";
    let failure: unknown;
    try {
      out = await this.bfc.stream(dir, ["answer", question, "--json"], (text) => send({ kind: "text", text }), signal);
    } catch (e) {
      failure = e;
    }
    this.running.delete(plan);
    if (signal.aborted) return send({ kind: "stopped" });
    if (failure) {
      const error = failure instanceof Error ? failure.message : String(failure);
      const missingClaude = failure instanceof NotFoundError || error.includes("not installed");
      return send({ kind: "failed", error, missingClaude, installURL: missingClaude ? claudeInstallURL : "" });
    }
    try {
      const reply = decode.message(JSON.parse(out));
      send({ kind: "answered", reply });
    } catch (e) {
      send({ kind: "failed", error: `bfc answer printed no reply: ${(e as Error).message}` });
    }
    await this.answered(dir);
  }

  /** stop stops the turn on the plan, if one runs, and waits for its end; bfc answer writes nothing then. */
  async stop(plan: string): Promise<void> {
    const turn = this.running.get(plan);
    turn?.stop.abort();
    await turn?.done;
  }

  /** close stops every running turn and starts no more, for closing the window. */
  async close(): Promise<void> {
    this.closed = true;
    await Promise.all([...this.running.keys()].map((plan) => this.stop(plan)));
  }
}
