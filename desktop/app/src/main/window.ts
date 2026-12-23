import { join } from "node:path";
import { BrowserWindow, shell, type WebContents } from "electron";
import { appURL } from "./assets";
import { isExternal } from "./links";

/** openExternal opens a link of the window in the system browser. */
export async function openExternal(url: string): Promise<void> {
  if (isExternal(url)) await shell.openExternal(url);
}

/** guard keeps the window on its own page: links leave it, nothing else does. */
export function guard(contents: WebContents): void {
  contents.on("will-navigate", (event) => {
    event.preventDefault();
    void openExternal(event.url);
  });
  contents.setWindowOpenHandler(({ url }) => {
    void openExternal(url);
    return { action: "deny" };
  });
  contents.on("will-attach-webview", (event) => event.preventDefault());
  contents.session.setPermissionRequestHandler((_contents, _permission, answer) => answer(false));
  contents.session.setPermissionCheckHandler(() => false);
}

export function createWindow(): BrowserWindow {
  const window = new BrowserWindow({
    title: "BeforeCode",
    width: 1100,
    height: 720,
    autoHideMenuBar: true,
    webPreferences: {
      preload: join(import.meta.dirname, "../preload/index.cjs"),
      contextIsolation: true,
      sandbox: true,
      nodeIntegration: false,
    },
  });
  guard(window.webContents);
  // electron-vite dev serves the window itself, without the policy, which
  // its hot reload could not keep.
  void window.loadURL(process.env.ELECTRON_RENDERER_URL ?? appURL);
  return window;
}
