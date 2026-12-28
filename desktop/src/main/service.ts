// The service behind the calls of the window. It reaches plans only by running
// bfc (ADR 0027). Its calls, events and timing are those of the Go service of
// the old app.
import type { Calls } from "@shared/api";
import * as decode from "@shared/decode";
import type { BfcStatus, CrewLog, CrewReport, FirstmateTurn, GateResult, InboxData, Message, Plan, PlanDetail, Steered, SyncResult, Work } from "@shared/types";
import { NotFoundError, type Bfc } from "./bfc";
import { CrewReader } from "./crew";
import type { Emit } from "./emit";
import { Firstmate, firstLine } from "./firstmate";
import { every, Lock } from "./loop";
import { repositoryURL } from "./remote";
import { changeSettings, readSettings } from "./settings";
import { Turns } from "./turns";
import { WorkReader } from "./work";

/** Where the README says how to install bfc. */
export const installURL = "https://github.com/admSla99/BeforeCode#getting-started";

/** How many repositories the menu offers. */
const keptRepositories = 5;

/** The intervals of the app, in ms. */
export const timing = {
  /** How often the app syncs while its window is focused, like the TUI. */
  sync: 15_000,
  /** How often it looks for a change of the work in the clone meanwhile. */
  work: 5_000,
  /** How often it asks GitHub while a plan waits for its merge. */
  merge: 60_000,
  /** How often it looks at the crewmates without the focus while one works or is stuck. */
  away: 15_000,
  /** The same while none does: a runner may have started elsewhere. */
  idle: 60_000,
  /** How long a wake of the First mate runs before the window shows it. */
  wakeShown: 1_000,
};

export interface ServiceOptions {
  bfc: Bfc;
  /** The file of the settings. */
  settings: string;
  /** Asks the person for a folder; "" when they cancelled. */
  choose: () => Promise<string>;
  emit: Emit;
  timing?: Partial<typeof timing>;
  /**
   * Whether the app wakes the First mate itself. A test with the real bfc
   * turns it off, so that no turn can start Claude Code.
   */
  autoWake?: boolean;
  now?: () => number;
}

export class Service implements Omit<Calls, "OpenURL" | "CopyText"> {
  private readonly bfc: Bfc;
  private readonly emit: Emit;
  private readonly timing: typeof timing;
  private readonly syncing = new Lock();
  /** Words to the crewmates, one at a time, so that they arrive in their order. */
  private readonly steering = new Lock();
  private readonly turns: Turns;
  private readonly firstmate: Firstmate;
  private readonly work: WorkReader;
  private readonly crew: CrewReader;
  private focused = true;
  /** The open repository and what ends its loops. */
  private open: { dir: string; stop: AbortController } | null = null;

  constructor(private readonly options: ServiceOptions) {
    this.bfc = options.bfc;
    this.emit = options.emit;
    this.timing = { ...timing, ...options.timing };
    this.turns = new Turns(this.bfc, this.emit, (dir) => this.SyncNow(dir));
    this.firstmate = new Firstmate(this.bfc, this.emit, this.timing.wakeShown);
    const watched = (dir: string) => this.focused && this.open?.dir === dir;
    this.work = new WorkReader(this.bfc, this.emit, this.timing.merge, watched, options.now);
    this.crew = new CrewReader(this.bfc, this.emit, { watched, wake: (dir) => this.wake(dir), idle: this.timing.idle, now: options.now ?? Date.now });
  }

  /** Bfc reports the version of bfc, or that it was not found and where to get it. */
  async Bfc(): Promise<BfcStatus> {
    try {
      const { version } = await this.bfc.json("", ["version", "--json"], decode.version);
      return { found: true, version, error: "", installURL };
    } catch (e) {
      const text = (e as Error).message;
      return { found: false, version: "", error: e instanceof NotFoundError ? `${text}.` : text, installURL };
    }
  }

  async LastRepository(): Promise<string> {
    return readSettings(this.options.settings).repository;
  }

  /** ChooseRepository asks for a folder and remembers it for the next start; "" when the person cancelled. */
  async ChooseRepository(): Promise<string> {
    const repository = await this.options.choose();
    if (repository) changeSettings(this.options.settings, { repository });
    return repository;
  }

  async Repositories(): Promise<string[]> {
    return readSettings(this.options.settings).repositories;
  }

  /** RememberRepository is called for a repository that did open, so that the list has no other folder. */
  async RememberRepository(dir: string): Promise<string[]> {
    const repositories = [dir, ...(await this.Repositories()).filter((other) => other !== dir)].slice(0, keptRepositories);
    changeSettings(this.options.settings, { repository: dir, repositories });
    return repositories;
  }

  /**
   * OpenRepository starts syncing dir: at once, then on the timer while the
   * window is focused. Beside it, it looks for changes of the work and of the
   * crewmates in the clone; the latter wakes the First mate for a new report
   * also without the focus. It stops all of it for the repository opened before.
   */
  async OpenRepository(dir: string): Promise<void> {
    this.open?.stop.abort();
    const stop = new AbortController();
    this.open = { dir, stop };
    this.crew.open(dir);
    void every(this.timing.work, stop.signal, () => this.work.check(dir));
    void every(this.timing.work, stop.signal, () => this.crew.check(dir));
    void every(this.timing.away, stop.signal, () => this.crew.checkAway(dir));
    void this.syncLoop(dir, stop.signal);
  }

  private async syncLoop(dir: string, signal: AbortSignal): Promise<void> {
    this.wake(dir);
    await this.SyncNow(dir);
    await every(this.timing.sync, signal, async () => {
      if (this.focused) await this.SyncNow(dir);
    });
  }

  /** SetFocused tells whether the window has the focus; without it only the look for reports of the crewmates goes on. */
  async SetFocused(focused: boolean): Promise<void> {
    this.focused = focused;
  }

  /** SyncNow syncs dir now, one sync at a time, reports the result and returns it. */
  async SyncNow(dir: string): Promise<SyncResult> {
    const result = await this.syncing.run(() => this.sync(dir));
    this.emit("sync", result);
    if (result.ok && result.changed) this.wake(dir);
    return result;
  }

  /**
   * syncAndWake syncs after one of the app's own writes, so that others see
   * it, and wakes the First mate: a sync after an own write reports no change,
   * yet an Approval or an answer is what the First mate waits on.
   */
  private async syncAndWake(dir: string): Promise<void> {
    const result = await this.SyncNow(dir);
    if (!result.ok || !result.changed) this.wake(dir); // a changed sync has woken it already
  }

  private wake(dir: string): void {
    if (this.options.autoWake ?? true) this.firstmate.wake(dir);
  }

  private async sync(dir: string): Promise<SyncResult> {
    const result: SyncResult = { repository: dir, ok: false, changed: false, error: "", conflict: false, at: new Date().toISOString().replace(/\.\d+/, "") };
    try {
      const out = await this.bfc.run(dir, ["sync"]);
      const pulled = out.split("\n").filter((line) => line.startsWith("pull")).map((line) => line.slice("pull".length).trim()).at(-1) ?? "";
      return { ...result, ok: true, changed: pulled !== "" && !pulled.includes("up to date") && !pulled.includes("has no plans yet") };
    } catch (e) {
      const text = (e as Error).message;
      const conflict = text.includes("changed the same files differently") || text.toLowerCase().includes("conflict");
      return { ...result, conflict, error: firstLine(text) + (conflict ? " Resolve it with bfc sync in a terminal or in the TUI." : "") };
    }
  }

  /** Plans lists the plans of the repository in dir, in bfc's order. */
  Plans(dir: string): Promise<Plan[]> {
    return this.bfc.json(dir, ["list", "--json"], decode.plans);
  }

  /**
   * Plan reads one plan without its pull requests, which the app takes from
   * Work: asking gh for them would hold the plan back. A bfc from before
   * --no-prs refuses it, and is asked again without it.
   */
  async Plan(dir: string, id: string): Promise<PlanDetail> {
    const show = ["show", id, "--json"];
    try {
      return await this.bfc.json(dir, [...show, "--no-prs"], decode.planDetail);
    } catch (e) {
      if (!(e as Error).message.startsWith("unknown flag: --no-prs")) throw e;
      return this.bfc.json(dir, show, decode.planDetail);
    }
  }

  Inbox(dir: string): Promise<InboxData> {
    return this.bfc.json(dir, ["inbox", "--json"], decode.inbox);
  }

  Work(dir: string): Promise<Work> {
    return this.work.read(dir);
  }

  /** CrewLog reads the session of a crewmate from the offset after on, or with -1 from its tail. */
  CrewLog(dir: string, id: string, after: number): Promise<CrewLog> {
    return this.bfc.json(dir, ["crew", "log", id, "--json", ...(after < 0 ? [] : ["--after", String(after)])], decode.crewLog);
  }

  /** SteerCrewmate says text to a crewmate and looks at once at what it does now. */
  async SteerCrewmate(dir: string, id: string, text: string): Promise<Steered> {
    const steered = await this.steering.run(() => this.bfc.json(dir, ["crew", "steer", id, "-m", text, "--json"], decode.steered));
    void this.crew.check(dir);
    return steered;
  }

  /** StopCrewmate ends the turn of a crewmate; its Task and its work stay. */
  async StopCrewmate(dir: string, id: string): Promise<void> {
    await this.bfc.run(dir, ["crew", "stop", id, "--json"]);
    void this.crew.check(dir);
  }

  /** CrewReports reads what a crewmate for a question reported. */
  CrewReports(dir: string, id: string): Promise<CrewReport[]> {
    return this.bfc.json(dir, ["crew", "show", id, "--json"], decode.crewReports);
  }

  /** AllowCrewmate lets a crewmate at its cost limit cost so many dollars more. The amount is the one that the button named. */
  async AllowCrewmate(dir: string, id: string, dollars: number): Promise<void> {
    await this.bfc.run(dir, ["crew", "allow", id, dollars.toFixed(2), "--json"]);
    void this.crew.check(dir);
  }

  /** CloseCrewmate removes the worktree of a crewmate for a question; its reports stay. */
  async CloseCrewmate(dir: string, id: string): Promise<void> {
    await this.bfc.run(dir, ["crew", "close", id]);
    void this.crew.check(dir);
  }

  /** ResumeCrew starts everything in the clone that waits at the limit of the Claude subscription, and looks at once at what goes on. */
  async ResumeCrew(dir: string): Promise<void> {
    await this.bfc.run(dir, ["crew", "resume", "--json"]);
    await this.crew.check(dir);
  }

  /** SetAutoResume sets the personal key crewmate.auto_resume; turned on, bfc counts it for what waits already. */
  async SetAutoResume(dir: string, on: boolean): Promise<void> {
    await this.bfc.run(dir, ["config", "set", "crewmate.auto_resume", on ? "on" : "off"]);
    await this.crew.check(dir);
  }

  /** Comment writes a comment that addresses nobody, on the part ref names or, with ref "", on the whole plan. */
  Comment(dir: string, id: string, ref: string, body: string): Promise<Message> {
    return this.write(dir, ["comment", id, ...about(ref), "-m", body, "--json"], false);
  }

  /** Ask writes a new Thread that is a Question to the addressees (email addresses or ai). */
  Ask(dir: string, id: string, to: string[], ref: string, body: string): Promise<Message> {
    return this.write(dir, ["ask", id, "--to", to.join(","), ...about(ref), "-m", body, "--json"], false);
  }

  /**
   * Reply replies to the Message with this ULID; with addressees the reply is
   * also a Question in the Thread. The First mate wakes after it: it may be
   * the answer it waits on.
   */
  Reply(dir: string, messageID: string, to: string[], body: string): Promise<Message> {
    return this.write(dir, ["reply", messageID, ...(to.length ? ["--to", to.join(",")] : []), "-m", body, "--json"], true);
  }

  /**
   * AnswerQuestion records the developer's answer, an option or their own
   * words, with bfc reply --verbatim: the words are the person's even when the
   * app runs inside an agent's environment, so a Grill counts them as the
   * answer.
   */
  async AnswerQuestion(dir: string, messageID: string, body: string): Promise<Message> {
    if (!body.trim()) throw new Error("give the answer");
    return this.write(dir, ["reply", messageID, "--verbatim", "-m", body, "--json"], true);
  }

  /** SkipQuestion skips a Grill Question (ADR 0019); bfc refuses any other. */
  SkipQuestion(dir: string, messageID: string): Promise<Message> {
    return this.write(dir, ["reply", messageID, "--skip", "--json"], true);
  }

  /** write runs a command that writes one Message, then starts a sync so others see it. */
  private async write(dir: string, args: string[], wake: boolean): Promise<Message> {
    const message = await this.bfc.json(dir, args, decode.message);
    void (wake ? this.syncAndWake(dir) : this.SyncNow(dir));
    return message;
  }

  /** Submit sends the draft to review, a Gate of the Desktop app (ADR 0033). bfc decides whether the viewer may. */
  Submit(dir: string, id: string): Promise<GateResult> {
    return this.gate(dir, ["submit", id, "--json"]);
  }

  /** Approve approves the plan, the other Gate (ADR 0027), with a note when it is not empty. */
  Approve(dir: string, id: string, note: string): Promise<GateResult> {
    return this.gate(dir, ["approve", id, ...(note ? ["-m", note] : []), "--json"]);
  }

  private async gate(dir: string, args: string[]): Promise<GateResult> {
    const result = await this.bfc.json(dir, args, decode.gateResult);
    void this.syncAndWake(dir);
    return result;
  }

  /** AskClaude writes a Question to ai on the plan, about ref, and starts a turn that answers it. */
  AskClaude(dir: string, plan: string, ref: string, body: string): Promise<Message> {
    return this.askAndAnswer(dir, plan, ["ask", plan, "--to", "ai", ...about(ref), "-m", body, "--json"]);
  }

  /** AskClaudeAgain replies to a Message of the AI with a new Question to ai and starts a turn that answers it. */
  AskClaudeAgain(dir: string, plan: string, messageID: string, body: string): Promise<Message> {
    return this.askAndAnswer(dir, plan, ["reply", messageID, "--to", "ai", "-m", body, "--json"]);
  }

  private async askAndAnswer(dir: string, plan: string, args: string[]): Promise<Message> {
    this.turns.checkFree(plan);
    const question = await this.bfc.json(dir, args, decode.message);
    this.turns.start(dir, plan, question.id);
    return question;
  }

  /** Answer starts a turn on an open Question to ai. One turn runs per plan. */
  async Answer(dir: string, plan: string, question: string): Promise<void> {
    this.turns.start(dir, plan, question);
  }

  async Answering(plan: string): Promise<string> {
    return this.turns.answering(plan);
  }

  StopAnswer(plan: string): Promise<void> {
    return this.turns.stop(plan);
  }

  async SendToFirstmate(dir: string, message: string): Promise<number> {
    return this.firstmate.send(dir, message);
  }

  StopFirstmate(): Promise<void> {
    return this.firstmate.stop();
  }

  /** FirstmateLog is the conversation of the clone in dir, oldest turn first. */
  FirstmateLog(dir: string): Promise<FirstmateTurn[]> {
    return this.bfc.json(dir, ["firstmate", "log", "--json"], decode.firstmateLog);
  }

  RepositoryURL(dir: string): Promise<string> {
    return repositoryURL(dir);
  }

  /** RunningTurns names the turns that a restart would end; a runner goes on. */
  RunningTurns(): string[] {
    return [...this.firstmate.turns(), ...this.turns.plans().map((plan) => `Claude's answer on ${plan}`)];
  }

  /**
   * StopForRestart is StopAll before an update; the result takes the work up
   * again when the restart does not come.
   */
  async StopForRestart(): Promise<() => void> {
    const dir = this.open?.dir;
    await this.StopAll();
    return () => {
      this.firstmate.reopen();
      this.turns.reopen();
      if (dir) void this.OpenRepository(dir);
    };
  }

  /**
   * StopAll is for closing the window: it ends the loops, stops every running
   * turn, the First mate's included, and then waits for the calls of bfc that
   * still run, so that no write or its sync is cut off.
   */
  async StopAll(): Promise<void> {
    this.open?.stop.abort();
    this.open = null;
    await Promise.all([this.firstmate.close(), this.turns.close()]);
    await this.bfc.idle();
  }
}

const about = (ref: string) => (ref ? ["--ref", ref] : []);
