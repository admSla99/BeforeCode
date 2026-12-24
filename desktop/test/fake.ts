import { existsSync, mkdtempSync, readFileSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { afterAll, onTestFinished, vi } from "vitest";
import type { EventName, Events } from "../src/shared/api";
import { Bfc, type BfcOptions } from "../src/main/bfc";
import { Service, type ServiceOptions } from "../src/main/service";

/** fakeBfc runs test/fakebfc.mjs with this Node.js as bfc. */
export const fakeBfc = (options: BfcOptions = {}) => new Bfc({ path: process.execPath, prefix: [resolve(import.meta.dirname, "fakebfc.mjs")], ...options });

const dirs: string[] = [];
// After all tests of the file: the services of a test end after it, and
// nothing may write into a directory that is going away.
afterAll(() => {
  for (const dir of dirs.splice(0)) rmSync(dir, { recursive: true, force: true, maxRetries: 20, retryDelay: 50 });
});

/** tempDir is a directory that goes away after the tests of the file. */
export function tempDir(): string {
  const dir = realpathSync.native(mkdtempSync(join(tmpdir(), "bfc-app-")));
  dirs.push(dir);
  return dir;
}

/** write puts files into dir. */
export function write(dir: string, files: Record<string, string>): void {
  for (const [name, data] of Object.entries(files)) writeFileSync(join(dir, name), data);
}

export const remove = (dir: string, name: string) => rmSync(join(dir, name), { force: true });

/** waitFor waits until check returns something true, and returns it. */
export const waitFor = <T>(check: () => T, timeout = 10_000) =>
  vi.waitUntil(check, { timeout, interval: 10 });

/** lines are the lines of a file in dir, none when it is not there. */
export const lines = (dir: string, name: string) =>
  existsSync(join(dir, name)) ? readFileSync(join(dir, name), "utf8").split("\n").filter(Boolean) : [];

/** calls are the calls of the fake bfc in dir, without sync. */
export const calls = (dir: string) => lines(dir, "calls.log").filter((l) => l !== "sync");

/** Sent keeps the events a service sent, by name. */
export class Sent {
  readonly sync: Events["sync"][] = [];
  readonly turn: Events["turn"][] = [];
  readonly firstmate: Events["firstmate"][] = [];
  readonly work: Events["work"][] = [];
  readonly crew: Events["crew"][] = [];
  readonly emit = <K extends EventName>(name: K, data: Events[K]) => void (this[name] as Events[K][]).push(data);

  /** syncs waits until n syncs have finished. */
  syncs = (n: number) => waitFor(() => this.sync.length >= n);
}

/**
 * newService is a service with the fake bfc that does not wake the First mate
 * itself and does not look for changes of the work, unless the test says so.
 * It closes after the test; a concurrent test passes its own finished.
 */
export function newService(options: Partial<ServiceOptions> = {}, finished: typeof onTestFinished = onTestFinished) {
  const sent = new Sent();
  const settings = join(tempDir(), "BeforeCode", "settings.json");
  const service = new Service({ bfc: fakeBfc(), settings, choose: async () => "", emit: sent.emit, autoWake: false, ...options, timing: { work: 3_600_000, ...options.timing } });
  finished(() => service.StopAll());
  return { service, sent };
}
