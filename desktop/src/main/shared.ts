// The one bfc of the app, the terminal and the hooks (plan bfc-efwv). An
// installed app brings the bfc of its release, which it cannot run from where
// it lies: a runner outlives the app (ADR 0037) and on Windows would lock it,
// and an AppImage is mounted only while it runs. So it installs that bfc where
// the install scripts do, or updates the one that is there.
import { execFile } from "node:child_process";
import { chmodSync, copyFileSync, existsSync, lstatSync, mkdirSync, realpathSync, renameSync, rmSync, statSync, unlinkSync, writeFileSync } from "node:fs";
import { basename, delimiter, dirname, join, resolve } from "node:path";
import { promisify } from "node:util";
import { Bfc, NotFoundError } from "./bfc";
import { find, firstIn, lookPath } from "./find";
import { appDir } from "./settings";

const run = promisify(execFile);

/** versionOf is the version bfc prints, such as v0.6.0 or dev, or null when it does not run. */
export async function versionOf(path: string): Promise<string | null> {
  try {
    const { stdout } = await run(path, ["version"], { windowsHide: true, timeout: 10_000 });
    return /^bfc (\S+)/.exec(stdout)?.[1] ?? null;
  } catch {
    return null;
  }
}

const release = /^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+.*)?$/;

/** isOlder says whether a is a release before the release b. What is no release, such as dev, is neither. */
export function isOlder(a: string, b: string): boolean {
  const [x, y] = [release.exec(a), release.exec(b)];
  if (!x || !y) return false;
  for (let i = 1; i <= 3; i++) {
    if (x[i] !== y[i]) return Number(x[i]) < Number(y[i]);
  }
  // A pre-release comes before its release.
  if (!x[4] || !y[4]) return !!x[4] && !y[4];
  const [p, q] = [x[4].split("."), y[4].split(".")];
  for (let i = 0; i < Math.min(p.length, q.length); i++) {
    if (p[i] === q[i]) continue;
    const [m, n] = [/^\d+$/.test(p[i]), /^\d+$/.test(q[i])];
    if (m && n) return Number(p[i]) < Number(q[i]);
    return m !== n ? m : p[i] < q[i];
  }
  return p.length < q.length;
}

/**
 * replaceFile puts source at target the way bfc update replaces bfc (ADR
 * 0018): Windows lets a running .exe be renamed but not overwritten, so the old
 * file is moved aside to <target>.old, the new one renamed into its place, and
 * the old one put back when that fails.
 */
export function replaceFile(target: string, source: string, rename: (from: string, to: string) => void = renameSync): void {
  const installed = statSync(target, { throwIfNoEntry: false });
  const old = `${target}.old`;
  rmSync(old, { force: true });
  const next = join(dirname(target), `.${basename(target)}.new-${process.pid}`);
  try {
    copyFileSync(source, next);
    chmodSync(next, installed ? installed.mode & 0o777 : 0o755);
    if (installed) rename(target, old);
    try {
      rename(next, target);
    } catch (e) {
      if (installed) rename(old, target);
      throw e;
    }
  } finally {
    rmSync(next, { force: true });
  }
  try {
    rmSync(old, { force: true });
  } catch {
    // A running .exe cannot be deleted on Windows; the next update removes it.
  }
}

// Step 8 of install.ps1. It writes HKCU directly, keeping the kind of the
// value, so that entries such as %USERPROFILE%\bin stay unexpanded. It has no
// double quote, which the command line of Windows would need escaped.
const pathScript = `
$ErrorActionPreference = 'Stop'
$dir = $env:BFC_PATH_DIR
$norm = { param($p) $p.Trim().TrimEnd('\\').ToLowerInvariant() }
$key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($env:BFC_PATH_KEY)
try {
    $old = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $entries = @($old -split ';' | Where-Object { $_ } | ForEach-Object { & $norm ([Environment]::ExpandEnvironmentVariables($_)) })
    if ($entries -contains (& $norm $dir)) { return }
    $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
    if ($old) { $kind = $key.GetValueKind('Path') }
    $new = if ($old) { $old.TrimEnd(';') + ';' + $dir } else { $dir }
    $key.SetValue('Path', $new, $kind)
} finally {
    $key.Close()
}
# Setting and removing a user variable through .NET tells running programs,
# such as Explorer, that the environment changed.
if ($env:BFC_PATH_KEY -eq 'Environment') {
    $notify = 'BFC_INSTALL_' + [Guid]::NewGuid().ToString('N')
    [Environment]::SetEnvironmentVariable($notify, '1', 'User')
    [Environment]::SetEnvironmentVariable($notify, $null, 'User')
}
`;

/** addToUserPath puts dir on the user's Path on Windows, unless it is there. key is for the tests. */
export async function addToUserPath(dir: string, key = "Environment"): Promise<void> {
  const powershell = join(process.env.SystemRoot ?? "C:\\Windows", "System32", "WindowsPowerShell", "v1.0", "powershell.exe");
  await run(powershell, ["-NoProfile", "-NonInteractive", "-Command", pathScript], {
    windowsHide: true,
    timeout: 30_000,
    env: { ...process.env, BFC_PATH_DIR: dir, BFC_PATH_KEY: key },
  });
}

export interface StartOptions {
  /** The bfc the app brings; a build from source has none there. */
  own: string;
  /** The executable of the app. */
  exe: string;
  /** The environment of the app; its PATH gets the directory of bfc. */
  env: NodeJS.ProcessEnv;
  platform: NodeJS.Platform;
  home: string;
  versionOf?: (path: string) => Promise<string | null>;
  addPath?: (dir: string) => Promise<void>;
}

export interface Started {
  bfc: Bfc;
  /** The bfc that runs; "" when there is none. */
  path: string;
  /** What the person should know. */
  notes: string[];
  /** The old app beside bfc, or "". */
  oldApp: string;
}

/** installDir is the default directory of install.ps1 and install.sh. */
function installDir({ env, platform, home }: StartOptions): string {
  if (platform !== "win32") return join(home, ".local", "bin");
  return join(env.LOCALAPPDATA || join(home, "AppData", "Local"), "Programs", "bfc");
}

function onPath(dir: string, { env, platform }: StartOptions): boolean {
  const norm = (p: string) => {
    const full = resolve(p.replaceAll('"', ""));
    return platform === "win32" ? full.toLowerCase() : full;
  };
  return (env.PATH ?? "").split(delimiter).some((p) => p !== "" && norm(p) === norm(dir));
}

/** oldAppBeside is the old app in the directory of bfc, where earlier releases of bfc update and the scripts put it, or "". */
function oldAppBeside(bfc: string, platform: NodeJS.Platform): string {
  if (platform !== "win32" && platform !== "linux") return "";
  const path = join(dirname(bfc), platform === "win32" ? "bfc-desktop.exe" : "bfc-desktop");
  try {
    return lstatSync(path).isFile() ? path : "";
  } catch {
    return "";
  }
}

/** install puts the app's bfc where the scripts do; "" when it could not. */
async function install(options: StartOptions, notes: string[]): Promise<string> {
  const { own, platform } = options;
  const dir = installDir(options);
  const path = join(dir, basename(own));
  try {
    mkdirSync(dir, { recursive: true });
    replaceFile(path, own);
  } catch (e) {
    notes.push(`Could not install bfc in ${dir}: ${(e as Error).message}`);
    return "";
  }
  if (platform === "win32") {
    await joinUserPath(dir, options, notes);
  } else if (!onPath(dir, options)) {
    // As install.sh, which edits no shell profile.
    notes.push(`${dir} is not on your PATH. Add it in your shell profile (~/.profile, ~/.bashrc or ~/.zshrc): export PATH="${dir}:$PATH"`);
  }
  return path;
}

/**
 * pathPending is a file beside bfc that says that the app could not put dir on
 * the user's Path. The next start tries again only then: a Path without dir may
 * also be what the person wants, as with BFC_SKIP_PATH of install.ps1.
 */
const pathPending = (dir: string) => join(dir, ".path-pending");

/** joinUserPath puts dir on the user's Path on Windows. */
async function joinUserPath(dir: string, options: StartOptions, notes: string[]): Promise<void> {
  const { addPath = addToUserPath } = options;
  try {
    if (!onPath(dir, options)) await addPath(dir);
    rmSync(pathPending(dir), { force: true });
  } catch (e) {
    try {
      writeFileSync(pathPending(dir), "");
    } catch {
      // then no later start tries again
    }
    notes.push(`bfc is installed, but ${dir} could not be added to your user Path; add it yourself: ${(e as Error).message}`);
  }
}

/** update replaces the bfc at path when it is a release before the app's. */
async function update(path: string, { own, versionOf: version = versionOf }: StartOptions, notes: string[]): Promise<void> {
  const [found, mine] = await Promise.all([version(path), version(own)]);
  if (!found || !mine || !isOlder(found, mine)) return;
  try {
    replaceFile(realpathSync(path), own);
  } catch (e) {
    notes.push(`${path} stays bfc ${found}, not ${mine}: ${(e as Error).message}`);
  }
}

/**
 * startBfc finds the bfc to run. An app that brings one looks on PATH and in
 * the directory of the install scripts, installs its own when there is none and
 * replaces an older release. A build from source takes the bfc next to it or on
 * PATH and changes nothing. It does not fail: what goes wrong is in the notes.
 */
export async function startBfc(options: StartOptions): Promise<Started> {
  const { own, exe, env, platform } = options;
  const notes: string[] = [];
  const look = () => lookPath(env.PATH, platform);
  if (!existsSync(own)) {
    try {
      const path = find(exe, platform, look);
      return { bfc: new Bfc({ path }), path, notes, oldApp: "" };
    } catch (e) {
      if (!(e instanceof NotFoundError)) throw e;
      return { bfc: new Bfc({ notFound: e }), path: "", notes, oldApp: "" };
    }
  }

  const dir = installDir(options);
  let path = look() ?? firstIn([dir], platform);
  if (path) {
    await update(path, options, notes);
    if (platform === "win32" && dirname(path) === dir && existsSync(pathPending(dir))) await joinUserPath(dir, options, notes);
  } else path = (await install(options, notes)) || null;
  if (!path) return { bfc: new Bfc({ notFound: new NotFoundError(["PATH", dir]) }), path: "", notes, oldApp: "" };

  // What the app starts, such as the hooks of a session, runs this bfc too.
  if (!onPath(dirname(path), options)) env.PATH = [env.PATH, dirname(path)].filter(Boolean).join(delimiter);
  let oldApp = "";
  try {
    oldApp = oldAppBeside(realpathSync(path), platform);
  } catch {
    // a bfc that is gone again
  }
  return { bfc: new Bfc({ path }), path, notes, oldApp };
}

/** Box is a message box of the system; the answer is the index of the button. */
export interface Box {
  type: "info" | "warning" | "question";
  message: string;
  detail: string;
  buttons: string[];
  defaultId: number;
  cancelId: number;
}

export type Ask = (box: Box) => Promise<number>;

/**
 * tellStart shows what the start found: what went wrong, and the old app
 * beside bfc. It offers to remove that app at one start only, and removes that
 * file alone, on the click. They are dialogs of the main process, so the window
 * can ask for no file to be removed.
 */
export async function tellStart({ notes, oldApp }: Pick<Started, "notes" | "oldApp">, configDir: string, ask: Ask): Promise<void> {
  if (notes.length) {
    await ask({ type: "warning", message: "BeforeCode and bfc", detail: notes.join("\n\n"), buttons: ["OK"], defaultId: 0, cancelId: 0 });
  }
  const marker = join(appDir(configDir), "old-app-offered");
  if (!oldApp || existsSync(marker)) return;
  // Kept before the answer: it is offered once, whatever the person does.
  try {
    mkdirSync(dirname(marker), { recursive: true });
    writeFileSync(marker, oldApp + "\n");
  } catch (e) {
    console.error("could not keep that the old app was offered:", e);
  }
  let box: Box = {
    type: "question",
    message: "Remove the old Desktop app?",
    detail: `This app replaces the old one, which is still at ${oldApp}. Only that file is removed.`,
    buttons: ["Keep it", "Remove it"],
    defaultId: 0,
    cancelId: 0,
  };
  while ((await ask(box)) === 1) {
    try {
      unlinkSync(oldApp);
      return;
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code === "ENOENT") return;
      box = {
        ...box,
        type: "warning",
        message: "The old Desktop app could not be removed",
        detail: `Close it and try again: ${(e as Error).message}`,
        buttons: ["Keep it", "Try again"],
      };
    }
  }
}
