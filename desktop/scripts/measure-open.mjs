// Times how long a plan takes to open: in the Desktop app from the click in the
// left bar, and in the TUI from Enter in the plan list, until the text of the
// plan shows. It builds the bfc and the app of this checkout and measures them
// in a throwaway clone, each run a first open in a new process. See
// desktop/README.md.
import { execFileSync, execSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { parseArgs } from "node:util";

const desktop = resolve(import.meta.dirname, "..");
const root = resolve(desktop, "..");
const ref = "refs/beforecode/plans";

/**
 * planSizes reads `git ls-tree -r -l` of the Plans ref and returns the bytes of
 * each plan's files by its ID.
 * @param {string} listing
 */
export function planSizes(listing) {
  /** @type {Map<string, number>} */
  const sizes = new Map();
  for (const line of listing.split("\n")) {
    const found = /^\d+ blob \S+ +(\d+)\tplans\/([^/]+)\//.exec(line);
    if (found) sizes.set(found[2], (sizes.get(found[2]) ?? 0) + Number(found[1]));
  }
  return sizes;
}

/**
 * largest returns the largest of all plans and the largest one in-progress,
 * once when they are the same.
 * @template {{id: string, state: string}} P
 * @param {P[]} plans
 * @param {Map<string, number>} sizes
 */
export function largest(plans, sizes) {
  const bySize = [...plans].sort((a, b) => (sizes.get(b.id) ?? 0) - (sizes.get(a.id) ?? 0));
  const running = bySize.find((p) => p.state === "in-progress");
  if (!running) throw new Error("no plan is in-progress; pass --tip with a commit of the Plans ref that has one");
  return [...new Set([bySize[0], running])];
}

/** @param {number[]} times */
export function median(times) {
  const sorted = [...times].sort((a, b) => a - b);
  const half = sorted.length >> 1;
  return sorted.length % 2 ? sorted[half] : (sorted[half - 1] + sorted[half]) / 2;
}

/** @param {string} dir @param {...string} args */
const git = (dir, ...args) => execFileSync("git", ["-C", dir, ...args], { encoding: "utf8", maxBuffer: 1 << 26 }).trim();

/**
 * throwawayClone clones this repository into dir with its Plans ref at tip. Its
 * origin is that of the repository, so that gh finds the pull requests, but it
 * syncs nothing; its author wrote no plan, so that no First mate wakes.
 * @param {string} dir @param {string} tip
 */
function throwawayClone(dir, tip) {
  execFileSync("git", ["clone", "-q", "--no-hardlinks", root, dir]);
  git(dir, "fetch", "-q", root, `${ref}:${ref}`);
  if (tip) git(dir, "update-ref", ref, tip);
  git(dir, "remote", "set-url", "origin", git(root, "remote", "get-url", "origin"));
  git(dir, "config", "user.name", "measure");
  git(dir, "config", "user.email", "measure@example.invalid");
  const config = join(dir, ".beforecode", "config.yaml");
  // Local mode takes no remote.
  const local = readFileSync(config, "utf8")
    .replace(/^ +(remote|interval): .*\r?\n/gm, "")
    .replace(/^(sync:(?:\r?\n[ \t]+.*)*?\r?\n[ \t]+enabled: )true/m, "$1false");
  if (!/enabled: false/.test(local)) throw new Error("could not turn sync off in the clone's config");
  writeFileSync(config, local);
}

/**
 * timeApp starts the app, finds the plan in the left bar and times the click.
 * @param {Record<string, string>} env @param {{title: string}} plan @param {number} settle
 */
async function timeApp(env, plan, settle) {
  const { _electron } = await import("@playwright/test");
  const app = await _electron.launch({ args: [desktop], env });
  try {
    const page = await app.firstWindow();
    // Its row in a group of the left bar, which has a done plan for 7 days.
    const row = page.getByRole("navigation", { name: "Plans" }).getByTitle(plan.title, { exact: true });
    await row.waitFor({ timeout: 60_000 }).catch(() => {
      throw new Error(`the left bar does not list ${plan.short_id}; it keeps a done plan for 7 days`);
    });
    await page.waitForTimeout(settle);
    return await row.evaluate(
      (button, title) =>
        new Promise((done, failed) => {
          const shown = () => {
            const article = document.querySelector('article[aria-label="Document"]');
            const heading = [...document.querySelectorAll("h2")].some((h) => h.textContent === title);
            return heading && !!article?.querySelector(".markdown")?.textContent?.trim();
          };
          if (shown()) return failed(new Error("the plan shows before the click"));
          let from = 0;
          const watch = new MutationObserver(() => {
            if (!shown()) return;
            watch.disconnect();
            // Once the browser painted it.
            requestAnimationFrame(() => setTimeout(() => done(performance.now() - from)));
          });
          watch.observe(document.body, { subtree: true, childList: true, characterData: true });
          setTimeout(() => failed(new Error("the plan did not show within 60 s")), 60_000);
          from = performance.now();
          /** @type {HTMLElement} */ (button).click();
        }),
      plan.title,
    );
  } finally {
    await app.close();
  }
}

/**
 * environment is that of a person's terminal, not of an agent, with the built
 * bfc and a claude that does nothing first on PATH, and the settings of the app
 * and of bfc in dir. gh keeps its own.
 * @param {string} dir @param {string} bin
 */
function environment(dir, bin) {
  const appData = process.env.APPDATA ?? "";
  /** @type {Record<string, string>} */
  const env = {};
  for (const [name, value] of Object.entries(process.env)) {
    if (value === undefined || /^(CLAUDE|BFC_)/i.test(name) || name.toUpperCase() === "PATH") continue;
    env[name] = value;
  }
  env.PATH = bin + delimiter + process.env.PATH;
  env.APPDATA = join(dir, "config");
  env.GH_CONFIG_DIR = process.env.GH_CONFIG_DIR ?? join(appData, "GitHub CLI");
  return env;
}

async function main() {
  const { values } = parseArgs({
    options: {
      runs: { type: "string", default: "5" },
      settle: { type: "string", default: "5000" },
      tip: { type: "string", default: "" },
      plan: { type: "string", multiple: true, default: [] },
    },
  });
  if (process.platform !== "win32") throw new Error("it measures on Windows only, where the time is to be met");
  const runs = Number(values.runs);
  const settle = Number(values.settle);
  if (!(runs >= 1) || !(settle >= 0)) throw new Error("--runs and --settle take numbers");

  const dir = mkdtempSync(join(tmpdir(), "bfc-measure-"));
  try {
    const bin = join(dir, "bin");
    const clone = join(dir, "clone");
    mkdirSync(bin);
    const bfc = join(bin, "bfc.exe");
    const tui = join(bin, "measure-tui.exe");
    execFileSync("go", ["build", "-o", bfc, "./cmd/bfc"], { cwd: root, stdio: "inherit" });
    execFileSync("go", ["build", "-o", tui, "./scripts/measure-tui"], { cwd: root, stdio: "inherit" });
    execSync("npx install-electron && npm run build", { cwd: desktop, stdio: ["ignore", "ignore", "inherit"] });
    writeFileSync(join(bin, "claude.cmd"), "@exit /b 1\r\n");
    throwawayClone(clone, values.tip);

    const env = environment(dir, bin);
    const settings = join(env.APPDATA, "BeforeCode");
    mkdirSync(settings, { recursive: true });
    writeFileSync(join(settings, "settings.json"), JSON.stringify({ repository: clone }));
    const run = (/** @type {string[]} */ args) => execFileSync(bfc, args, { cwd: clone, env, encoding: "utf8", maxBuffer: 1 << 26 });

    const tip = git(clone, "rev-parse", ref);
    const sizes = planSizes(git(clone, "ls-tree", "-r", "-l", tip));
    /** @type {{id: string, short_id: string, title: string, state: string}[]} */
    const all = JSON.parse(run(["list", "--all", "--json"]));
    const plans = values.plan.length
      ? values.plan.map((id) => all.find((p) => p.short_id === id) ?? fail(`no plan ${id}`))
      : largest(all, sizes);

    const rows = [];
    for (const plan of plans) {
      // The first "## " heading of plan.md is what the TUI is watched for.
      const marker = /^## +(.+?)\s*$/m.exec(JSON.parse(run(["show", plan.short_id, "--json"])).plan ?? "")?.[1];
      if (!marker) throw new Error(`${plan.short_id} has no plan.md with a ## heading`);
      const app = [];
      for (let i = 0; i < runs; i++) app.push(/** @type {number} */ (await timeApp(env, plan, settle)));
      const args = ["-bfc", bfc, "-dir", clone, "-plan", plan.short_id, "-marker", marker, "-runs", String(runs), "-settle", `${settle}ms`];
      /** @type {number[]} */
      const terminal = JSON.parse(execFileSync(tui, args, { env, encoding: "utf8" }));
      const about = `${plan.short_id} (${plan.state}, ${Math.round((sizes.get(plan.id) ?? 0) / 1024)} KiB)`;
      rows.push([about, "Desktop app, click", app], [about, "TUI, Enter", terminal]);
    }

    const s = (/** @type {number} */ ms) => (ms / 1000).toFixed(2);
    console.log(`Code at ${git(root, "rev-parse", "--short", "HEAD")}${git(root, "status", "--porcelain") ? " (with uncommitted changes)" : ""}, Plans ref at ${tip}, ${runs} first opens each, in seconds.`);
    console.log("\n| Plan | Open | Median | Fastest | Slowest | All runs |\n| --- | --- | --- | --- | --- | --- |");
    for (const [plan, how, times] of /** @type {[string, string, number[]][]} */ (rows)) {
      console.log(`| ${plan} | ${how} | ${s(median(times))} | ${s(Math.min(...times))} | ${s(Math.max(...times))} | ${times.map(s).join(", ")} |`);
    }
  } finally {
    try {
      rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
    } catch {
      console.error(`measure-open.mjs: ${dir} is still in use; remove it by hand`);
    }
  }
}

/** @param {string} message @returns {never} */
function fail(message) {
  throw new Error(message);
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  try {
    await main();
  } catch (e) {
    console.error(`measure-open.mjs: ${/** @type {Error} */ (e).message}`);
    process.exit(1);
  }
}
