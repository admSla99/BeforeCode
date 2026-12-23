// The state of the window and what changes it. The view (App.tsx) only shows
// it; the calls and events of the main process come in as a Backend.
import type { Bridge, Calls } from "@shared/api";
import type { BfcStatus, FirstmateTurn, InboxData, Plan, PlanDetail, SyncResult, Work } from "@shared/types";
import type { UpdateBridge, UpdateState } from "@shared/update";
import { errorText } from "./action";
import { applyTurn, type Turn } from "./claude";
import { applyFirstmate, type Exchange } from "./firstmate";

export type Tab = "inbox" | "plans" | "conversation";

export interface State {
  status: BfcStatus | null;
  repository: string;
  /** The repositories opened last, for the menu. */
  repositories: string[];
  plans: Plan[] | null;
  inbox: InboxData | null;
  tab: Tab;
  exchanges: Exchange[];
  /** The turns of the log, and why it could not be read. */
  conversation: FirstmateTurn[];
  logError: string;
  error: string;
  loading: boolean;
  /** Set once the start knows whether there is a repository to open. */
  ready: boolean;
  /** The open plan. */
  current: PlanDetail | null;
  /** The turn of Claude on it. */
  turn: Turn | null;
  /** The drafts submitted from the Inbox in this window (#265). */
  submitted: string[];
  lastSync: SyncResult | null;
  now: Date;
  work: Work | null;
  workError: string;
  /** Where an update of the app is. */
  update: UpdateState | null;
  /**
   * Why a plan did not open while another one is open: it shows in the Tasks
   * pane, because the open plan stays.
   */
  openError: string;
  /** The kept choice of the Tasks pane, and whether it is open over a plan. */
  paneOpen: boolean;
  paneOver: boolean;
  width: number;
}

/**
 * narrow says whether the Tasks pane beside the open plan would squeeze the
 * document: there it starts as the rail and opens over the content, which
 * leaves the kept choice alone (#294).
 */
export const narrow = (s: State): boolean => s.current !== null && s.width < 1400;

interface Backend {
  service: Calls;
  on: Bridge["on"];
  /** Without it the window says nothing about updates. */
  updates?: UpdateBridge;
}

/** AppStore holds the state; useSyncExternalStore reads it. */
export class AppStore {
  private readonly service: Calls;
  private readonly on: Bridge["on"];
  private readonly updates?: UpdateBridge;
  private readonly listeners = new Set<() => void>();
  /** Numbers the clicks that open or leave a plan: only the last one counts. */
  private opening = 0;
  private state: State;

  constructor({ service, on, updates }: Backend, width: number) {
    this.service = service;
    this.on = on;
    this.updates = updates;
    this.state = {
      status: null,
      repository: "",
      repositories: [],
      plans: null,
      inbox: null,
      tab: "inbox",
      exchanges: [],
      conversation: [],
      logError: "",
      error: "",
      loading: false,
      ready: false,
      current: null,
      turn: null,
      submitted: [],
      lastSync: null,
      now: new Date(),
      work: null,
      workError: "",
      update: null,
      openError: "",
      paneOpen: true,
      paneOver: false,
      width,
    };
  }

  readonly getState = (): State => this.state;

  readonly subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => void this.listeners.delete(listener);
  };

  private set(change: Partial<State>): void {
    const before = this.state;
    const next = { ...before, ...change };
    // Another plan or another width of the window closes the pane over it.
    if (next.current?.short_id !== before.current?.short_id || narrow(next) !== narrow(before)) next.paneOver = false;
    this.state = next;
    for (const listener of this.listeners) listener();
  }

  /** start follows the events and opens the last repository; the result ends the first. */
  start(): () => void {
    const ends = [
      this.on("sync", (r) => {
        if (r.repository !== this.state.repository) return;
        this.set({ lastSync: r });
        if (r.changed) void this.reload();
      }),
      this.on("work", (w) => this.showWork(w)),
      this.on("turn", (e) => {
        if (e.plan !== this.state.current?.short_id) return;
        this.set({ turn: applyTurn(this.state.turn, e) });
        if (e.kind === "answered" || e.kind === "stopped") void this.reload();
      }),
      this.on("firstmate", (e) => {
        if (e.repository !== this.state.repository) return;
        this.set({ exchanges: applyFirstmate(this.state.exchanges, e) });
        // A turn may have written plans, and its turn is in the log.
        if (e.kind === "answered" || e.kind === "failed" || e.kind === "stopped") {
          void this.reload();
          void this.loadConversation();
        }
      }),
    ];
    const clock = setInterval(() => this.set({ now: new Date() }), 5000);
    if (this.updates) ends.push(this.followUpdate(this.updates));
    void this.openLast();
    return () => {
      clearInterval(clock);
      ends.forEach((end) => end());
    };
  }

  /**
   * followUpdate shows where an update of the app is. It reads what was known
   * before the window listened; a state told meanwhile is newer. The result
   * ends it.
   */
  private followUpdate(updates: UpdateBridge): () => void {
    const end = updates.on((update) => this.set({ update }));
    void updates.Update().then((update) => this.state.update ?? this.set({ update }));
    return end;
  }

  readonly installUpdate = () => void this.updates?.InstallUpdate();
  readonly restartToUpdate = () => void this.updates?.RestartToUpdate();

  private async openLast(): Promise<void> {
    try {
      this.set({ paneOpen: await this.service.TasksPaneOpen() });
      const status = await this.service.Bfc();
      this.set({ status });
      this.set({ repositories: await this.service.Repositories() });
      const last = await this.service.LastRepository();
      if (last && status.found) await this.open(last);
    } catch (e) {
      this.set({ error: errorText(e) });
    }
    this.set({ ready: true });
  }

  setFocused(focused: boolean): void {
    void this.service.SetFocused(focused);
  }

  setWidth(width: number): void {
    this.set({ width });
  }

  showPane(open: boolean): void {
    if (narrow(this.state)) return this.set({ paneOver: open });
    this.set({ paneOpen: open });
    void this.service.SetTasksPaneOpen(open);
  }

  /** closeOver closes the Tasks pane that is open over a plan. */
  closeOver(): void {
    if (this.state.paneOver) this.set({ paneOver: false });
  }

  /** showWork takes an answer of bfc work unless a newer one is shown. */
  private showWork(work: Work): void {
    const { repository, work: shown } = this.state;
    if (work.repository !== repository || (shown && work.seq <= shown.seq)) return;
    this.set({ work, workError: "" });
  }

  /** loadWork reads on its own: it may ask GitHub, and a failure shows in the pane and stops nothing else. */
  private async loadWork(): Promise<void> {
    const dir = this.state.repository;
    try {
      this.showWork(await this.service.Work(dir));
    } catch (e) {
      if (dir === this.state.repository) this.set({ workError: errorText(e) });
    }
  }

  /**
   * reload reads the lists and the open plan again, keeping what is shown when
   * bfc fails (offline reading keeps working).
   */
  private async reload(): Promise<void> {
    const { repository } = this.state;
    if (!repository) return;
    // Another repository may be open by the time bfc answers.
    const same = () => this.state.repository === repository;
    void this.loadWork();
    try {
      const [plans, inbox] = await Promise.all([this.service.Plans(repository), this.service.Inbox(repository)]);
      if (!same()) return;
      this.set({ plans, inbox, error: "" });
      const id = this.state.current?.short_id;
      if (!id) return;
      const next = await this.service.Plan(repository, id);
      if (same() && this.state.current?.short_id === id) this.set({ current: next });
    } catch (e) {
      if (same()) this.set({ error: errorText(e) });
    }
  }

  /** thenReload runs a write and reloads either way, so that what is shown follows the plan's state. */
  private async thenReload(write: () => Promise<unknown>): Promise<void> {
    try {
      await write();
    } finally {
      await this.reload();
    }
  }

  async open(dir: string): Promise<void> {
    this.opening++;
    this.set({
      repository: dir,
      current: null,
      turn: null,
      lastSync: null,
      plans: null,
      inbox: null,
      work: null,
      workError: "",
      openError: "",
      exchanges: [],
      conversation: [],
      logError: "",
      submitted: [],
      tab: "inbox",
      error: "",
      loading: true,
    });
    void this.loadConversation();
    await this.reload();
    void this.service.OpenRepository(dir);
    this.set({ loading: false });
    // Only a folder that did open is offered again.
    if (this.state.repository === dir && this.state.plans) this.set({ repositories: await this.service.RememberRepository(dir) });
  }

  /** reopen opens a repository of the menu; one that is gone or no clone rejects, and the open one stays. */
  readonly reopen = async (dir: string): Promise<void> => {
    if (dir === this.state.repository) return;
    await this.service.Plans(dir);
    await this.open(dir);
  };

  readonly choose = async (): Promise<void> => {
    try {
      const dir = await this.service.ChooseRepository();
      if (dir) await this.open(dir);
    } catch (e) {
      this.set({ error: errorText(e) });
    }
  };

  readonly refresh = async (): Promise<void> => {
    await this.service.SyncNow(this.state.repository);
  };

  async show(tab: Tab): Promise<void> {
    this.set({ tab });
    if (tab === "conversation") await this.loadConversation();
  }

  private async loadConversation(): Promise<void> {
    const { repository } = this.state;
    const same = () => this.state.repository === repository;
    try {
      const conversation = await this.service.FirstmateLog(repository);
      if (same()) this.set({ conversation, logError: "" });
    } catch (e) {
      if (same()) this.set({ logError: errorText(e) });
    }
  }

  async openPlan(id: string): Promise<void> {
    const mine = ++this.opening;
    this.set({ error: "", openError: "" });
    try {
      const next = await this.service.Plan(this.state.repository, id);
      if (mine !== this.opening) return;
      // The Tasks pane opens a plan from another one: that one is left as by
      // going back, and its view is made anew for the next.
      if (this.state.current?.short_id !== id) await this.leave();
      if (mine === this.opening) this.set({ current: next });
    } catch (e) {
      if (mine === this.opening) this.set(this.state.current ? { openError: errorText(e) } : { error: errorText(e) });
    }
  }

  async back(): Promise<void> {
    this.opening++;
    this.set({ openError: "" });
    await this.leave();
    this.set({ current: null });
  }

  /** leave stops the turn of the plan that is left. */
  private async leave(): Promise<void> {
    const { current } = this.state;
    if (current) await this.service.StopAnswer(current.short_id);
    this.set({ turn: null });
  }

  /** onPlan runs a call on the open plan and reloads after it. */
  private async onPlan(write: (dir: string, id: string) => Promise<unknown>): Promise<void> {
    const { repository, current } = this.state;
    if (!current) return;
    await write(repository, current.short_id);
    await this.reload();
  }

  readonly send = (ref: string, body: string, to: string[]) =>
    this.onPlan((dir, id) => (to.length ? this.service.Ask(dir, id, to, ref, body) : this.service.Comment(dir, id, ref, body)));

  readonly reply = (message: string, body: string, to: string[]) => this.onPlan((dir) => this.service.Reply(dir, message, to, body));

  readonly askClaude = (ref: string, body: string) => this.onPlan((dir, id) => this.service.AskClaude(dir, id, ref, body));

  /** claude is what a Thread can do with Claude, beside the turn. */
  readonly claude = {
    answer: async (question: string) => {
      const { repository, current } = this.state;
      if (current) await this.service.Answer(repository, current.short_id, question);
    },
    stop: async () => {
      const { current } = this.state;
      if (current) await this.service.StopAnswer(current.short_id);
    },
    askAgain: (message: string, body: string) => this.onPlan((dir, id) => this.service.AskClaudeAgain(dir, id, message, body)),
  };

  /** approve and submit are the Gates on the open plan; a refusal stays in the box and the plan reloads too. */
  readonly approve = async (note: string) => {
    const { repository, current } = this.state;
    if (current) await this.thenReload(() => this.service.Approve(repository, current.short_id, note));
  };

  readonly submit = async () => {
    const { repository, current } = this.state;
    if (current) await this.thenReload(() => this.service.Submit(repository, current.short_id));
  };

  readonly firstmate = {
    onSend: async (text: string) => {
      await this.service.SendToFirstmate(this.state.repository, text);
    },
    onStop: () => this.service.StopFirstmate(),
  };

  /** decide is how the Inbox decides its own items (#265); the service wakes the First mate after each. */
  readonly decide = {
    answer: (id: string, body: string) => this.thenReload(() => this.service.AnswerQuestion(this.state.repository, id, body)),
    skip: (id: string) => this.thenReload(() => this.service.SkipQuestion(this.state.repository, id)),
    submit: (id: string) =>
      this.thenReload(async () => {
        await this.service.Submit(this.state.repository, id);
        this.set({ submitted: [...this.state.submitted, id] });
      }),
    approve: (id: string) => this.thenReload(() => this.service.Approve(this.state.repository, id, "")),
  };

  /** talk sends a message to the First mate, exactly as typed, and shows the conversation. */
  readonly talk = async (text: string) => {
    await this.service.SendToFirstmate(this.state.repository, text);
    if (this.state.current) await this.back();
  };

  readonly openPullRequest = async (number: number) => {
    const repository = await this.service.RepositoryURL(this.state.repository);
    await this.service.OpenURL(`${repository}/pull/${number}`);
  };

  readonly openURL = (url: string) => void this.service.OpenURL(url);
  readonly copyText = (text: string) => this.service.CopyText(text);
}
