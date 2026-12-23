import { expect, it, vi } from "vitest";
import { callNames, type Answer, type Calls } from "@shared/api";
import { BfcError } from "./bfc";
import { handleCalls } from "./ipc";

function handled(service: Partial<Record<keyof Calls, unknown>>) {
  const handlers = new Map<string, (event: string, ...args: unknown[]) => Promise<Answer<unknown>>>();
  handleCalls<string>((channel, listener) => handlers.set(channel, listener), service as unknown as Calls, (event) => event === "app");
  return { handlers, call: (name: string, ...args: unknown[]) => handlers.get(`call:${name}`)!("app", ...args) };
}

it("answers every call", async () => {
  const Plan = vi.fn(async () => ({ short_id: "bfc-1aaa" }));
  const { handlers, call } = handled({ Plan });
  expect(handlers.size).toBe(callNames.length);
  expect(await call("Plan", "repo", "bfc-1aaa")).toEqual({ ok: true, value: { short_id: "bfc-1aaa" } });
  expect(Plan).toHaveBeenCalledWith("repo", "bfc-1aaa");
});

// AC-4: the text of bfc travels as a value, as bfc wrote it.
it("returns an error as a value with bfc's text", async () => {
  const { call } = handled({
    Submit: async () => {
      throw new BfcError(["submit"], 1, "Error: bfc-1aaa cannot be submitted:\n  no plan.md\n");
    },
  });
  expect(await call("Submit", "repo", "bfc-1aaa")).toEqual({ ok: false, error: "bfc-1aaa cannot be submitted:\n  no plan.md" });
});

it.each([
  ["Plan", ["repo"]],
  ["Plan", ["repo", 1]],
  ["Plan", ["repo", "x", "y"]],
  ["SetFocused", ["yes"]],
  ["Ask", ["repo", "x", "ben@example.com", "", "?"]],
  ["Ask", ["repo", "x", [1], "", "?"]],
])("runs nothing for %s with %j", async (name, args) => {
  const run = vi.fn();
  expect(await handled({ [name]: run }).call(name, ...args)).toMatchObject({ ok: false, error: expect.stringContaining(`${name} takes (`) as string });
  expect(run).not.toHaveBeenCalled();
});

// AC-6: another page gets nothing.
it("runs nothing for another sender", async () => {
  const Plans = vi.fn();
  const { handlers } = handled({ Plans });
  expect(await handlers.get("call:Plans")!("elsewhere", "repo")).toEqual({ ok: false, error: "this page may not call the app" });
  expect(Plans).not.toHaveBeenCalled();
});
