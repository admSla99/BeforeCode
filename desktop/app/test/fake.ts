import { mkdtempSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { onTestFinished } from "vitest";
import { Bfc, type BfcOptions } from "../src/main/bfc";

/** fakeBfc runs test/fakebfc.mjs with this Node.js as bfc. */
export const fakeBfc = (options: BfcOptions = {}) => new Bfc({ path: process.execPath, prefix: [resolve(import.meta.dirname, "fakebfc.mjs")], ...options });

/** tempDir is a directory that goes away after the test. */
export function tempDir(): string {
  const dir = realpathSync.native(mkdtempSync(join(tmpdir(), "bfc-app-")));
  // Windows keeps the directory of a process that just ended a little longer.
  onTestFinished(() => rmSync(dir, { recursive: true, force: true, maxRetries: 20, retryDelay: 50 }));
  return dir;
}

/** write puts files into dir. */
export function write(dir: string, files: Record<string, string>): void {
  for (const [name, data] of Object.entries(files)) writeFileSync(join(dir, name), data);
}
