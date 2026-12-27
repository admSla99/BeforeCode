// The state of the window and what changes it. The view (App.tsx) only shows
// it; the calls and events of the main process come in as a Backend.
import type { Bridge, Calls } from "@shared/api";
import type { BfcStatus, CrewLimit, Crewmate, CrewQuestion, FirstmateTurn, InboxData, Plan, PlanDetail, SyncResult, Work } from "@shared/types";
import type { UpdateBridge, UpdateState } from "@shared/update";
import { errorText } from "./action";
import { applyTurn, type Turn } from "./claude";
import { applyFirstmate, type Exchange } from "./firstmate";

export interface State {
  status: BfcStatus | null;
  repository: string;
  /** The repositories opened last, for the menu. */
  repositories: string[];
  plans: Plan[] | null;
  inbox: InboxData | null;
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
  lastSync: SyncResult | null;
  now: Date;
  work: Work | null;
  workError: string;
  /** The crewmates of the clone, those that are Queued last; none with a bfc that does not know them. */
  crew: Crewmate[];
  /** Its crewmates for a question, in the same way. */
  questions: CrewQuestion[];
  /** The limit of the Claude subscription, while work of the clone waits at it. */
  limit: CrewLimit | null;
  /** The crewmate whose session is open, as last heard of. */
  crewmate: Crewmate | CrewQuestion | null;
  /** Where an update of the app is. */
  update: UpdateState | null;
}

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

  constructor({ service, on, updates }: Backend) {
    this.service = service;
    this.on = on;
    this.updates = updates;
    this.state = {
      status: null,
      repository: "",
      repositories: [],
      plans: null,
      inbox: null,
      exchanges: [],
      conversation: [],
      logError: "",
      error: "",
      loading: false,
      ready: false,
      current: null,
      turn: null,
      lastSync: null,
      now: new Date(),
      work: null,
      workError: "",
      crew: [],
      questions: [],
      limit: null,
      crewmate: null,
      update: null,
    };
  }

  readonly getState = (): State => this.state;

  readonly subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => void this.listeners.delete(listener);
  };

  private set(change: Partial<State>): void {
    this.state = { ...this.state, ...change };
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
      this.on("crew", ({ repository, crewmates, questions = [], queued, limit = null }) => {
        if (repository !== this.state.repository) return;
        const { crewmate } = this.state;
        const crew = [...crewmates, ...(queued?.crewmates ?? [])];
        const asked = [...questions, ...(queued?.questions ?? [])];
        this.set({ crew, questions: asked, limit, crewmate: crewmate && ([...crew, ...asked].find((c) => c.id === crewmate.id) ?? crewmate) });
      }),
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

  /** showWork takes an answer of bfc work unless a newer one is shown. */
  private showWork(work: Work): void {
    const { repository, work: shown } = this.state;
    if (work.repository !== repository || (shown && work.seq <= shown.seq)) return;
    this.set({ work, workError: "" });
  }

  /** loadWork reads on its own: it may ask GitHub, and a failure shows in the list and stops nothing else. */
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
      crew: [],
      questions: [],
      limit: null,
      crewmate: null,
      exchanges: [],
      conversation: [],
      logError: "",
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
    this.set({ error: "" });
    try {
      const next = await this.service.Plan(this.state.repository, id);
      if (mine !== this.opening) return;
      // The list opens a plan from another one: that one is left as by going
      // back, and its view is made anew for the next.
      if (this.state.current?.short_id !== id) await this.leave();
      if (mine === this.opening) this.set({ current: next });
    } catch (e) {
      if (mine === this.opening) this.set({ error: errorText(e) });
    }
  }

  async back(): Promise<void> {
    this.opening++;
    this.set({ error: "" });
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

  /** decide records what the developer decides on a card; the service wakes the First mate after each. */
  readonly decide = {
    answer: (id: string, body: string) => this.thenReload(() => this.service.AnswerQuestion(this.state.repository, id, body)),
    skip: (id: string) => this.thenReload(() => this.service.SkipQuestion(this.state.repository, id)),
  };

  readonly stopFirstmate = () => this.service.StopFirstmate();

  /** talk sends a message to the First mate, exactly as typed, and shows the conversation. */
  readonly talk = async (text: string) => {
    await this.service.SendToFirstmate(this.state.repository, text);
    if (this.state.current) await this.back();
  };

  /** openCrewmate opens the session of a crewmate, closeCrewmate closes it. */
  readonly openCrewmate = (crewmate: Crewmate | CrewQuestion) => this.set({ crewmate });
  readonly closeCrewmate = () => this.set({ crewmate: null });
  readonly readCrewLog = (id: string, after: number) => this.service.CrewLog(this.state.repository, id, after);

  readonly steerCrewmate = (id: string, text: string) => this.service.SteerCrewmate(this.state.repository, id, text);
  readonly stopCrewmate = (id: string) => this.service.StopCrewmate(this.state.repository, id);
  readonly readCrewReports = (id: string) => this.service.CrewReports(this.state.repository, id);
  readonly allowCrewmate = (id: string, dollars: number) => this.service.AllowCrewmate(this.state.repository, id, dollars);
  /** endCrewmate closes a crewmate for a question, and its session with it. */
  readonly endCrewmate = (id: string) => this.service.CloseCrewmate(this.state.repository, id);
  /** resumeCrew starts all that waits at the limit of the subscription. */
  readonly resumeCrew = () => this.service.ResumeCrew(this.state.repository);
  readonly setAutoResume = (on: boolean) => this.service.SetAutoResume(this.state.repository, on);

  readonly openPullRequest = async (number: number) => {
    const repository = await this.service.RepositoryURL(this.state.repository);
    await this.service.OpenURL(`${repository}/pull/${number}`);
  };

  readonly openURL = (url: string) => void this.service.OpenURL(url);
  readonly copyText = (text: string) => this.service.CopyText(text);
}
