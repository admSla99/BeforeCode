import { join } from "node:path";
import { app, BrowserWindow, shell, type WebContents } from "electron";
import { appURL, scheme } from "./assets";
import { isExternal } from "./links";

// electron-vite dev serves the window itself, without the policy, which its
// hot reload could not keep. An app that is packaged loads only its own page.
const devURL = app.isPackaged ? undefined : process.env.ELECTRON_RENDERER_URL;

/** isAppPage says whether url is a page of the app. */
export const isAppPage = (url: string): boolean => url.startsWith(`${scheme}://app/`) || (!!devURL && url.startsWith(devURL));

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
    width: 1200,
    height: 780,
    minWidth: 900,
    minHeight: 560,
    autoHideMenuBar: true,
    webPreferences: {
      preload: join(import.meta.dirname, "../preload/index.cjs"),
      contextIsolation: true,
      sandbox: true,
      nodeIntegration: false,
    },
  });
  guard(window.webContents);
  void window.loadURL(devURL ?? appURL);
  return window;
}
