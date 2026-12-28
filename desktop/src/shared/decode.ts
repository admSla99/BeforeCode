// The decoders of what bfc prints with --json. Go filled a field that an older
// bfc does not print with its zero value, and the views rely on that; here the
// decoder does it: "", 0 and false, an empty list, an object of zero values,
// and null where the type says so. A field the app does not know is dropped,
// and one of another type is an error that names it.
import type {
  Action,
  ApprovalInWords,
  Crew,
  CrewEntry,
  CrewCost,
  CrewLimit,
  CrewLog,
  Crewmate,
  CrewQuestion,
  CrewReport,
  CrewWait,
  CrewWords,
  FirstmateLogEvent,
  FirstmateTurn,
  GateResult,
  InboxData,
  InboxFinding,
  InboxMerge,
  InboxPausedTask,
  InboxPlan,
  InboxQuestion,
  InboxSubmit,
  InboxTask,
  InboxWork,
  InboxWorkTask,
  InboxYourPlan,
  Message,
  Person,
  Plan,
  PlanDetail,
  Ref,
  Steered,
  Work,
  WorkPhase,
  WorkPlan,
  WorkStep,
  WorkTask,
} from "./types";

/** Decoder turns a value of JSON at a place in the answer into a T. */
type Decoder<T> = (value: unknown, at?: string) => T;

function fail(at: string, what: string): never {
  throw new Error(`${at || "the answer"} is not ${what}`);
}

const text: Decoder<string> = (v, at = "") => (v == null ? "" : typeof v === "string" ? v : fail(at, "a string"));
const number: Decoder<number> = (v, at = "") => (v == null ? 0 : typeof v === "number" ? v : fail(at, "a number"));
const flag: Decoder<boolean> = (v, at = "") => (v == null ? false : typeof v === "boolean" ? v : fail(at, "true or false"));

const nullable =
  <T>(decode: Decoder<T>): Decoder<T | null> =>
  (v, at) =>
    v == null ? null : decode(v, at);

/** optional is a field that an older bfc does not print, and that says so by being undefined. */
const optional =
  <T>(decode: Decoder<T>): Decoder<T | undefined> =>
  (v, at) =>
    v === undefined ? undefined : decode(v, at);

const list =
  <T>(decode: Decoder<T>): Decoder<T[]> =>
  (v, at = "") =>
    v == null ? [] : Array.isArray(v) ? v.map((x, i) => decode(x, `${at}[${i}]`)) : fail(at, "a list");

type Fields<T> = { [K in keyof T]-?: Decoder<T[K]> };

const object =
  <T>(fields: Fields<T>): Decoder<T> =>
  (v, at = "") => {
    if (v != null && (typeof v !== "object" || Array.isArray(v))) fail(at, "an object");
    const from = (v ?? {}) as Record<string, unknown>;
    const names = Object.keys(fields) as (keyof T & string)[];
    return Object.fromEntries(names.map((name) => [name, fields[name](from[name], at ? `${at}.${name}` : name)])) as T;
  };

const texts = list(text);
const person = object<Person>({ name: text, email: text });

const messageFields: Fields<Message> = {
  id: text,
  author: person,
  at: text,
  agent: text,
  to: texts,
  reply_to: text,
  ref: text,
  options: texts,
  recommended: nullable(text),
  skipped: flag,
  body: text,
  answered: nullable(flag),
  skipped_by: nullable(person),
};

/** message is a Message as bfc comment, ask, reply and answer print it. */
export const message = object(messageFields);

/** plans is bfc list --json. */
export const plans = list(object<Plan>({ short_id: text, title: text, state: text, author: person, labels: texts, last_activity: text }));

/** planDetail is bfc show --json. */
export const planDetail = object<PlanDetail>({
  id: text,
  short_id: text,
  title: text,
  state: text,
  author: person,
  labels: texts,
  created: nullable(text),
  last_activity: text,
  approvals: number,
  required_approvals: number,
  intent: text,
  plan: nullable(text),
  acceptance_criteria: texts,
  refs: list(object<Ref>({ label: text, ref: text })),
  messages: list(message),
  approvers: texts,
  approvals_in_words: list(object<ApprovalInWords>({ email: text, agent: text, words: text })),
  actions: list(object<Action>({ name: text, allowed: flag, reason: text })),
  viewer: person,
});

/** gateResult is bfc submit --json and bfc approve --json. */
export const gateResult = object<GateResult>({ short_id: text, state: text, approvals: number, required_approvals: number, approvers: texts });

/** version is bfc version --json. */
export const version = object<{ version: string }>({ version: text });

const inboxPlan: Fields<InboxPlan> = { plan: text, short_id: text, title: text };
const inboxTask = object<InboxTask>({ id: text, text, state: text, holder: nullable(person), agent: text });

/** inbox is bfc inbox --json. */
export const inbox = object<InboxData>({
  identity: person,
  findings: list(object<InboxFinding>({ ...inboxPlan, pr: number, check: text, criterion: text, out_of_scope: text })),
  reviews: list(object<InboxPlan>(inboxPlan)),
  submits: list(object<InboxSubmit>({ ...inboxPlan, approve: flag })),
  merges: list(object<InboxMerge>({ ...inboxPlan, pr: number })),
  blocked: list(object<InboxPlan>(inboxPlan)),
  questions: list(
    object<InboxQuestion>({
      ...inboxPlan,
      id: text,
      author: person,
      at: text,
      to: texts,
      ref: text,
      body: text,
      options: texts,
      recommended: text,
      grill: flag,
    }),
  ),
  work: object<InboxWork>({
    yours: list(object<InboxYourPlan>({ ...inboxPlan, labels: texts, state: text, done: list(inboxTask), now: list(inboxTask), next: list(inboxTask) })),
    ready: list(object<InboxWorkTask>({ ...inboxPlan, task: inboxTask })),
    paused: list(object<InboxPausedTask>({ ...inboxPlan, task: inboxTask, note: text })),
    alone: flag,
  }),
});

const crewWait = object<CrewWait>({ reason: text, since: text, reset: optional(nullable(text)) });

/** work is bfc work --json; the app adds repository and seq. */
export const work = object<Work>({
  repository: text,
  seq: number,
  viewer: person,
  plans: list(
    object<WorkPlan>({
      short_id: text,
      title: text,
      state: text,
      phase: nullable(object<WorkPhase>({ name: text, message: text, waits_on: list(person), command: text })),
      tasks: list(object<WorkTask>({ id: text, text, state: text, holder: nullable(person), agent: text, since: nullable(text), waits_for: texts, queued: optional(crewWait) })),
      steps: list(object<WorkStep>({ step: text, state: text, round: number, verdict: text, number })),
    }),
  ),
});

/** record is an object whose fields the app does not know, {} without one. */
const record: Decoder<Record<string, unknown>> = (v, at = "") => (v == null ? {} : typeof v === "object" && !Array.isArray(v) ? (v as Record<string, unknown>) : fail(at, "an object"));

const crewEntry = object<CrewEntry>({ at: nullable(text), kind: text, text, tool: text, tool_id: text, input: record, id: optional(text), from: optional(text) });

const crewCost = object<CrewCost>({ spent: number, limit: nullable(number), allow: nullable(number) });
const reportName = nullable(object<{ id: string; kind: string }>({ id: text, kind: text }));

const crewmate = object<Crewmate>({
  id: text,
  short_id: text,
  title: text,
  task: text,
  text,
  state: text,
  stopped_by: optional(nullable(text)),
  wait: optional(crewWait),
  model: nullable(text),
  start: nullable(text),
  end: nullable(text),
  last_activity: nullable(text),
  quiet: flag,
  last_report: nullable(text),
  report: optional(reportName),
  cost: optional(crewCost),
  last_entry: nullable(crewEntry),
});

const crewQuestion = object<CrewQuestion>({
  id: text,
  goal: text,
  words: text,
  state: text,
  stopped_by: nullable(text),
  wait: optional(crewWait),
  model: nullable(text),
  start: nullable(text),
  last_activity: nullable(text),
  quiet: flag,
  last_report: nullable(text),
  report: reportName,
  cost: crewCost,
  last_entry: nullable(crewEntry),
});

/** crew is bfc crew status --json; the app adds repository. */
export const crew = object<Crew>({
  repository: text,
  crewmates: list(crewmate),
  finished: optional(list(object<{ short_id: string; at: string }>({ short_id: text, at: text }))),
  questions: optional(list(crewQuestion)),
  queued: optional(object<NonNullable<Crew["queued"]>>({ crewmates: list(crewmate), questions: list(crewQuestion) })),
  limit: optional(nullable(object<CrewLimit>({ since: text, reset: nullable(text), waiting: texts, auto_resume: flag, next: nullable(text) }))),
});

/** crewReports are the reports of bfc crew show --json, oldest first. */
export const crewReports: Decoder<CrewReport[]> = (v) => object<{ reports: CrewReport[] }>({ reports: list(object<CrewReport>({ id: text, kind: text, sure: text, text, at: text })) })(v).reports;

/** crewLog is bfc crew log --json. */
export const crewLog = object<CrewLog>({ id: text, entries: list(crewEntry), unread: optional(list(object<CrewWords>({ id: text, from: text, text }))), next: number });

/** steered is bfc crew steer --json. */
export const steered = object<Steered>({ words: text, state: text });

/** firstmateLog is bfc firstmate log --json. */
export const firstmateLog = list(
  object<FirstmateTurn>({ at: text, message: text, reply: text, events: list(object<FirstmateLogEvent>({ kind: text, text, tool: text })), error: text }),
);

/** firstmateEvent is one line of bfc firstmate --json. */
export const firstmateEvent = object<{ kind: string; text: string }>({ kind: text, text });
