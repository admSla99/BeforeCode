import { execFile, spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { once } from "node:events";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readdirSync, readFileSync, renameSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import { delimiter, join, resolve } from "node:path";
import { promisify } from "node:util";
import { describe, expect, it, onTestFinished, vi } from "vitest";
import { tempDir } from "../../test/fake";
import { addToUserPath, isOlder, replaceFile, startBfc, tellStart, versionOf, type Box, type StartOptions } from "./shared";

const run = promisify(execFile);
const platform = process.platform;
const windows = platform === "win32";
const name = windows ? "bfc.exe" : "bfc";
const oldName = windows ? "bfc-desktop.exe" : "bfc-desktop";

/** A bfc of these tests is a file whose first line is its version. */
const read = async (path: string) => readFileSync(path, "utf8").split("\n")[0];

function file(path: string, text: string): string {
  mkdirSync(join(path, ".."), { recursive: true });
  writeFileSync(path, text, { mode: 0o755 });
  return path;
}

/** A computer with an empty home, an empty directory on PATH and the bfc of the app. */
function computer(own = "v1.2.0", over: Partial<StartOptions> = {}) {
  const home = tempDir();
  const local = tempDir();
  const onPath = tempDir();
  const config = tempDir();
  const installDir = windows ? join(local, "Programs", "bfc") : join(home, ".local", "bin");
  const addPath = vi.fn(async (_: string) => {});
  const options: StartOptions = {
    own: file(join(tempDir(), "resources", name), own),
    exe: join(tempDir(), "BeforeCode"),
    env: { PATH: onPath, LOCALAPPDATA: local },
    platform,
    home,
    versionOf: read,
    addPath,
    ...over,
  };
  return { options, home, onPath, installDir, config, addPath };
}

// AC-1: the parts the app has in it; the installer comes with T-3.
describe("AC-1: without a bfc", () => {
  it("installs the bfc of the app in the directory of the install scripts and runs it", async () => {
    const c = computer();
    const started = await startBfc(c.options);
    const installed = join(c.installDir, name);
    expect(started.path).toBe(installed);
    expect(readFileSync(installed, "utf8")).toBe("v1.2.0");
    expect(readdirSync(c.installDir)).toEqual([name]);
    if (!windows) expect(statSync(installed).mode & 0o111).not.toBe(0);
    // What the app starts finds it too, such as the hooks of a session.
    expect(c.options.env.PATH!.split(delimiter)).toEqual([c.onPath, c.installDir]);
  });

  it.runIf(windows)("puts the directory on the user's Path on Windows", async () => {
    const c = computer();
    const { notes } = await startBfc(c.options);
    expect(c.addPath).toHaveBeenCalledWith(c.installDir);
    expect(notes).toEqual([]);
  });

  it.runIf(windows)("says so when the Path cannot be changed, and runs bfc all the same", async () => {
    const c = computer("v1.2.0", { addPath: async () => Promise.reject(new Error("access denied")) });
    const { path, notes } = await startBfc(c.options);
    expect(path).toBe(join(c.installDir, name));
    expect(notes).toEqual([expect.stringContaining(c.installDir)]);
    expect(notes[0]).toContain("access denied");
  });

  it.runIf(!windows)("says how to put the directory on PATH, and edits no profile", async () => {
    const c = computer();
    const { notes } = await startBfc(c.options);
    expect(c.addPath).not.toHaveBeenCalled();
    expect(notes).toEqual([expect.stringContaining(`export PATH="${c.installDir}:$PATH"`)]);
    expect(readdirSync(c.home)).toEqual([".local"]);
  });

  it("says why it could not install, and has no bfc", async () => {
    const c = computer();
    file(c.installDir, "a file where the directory belongs");
    const started = await startBfc(c.options);
    expect(started.path).toBe("");
    expect(started.notes).toEqual([expect.stringContaining(c.installDir)]);
    await expect(started.bfc.run("", ["version"])).rejects.toThrow("bfc was not found");
  });
});

describe("AC-5: a bfc that is there", () => {
  it("replaces an older release on PATH with the app's", async () => {
    const c = computer();
    const found = file(join(c.onPath, name), "v1.1.9");
    const started = await startBfc(c.options);
    expect(started).toMatchObject({ path: found, notes: [] });
    expect(readFileSync(found, "utf8")).toBe("v1.2.0");
    expect(readdirSync(c.onPath)).toEqual([name]);
    expect(existsSync(c.installDir)).toBe(false);
    expect(c.addPath).not.toHaveBeenCalled();
  });

  it("replaces an older release in the directory of the scripts, which PATH lacks", async () => {
    const c = computer();
    const found = file(join(c.installDir, name), "v1.1.0");
    expect((await startBfc(c.options)).path).toBe(found);
    expect(readFileSync(found, "utf8")).toBe("v1.2.0");
    expect(c.options.env.PATH!.split(delimiter)).toContain(c.installDir);
  });

  it.runIf(windows)("puts the directory of the scripts on the user's Path when an earlier start could not", async () => {
    const addPath = vi.fn(async (_: string) => {}).mockRejectedValueOnce(new Error("access denied"));
    const c = computer("v1.2.0", { addPath });
    expect((await startBfc(c.options)).notes).toHaveLength(1);
    // The next start of the app has the environment of the system again.
    c.options.env = { ...c.options.env, PATH: c.onPath };
    expect((await startBfc(c.options)).notes).toEqual([]);
    expect(addPath.mock.calls).toEqual([[c.installDir], [c.installDir]]);
    expect(readdirSync(c.installDir)).toEqual([name]);
  });

  it.runIf(windows)("does not try again when bfc was installed elsewhere meanwhile", async () => {
    const addPath = vi.fn(async (_: string) => Promise.reject(new Error("access denied")));
    const c = computer("v1.2.0", { addPath });
    await startBfc(c.options);
    const found = file(join(c.onPath, name), "v1.2.0");
    c.options.env = { ...c.options.env, PATH: c.onPath };
    expect(await startBfc(c.options)).toMatchObject({ path: found, notes: [] });
    expect(addPath).toHaveBeenCalledTimes(1);
  });

  it("leaves the user's Path to a person who keeps the directory of the scripts out of it", async () => {
    const c = computer();
    file(join(c.installDir, name), "v1.2.0");
    expect((await startBfc(c.options)).notes).toEqual([]);
    expect(c.addPath).not.toHaveBeenCalled();
  });

  it.each(["v1.2.0", "v1.2.1", "v2.0.0", "dev", "something else"])("leaves %s as it is", async (version) => {
    const c = computer();
    // The second line tells it from the app's own of the same version.
    const found = file(join(c.onPath, name), `${version}\nfound`);
    expect(await startBfc(c.options)).toMatchObject({ path: found, notes: [] });
    expect(readFileSync(found, "utf8")).toBe(`${version}\nfound`);
  });

  it("leaves a bfc that does not run", async () => {
    const c = computer("v1.2.0", { versionOf: async (path) => (path.includes("resources") ? "v1.2.0" : null) });
    const found = file(join(c.onPath, name), "broken");
    expect((await startBfc(c.options)).path).toBe(found);
    expect(readFileSync(found, "utf8")).toBe("broken");
  });

  it("keeps the old one and says so when it cannot be replaced", async () => {
    const c = computer();
    const found = file(join(c.onPath, name), "v1.1.0");
    // A leftover that cannot be removed, as one that still runs on Windows.
    file(join(found + ".old", "held"), "");
    const { path, notes } = await startBfc(c.options);
    expect(path).toBe(found);
    expect(readFileSync(found, "utf8")).toBe("v1.1.0");
    expect(notes).toEqual([expect.stringContaining("v1.1.0")]);
    expect(notes[0]).toContain(found);
  });

  it.skipIf(windows)("replaces the file a link on PATH points to", async () => {
    const c = computer();
    const real = file(join(tempDir(), name), "v1.1.0");
    symlinkSync(real, join(c.onPath, name));
    await startBfc(c.options);
    expect(readFileSync(real, "utf8")).toBe("v1.2.0");
    expect(readFileSync(join(c.onPath, name), "utf8")).toBe("v1.2.0");
  });

  it("orders releases as semantic versions", () => {
    for (const [a, b] of [["v1.9.0", "v1.10.0"], ["v1.2.3-rc.1", "v1.2.3"], ["v1.2.3-rc.2", "v1.2.3-rc.10"], ["v1.2.3-alpha", "v1.2.3-beta"], ["v0.9.9", "v1.0.0"]]) {
      expect(isOlder(a, b), `${a} < ${b}`).toBe(true);
      expect(isOlder(b, a), `${b} < ${a}`).toBe(false);
    }
    expect(isOlder("v1.0.0", "v1.0.0")).toBe(false);
    expect(isOlder("dev", "v1.0.0")).toBe(false);
    expect(isOlder("v1.0.0", "dev")).toBe(false);
  });

  it("updates a real older bfc, and reads the version bfc prints", async () => {
    const dir = tempDir();
    const build = async (out: string, version: string) => {
      await run("go", ["build", "-ldflags", `-X main.version=${version}`, "-o", out, "./cmd/bfc"], { cwd: resolve(import.meta.dirname, "../../..") });
      return out;
    };
    mkdirSync(join(dir, "own"));
    mkdirSync(join(dir, "path"));
    const own = await build(join(dir, "own", name), "v1.2.0");
    const found = await build(join(dir, "path", name), "v1.1.0");
    expect(await versionOf(found)).toBe("v1.1.0");
    const c = computer("unused", { own, env: { PATH: join(dir, "path") }, versionOf: undefined });
    expect(await startBfc(c.options)).toMatchObject({ path: found, notes: [] });
    expect(await versionOf(found)).toBe("v1.2.0");
  }, 300_000);

  it("replaces a bfc that runs", async () => {
    const dir = tempDir();
    const target = join(dir, name);
    copyFileSync(process.execPath, target);
    chmodSync(target, 0o755);
    const running = spawn(target, ["-e", "setInterval(() => {}, 1000); console.log('up')"], { stdio: ["ignore", "pipe", "ignore"] });
    const ended = once(running, "exit");
    onTestFinished(async () => {
      running.kill("SIGKILL");
      await ended;
    });
    await once(running.stdout!, "data");
    replaceFile(target, file(join(tempDir(), name), "new"));
    expect(readFileSync(target, "utf8")).toBe("new");
    expect(running.exitCode).toBeNull();
  }, 60_000);

  it("puts the old file back when the new one cannot be renamed into place", () => {
    const dir = tempDir();
    const target = file(join(dir, name), "old");
    let renames = 0;
    const rename = (from: string, to: string) => {
      if (++renames === 2) throw new Error("no");
      renameSync(from, to);
    };
    expect(() => replaceFile(target, file(join(tempDir(), name), "new"), rename)).toThrow("no");
    expect(readFileSync(target, "utf8")).toBe("old");
    expect(readdirSync(dir)).toEqual([name]);
  });
});

it("runs the bfc beside the executable or on PATH when the app brings none", async () => {
  const c = computer("v1.2.0", { own: join(tempDir(), name) });
  const found = file(join(c.onPath, name), "v0.1.0");
  const started = await startBfc(c.options);
  expect(started).toMatchObject({ path: found, notes: [], oldApp: "" });
  expect(readFileSync(found, "utf8")).toBe("v0.1.0");
});

describe("AC-11: the old app", () => {
  const beside = (c: ReturnType<typeof computer>) => {
    file(join(c.onPath, name), "v1.2.0");
    file(join(c.onPath, "notes.txt"), "mine");
    return file(join(c.onPath, oldName), "old app");
  };
  /** dialogs answers each box with the next of clicks, else with its first button, and keeps them. */
  function dialogs(...clicks: number[]) {
    const boxes: Box[] = [];
    return { boxes, ask: async (box: Box) => (boxes.push(box), clicks.shift() ?? 0) };
  }
  const start = async (c: ReturnType<typeof computer>, ask: ReturnType<typeof dialogs>["ask"]) => tellStart(await startBfc(c.options), c.config, ask);

  it.runIf(windows || platform === "linux")("is offered once, and stays without the click", async () => {
    const c = computer();
    const old = beside(c);
    const first = dialogs();
    await start(c, first.ask);
    expect(first.boxes).toEqual([expect.objectContaining({ buttons: ["Keep it", "Remove it"], defaultId: 0, cancelId: 0 })]);
    expect(first.boxes[0].detail).toContain(old);
    const next = dialogs(1);
    await start(c, next.ask);
    expect(next.boxes).toEqual([]);
    expect(existsSync(old)).toBe(true);
  });

  it.runIf(windows || platform === "linux")("is removed by the click, and nothing else", async () => {
    const c = computer();
    const old = beside(c);
    await start(c, dialogs(1).ask);
    expect(existsSync(old)).toBe(false);
    expect(readdirSync(c.onPath).sort()).toEqual([name, "notes.txt"].sort());
  });

  it.runIf(windows || platform === "linux")("says why it could not be removed, and tries again on a click", async () => {
    const c = computer();
    const old = beside(c);
    const started = await startBfc(c.options);
    const boxes: Box[] = [];
    // A directory in its place cannot be unlinked, as a running app on Windows.
    await tellStart(started, c.config, async (box) => {
      boxes.push(box);
      if (boxes.length === 1) {
        rmSync(old);
        mkdirSync(old);
      } else {
        rmSync(old, { recursive: true });
        writeFileSync(old, "old app");
      }
      return 1;
    });
    expect(boxes.map((b) => b.buttons[1])).toEqual(["Remove it", "Try again"]);
    expect(boxes[1].detail).toContain("Close it");
    expect(existsSync(old)).toBe(false);
  });

  it("is not there when nothing of its name lies beside bfc", async () => {
    const c = computer();
    file(join(c.onPath, name), "v1.2.0");
    mkdirSync(join(c.onPath, oldName));
    const d = dialogs(1);
    await start(c, d.ask);
    expect(d.boxes).toEqual([]);
    expect(existsSync(join(c.onPath, oldName))).toBe(true);
  });

  it("is not offered by an app that brings no bfc", async () => {
    const c = computer("v1.2.0", { own: join(tempDir(), name) });
    beside(c);
    const d = dialogs(1);
    await start(c, d.ask);
    expect(d.boxes).toEqual([]);
  });

  it("shows what went wrong with bfc at the start", async () => {
    const d = dialogs();
    await tellStart({ notes: ["/usr/bin/bfc stays bfc v1.1.0"], oldApp: "" }, tempDir(), d.ask);
    expect(d.boxes).toEqual([expect.objectContaining({ type: "warning", detail: "/usr/bin/bfc stays bfc v1.1.0" })]);
  });
});

// AC-1: what a new terminal reads. The test writes a key of its own.
describe.runIf(windows)("addToUserPath", () => {
  const reg = (...args: string[]) => run("reg", args).then((r) => r.stdout);

  function scratch(): string {
    const key = `Software\\bfc-test-${randomUUID()}`;
    onTestFinished(async () => void (await reg("delete", `HKCU\\${key}`, "/f").catch(() => {})));
    return key;
  }
  const value = async (key: string) => (await reg("query", `HKCU\\${key}`, "/v", "Path")).match(/Path\s+(REG_\w+)\s+(.*?)\r?$/m)!.slice(1);

  it("adds the directory once and keeps the value as it was", async () => {
    const key = scratch();
    await reg("add", `HKCU\\${key}`, "/v", "Path", "/t", "REG_EXPAND_SZ", "/d", "%USERPROFILE%\\bin;");
    await addToUserPath("C:\\tools\\bfc", key);
    await addToUserPath("c:\\Tools\\BFC\\", key);
    expect(await value(key)).toEqual(["REG_EXPAND_SZ", "%USERPROFILE%\\bin;C:\\tools\\bfc"]);
  }, 60_000);

  it("makes the value where there is none", async () => {
    const key = scratch();
    await addToUserPath("C:\\tools\\bfc", key);
    expect(await value(key)).toEqual(["REG_EXPAND_SZ", "C:\\tools\\bfc"]);
  }, 60_000);
});
