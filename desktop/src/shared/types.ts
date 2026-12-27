// The data of the calls and events between the main process and the window.
// The fields are those bfc prints with --json. An answer of bfc passes its
// decoder in decode.ts, which fills a field that an older bfc does not
// print, so a field here is never undefined and a list is never null.

/** Person is an author or a viewer as bfc prints them. */
export interface Person {
  name: string;
  email: string;
}

/** Plan is one plan of bfc list --json, with the fields the list shows. */
export interface Plan {
  short_id: string;
  title: string;
  state: string;
  author: Person;
  labels: string[];
  last_activity: string;
}

/** Ref is a part of the plan a Message may point at (bfc show --json refs). */
export interface Ref {
  label: string;
  ref: string;
}

/** PlanDetail is one plan as bfc show --json prints it, with the fields the plan view uses. */
export interface PlanDetail {
  id: string;
  short_id: string;
  title: string;
  state: string;
  author: Person;
  labels: string[];
  created: string | null;
  last_activity: string;
  approvals: number;
  required_approvals: number;
  intent: string;
  plan: string | null;
  acceptance_criteria: string[];
  refs: Ref[];
  messages: Message[];
  approvers: string[];
  /**
   * The Approvals that an agent carried out on the approver's own words
   * (ADR 0049); empty from a bfc without it.
   */
  approvals_in_words: ApprovalInWords[];
  /** What the viewer may do now, decided by bfc. */
  actions: Action[];
  /** The current git author; empty from a bfc without it. */
  viewer: Person;
}

/**
 * ApprovalInWords is an Approval that an agent carried out: who gave it, the
 * harness, and the words that asked for it.
 */
export interface ApprovalInWords {
  email: string;
  agent: string;
  words: string;
}

/**
 * Action is an action of bfc show --json: whether the viewer may take it now
 * and, when not, why.
 */
export interface Action {
  name: string;
  allowed: boolean;
  reason: string;
}

/** BfcStatus says whether bfc can be run and its version, or why not. */
export interface BfcStatus {
  found: boolean;
  version: string;
  error: string;
  installURL: string;
}

/**
 * Message is a Message of the Discussion as bfc show --json prints it under
 * messages, and as bfc comment, bfc ask and bfc reply print the one they
 * wrote.
 */
export interface Message {
  id: string;
  author: Person;
  at: string;
  agent: string;
  to: string[];
  reply_to: string;
  ref: string;
  options: string[];
  recommended: string | null;
  skipped: boolean;
  body: string;
  /** Set for a Question only. */
  answered: boolean | null;
  skipped_by: Person | null;
}

/**
 * GateResult is the plan after a Gate of the Desktop app, as bfc approve
 * --json and bfc submit --json print it.
 */
export interface GateResult {
  short_id: string;
  state: string;
  approvals: number;
  required_approvals: number;
  approvers: string[];
}

/** InboxData is the Inbox reported by bfc inbox --json. */
export interface InboxData {
  identity: Person;
  findings: InboxFinding[];
  reviews: InboxPlan[];
  /** The drafts that wait only for the developer to submit them (#265). */
  submits: InboxSubmit[];
  merges: InboxMerge[];
  /** The Paused Tasks that wait on a person (#235). */
  blocked: InboxPlan[];
  questions: InboxQuestion[];
  work: InboxWork;
}

export interface InboxPlan {
  plan: string;
  short_id: string;
  title: string;
}

/**
 * InboxSubmit is a draft to submit. approve says that its author may approve
 * it in the same step (ADR 0049); false from a bfc without it.
 */
export interface InboxSubmit extends InboxPlan {
  approve: boolean;
}

export interface InboxFinding extends InboxPlan {
  pr: number;
  check: string;
  criterion: string;
  out_of_scope: string;
}

export interface InboxMerge extends InboxPlan {
  pr: number;
}

export interface InboxQuestion extends InboxPlan {
  id: string;
  author: Person;
  at: string;
  to: string[];
  ref: string;
  body: string;
  /**
   * The likely answers, and the one the asker recommends, "" when none;
   * grill says it may be skipped (#265).
   */
  options: string[];
  recommended: string;
  grill: boolean;
}

export interface InboxTask {
  id: string;
  text: string;
  state: string;
  holder: Person | null;
  agent: string;
}

export interface InboxYourPlan extends InboxPlan {
  labels: string[];
  state: string;
  done: InboxTask[];
  now: InboxTask[];
  next: InboxTask[];
}

export interface InboxWorkTask extends InboxPlan {
  task: InboxTask;
}

export interface InboxPausedTask extends InboxWorkTask {
  note: string;
}

export interface InboxWork {
  yours: InboxYourPlan[];
  ready: InboxWorkTask[];
  paused: InboxPausedTask[];
  alone: boolean;
}

/** Work is what bfc work --json says of all plans. */
export interface Work {
  repository: string;
  /**
   * Grows with each read, so that the window never replaces an answer with an
   * older one.
   */
  seq: number;
  viewer: Person;
  plans: WorkPlan[];
}

/** WorkPlan is one plan of bfc work --json. */
export interface WorkPlan {
  short_id: string;
  title: string;
  state: string;
  /** Null for a plan that is neither approved nor in progress. */
  phase: WorkPhase | null;
  tasks: WorkTask[];
  steps: WorkStep[];
}

/** WorkPhase is the Plan phase, decided by bfc. */
export interface WorkPhase {
  name: string;
  message: string;
  waits_on: Person[];
  command: string;
}

/** WorkTask is a Task with since when it has its state and the Tasks it waits for. */
export interface WorkTask {
  id: string;
  text: string;
  state: string;
  holder: Person | null;
  agent: string;
  since: string | null;
  waits_for: string[];
  /** Why its crewmate in this clone is Queued (#323); undefined when none is. */
  queued?: CrewWait;
}

/** WorkStep is the Change review or the pull request after the last Task. */
export interface WorkStep {
  step: string;
  state: string;
  round: number;
  verdict: string;
  number: number;
}

/** Crew has the crewmates of the clone, from bfc crew status --json (#322); the app adds repository. */
export interface Crew {
  repository: string;
  crewmates: Crewmate[];
  /** The plans that the runner finished; undefined with a bfc whose crewmates do not report. */
  finished?: { short_id: string; at: string }[];
  /** The open crewmates for a question (#326), oldest first; undefined with a bfc that has none. */
  questions?: CrewQuestion[];
  /** Those of both kinds that are Queued (#323), which are in no other list; undefined with a bfc that starts all at once. */
  queued?: { crewmates: Crewmate[]; questions: CrewQuestion[] };
  /** What waits at the limit of the Claude subscription, null when nothing does. */
  limit?: CrewLimit | null;
}

/** CrewWait says why a crewmate is Queued: reason is "room" on this computer, or "limit" of the subscription with its reset when that is known. */
export interface CrewWait {
  reason: string;
  since: string;
  reset?: string | null;
}

/** CrewLimit is the limit of the Claude subscription, at which work of this clone waits. */
export interface CrewLimit {
  since: string;
  /** When it resets, null when Claude Code did not say. */
  reset: string | null;
  /** The IDs of the crewmates that wait, and <Short ID>/<step> for a step after the last Task. */
  waiting: string[];
  /** Whether all of it goes on by itself; next is when one tries again, null while one does. */
  auto_resume: boolean;
  next: string | null;
}

/** CrewCost is what a crewmate cost, in dollars, over all its sessions. */
export interface CrewCost {
  spent: number;
  /** All that it may cost, null without a limit. */
  limit: number | null;
  /** The limit once more, which one press allows; null without a limit. */
  allow: number | null;
}

/** CrewQuestion is a crewmate that answers a question and has no plan (#326). What is not known is null. */
export interface CrewQuestion {
  /** crew-<4 characters> */
  id: string;
  /** What it finds out, in one sentence. */
  goal: string;
  /** The words with which the developer asked. */
  words: string;
  /** "queued", "working", "stopped", "stuck", "interrupted", "answered" or "closed". */
  state: string;
  /** Who stopped it, "developer", "firstmate", "limit" of its cost or "spend", when the account may spend no more, else null. */
  stopped_by: string | null;
  /** Why it is Queued. */
  wait?: CrewWait;
  model: string | null;
  start: string | null;
  last_activity: string | null;
  quiet: boolean;
  last_report: string | null;
  /** Its newest report: "answer", "stuck", "limit" or "spend". */
  report: { id: string; kind: string } | null;
  cost: CrewCost;
  last_entry: CrewEntry | null;
}

/** CrewReport is a report of a crewmate for a question, whole; sure is "high", "medium" or "low" for an answer. */
export interface CrewReport {
  id: string;
  kind: string;
  sure: string;
  text: string;
  at: string;
}

/** Crewmate is the session of one Task that the runner of this clone started. What is not known is null. */
export interface Crewmate {
  /** <Short ID>/T-<n> */
  id: string;
  short_id: string;
  title: string;
  task: string;
  text: string;
  /** "queued", "working", "stopped", "stuck", "interrupted", "paused", "blocked" or "completed". */
  state: string;
  /** Who stopped it, "developer", "firstmate", at its cost limit "limit" or, when the account may spend no more, "spend", else null; undefined with a bfc that cannot steer and stop one. */
  stopped_by?: string | null;
  /** Why it is Queued. */
  wait?: CrewWait;
  model: string | null;
  start: string | null;
  end: string | null;
  last_activity: string | null;
  /** It works and said nothing for 20 minutes. */
  quiet: boolean;
  last_report: string | null;
  /** Its newest report (#325): "done", "stuck", "decision", "limit" or "spend"; null or undefined without one. */
  report?: { id: string; kind: string } | null;
  /** What it cost; undefined with a bfc that has no limit. */
  cost?: CrewCost;
  /** The last text or tool call of a working one, cut to a line. */
  last_entry: CrewEntry | null;
}

/** CrewEntry is one line of a session: a text, a tool call, a result, an error, words that someone said to the crewmate or a note of bfc. */
export interface CrewEntry {
  at: string | null;
  kind: string;
  text: string;
  tool: string;
  tool_id: string;
  input: Record<string, unknown>;
  /** Of words: their ID and who said them, "developer" or "firstmate". */
  id?: string;
  from?: string;
}

/** CrewWords are words that a crewmate has not read. */
export interface CrewWords {
  id: string;
  from: string;
  text: string;
}

/** CrewLog is a part of a session, from bfc crew log --json; next is where the next part begins. */
export interface CrewLog {
  id: string;
  entries: CrewEntry[];
  /** All words not read yet, oldest first; undefined with an older bfc. */
  unread?: CrewWords[];
  next: number;
}

/** Steered is what bfc crew steer says of the words with the ID words: "read", "waiting" or "starting". */
export interface Steered {
  words: string;
  state: string;
}

/**
 * FirstmateLogEvent is one text or tool event of a turn in the log. The
 * window shows them only in the conversation view.
 */
export interface FirstmateLogEvent {
  kind: string;
  text: string;
  tool: string;
}

/** FirstmateTurn is one turn of bfc firstmate log --json. */
export interface FirstmateTurn {
  at: string;
  message: string;
  reply: string;
  events: FirstmateLogEvent[];
  error: string;
}

/** SyncResult is the outcome of one bfc sync. */
export interface SyncResult {
  repository: string;
  ok: boolean;
  /** Set when the pull brought something new. */
  changed: boolean;
  /**
   * The first line of bfc's error; conflict is set when the local and remote
   * plans differ in the same files.
   */
  error: string;
  conflict: boolean;
  at: string;
}

/**
 * TurnEvent reports a Claude turn on a Question to the window: kind is
 * "started", "text" (a line the agent wrote, in text), "answered" (reply is
 * the reply Message), "stopped", or "failed" (error is bfc's error;
 * missingClaude is set when the claude command is not installed).
 */
export interface TurnEvent {
  plan: string;
  question: string;
  kind: "started" | "text" | "answered" | "stopped" | "failed";
  text: string;
  error: string;
  missingClaude: boolean;
  installURL: string;
  reply: Message | null;
}

/**
 * FirstmateEvent reports one message or wake of the First mate to the window.
 * kind is "queued" (message is the developer's text; a wake has none),
 * "started" (the turn runs: show the working mark), "answered" (reply is the
 * final reply), "failed" (error is the first line of bfc's error), "stopped",
 * or "idle" (a wake that started no turn: forget it). The id is the same for
 * all events of one message.
 */
export interface FirstmateEvent {
  id: number;
  /** When the run began, before the turn that bfc logs for it; of a queued message, when it came. */
  at: string;
  repository: string;
  kind: "queued" | "started" | "answered" | "failed" | "stopped" | "idle";
  wake: boolean;
  message: string;
  reply: string;
  error: string;
}
