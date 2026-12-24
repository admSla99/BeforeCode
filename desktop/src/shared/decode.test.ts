import { expect, it } from "vitest";
import * as decode from "./decode";

// AC-3: Go filled a field that an older bfc does not print with its zero
// value; so does the decoder, at every depth. A list is empty, never null.
it("fills the fields that bfc does not print", () => {
  const nobody = { name: "", email: "" };
  expect(decode.plans([{ short_id: "bfc-1aaa", author: { name: "Ada" } }])).toEqual([
    { short_id: "bfc-1aaa", title: "", state: "", author: { name: "Ada", email: "" }, labels: [], last_activity: "" },
  ]);
  expect(decode.planDetail({ short_id: "bfc-1aaa", messages: [{ id: "01Q" }], actions: [{ name: "submit" }] })).toEqual({
    id: "",
    short_id: "bfc-1aaa",
    title: "",
    state: "",
    author: nobody,
    labels: [],
    created: null,
    last_activity: "",
    approvals: 0,
    required_approvals: 0,
    intent: "",
    plan: null,
    acceptance_criteria: [],
    refs: [],
    messages: [
      { id: "01Q", author: nobody, at: "", agent: "", to: [], reply_to: "", ref: "", options: [], recommended: null, skipped: false, body: "", answered: null, skipped_by: null },
    ],
    approvers: [],
    approvals_in_words: [],
    actions: [{ name: "submit", allowed: false, reason: "" }],
    viewer: nobody,
  });
  expect(decode.inbox({ work: { yours: [{ short_id: "bfc-1aaa" }] }, submits: [{ short_id: "bfc-2bbb" }], questions: null })).toEqual({
    identity: nobody,
    findings: [],
    reviews: [],
    submits: [{ plan: "", short_id: "bfc-2bbb", title: "", approve: false }],
    merges: [],
    blocked: [],
    questions: [],
    work: { yours: [{ plan: "", short_id: "bfc-1aaa", title: "", labels: [], state: "", done: [], now: [], next: [] }], ready: [], paused: [], alone: false },
  });
  expect(decode.work({ plans: [{ tasks: [{ id: "T-1" }], steps: [{ step: "pull-request" }] }] }).plans).toEqual([
    {
      short_id: "",
      title: "",
      state: "",
      phase: null,
      tasks: [{ id: "T-1", text: "", state: "", holder: null, agent: "", since: null, waits_for: [] }],
      steps: [{ step: "pull-request", state: "", round: 0, verdict: "", number: 0 }],
    },
  ]);
  expect(decode.crew({ crewmates: [{ id: "bfc-1aaa/T-1", last_entry: {} }] }).crewmates).toEqual([
    {
      id: "bfc-1aaa/T-1",
      short_id: "",
      title: "",
      task: "",
      text: "",
      state: "",
      model: null,
      start: null,
      end: null,
      last_activity: null,
      quiet: false,
      last_report: null,
      last_entry: { at: null, kind: "", text: "", tool: "", tool_id: "", input: {} },
    },
  ]);
  expect(decode.crewLog({ id: "bfc-1aaa/T-1" })).toEqual({ id: "bfc-1aaa/T-1", entries: [], next: 0 });
  expect(decode.firstmateLog([{ message: "hi" }])).toEqual([{ at: "", message: "hi", reply: "", events: [], error: "" }]);
  expect(decode.gateResult({}).approvers).toEqual([]);
  expect(decode.plans(null)).toEqual([]);
});

it("keeps what bfc prints and drops fields the app does not know", () => {
  const m = decode.message({ id: "01R", to: ["ai"], recommended: "x", answered: false, skipped_by: { name: "Ben", email: "b@e" }, blocks: [1] });
  expect(m).toMatchObject({ id: "01R", to: ["ai"], recommended: "x", answered: false, skipped_by: { name: "Ben", email: "b@e" } });
  expect(m).not.toHaveProperty("blocks");
});

it("names the field that has another type", () => {
  expect(() => decode.plans([{}, { author: { name: 1 } }])).toThrow("[1].author.name is not a string");
  expect(() => decode.plans({})).toThrow("the answer is not a list");
  expect(() => decode.work({ plans: [{ phase: "x" }] })).toThrow("plans[0].phase is not an object");
  expect(() => decode.crewLog({ entries: [{ input: [1] }] })).toThrow("entries[0].input is not an object");
  expect(() => decode.gateResult({ approvals: "1" })).toThrow("approvals is not a number");
});

// Plan bfc-nkp3 AC-12: what an older bfc does not print is undefined, not empty.
it("tells a bfc that cannot steer a crewmate from one that can", () => {
  const of = (c: object) => decode.crew({ crewmates: [c] }).crewmates[0].stopped_by;
  expect([of({}), of({ stopped_by: null }), of({ stopped_by: "firstmate" })]).toEqual([undefined, null, "firstmate"]);
  expect(decode.crewLog({}).unread).toBeUndefined();
  const words = { id: "01A", from: "developer", text: "Use tabs." };
  expect(decode.crewLog({ entries: [{ kind: "words", ...words }], unread: [{ ...words, at: "2026-12-24T09:00:00Z" }] })).toMatchObject({ entries: [{ kind: "words", ...words }], unread: [words] });
});

// Plan bfc-g5ya AC-13 (#325): an older bfc has neither reports nor finished plans.
it("tells a bfc whose crewmates do not report from one whose do", () => {
  const old = decode.crew({ crewmates: [{}] });
  expect([old.finished, old.crewmates[0].report]).toEqual([undefined, undefined]);
  expect(decode.crew({ crewmates: [{ report: null }, { report: { id: "01", kind: "stuck" } }], finished: [{ plan: "01", short_id: "bfc-1aaa", at: "2026-12-24T09:00:00Z" }] })).toMatchObject({
    crewmates: [{ report: null }, { report: { id: "01", kind: "stuck" } }],
    finished: [{ short_id: "bfc-1aaa", at: "2026-12-24T09:00:00Z" }],
  });
});
