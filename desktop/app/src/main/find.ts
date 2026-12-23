import { realpathSync, statSync } from "node:fs";
import { basename, delimiter, dirname, isAbsolute, join } from "node:path";
import { Bfc, NotFoundError } from "./bfc";

/**
 * isExecutable says whether path is a regular file that this system can run:
 * on Windows any regular file, elsewhere one with an executable bit.
 */
function isExecutable(path: string): boolean {
  const stat = statSync(path, { throwIfNoEntry: false });
  return !!stat?.isFile() && (process.platform === "win32" || (stat.mode & 0o111) !== 0);
}

const nameOn = (platform: NodeJS.Platform) => (platform === "win32" ? "bfc.exe" : "bfc");

/** firstIn is the first of dirs that holds bfc, with bfc's name. */
function firstIn(dirs: string[], platform: NodeJS.Platform): string | null {
  return dirs.map((dir) => join(dir, nameOn(platform))).find((path) => {
    try {
      return isExecutable(path);
    } catch {
      return false; // a place that cannot be read
    }
  }) ?? null;
}

/** lookPath is the first bfc in the absolute directories of PATH, or null. */
export function lookPath(path: string | undefined, platform: NodeJS.Platform): string | null {
  return firstIn((path ?? "").split(delimiter).map((dir) => dir.replaceAll('"', "")).filter(isAbsolute), platform);
}

/**
 * find looks for bfc in the directory of the executable exe, on macOS also in
 * the directory that holds its .app bundle, then with look. It throws a
 * NotFoundError that names the places it looked.
 */
export function find(exe: string, platform: NodeJS.Platform, look: () => string | null): string {
  const dir = dirname(exe);
  const dirs = [dir];
  // BeforeCode.app/Contents/MacOS/BeforeCode: look beside the bundle.
  const contents = dirname(dir);
  const bundle = dirname(contents);
  if (platform === "darwin" && basename(dir) === "MacOS" && basename(contents) === "Contents" && bundle.endsWith(".app")) {
    dirs.push(dirname(bundle));
  }
  const found = firstIn(dirs, platform) ?? look();
  if (!found) throw new NotFoundError([...dirs, "PATH"]);
  return found;
}

/** findBfc finds the bfc of this app. Without one path is "" and every call of bfc says where it looked. */
export function findBfc(): { bfc: Bfc; path: string } {
  let exe = process.execPath;
  try {
    exe = realpathSync(exe);
  } catch {
    // the path as it is
  }
  try {
    const path = find(exe, process.platform, () => lookPath(process.env.PATH, process.platform));
    return { bfc: new Bfc({ path }), path };
  } catch (e) {
    if (!(e instanceof NotFoundError)) throw e;
    return { bfc: new Bfc({ notFound: e }), path: "" };
  }
}
