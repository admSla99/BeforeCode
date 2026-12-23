import { describe, expect, it, onTestFinished, vi } from "vitest";
import type { UpdateState } from "@shared/update";
import { waitFor } from "../../test/fake";
import { newUpdater, serveRelease } from "../../test/updateServer";
import { releaseURL, runsAsAppImage, timing, Updates, type UpdatesOptions } from "./update";

// Plan bfc-efwv T-2: the real electron-updater against a release on a local
// server.

/** updatesFor makes the Updates of an app whose releases are at url, closed after the test. */
function updatesFor(url: string, options: Partial<UpdatesOptions> = {}) {
  const updates = new Updates({ updater: newUpdater(url), emit: () => {}, running: () => [], stop: async () => () => {}, ...options });
  onTestFinished(() => updates.close());
  return updates;
}

/**
 * start starts the checks and waits for the first. quitAndInstall is replaced,
 * because nothing here may run an installer.
 */
async function start() {
  const { release, url } = await serveRelease();
  const updater = newUpdater(url);
  const install = vi.spyOn(updater, "quitAndInstall").mockImplementation(() => {});
  const states: UpdateState[] = [];
  const resume = vi.fn();
  const stop = vi.fn(async () => resume);
  const running: string[] = [];
  const updates = updatesFor(url, { updater, emit: (state) => void states.push(state), running: () => [...running], stop });
  updates.start();
  await waitFor(() => states.length);
  return { release, updater, updates, states, install, stop, resume, running };
}

const downloads = (requests: string[]) => requests.filter((path) => path.endsWith(".exe"));

describe("the kind of the package", () => {
  const mount = "/tmp/.mount_BeforeAbc123";
  it.each([
    ["an AppImage", { APPIMAGE: "/home/a/BeforeCode.AppImage", APPDIR: mount }, `${mount}/beforecode`, true],
    ["the .deb", {}, "/opt/BeforeCode/beforecode", false],
    ["the .deb, started from another AppImage", { APPIMAGE: "/home/a/Terminal.AppImage", APPDIR: mount }, "/opt/BeforeCode/beforecode", false],
    ["a directory that only starts with the same name", { APPIMAGE: "/home/a/x.AppImage", APPDIR: mount }, `${mount}4/beforecode`, false],
  ])("knows %s", (_, env, exe, want) => {
    expect(runsAsAppImage(env, exe)).toBe(want);
  });

  it("knows an AppImage mounted through a link", () => {
    const real = (path: string) => path.replace(/^\/tmp\//, "/data/tmp/");
    expect(runsAsAppImage({ APPIMAGE: "/home/a/BeforeCode.AppImage", APPDIR: mount }, `/data${mount}/beforecode`, real)).toBe(true);
  });
});

describe("the check", () => {
  // AC-6: without a click nothing is downloaded.
  it("offers a newer release at the start and downloads nothing", async () => {
    const t = await start();
    expect(await t.updates.Update()).toEqual({ phase: "available", version: "2.0.0", percent: 0, error: "", running: [], releaseURL });
    await new Promise((r) => setTimeout(r, 200));
    expect(downloads(t.release.requests)).toEqual([]);
    expect(t.updater.autoDownload).toBe(false);
    expect(t.updater.autoInstallOnAppQuit).toBe(false);
  });

  it.each(["1.0.0", "0.9.0"])("offers nothing for release %s of an app 1.0.0", async (version) => {
    const { release, url } = await serveRelease();
    release.version = version;
    const updates = updatesFor(url);
    await updates.check();
    expect(await updates.Update()).toMatchObject({ phase: "none", error: "" });
    await updates.InstallUpdate();
    expect(downloads(release.requests)).toEqual([]);
  });

  it("comes again every interval, and says why it failed", async () => {
    const { release, url } = await serveRelease();
    release.down = true;
    const updates = updatesFor(url, { interval: 20 });
    updates.start();
    await vi.waitFor(async () => expect((await updates.Update()).error).toContain("500"));
    expect((await updates.Update()).phase).toBe("none");
    release.down = false;
    await vi.waitFor(async () => expect(await updates.Update()).toMatchObject({ phase: "available", error: "" }));
  });

  it("comes every 4 hours", () => {
    expect(timing.check).toBe(4 * 60 * 60 * 1000);
  });

  it("does not happen without an updater, as from the source", async () => {
    const updates = new Updates({ updater: null, emit: () => {}, running: () => [], stop: async () => () => {} });
    updates.start();
    await updates.check();
    await updates.InstallUpdate();
    await updates.RestartToUpdate();
    expect(await updates.Update()).toMatchObject({ phase: "none", error: "" });
  });
});

describe("a click", () => {
  // AC-3, AC-6: one click downloads, shows progress and restarts.
  it("downloads with progress, stops the app's work and installs", async () => {
    const t = await start();
    await t.updates.InstallUpdate();
    expect(downloads(t.release.requests)).toEqual(["/BeforeCode-2.0.0.exe"]);
    expect(t.states.filter((s) => s.phase === "downloading").at(-1)!.percent).toBe(100);
    expect(t.states.at(-1)!.phase).toBe("restarting");
    expect(t.stop.mock.invocationCallOrder[0]).toBeLessThan(t.install.mock.invocationCallOrder[0]);
    // Silently, and the new version starts.
    expect(t.install).toHaveBeenCalledExactlyOnceWith(true, true);
    expect(t.resume).not.toHaveBeenCalled();
  });

  // AC-6: a download with a wrong checksum is not installed.
  it("does not install a download with a wrong checksum, says so and can try again", async () => {
    const t = await start();
    t.release.checksum = Buffer.alloc(64).toString("base64");
    await t.updates.check();
    await t.updates.InstallUpdate();
    const state = await t.updates.Update();
    expect(state).toMatchObject({ phase: "available", version: "2.0.0", releaseURL });
    expect(state.error).toContain("checksum mismatch");
    expect(t.stop).not.toHaveBeenCalled();
    expect(t.install).not.toHaveBeenCalled();

    t.release.checksum = "";
    await t.updates.check();
    await t.updates.InstallUpdate();
    expect(t.install).toHaveBeenCalledOnce();
  });

  it("starts one download for two clicks", async () => {
    const t = await start();
    await Promise.all([t.updates.InstallUpdate(), t.updates.InstallUpdate()]);
    expect(downloads(t.release.requests)).toHaveLength(1);
    expect(t.install).toHaveBeenCalledOnce();
  });

  it("names a running turn before the restart and waits for a second click", async () => {
    const t = await start();
    t.running.push("Claude's answer on bfc-aaaa");
    await t.updates.InstallUpdate();
    expect(await t.updates.Update()).toMatchObject({ phase: "ready", running: ["Claude's answer on bfc-aaaa"] });
    expect(t.stop).not.toHaveBeenCalled();
    expect(t.install).not.toHaveBeenCalled();

    // A turn that started since is named first, too.
    t.running.push("the First mate's turn after a change");
    await t.updates.RestartToUpdate();
    expect(await t.updates.Update()).toMatchObject({ phase: "ready", running: ["Claude's answer on bfc-aaaa", "the First mate's turn after a change"] });
    expect(t.install).not.toHaveBeenCalled();

    await t.updates.RestartToUpdate();
    expect(t.stop).toHaveBeenCalledOnce();
    expect(t.install).toHaveBeenCalledOnce();
  });

  it("keeps the installed version and resumes the app when the installer cannot run", async () => {
    const t = await start();
    t.install.mockRestore();
    vi.spyOn(t.updater as unknown as { doInstall(): boolean }, "doInstall").mockImplementation(() => {
      throw new Error("the installer did not start");
    });
    await t.updates.InstallUpdate();
    expect(await t.updates.Update()).toMatchObject({ phase: "available", error: "the installer did not start", releaseURL });
    expect(t.stop).toHaveBeenCalledOnce();
    expect(t.resume).toHaveBeenCalledOnce();
  });
});
