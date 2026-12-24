import { act, render } from "./render";
import { vi, type Mock } from "vitest";
import { callNames, type Bridge, type CallName, type EventName } from "../src/shared/api";
import * as decode from "../src/shared/decode";
import type { UpdateState } from "../src/shared/update";
import { App } from "../src/renderer/src/App";

// The window with a bridge in place of the preload script; as in the app,
// answers of bfc come decoded and an error comes as a value. A test changes
// what bfc says in bfc and looks at the calls in calls.
export const ada = { name: "Ada", email: "ada@example.com" };
export const ben = { name: "Ben", email: "ben@example.com" };

const newBfc = () => ({
  status: { found: true, version: "v1.2.3", error: "", installURL: "https://example.com/install" },
  last: "C:/work/shop",
  repositories: ["C:/work/shop"],
  plans: [
    { short_id: "bfc-aaaa", title: "Exports", state: "in-progress" },
    { short_id: "bfc-bbbb", title: "Imports", state: "in-review" },
  ] as object[],
  inbox: {} as object,
  work: {
    viewer: ada,
    plans: [
      {
        short_id: "bfc-aaaa",
        title: "Exports",
        state: "in-progress",
        phase: { name: "working", message: "T-1 is worked on." },
        tasks: [{ id: "T-1", text: "Do it.", state: "claimed", holder: ada }],
      },
      { short_id: "bfc-bbbb", title: "Imports", state: "in-review" },
    ],
  } as object,
  log: [] as object[],
  /** What bfc show adds to a plan of the list. */
  detail: {} as object,
});
export let bfc = newBfc();

let seq = 0;
const events = new Map<EventName, (data: never) => void>();
const base: Partial<Record<CallName, (...args: never[]) => unknown>> = {
  Bfc: () => bfc.status,
  LastRepository: () => bfc.last,
  Repositories: () => bfc.repositories,
  RememberRepository: (dir) => [dir, ...bfc.repositories.filter((d) => d !== dir)],
  Plans: () => decode.plans(bfc.plans),
  Inbox: () => decode.inbox({ identity: ada, ...bfc.inbox }),
  Work: (dir) => decode.work({ repository: dir, seq: ++seq, ...bfc.work }),
  FirstmateLog: () => decode.firstmateLog(bfc.log),
  Plan: (_dir, id) => decode.planDetail({ author: ben, viewer: ada, intent: "## Problem\n", plan: "## Context\n\nText\n", ...bfc.plans.find((p) => (p as { short_id: string }).short_id === id), ...bfc.detail }),
};
/** calls are the calls of the window, each a mock. */
export const calls = Object.fromEntries(callNames.map((name) => [name, vi.fn()])) as Record<CallName, Mock<(...args: never[]) => unknown>>;

/** emit sends the window an event of the main process. */
export const emit = (name: EventName, data: unknown) => act(async () => events.get(name)!(data as never));

export const synced = (over: object = {}) => ({ repository: "C:/work/shop", ok: true, changed: false, error: "", conflict: false, at: new Date().toISOString(), ...over });
export const firstmate = (kind: string, id: number, over: object = {}) => ({ id, at: new Date().toISOString(), repository: "C:/work/shop", kind, wake: false, message: "", reply: "", error: "", ...over });

/** resetWindow is for beforeEach: bfc answers again as at the start. */
export function resetWindow(): void {
  bfc = newBfc();
  events.clear();
  delete window.updates;
  for (const name of callNames) calls[name].mockReset().mockImplementation(base[name] ?? (() => undefined));
  window.bfc = {
    calls: Object.fromEntries(
      callNames.map((name) => [
        name,
        async (...args: unknown[]) => {
          try {
            return { ok: true, value: await calls[name](...(args as never[])) };
          } catch (e) {
            return { ok: false, error: (e as Error).message };
          }
        },
      ]),
    ),
    on: (name: EventName, listener: (data: never) => void) => {
      events.set(name, listener);
      return () => events.delete(name);
    },
  } as unknown as Bridge;
}

/** showApp opens the window and waits until bfc has answered. */
export async function showApp() {
  const result = render(App, {});
  await settle();
  return result;
}

/** settle waits until the calls that run have answered. */
export const settle = () =>
  act(async () => {
    for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r));
  });

/** updates gives the window a new version of the app; say tells it a new state. */
export function updates(state: Partial<UpdateState>) {
  const upToDate: UpdateState = { phase: "none", version: "2.0.0", percent: 0, error: "", running: [], releaseURL: "https://example.com/releases" };
  let tell = (_: UpdateState) => {};
  const bridge = {
    Update: vi.fn(async () => ({ ...upToDate, ...state })),
    InstallUpdate: vi.fn(async () => {}),
    RestartToUpdate: vi.fn(async () => {}),
    on: (listener: (state: UpdateState) => void) => ((tell = listener), () => {}),
  };
  window.updates = bridge;
  return { ...bridge, say: (change: Partial<UpdateState>) => act(async () => tell({ ...upToDate, ...change })) };
}
