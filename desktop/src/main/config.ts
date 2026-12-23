// The files of the app in the user's config directory, which it shares with
// the old app and with bfc doctor.
import { mkdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { dirname, isAbsolute, join, resolve } from "node:path";

/** userConfigDir is os.UserConfigDir of Go, which the old app used and bfc uses. */
export function userConfigDir(env: NodeJS.ProcessEnv, platform: NodeJS.Platform, home: string): string {
  switch (platform) {
    case "win32":
      if (!env.APPDATA) throw new Error("%APPDATA% is not defined");
      return env.APPDATA;
    case "darwin":
      return join(home, "Library", "Application Support");
    default:
      if (!env.XDG_CONFIG_HOME) return join(home, ".config");
      if (!isAbsolute(env.XDG_CONFIG_HOME)) throw new Error("the path in $XDG_CONFIG_HOME is relative");
      return env.XDG_CONFIG_HOME;
  }
}

/**
 * recordBfc adds the absolute path of bfc to bfc/desktop.json under configDir,
 * the list of every bfc a Desktop app has used, for bfc doctor (ADR 0029). It
 * leaves a file that is not valid JSON alone and throws.
 */
export function recordBfc(configDir: string, bfc: string): void {
  const file = join(configDir, "bfc", "desktop.json");
  let recorded: string[] = [];
  let data: string | null = null;
  try {
    data = readFileSync(file, "utf8");
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code !== "ENOENT") throw e;
  }
  if (data !== null) {
    try {
      recorded = (JSON.parse(data) as { bfc?: string[] | null }).bfc ?? [];
      if (!Array.isArray(recorded)) throw new Error("bfc is not a list");
    } catch (e) {
      throw new Error(`${file}: ${(e as Error).message}`);
    }
  }
  const path = resolve(bfc);
  if (recorded.includes(path)) return;
  mkdirSync(dirname(file), { recursive: true });
  const next = join(dirname(file), `desktop-${process.pid}.json`);
  try {
    writeFileSync(next, JSON.stringify({ bfc: [...recorded, path] }, null, 2) + "\n");
    renameSync(next, file);
  } catch (e) {
    rmSync(next, { force: true });
    throw e;
  }
}
