import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { _electron, type ElectronApplication, type Page } from "@playwright/test";

/** config is a user config directory of its own, so that a test never touches the developer's. */
export const newConfig = () => mkdtempSync(join(tmpdir(), "bfc-e2e-"));

/** start starts the built app with this user config directory. */
export async function start(config: string, env: Record<string, string> = {}): Promise<{ app: ElectronApplication; page: Page }> {
  const app = await _electron.launch({
    args: [resolve(import.meta.dirname, "..")],
    env: { ...(process.env as Record<string, string>), APPDATA: config, XDG_CONFIG_HOME: config, ...env },
  });
  return { app, page: await app.firstWindow() };
}
