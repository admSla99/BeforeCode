import { mkdirSync, mkdtempSync, realpathSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, dirname, join, resolve } from "node:path";
import { _electron, type ElectronApplication, type Page } from "@playwright/test";

const dirs: string[] = [];

export function tempDir(): string {
  const dir = realpathSync.native(mkdtempSync(join(tmpdir(), "bfc-e2e-")));
  dirs.push(dir);
  return dir;
}

/** removeDirs removes what tempDir made; what a process still holds stays for the system to clean. */
export function removeDirs(): void {
  for (const dir of dirs.splice(0)) {
    try {
      rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 });
    } catch {
      // in use
    }
  }
}

/**
 * start starts the built app with this home directory, so that a test never
 * touches the developer's files, and with this bfc first on PATH.
 */
export async function start(home: string, bfc: string, env: Record<string, string> = {}): Promise<{ app: ElectronApplication; page: Page }> {
  mkdirSync(configDir(home), { recursive: true });
  const ours: Record<string, string> = { HOME: home, USERPROFILE: home, APPDATA: configDir(home), XDG_CONFIG_HOME: configDir(home), ...env };
  const kept = Object.entries(process.env).filter(([name]) => !(name.toUpperCase() in ours) && name.toUpperCase() !== "PATH");
  const app = await _electron.launch({
    args: [resolve(import.meta.dirname, "..")],
    env: { ...(Object.fromEntries(kept) as Record<string, string>), ...ours, PATH: dirname(bfc) + delimiter + process.env.PATH },
  });
  return { app, page: await app.firstWindow() };
}

/** configDir is the user config directory of a home that start used. */
export const configDir = (home: string) => (process.platform === "darwin" ? join(home, "Library", "Application Support") : join(home, "config"));
