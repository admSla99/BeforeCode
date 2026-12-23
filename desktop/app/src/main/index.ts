// The main process of the BeforeCode Desktop app: it reviews plans by running
// bfc with --json (ADR 0027, 0052).
import { homedir } from "node:os";
import { join } from "node:path";
import { app, BrowserWindow, clipboard, dialog, ipcMain, Menu, protocol, type IpcMainInvokeEvent } from "electron";
import electronUpdater from "electron-updater";
import { eventChannel, type Calls } from "@shared/api";
import { updateEvent } from "@shared/update";
import { scheme, serve } from "./assets";
import { recordBfc, userConfigDir } from "./config";
import type { Emit } from "./emit";
import { findBfc } from "./find";
import { handleCalls, handleUpdates } from "./ipc";
import { Service } from "./service";
import { appDir, settingsPath } from "./settings";
import { Updates } from "./update";
import { createWindow, isAppPage, openExternal } from "./window";

const configDir = userConfigDir(process.env, process.platform, homedir());
// Chromium's own files go beside the settings, not among them.
app.setPath("userData", join(appDir(configDir), "chromium"));
protocol.registerSchemesAsPrivileged([{ scheme, privileges: { standard: true, secure: true } }]);

let window: BrowserWindow | null = null;

const emit: Emit = (name, data) => {
  if (window && !window.isDestroyed()) window.webContents.send(eventChannel(name), data);
};

async function choose(): Promise<string> {
  if (!window) return "";
  const { filePaths } = await dialog.showOpenDialog(window, { title: "Open a repository", properties: ["openDirectory"] });
  return filePaths[0] ?? "";
}

// A missing bfc is reported in the window, not here.
const { bfc, path } = findBfc();
if (path) {
  try {
    recordBfc(configDir, path);
  } catch (e) {
    console.error("could not record the bfc in use:", e);
  }
}
const service = new Service({ bfc, settings: settingsPath(configDir), choose, emit });

// An installed app updates itself, on Windows and Linux only: macOS has no
// download. From the source there is nothing to update, unless a test names a
// feed, which a packaged app never reads.
const testFeed = app.isPackaged ? undefined : process.env.BFC_TEST_UPDATE_CONFIG;
function appUpdater() {
  if (process.platform === "darwin" || !(app.isPackaged || testFeed)) return null;
  const updater = electronUpdater.autoUpdater;
  if (testFeed) {
    updater.forceDevUpdateConfig = true;
    updater.updateConfigPath = testFeed;
  }
  return updater;
}

let closing: "no" | "stopping" | "stopped" = "no";
const updates = new Updates({
  updater: appUpdater(),
  emit: (state) => {
    if (window && !window.isDestroyed()) window.webContents.send(updateEvent, state);
  },
  running: () => service.RunningTurns(),
  stop: async () => {
    const resume = await service.StopForRestart();
    closing = "stopped"; // the quit of the installer has nothing left to wait for
    return () => {
      closing = "no";
      resume();
    };
  },
});

const calls: Calls = Object.assign(service, {
  OpenURL: openExternal,
  CopyText: async (text: string) => clipboard.writeText(text),
});
const trusted = (event: IpcMainInvokeEvent) => !!window && event.senderFrame === window.webContents.mainFrame && isAppPage(event.senderFrame.url);
handleCalls<IpcMainInvokeEvent>((channel, listener) => ipcMain.handle(channel, listener), calls, trusted);
handleUpdates<IpcMainInvokeEvent>((channel, listener) => ipcMain.handle(channel, listener), updates, trusted);

// Closing the window ends the app on every system, and stops a running turn
// of Claude and of the First mate first; a runner the First mate started keeps
// going (ADR 0037).
app.on("window-all-closed", () => app.quit());
app.on("before-quit", (event) => {
  if (closing === "stopped") return;
  event.preventDefault();
  if (closing === "stopping") return;
  closing = "stopping";
  window?.hide();
  void service.StopAll().finally(() => {
    closing = "stopped";
    app.quit();
  });
});

void app.whenReady().then(() => {
  // The default menu is one for developers; macOS needs it to copy and paste.
  if (app.isPackaged && process.platform !== "darwin") Menu.setApplicationMenu(null);
  protocol.handle(scheme, (request) => serve(join(import.meta.dirname, "../renderer"), request.url));
  window = createWindow();
  window.on("closed", () => (window = null));
  updates.start();
});
