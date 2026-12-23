import { spawn } from "node:child_process";
import { appendFileSync, readdirSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import { expect, test } from "@playwright/test";
import { configDir, removeDirs, tempDir } from "./start";

// AC-2: a Linux package starts. CI names the program in BFC_PACKAGED, once the
// AppImage and once the one the .deb installs. The test starts it itself, not
// through Playwright, so that nothing adds --no-sandbox to it.
const program = process.env.BFC_PACKAGED;

test.afterAll(removeDirs);

/** evaluate runs expression in the page behind a DevTools WebSocket. */
async function evaluate(url: string, expression: string): Promise<unknown> {
  const socket = new WebSocket(url);
  try {
    return await new Promise((done, failed) => {
      socket.onopen = () => socket.send(JSON.stringify({ id: 1, method: "Runtime.evaluate", params: { expression, returnByValue: true } }));
      socket.onmessage = (event) => done(JSON.parse(String(event.data)).result?.result?.value);
      socket.onerror = () => failed(new Error("the DevTools socket failed"));
    });
  } finally {
    socket.close();
  }
}

/** renderers lists the renderer processes of the app whose home is home. */
function renderers(home: string): { noSandbox: boolean; seccomp: boolean }[] {
  return readdirSync("/proc")
    .filter((pid) => /^\d+$/.test(pid))
    .flatMap((pid) => {
      try {
        const cmdline = readFileSync(`/proc/${pid}/cmdline`, "utf8");
        if (!cmdline.includes("--type=renderer") || !cmdline.includes(home)) return [];
        const status = readFileSync(`/proc/${pid}/status`, "utf8");
        return [{ noSandbox: cmdline.includes("--no-sandbox"), seccomp: /^Seccomp:\s+2$/m.test(status) }];
      } catch {
        return []; // ended meanwhile
      }
    });
}

test("the packaged app opens its window", async () => {
  test.skip(!program, "BFC_PACKAGED names no packaged app");
  test.setTimeout(120_000);
  const home = tempDir();
  const app = spawn(resolve(program!), ["--remote-debugging-port=0"], {
    // A group of its own, to end every process of the app at once.
    detached: true,
    env: { ...process.env, HOME: home, XDG_CONFIG_HOME: configDir(home) },
    stdio: ["ignore", "pipe", "pipe"],
  });
  let output = "";
  app.stdout.on("data", (data) => (output += data));
  app.stderr.on("data", (data) => (output += data));
  app.on("error", (e) => (output += e.message));
  try {
    const port = () => /DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)/.exec(output)?.[1];
    await expect
      .poll(
        async () => {
          if (!port()) return `no window; exit code ${app.exitCode}; output:\n${output}`;
          const targets = (await (await fetch(`http://127.0.0.1:${port()}/json/list`)).json()) as { type: string; webSocketDebuggerUrl: string }[];
          const page = targets.find((t) => t.type === "page");
          return page ? await evaluate(page.webSocketDebuggerUrl, "document.body.innerText") : `no page; output:\n${output}`;
        },
        { timeout: 60_000 },
      )
      .toContain("Open a clone of a repository to see its plans.");

    const found = renderers(home);
    expect(found.length, "renderer processes of the app").toBeGreaterThan(0);
    // AC-2 asks the pull request to say whether the sandbox was on.
    const on = found.every((r) => !r.noSandbox && r.seccomp);
    const report = `${program}: started, Chromium's sandbox was ${on ? "on" : "OFF"} (${JSON.stringify(found)})`;
    console.log(report);
    if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, `- ${report}\n`);
  } finally {
    try {
      process.kill(-app.pid!, "SIGKILL");
    } catch {
      // ended already
    }
  }
});
