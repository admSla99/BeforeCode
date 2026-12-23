import { describe, expect, it } from "vitest";
import { threads, refState, counts, questionStatus, ago, addressees } from "./threads";
import { messages, refs } from "./discussion.fixture";

describe("threads", () => {
  // AC-1: Threads in the order of their first Message, replies nested,
  // every Message once.
  it("nests replies under the Message they reply to", () => {
    const tree = threads(messages);
    expect(tree.map((n) => n.message.id)).toEqual(["01A", "01B", "01E", "01G"]);
    expect(tree[0].replies.map((n) => n.message.id)).toEqual(["01C"]);
    expect(tree[0].replies[0].replies.map((n) => n.message.id)).toEqual(["01D"]);
    expect(tree[1].replies.map((n) => n.message.id)).toEqual(["01F"]);
    const all: string[] = [];
    const walk = (ns: typeof tree) => ns.forEach((n) => { all.push(n.message.id); walk(n.replies); });
    walk(tree);
    expect(all.sort()).toEqual(messages.map((m) => m.id).sort());
  });

  it("starts a Thread for a reply to a missing Message", () => {
    expect(threads([{ ...messages[2], reply_to: "01X" }]).length).toBe(1);
  });
});

describe("helpers", () => {
  // AC-7: stale refs.
  it("tells current, stale and other refs apart", () => {
    expect(refState("plan.md#context", refs)).toBe("current");
    expect(refState("plan.md", refs)).toBe("current");
    expect(refState("plan.md#rollout", refs)).toBe("stale");
    expect(refState("checks/01ABC", refs)).toBe("other");
    expect(refState("", refs)).toBe("none");
  });

  it("counts Messages per ref", () => {
    expect(counts(messages).get("plan.md#context")).toBe(1);
  });

  // AC-2
  it("names the status of a Question", () => {
    expect(messages.map(questionStatus)).toEqual(["answered", "open", "", "", "", "", "skipped"]);
  });

  it("formats times and addressees", () => {
    const now = new Date("2026-12-09T10:00:00Z");
    expect(ago("2026-12-09T09:59:30Z", now)).toBe("just now");
    expect(ago("2026-12-09T09:30:00Z", now)).toBe("30 min ago");
    expect(ago("2026-12-08T09:00:00Z", now)).toBe("yesterday");
    expect(addressees(" ben@example.com, cy@example.com ;")).toEqual(["ben@example.com", "cy@example.com"]);
  });
});
