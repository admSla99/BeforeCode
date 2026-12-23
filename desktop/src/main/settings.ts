import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";

/** Settings are kept between starts of the app, under the keys of the old app. */
export interface Settings {
  repository: string;
  /** The repositories opened last, the newest first. */
  repositories: string[];
}

const empty: Settings = { repository: "", repositories: [] };

/** The folder of the app in the user config directory, shared with the old app. */
export const appDir = (configDir: string) => join(configDir, "BeforeCode");

/** settingsPath is the settings.json that the old app wrote too. */
export const settingsPath = (configDir: string) => join(appDir(configDir), "settings.json");

/** readSettings reads the kept settings; missing or unreadable ones are empty. */
export function readSettings(path: string): Settings {
  try {
    const kept = JSON.parse(readFileSync(path, "utf8")) as Partial<Record<keyof Settings, unknown>>;
    const { repository = "" } = kept;
    if (typeof repository !== "string") return empty;
    // An app before the list kept only the last repository.
    const listed = Array.isArray(kept.repositories) && kept.repositories.every((dir) => typeof dir === "string");
    const repositories = listed ? (kept.repositories as string[]) : repository ? [repository] : [];
    return { repository, repositories };
  } catch {
    return empty;
  }
}

/** changeSettings changes some settings and keeps the others. */
export function changeSettings(path: string, change: Partial<Settings>): void {
  const { repository, repositories } = { ...readSettings(path), ...change };
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, JSON.stringify({ repository, repositories }, null, 2));
}
