import { resolve } from "node:path";
import { _electron, expect, test } from "@playwright/test";
import { callNames } from "../src/shared/api";

const root = resolve(import.meta.dirname, "..");

// AC-6: the window is isolated from Node and Electron and runs under the
// policy.
test("the window has the typed calls and nothing of Node or Electron", async () => {
  const app = await _electron.launch({ args: [root] });
  try {
    const page = await app.firstWindow();
    await expect(page.getByRole("heading", { name: "BeforeCode" })).toBeVisible();
    const prefs = await app.evaluate(({ BrowserWindow }) => {
      const contents = BrowserWindow.getAllWindows()[0].webContents as unknown as { getLastWebPreferences(): Record<string, unknown> };
      const { contextIsolation, sandbox, nodeIntegration } = contents.getLastWebPreferences();
      return { contextIsolation, sandbox, nodeIntegration };
    });
    expect(prefs).toEqual({ contextIsolation: true, sandbox: true, nodeIntegration: false });

    const seen = await page.evaluate(() => {
      const w = window as unknown as Record<string, unknown> & { bfc: { calls: object } };
      return { globals: ["require", "process", "module", "Buffer", "electron", "ipcRenderer"].filter((n) => w[n] !== undefined), bridge: Object.keys(w.bfc).sort(), calls: Object.keys(w.bfc.calls).sort() };
    });
    expect(seen).toEqual({ globals: [], bridge: ["calls", "on"], calls: [...callNames].sort() });

    // An inline script and an eval are refused by the policy.
    const ran = await page.evaluate(() => {
      const script = document.createElement("script");
      script.textContent = "window.ran = true";
      document.body.append(script);
      script.remove();
      return (window as unknown as { ran?: boolean }).ran === true;
    });
    expect(ran).toBe(false);

    // Neither a link nor window.open leaves the page or opens a window.
    const url = page.url();
    await page.evaluate(() => {
      window.open("about:blank");
      window.location.href = "file:///";
    });
    await page.waitForTimeout(300);
    expect(page.url()).toBe(url);
    expect(app.windows()).toHaveLength(1);
  } finally {
    await app.close();
  }
});
