// What the window may ask of the main process and what it is told. The names
// are those of the Go service the old app had.
import type {
  BfcStatus,
  Crew,
  CrewLog,
  CrewReport,
  FirstmateEvent,
  FirstmateTurn,
  GateResult,
  InboxData,
  Message,
  Plan,
  PlanDetail,
  Steered,
  SyncResult,
  TurnEvent,
  Work,
} from "./types";

/** Calls are the calls of the window. Each rejects with bfc's own text. */
export interface Calls {
  Bfc(): Promise<BfcStatus>;
  LastRepository(): Promise<string>;
  ChooseRepository(): Promise<string>;
  /** The repositories opened last, the newest first. */
  Repositories(): Promise<string[]>;
  /** Puts an opened repository first among them and returns them. */
  RememberRepository(dir: string): Promise<string[]>;
  OpenRepository(dir: string): Promise<void>;
  SetFocused(focused: boolean): Promise<void>;
  SyncNow(dir: string): Promise<SyncResult>;
  Plans(dir: string): Promise<Plan[]>;
  Plan(dir: string, id: string): Promise<PlanDetail>;
  Inbox(dir: string): Promise<InboxData>;
  Work(dir: string): Promise<Work>;
  /** The session of a crewmate from the offset after on; -1 begins at its tail. */
  CrewLog(dir: string, id: string, after: number): Promise<CrewLog>;
  /** Says text to a crewmate, exactly as typed. */
  SteerCrewmate(dir: string, id: string, text: string): Promise<Steered>;
  StopCrewmate(dir: string, id: string): Promise<void>;
  /** The reports of a crewmate for a question, whole and oldest first (#326). */
  CrewReports(dir: string, id: string): Promise<CrewReport[]>;
  /** Allows a crewmate at its cost limit so many dollars more, which starts it again. */
  AllowCrewmate(dir: string, id: string, dollars: number): Promise<void>;
  /** Closes a crewmate for a question: its worktree goes, its reports stay. */
  CloseCrewmate(dir: string, id: string): Promise<void>;
  /** Starts everything in the clone that waits at the limit of the Claude subscription (#323). */
  ResumeCrew(dir: string): Promise<void>;
  /** Turns auto resume on or off for the developer, in every repository. */
  SetAutoResume(dir: string, on: boolean): Promise<void>;
  Comment(dir: string, id: string, ref: string, body: string): Promise<Message>;
  Ask(dir: string, id: string, to: string[], ref: string, body: string): Promise<Message>;
  Reply(dir: string, messageID: string, to: string[], body: string): Promise<Message>;
  AnswerQuestion(dir: string, messageID: string, body: string): Promise<Message>;
  SkipQuestion(dir: string, messageID: string): Promise<Message>;
  Submit(dir: string, id: string): Promise<GateResult>;
  Approve(dir: string, id: string, note: string): Promise<GateResult>;
  AskClaude(dir: string, plan: string, ref: string, body: string): Promise<Message>;
  AskClaudeAgain(dir: string, plan: string, messageID: string, body: string): Promise<Message>;
  Answer(dir: string, plan: string, question: string): Promise<void>;
  Answering(plan: string): Promise<string>;
  StopAnswer(plan: string): Promise<void>;
  SendToFirstmate(dir: string, message: string): Promise<number>;
  StopFirstmate(): Promise<void>;
  FirstmateLog(dir: string): Promise<FirstmateTurn[]>;
  /** The page of the repository on GitHub. */
  RepositoryURL(dir: string): Promise<string>;
  /** Opens a link in the system browser. */
  OpenURL(url: string): Promise<void>;
  /** Puts text on the clipboard. */
  CopyText(text: string): Promise<void>;
}

export type CallName = keyof Calls;

/** ArgKind is the type of an argument, checked where a call arrives: a number is whole, and dollars are above 0 and may have cents. */
export type ArgKind = "string" | "strings" | "boolean" | "number" | "dollars";

/** The calls with the types of their arguments. */
export const calls: Record<CallName, readonly ArgKind[]> = {
  Bfc: [],
  LastRepository: [],
  ChooseRepository: [],
  Repositories: [],
  RememberRepository: ["string"],
  OpenRepository: ["string"],
  SetFocused: ["boolean"],
  SyncNow: ["string"],
  Plans: ["string"],
  Plan: ["string", "string"],
  Inbox: ["string"],
  Work: ["string"],
  CrewLog: ["string", "string", "number"],
  SteerCrewmate: ["string", "string", "string"],
  StopCrewmate: ["string", "string"],
  CrewReports: ["string", "string"],
  AllowCrewmate: ["string", "string", "dollars"],
  CloseCrewmate: ["string", "string"],
  ResumeCrew: ["string"],
  SetAutoResume: ["string", "boolean"],
  Comment: ["string", "string", "string", "string"],
  Ask: ["string", "string", "strings", "string", "string"],
  Reply: ["string", "string", "strings", "string"],
  AnswerQuestion: ["string", "string", "string"],
  SkipQuestion: ["string", "string"],
  Submit: ["string", "string"],
  Approve: ["string", "string", "string"],
  AskClaude: ["string", "string", "string", "string"],
  AskClaudeAgain: ["string", "string", "string", "string"],
  Answer: ["string", "string", "string"],
  Answering: ["string"],
  StopAnswer: ["string"],
  SendToFirstmate: ["string", "string"],
  StopFirstmate: [],
  FirstmateLog: ["string"],
  RepositoryURL: ["string"],
  OpenURL: ["string"],
  CopyText: ["string"],
};

export const callNames = Object.keys(calls) as CallName[];

/** Events are what the main process tells the window. */
export interface Events {
  sync: SyncResult;
  turn: TurnEvent;
  firstmate: FirstmateEvent;
  work: Work;
  crew: Crew;
}

export type EventName = keyof Events;

export const eventNames: readonly EventName[] = ["sync", "turn", "firstmate", "work", "crew"];

/**
 * Answer is what an IPC handler returns. Electron puts its own words before
 * the text of an error thrown in a handler, so an error travels as a value.
 */
export type Answer<T> = { ok: true; value: T } | { ok: false; error: string };

/** The IPC channel of a call and of an event. */
export const callChannel = (name: CallName) => `call:${name}`;
export const eventChannel = (name: EventName) => `event:${name}`;

/** Bridge is what the preload script puts on window.bfc, and nothing else. */
export interface Bridge {
  calls: { [K in CallName]: (...args: Parameters<Calls[K]>) => Promise<Answer<Awaited<ReturnType<Calls[K]>>>> };
  /** on calls listener for each event of this name; the result ends that. */
  on<K extends EventName>(name: K, listener: (data: Events[K]) => void): () => void;
}
