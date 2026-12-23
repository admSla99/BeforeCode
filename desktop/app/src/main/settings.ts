import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";

/** Settings are kept between starts of the app, under the keys of the Wails app. */
export interface Settings {
  repository: string;
  /** Set while the Tasks pane is hidden; the pane is open the first time. */
  tasks_pane_hidden: boolean;
}

/** The folder of the app in the user config directory, shared with the Wails app. */
export const appDir = (configDir: string) => join(configDir, "BeforeCode");

/** settingsPath is the settings.json that the Wails app writes too. */
export const settingsPath = (configDir: string) => join(appDir(configDir), "settings.json");

/** readSettings reads the kept settings; missing or unreadable ones are empty. */
export function readSettings(path: string): Settings {
  const empty = { repository: "", tasks_pane_hidden: false };
  try {
    const { repository = "", tasks_pane_hidden = false } = JSON.parse(readFileSync(path, "utf8")) as Partial<Settings>;
    return typeof repository === "string" && typeof tasks_pane_hidden === "boolean" ? { repository, tasks_pane_hidden } : empty;
  } catch {
    return empty;
  }
}

/** changeSettings changes some settings and keeps the others. */
export function changeSettings(path: string, change: Partial<Settings>): void {
  const { repository, tasks_pane_hidden } = { ...readSettings(path), ...change };
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, JSON.stringify({ repository, ...(tasks_pane_hidden && { tasks_pane_hidden }) }, null, 2));
}
