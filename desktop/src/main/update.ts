// Updates of the app with electron-updater (plan bfc-efwv): it checks at the
// start and every 4 hours, and downloads and installs only on a click.
import type { UpdateCalls, UpdateState } from "@shared/update";
import type { AppUpdater } from "electron-updater";
import { every } from "./loop";

/** Where the packages of a release are, for when an update fails. */
export const releaseURL = "https://github.com/admSla99/BeforeCode/releases/latest";

export const timing = {
  /** How often the app asks for a new version while it is open. */
  check: 4 * 60 * 60 * 1000,
};

export interface UpdatesOptions {
  /** null where the app cannot update itself, such as from the source. */
  updater: AppUpdater | null;
  emit: (state: UpdateState) => void;
  /** The turns that a restart would end, by name. */
  running: () => string[];
  /** Ends the work of the app before the restart; the result takes it up again. */
  stop: () => Promise<() => void>;
  interval?: number;
}

/**
 * runsAsAppImage says whether the program at exe runs from the AppImage of the
 * environment. APPIMAGE alone may come from another AppImage that started it,
 * such as a terminal. realPath resolves links, as they are in exe already.
 */
export function runsAsAppImage(env: NodeJS.ProcessEnv, exe: string, realPath = (path: string) => path): boolean {
  return !!env.APPIMAGE && !!env.APPDIR && exe.startsWith(realPath(env.APPDIR).replace(/\/*$/, "/"));
}

const firstLine = (e: unknown) => (e instanceof Error ? e.message : String(e)).split("\n", 1)[0];

export class Updates implements UpdateCalls {
  private state: UpdateState = { phase: "none", version: "", percent: 0, error: "", running: [], releaseURL };
  private readonly closed = new AbortController();
  /** The last error of the updater: an install reports its failure only as an event. */
  private failure: unknown = null;

  constructor(private readonly options: UpdatesOptions) {
    const { updater } = options;
    if (!updater) return;
    updater.autoDownload = false;
    updater.autoInstallOnAppQuit = false;
    updater.on("error", (e) => (this.failure = e));
    updater.on("download-progress", ({ percent }) => {
      if (this.state.phase === "downloading") this.set({ percent: Math.floor(percent) });
    });
  }

  private set(change: Partial<UpdateState>): void {
    this.state = { ...this.state, ...change };
    this.options.emit(this.state);
  }

  /** start checks now and then every interval, until close. */
  start(): void {
    if (!this.options.updater) return;
    void this.check();
    void every(this.options.interval ?? timing.check, this.closed.signal, () => this.check());
  }

  close(): void {
    this.closed.abort();
  }

  /** check asks for a newer version, unless one is already on its way in. */
  async check(): Promise<void> {
    const { updater } = this.options;
    const idle = () => this.state.phase === "none" || this.state.phase === "available";
    if (!updater || !idle()) return;
    try {
      const result = await updater.checkForUpdates();
      if (!idle()) return;
      if (result?.isUpdateAvailable) this.set({ phase: "available", version: result.updateInfo.version, error: "" });
      else this.set({ phase: "none", version: "", error: "" });
    } catch (e) {
      if (idle()) this.set({ error: `Could not check for updates: ${firstLine(e)}` });
    }
  }

  /** Update is what the window shows; it asks when it starts. */
  async Update(): Promise<UpdateState> {
    return this.state;
  }

  /**
   * InstallUpdate is the click: it downloads the new version, which
   * electron-updater checks against its SHA-512, and restarts into it. While a
   * turn runs it names it and waits for RestartToUpdate instead.
   */
  async InstallUpdate(): Promise<void> {
    const { updater } = this.options;
    if (!updater || this.state.phase !== "available") return;
    this.set({ phase: "downloading", percent: 0, error: "" });
    try {
      await updater.downloadUpdate();
    } catch (e) {
      return this.set({ phase: "available", error: firstLine(e) });
    }
    const running = this.options.running();
    if (running.length) return this.set({ phase: "ready", running });
    await this.restart();
  }

  /**
   * RestartToUpdate restarts into the downloaded version and ends the turns
   * that the window has named; one that started since is named first.
   */
  async RestartToUpdate(): Promise<void> {
    if (this.state.phase !== "ready") return;
    const running = this.options.running();
    if (running.some((turn) => !this.state.running.includes(turn))) return this.set({ running });
    await this.restart();
  }

  private async restart(): Promise<void> {
    const updater = this.options.updater!;
    this.set({ phase: "restarting", running: [] });
    const resume = await this.options.stop();
    this.failure = null;
    try {
      // Without the installer's windows, and the new version starts.
      updater.quitAndInstall(true, true);
    } catch (e) {
      this.failure = e;
    }
    if (!this.failure) return;
    resume();
    this.set({ phase: "available", error: firstLine(this.failure) });
  }
}
