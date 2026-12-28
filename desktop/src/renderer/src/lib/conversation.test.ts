import { describe, expect, it } from "vitest";
import * as decode from "@shared/decode";
import type { FirstmateEvent } from "@shared/types";
import { cardsOf, conversation, wakeMessage } from "./conversation";
import { applyFirstmate, type Exchange } from "./firstmate";

const at = (minute: number) => `2026-12-23T10:${String(minute).padStart(2, "0")}:00.123456789Z`;
const turns = (...list: object[]) => decode.firstmateLog(list);
const exchange = (id: number, status: Exchange["status"], over: Partial<Exchange> = {}): Exchange => ({ id, at: at(id), message: `m${id}`, wake: false, status, reply: "", error: "", ...over });
const shown = (items: ReturnType<typeof conversation>) => items.map((x) => `${x.message}|${x.reply || x.error}|${x.state}`);

// Plan bfc-5gmf AC-5
describe("conversation", () => {
  it("has the turns of the log in their order, then what runs and waits", () => {
    const items = conversation(turns({ at: at(1), message: "one", reply: "1" }, { at: at(2), message: "two", error: "rate limited" }), [exchange(3, "working"), exchange(4, "queued")]);
    expect(shown(items)).toEqual(["one|1|done", "two|rate limited|failed", "m3||working", "m4||queued"]);
  });

  it("shows a turn once when it is in the log too", () => {
    const list = [exchange(3, "answered", { message: "yes", reply: "First." }), exchange(5, "answered", { message: "yes", reply: "Second." })];
    const log = [{ at: at(1), message: "yes", reply: "Long ago." }, { at: at(3), message: "yes", reply: "First." }];
    expect(shown(conversation(turns(...log), list))).toEqual(["yes|Long ago.|done", "yes|First.|done", "yes|Second.|done"]);
    // The log may be read before the event of the end arrives.
    expect(shown(conversation(turns({ at: at(3), message: "m3", reply: "R" }), [exchange(3, "working")]))).toEqual(["m3|R|done"]);
    expect(shown(conversation(turns({ at: at(3), message: "m3", reply: "R" }), [exchange(3, "queued")]))).toEqual(["m3|R|done", "m3||queued"]);
  });

  // On Windows a stopped turn, and everywhere one that never started, is not in the log.
  it("keeps a turn that the log does not have at its place", () => {
    const list = [exchange(2, "stopped"), exchange(3, "failed", { error: "a First mate turn is running in this clone" })];
    expect(shown(conversation(turns({ at: at(1), message: "one", reply: "1" }, { at: at(4), message: "four", reply: "4" }), list))).toEqual([
      "one|1|done",
      "m2||stopped",
      "m3|a First mate turn is running in this clone|failed",
      "four|4|done",
    ]);
  });

  // Every wake has the same message, and a developer may send the same again.
  it.each([
    ["a stopped wake", true, "stopped", ""],
    ["a failed wake", true, "failed", "a First mate turn is running in this clone"],
    ["a stopped message", false, "stopped", ""],
  ] as const)("does not give the turn after %s to it", (_, wake, status, error) => {
    const message = wake ? "" : "yes";
    const list = [exchange(2, status, { message, wake, error }), exchange(4, "answered", { message, wake, reply: "R" }), exchange(6, "answered", { message, wake, reply: "S" })];
    const log = [{ at: at(4), message: wake ? wakeMessage : "yes", reply: "R" }, { at: at(6), message: wake ? wakeMessage : "yes", reply: "S" }];
    expect(shown(conversation(turns(...log), list))).toEqual([`${message}|${error}|${status}`, `${message}|R|done`, `${message}|S|done`]);
  });

  it("says Stopped for a turn that the developer interrupted", () => {
    expect(shown(conversation(turns({ at: at(1), message: "one", error: "context canceled" }), []))).toEqual(["one||stopped"]);
  });

  it("shows no message of the developer above a wake", () => {
    expect(shown(conversation(turns({ at: at(1), message: wakeMessage, reply: "Ana answered." }), [exchange(1, "answered", { message: "", wake: true, reply: "Ana answered." })]))).toEqual(["|Ana answered.|done"]);
  });

  it("keeps what the First mate did", () => {
    const [item] = conversation(turns({ message: "hi", events: [{ kind: "text", text: "Thinking." }, { kind: "tool_use", tool: "Bash" }, { kind: "result", text: "Hello." }] }), []);
    expect(item.did).toEqual(["Thinking.", "ran Bash"]);
  });

  it("has a key of its own for each item", () => {
    const keys = conversation(turns({ at: at(1) }, { at: at(1) }), [exchange(1, "queued"), exchange(2, "queued")]).map((x) => x.key);
    expect(new Set(keys).size).toBe(4);
  });
});

it("gives an exchange the time its run began", () => {
  const event: FirstmateEvent = { id: 1, at: at(7), repository: "", kind: "queued", wake: false, message: "hi", reply: "", error: "" };
  const list = applyFirstmate([], event);
  expect(list[0].at).toBe(at(7));
  expect(applyFirstmate(list, { ...event, kind: "started", at: at(8) })[0].at).toBe(at(8));
});

describe("cardsOf", () => {
  const ref = { short_id: "bfc-1aaa", title: "Pay" };
  it("has the oldest Question first, then merges and Findings", () => {
    const cards = cardsOf(decode.inbox({ questions: [{ ...ref, id: "01B", at: at(2) }, { ...ref, id: "01A", at: at(1) }], merges: [{ ...ref, pr: 7 }], findings: [{ ...ref, pr: 8 }], reviews: [ref], submits: [ref] }));
    expect(cards.questions.map((q) => q.id)).toEqual(["01A", "01B"]);
    expect([cards.merges.length, cards.findings.length, cards.count]).toEqual([1, 1, 4]);
  });
  it("is empty before the Inbox is read", () => {
    expect(cardsOf(null)).toEqual({ questions: [], merges: [], findings: [], limit: null, count: 0 });
  });
});
