import { execFileSync } from "node:child_process";
import { appendFileSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, utimesSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { join } from "node:path";
import { expect, test, type ElectronApplication, type Page } from "@playwright/test";
import { callNames, type Bridge } from "../src/shared/api";
import { git, goBuild, newProject, plainEnvironment, planMD, runBfc } from "../test/repository";
import { configDir, removeDirs, start, tempDir } from "./start";

declare global {
  interface Window {
    bfc: Bridge;
  }
}

// The built app with the real bfc of this repository.
let bfc: string;
test.beforeAll(async () => {
  test.setTimeout(300_000);
  const dir = tempDir();
  plainEnvironment(dir);
  bfc = await goBuild(dir, "bfc", "./cmd/bfc");
});

test.afterAll(removeDirs);

let app: ElectronApplication | undefined;
test.afterEach(async () => {
  await app?.close().catch(() => {});
  app = undefined;
});

/**
 * closeWindow closes the window as a person does, and waits until the process
 * of the app has ended. The "close" event of Playwright comes later: it waits
 * for pipes that Playwright gave the app, and a runner that goes on may hold
 * them.
 */
async function closeWindow(): Promise<void> {
  const main = app!.process();
  const ended = new Promise<void>((resolve) => main.once("exit", () => resolve()));
  await app!.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].close());
  const late = new Promise<never>((_, reject) => setTimeout(() => reject(new Error("the app did not end within 30 s")), 30_000).unref());
  await Promise.race([ended, late]);
  app = undefined;
}

// AC-6: the window is isolated from Node and Electron and runs under the
// policy.
test("the window has the typed calls and nothing of Node or Electron", async () => {
  const started = await start(tempDir(), bfc);
  app = started.app;
  const { page } = started;
  await expect(page.getByRole("heading", { name: "Open a repository to begin" })).toBeVisible();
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

  // The policy refuses an inline script and a javascript: link.
  await page.evaluate(() => {
    const script = document.createElement("script");
    script.textContent = "window.ran = true";
    const link = document.createElement("a");
    link.href = "javascript:void(window.ran = true)";
    document.body.append(script, link);
    link.click();
  });
  // Neither a link nor window.open leaves the page or opens a window.
  const url = page.url();
  await page.evaluate(() => {
    window.open("about:blank");
    window.location.href = "file:///";
  });
  await page.waitForTimeout(300);
  expect(await page.evaluate(() => "ran" in window)).toBe(false);
  expect(page.url()).toBe(url);
  expect(app.windows()).toHaveLength(1);
});

const hostile = planMD.replace(
  "Cards fail.",
  `Cards fail. See [the docs](https://example.com/docs).

[Run it](javascript:window.ran=true) <a href="javascript:window.ran=true">raw link</a>

<script>window.ran = true</script>

<img src="x" onerror="window.ran = true">`,
);

// AC-3, AC-4, AC-6, AC-7: from the settings of the old app to a review.
test("reviews a plan in the repository chosen in the old app", async () => {
  test.setTimeout(120_000);
  const [home, parent] = [tempDir(), tempDir()];
  const { remote, ana, short } = await newProject(bfc, parent, hostile);
  const settings = join(configDir(home), "BeforeCode", "settings.json");
  mkdirSync(join(configDir(home), "BeforeCode"), { recursive: true });
  writeFileSync(settings, JSON.stringify({ repository: ana, tasks_pane_hidden: true }, null, 2));

  const started = await start(home, bfc);
  app = started.app;
  const { page } = started;
  const problems: string[] = [];
  page.on("pageerror", (e) => problems.push(e.message));
  // The repository is that of the settings; the menu names its folder.
  const list = page.getByRole("navigation", { name: "Plans" });
  await expect(list.getByRole("region", { name: "Waits for you" }).getByRole("button", { name: "Payments" })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Message to the First mate" })).toBeVisible();
  await page.getByRole("button", { name: "Ana", exact: true }).click();
  const menu = page.getByRole("group", { name: "Repository" });
  await expect(menu.getByText(ana)).toBeVisible();
  await expect(menu.getByRole("status")).toHaveText(/^synced/i);
  await page.keyboard.press("Escape");
  await expect(menu).toBeHidden();

  await list.getByRole("button", { name: "Payments" }).click();
  const article = page.locator("article");
  await expect(article.getByRole("heading", { name: "Context" })).toBeVisible();
  // Nothing of the plan runs; raw HTML is text.
  await expect(article).toContainText('<img src="x" onerror="window.ran = true">');
  await article.getByText("Run it").click();
  await article.getByText("raw link").click();
  await expect(article.locator("img, script, a[href^=javascript]")).toHaveCount(0);
  expect(await page.evaluate(() => "ran" in window)).toBe(false);

  // Links open in the system browser, here a stand-in.
  await app.evaluate(({ shell }) => {
    const opened: string[] = [];
    Object.assign(globalThis, { opened });
    shell.openExternal = async (url: string) => void opened.push(url);
  });
  await article.getByRole("link", { name: "the docs" }).click();
  await expect.poll(() => app!.evaluate(() => (globalThis as unknown as { opened: string[] }).opened)).toEqual(["https://example.com/docs"]);

  // A comment on a criterion reaches bfc and the document counts it.
  const criterion = article.locator("#AC-1");
  await criterion.hover();
  await criterion.getByRole("button", { name: "Comment on this" }).click();
  const discussion = page.getByRole("region", { name: "Discussion" });
  await discussion.getByRole("textbox", { name: "Comment" }).fill("Which **cards**?");
  await discussion.getByRole("button", { name: "Comment", exact: true }).click();
  await expect(discussion.locator(".message")).toContainText("Which cards?");
  await expect(criterion.locator(".msg-count")).toHaveText("1");

  // A refusal shows bfc's text and nothing before it.
  const refusal = await runBfc(bfc, ana, ["ask", short, "--to", "bob", "-m", "?"]).then(
    () => "",
    (e: { stderr: string }) => e.stderr.replace(/^Error: /, "").trim(),
  );
  expect(refusal).toContain("bob");
  await discussion.getByRole("textbox", { name: "Comment" }).fill("?");
  await discussion.getByRole("textbox", { name: "Ask" }).fill("bob");
  await discussion.getByRole("button", { name: "Ask", exact: true }).click();
  await expect(discussion.getByRole("alert")).toHaveText(refusal);

  // The author submits the draft, which then waits for somebody else.
  await page.getByRole("button", { name: "Submit" }).click();
  await expect(page.getByText("0 of 1 approvals")).toBeVisible();
  await expect(list.getByRole("region", { name: "Waits for others" }).getByRole("button", { name: "Payments" })).toBeVisible();
  await page.getByRole("button", { name: "Back to the First mate" }).click();
  await expect(list.getByRole("button", { name: "First mate" })).toHaveAttribute("aria-current", "page");
  await expect.poll(() => JSON.parse(readFileSync(settings, "utf8")) as unknown).toEqual({ repository: ana, repositories: [ana] });
  expect(problems).toEqual([]);

  // Closing at once after a write loses neither the write nor its sync.
  const plans = (dir: string) => git(dir, "rev-parse", "refs/beforecode/plans");
  await expect.poll(async () => (await plans(ana)) === (await plans(remote))).toBe(true);
  const before = await plans(ana);
  await page.evaluate(([dir, id]) => void window.bfc.calls.Comment(dir, id, "", "Last words."), [ana, short]);
  await closeWindow();
  expect(await plans(ana)).not.toBe(before);
  expect(await plans(remote)).toBe(await plans(ana));

  const recorded = JSON.parse(readFileSync(join(configDir(home), "bfc", "desktop.json"), "utf8")) as { bfc: string[] };
  expect(recorded.bfc).toEqual([bfc]);
});

/** wide are the elements that are wider than their box, so that a part of them is cut off or scrolls sideways. */
const wide = (page: Page) =>
  page.evaluate(() =>
    [...document.querySelectorAll<HTMLElement>("body *")]
      .filter((el) => {
        const { display, textOverflow } = getComputedStyle(el);
        return el.scrollWidth > el.clientWidth + 1 && display !== "inline" && textOverflow !== "ellipsis" && !el.classList.contains("sr-only");
      })
      .map((el) => `${el.tagName} ${el.className}: ${el.scrollWidth} in ${el.clientWidth}`),
  );

// Plan bfc-5gmf AC-6, AC-10, AC-14, AC-15: what jsdom cannot show, because it
// lays nothing out and runs no bfc.
test("reads a long conversation and follows a claim, at 900 pixels and from the keyboard", async () => {
  test.setTimeout(120_000);
  const [home, parent] = [tempDir(), tempDir()];
  const { ana, short } = await newProject(bfc, parent);
  const config = join(ana, ".beforecode", "config.yaml");
  writeFileSync(config, readFileSync(config, "utf8").replace(/required_approvals: \d+/, "required_approvals: 0"));
  await runBfc(bfc, ana, ["submit", short]);
  await runBfc(bfc, ana, ["approve", short]);
  const log = join(ana, ".git", "beforecode", "firstmate");
  mkdirSync(log, { recursive: true });
  const turn = (_: unknown, i: number) => ({ at: new Date(Date.UTC(2026, 0, 1, 0, i)).toISOString(), message: `Message ${i + 1}.`, reply: `Reply ${i + 1}. ${"It goes on. ".repeat((i % 9) * 8)}`, events: [] });
  writeFileSync(join(log, "log.jsonl"), Array.from({ length: 500 }, turn).map((t) => JSON.stringify(t) + "\n").join(""));
  mkdirSync(join(configDir(home), "BeforeCode"), { recursive: true });
  writeFileSync(join(configDir(home), "BeforeCode", "settings.json"), JSON.stringify({ repository: ana }));
  // No turn of a First mate starts here: a wake has nothing to continue.
  const started = await start(home, bfc);
  app = started.app;
  const { page } = started;
  await page.emulateMedia({ reducedMotion: "reduce" });
  await app.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].setContentSize(900, 640));
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(900);

  // AC-6: at its end, 50 drawn, and earlier ones come above what one reads.
  const turns = page.getByRole("log").getByRole("article");
  await expect(turns).toHaveCount(50);
  await expect(page.getByText("Message 500.")).toBeInViewport();
  expect(await wide(page)).toEqual([]);
  const earlier = page.getByRole("button", { name: "Show earlier messages" });
  await earlier.scrollIntoViewIfNeeded();
  const first = page.getByText("Message 451.");
  const before = (await first.boundingBox())!.y;
  await earlier.click();
  await expect(turns).toHaveCount(100);
  expect(Math.abs((await first.boundingBox())!.y - before)).toBeLessThan(2);

  // AC-7, AC-14: the search from the keyboard alone, with a visible focus.
  await page.getByRole("searchbox", { name: "Find a plan" }).focus();
  await page.keyboard.type("paym");
  await page.keyboard.press("Tab");
  const row = page.getByRole("button", { name: /^Payments/ });
  await expect(row).toBeFocused();
  expect(await row.evaluate((el) => getComputedStyle(el).outlineStyle)).toBe("solid");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Payments" })).toBeVisible();

  // AC-10: a claim made in a terminal shows within 10 seconds.
  const tasks = page.getByRole("list", { name: "Tasks" });
  await expect(page.getByRole("group", { name: "Plan phase" }).getByRole("button", { name: `Copy bfc run ${short} --background` })).toBeVisible();
  await expect(tasks).toContainText("T-1: Add the client.Open");
  expect(await wide(page)).toEqual([]);
  await page.bringToFront();
  await runBfc(bfc, ana, ["claim", short, "T-1"]);
  await expect(tasks).toContainText("Working · you", { timeout: 10_000 });
  // AC-14: selected text is asked about without a mouse, and the box for the
  // question has the focus.
  await page.getByRole("article", { name: "Document" }).focus();
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Shift+ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("group", { name: "Ask Claude" }).locator("blockquote")).toContainText("Context");
  await expect(page.getByRole("textbox", { name: "Your question to Claude" })).toBeFocused();
  // AC-14: nothing moves with reduced motion.
  expect(await page.evaluate(() => document.getAnimations().length)).toBe(0);
});

/** over are the pairs of texts of the crewmates that lie on each other. */
const over = (page: Page) =>
  page.evaluate(() => {
    const texts = [...document.querySelectorAll<HTMLElement>("section[aria-label=Crewmates] :is(li button > span:not(.sr-only), ul ~ *, div:has(> svg) > span)")];
    const boxes = texts.map((el) => ({ text: el.textContent!, ...el.getBoundingClientRect().toJSON() })) as (DOMRect & { text: string })[];
    return boxes.flatMap((a, i) => boxes.slice(i + 1).filter((b) => a.width && b.width && Math.min(a.right, b.right) - Math.max(a.left, b.left) > 0.5 && Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 0.5).map((b) => `${a.text} / ${b.text}`));
  });

// Plan bfc-zveg AC-1, AC-2: only a layout shows that the window itself does not
// scroll beside the conversation and the list of plans.
test("has no scroll bar of its own beside a long conversation and a long list", async () => {
  test.setTimeout(180_000);
  const [home, parent] = [tempDir(), tempDir()];
  const { ana, short } = await newProject(bfc, parent);
  const log = join(ana, ".git", "beforecode", "firstmate");
  mkdirSync(log, { recursive: true });
  const turn = (_: unknown, i: number) => ({ at: new Date(Date.UTC(2026, 0, 1, 0, i)).toISOString(), message: `Message ${i + 1}.`, reply: `Reply ${i + 1}.`, events: [] });
  writeFileSync(join(log, "log.jsonl"), Array.from({ length: 40 }, turn).map((t) => JSON.stringify(t) + "\n").join(""));
  // A row with an open Question has a text for a screen reader.
  const plans = [short];
  for (let i = 1; i < 30; i++) plans.push((await runBfc(bfc, ana, ["new", "--no-edit", `Plan ${i}`])).split(/\s+/)[0]);
  for (const plan of plans) await runBfc(bfc, ana, ["ask", plan, "--to", "ana@example.com", "-m", "Which one?"]);
  mkdirSync(join(configDir(home), "BeforeCode"), { recursive: true });
  writeFileSync(join(configDir(home), "BeforeCode", "settings.json"), JSON.stringify({ repository: ana }));
  const started = await start(home, bfc);
  app = started.app;
  const { page } = started;
  await app.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].setContentSize(900, 640));
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(900);
  const list = page.getByRole("navigation", { name: "Plans" });
  await expect(list.getByRole("region", { name: "Waits for you" }).getByRole("button")).toHaveCount(30);
  const talk = page.getByRole("log");
  await expect(talk.getByRole("article")).toHaveCount(40);

  const size = await page.evaluate(() => ({ scroll: document.documentElement.scrollHeight, client: document.documentElement.clientHeight }));
  expect(size.scroll).toBe(size.client);

  // Each of the two still scrolls on its own.
  for (const box of [talk.locator("xpath=ancestor::div[contains(@class,'overflow-y-auto')]"), list]) {
    const moved = await box.evaluate((el) => {
      el.scrollTop = 0;
      el.scrollTop = 100;
      return el.scrollTop;
    });
    expect(moved).toBe(100);
  }
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
});

// Plan bfc-hpc6 AC-7, AC-9, AC-13, AC-14: the crewmates of two plans, laid out
// and live. The files of a runner are written here, so that no session runs.
test("shows the crewmates of two plans and follows a session", async () => {
  test.setTimeout(120_000);
  const [home, parent] = [tempDir(), tempDir()];
  const tasks = (list: string) => planMD.replace("- T-1: Add the client.", list);
  const words = "with a longer text, so that it needs two lines and is cut after them";
  const many = [..."12345678"].map((n) => `- T-${n}: Build the part ${n} ${words}.\n  after: none`).join("\n");
  const { ana, short } = await newProject(bfc, parent, tasks(`${many}\n- T-9: Join two.\n  after: T-1, T-2\n- T-10: Join more ${words}.\n  after: T-3, T-8\n- T-11: Go on.\n  after: T-5\n- T-12: Finish.\n  after: T-1, T-9, T-10, T-11`));
  const config = join(ana, ".beforecode", "config.yaml");
  writeFileSync(config, readFileSync(config, "utf8").replace(/required_approvals: \d+/, "required_approvals: 0"));
  const other = (await runBfc(bfc, ana, ["new", "--no-edit", "Refunds"])).split(/\s+/)[0];
  await runBfc(bfc, ana, ["edit", other, "--stdin"], tasks("- T-1: Add the refund.\n- T-2: Test it.\n- T-3: Write the guide.\n  after: T-1"));
  const run = join(ana, ".git", "beforecode", "run");
  const entry = (kind: string, more: object) => JSON.stringify({ at: new Date().toISOString(), kind, ...more }) + "\n";
  /** crewmate is a Task that the runner holds, with a session that said something. */
  const crewmate = async (plan: string, task: string) => {
    await runBfc(bfc, ana, ["claim", plan, task]);
    writeFileSync(join(run, plan, `${task}.json`), JSON.stringify({ model: "opus", worktree: "", claimed: new Date().toISOString() }));
    writeFileSync(join(run, plan, `${task}.log`), entry("text", { text: `I read the plan of ${task}.` }) + entry("tool_use", { tool: "Bash", input: { command: `go test ./internal/${task} -run ${"Long".repeat(30)}` } }));
  };
  for (const plan of [short, other]) {
    await runBfc(bfc, ana, ["submit", plan]);
    await runBfc(bfc, ana, ["approve", plan]);
    mkdirSync(join(run, plan), { recursive: true });
  }
  await crewmate(short, "T-1");
  await runBfc(bfc, ana, ["handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Built the part 1."]);
  for (const task of ["T-2", "T-3", "T-5"]) await crewmate(short, task);
  await crewmate(other, "T-1");
  const lock = join(run, "lock");
  writeFileSync(lock, JSON.stringify({ pid: process.pid, token: "test", started: new Date().toISOString() }));
  const beat = setInterval(() => utimesSync(lock, new Date(), new Date()), 2000);
  for (const plan of [short, other]) writeFileSync(join(run, plan, "state.json"), JSON.stringify({ short_id: plan, state: "running", at: new Date(Date.now() + 1000).toISOString() }));
  mkdirSync(join(configDir(home), "BeforeCode"), { recursive: true });
  writeFileSync(join(configDir(home), "BeforeCode", "settings.json"), JSON.stringify({ repository: ana }));
  try {
    const started = await start(home, bfc);
    app = started.app;
    const { page } = started;
    await page.emulateMedia({ reducedMotion: "reduce" });
    await app.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].setContentSize(900, 640));
    await page.bringToFront();
    const panel = page.getByRole("region", { name: "Crewmates" });
    await expect(panel.getByRole("button", { name: /^4 crewmates at work/ })).toBeVisible();
    await expect(panel.getByRole("list", { name: "Tasks of Payments" }).getByRole("listitem")).toHaveCount(12);
    await expect(panel.getByRole("list", { name: "Tasks of Refunds" }).getByRole("listitem")).toHaveCount(3);
    expect(await over(page)).toEqual([]);
    expect((await panel.boundingBox())!.height).toBeLessThan(330);
    expect(await page.evaluate(() => document.getAnimations().length)).toBe(0);

    // With the keyboard alone: Enter opens, Escape gives the focus back.
    const node = panel.getByRole("button", { name: /^T-2: Build/ });
    await node.focus();
    await page.keyboard.press("Enter");
    const sheet = page.getByRole("dialog", { name: "Crewmate on T-2" });
    await expect(sheet).toContainText("Crewmate on T-2 with opus. At work");
    await expect(sheet.getByText("I read the plan of T-2.")).toBeVisible();
    const line = `Something new ${"and long ".repeat(400)}`;
    appendFileSync(join(run, short, "T-2.log"), entry("text", { text: `${line}first.` }));
    await expect(sheet.getByText(/first\.$/)).toBeAttached({ timeout: 3000 });
    const session = sheet.getByRole("region", { name: "Session" });
    const fromEnd = () => session.evaluate((el) => el.scrollHeight - el.scrollTop - el.clientHeight);
    expect(await fromEnd()).toBeLessThan(2);
    await session.evaluate((el) => (el.scrollTop = 0));
    appendFileSync(join(run, short, "T-2.log"), entry("text", { text: `${line}second.` }));
    await expect(sheet.getByText(/second\.$/)).toBeAttached({ timeout: 3000 });
    expect(await session.evaluate((el) => el.scrollTop)).toBe(0);
    await sheet.getByText(/^Runs go test/).click();
    await expect(sheet.locator("pre")).toContainText("LongLong");
    expect(await wide(page).then((all) => all.filter((x) => !/overflow-auto/.test(x)))).toEqual([]);
    await page.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
    await expect(node).toBeFocused();

    // Plan bfc-nkp3 AC-11: words with the keyboard alone. The runner that would
    // pass them on is played here.
    await node.press("Enter");
    const box = sheet.getByRole("textbox", { name: "Message to this crewmate" });
    await box.focus();
    await page.keyboard.type('Use "tabs"');
    await page.keyboard.press("Shift+Enter");
    await page.keyboard.type("and $HOME.");
    await page.keyboard.press("Enter");
    await expect(sheet.getByText("You, not read yet")).toBeVisible({ timeout: 1000 });
    await expect(box).toHaveValue("");
    const folder = join(run, short, "T-2.words");
    await expect.poll(() => (existsSync(folder) ? readdirSync(folder).filter((f) => f.endsWith(".json")) : [])).toHaveLength(1);
    const file = join(folder, readdirSync(folder)[0]);
    const words = JSON.parse(readFileSync(file, "utf8")) as { id: string; from: string; text: string };
    expect([words.from, words.text]).toEqual(["developer", 'Use "tabs"\nand $HOME.']);
    appendFileSync(join(run, short, "T-2.log"), entry("words", words));
    rmSync(file);
    await expect(sheet.getByText("You, not read yet")).toBeHidden();
    await expect(sheet.getByText('Use "tabs"')).toHaveCount(1);
    expect(await wide(page).then((all) => all.filter((x) => !/overflow-auto/.test(x)))).toEqual([]);
    await page.keyboard.press("Escape");

    // AC-12: a stopped one waits for the developer, and keeps the panel.
    const claim = JSON.parse(await runBfc(bfc, ana, ["claim", short, "T-4", "--json"])) as { event: string };
    writeFileSync(join(run, short, "T-4.json"), JSON.stringify({ model: "opus", worktree: "", claimed: new Date().toISOString() }));
    writeFileSync(join(run, short, "T-4.log"), entry("text", { text: "I read the plan of T-4." }));
    writeFileSync(join(run, short, "T-4.stopped.json"), JSON.stringify({ by: "firstmate", at: new Date().toISOString(), claim: claim.event }));
    const stopped = panel.getByRole("button", { name: /^T-4: Build/ });
    await expect(stopped).toContainText("Stopped by the First mate");
    await expect(panel.getByRole("button", { name: /^4 crewmates at work, 1 stopped/ })).toBeVisible();
    await stopped.press("Enter");
    await expect(page.getByRole("dialog", { name: "Crewmate on T-4" })).toContainText("Its work is kept");
    await page.keyboard.press("Escape");

    // Plan bfc-8dfc AC-15: two plans wait at the limit of the subscription. It
    // is one card and one line with the crewmates; the switch and Resume work
    // with the keyboard. The runner is played here, so nothing starts.
    const mark = join(run, "limit.json");
    const now = new Date().toISOString();
    const reset = new Date(Date.now() + 90 * 60_000);
    writeFileSync(mark, JSON.stringify({ since: now, last: now, reset: reset.toISOString(), waiting: [`${short}/T-5`, `${other}/T-1`].map((id) => ({ id, at: now })) }));
    const limit = panel.getByRole("group", { name: "Limit of the Claude subscription" });
    const card = page.getByRole("region", { name: "For you to decide" }).getByRole("group", { name: "Limit of the Claude subscription" });
    // The window names the day too when the reset is tomorrow, as late in the evening.
    const time = await page.evaluate((at) => {
      const date = new Date(at);
      const clock = date.toLocaleTimeString(undefined, { timeStyle: "short" });
      return date.toDateString() === new Date().toDateString() ? clock : `${date.toLocaleDateString(undefined, { dateStyle: "medium" })}, ${clock}`;
    }, reset.toISOString());
    await expect(limit).toContainText(`resets at ${time}`);
    await expect(limit).toContainText("2 wait until you resume.");
    await expect(card).toHaveCount(1);
    await expect(panel.getByRole("button", { name: /^2 crewmates at work, 2 queued, 1 stopped/ })).toBeVisible();
    await expect(panel.getByRole("button", { name: /^T-5: Build/ })).toContainText("Queued at the limit");
    expect(await over(page)).toEqual([]);
    expect(await wide(page).then((all) => all.filter((x) => !/overflow-auto/.test(x)))).toEqual([]);
    if (process.env.BFC_SHOTS) await page.screenshot({ path: join(process.env.BFC_SHOTS, "queued.png") });
    const auto = limit.getByRole("switch", { name: "Auto resume" });
    await auto.focus();
    await page.keyboard.press("Space");
    await expect(card).toHaveCount(0);
    await expect(auto).toBeChecked();
    await expect(auto).toBeFocused();
    await expect(limit).toContainText(`Tries again at ${time}`);
    expect((await runBfc(bfc, ana, ["config", "--json"])).includes("auto_resume")).toBe(true);
    await page.keyboard.press("Space");
    await expect(card).toHaveCount(1);
    await page.keyboard.press("Tab");
    await expect(limit.getByRole("button", { name: "Resume" })).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(limit).toBeHidden();
    await expect(card).toHaveCount(0);
    expect(existsSync(mark)).toBe(false);
    await expect(panel.getByRole("button", { name: /^4 crewmates at work, 1 stopped/ })).toBeVisible();

    // Plan bfc-1716 AC-14: a question has a line of its own under the plans, and
    // its sheet the answer above the session. At its cost limit it names the
    // amount; bfc closes it for good. All with the keyboard.
    const questions = join(run, "crew");
    const ask = (id: string, goal: string, files: Record<string, object>) => {
      mkdirSync(join(questions, `${id}.reports`), { recursive: true });
      for (const [name, data] of Object.entries(files)) writeFileSync(join(questions, `${id}${name}`), JSON.stringify(data));
      writeFileSync(join(questions, `${id}.log`), entry("text", { text: `I look into ${id}.` }));
      writeFileSync(join(questions, `${id}.json`), JSON.stringify({ model: "opus", worktree: "", claimed: new Date().toISOString(), question: { goal, words: "Look at why CI fails, please." } }));
    };
    const answer = { id: "01MAPP579FT28BN2MPQHZ8N49R", kind: "answer", sure: "high", claim: "crew-ab12", at: new Date().toISOString(), text: `The cache key has no Go version.\n\n## Evidence\n\n- \`.github/workflows/${"long".repeat(30)}.yml:12\`\n\n## Not checked\n\nThe Mac runner.` };
    ask("crew-ab12", `Find out why the check fails on main ${"with a long sentence ".repeat(6)}.`, { [`.reports/${answer.id}.json`]: answer, ".answered.json": answer, ".cost.json": { spent: 0.41 } });
    ask("crew-cd34", "Can we drop the old client?", { ".stopped.json": { by: "limit", at: new Date().toISOString(), claim: "crew-cd34", cost: "$5.02 of $5.00" }, ".cost.json": { spent: 5.02 } });
    await runBfc(bfc, ana, ["config", "set", "crewmate.max_cost", "5"]);
    const list = panel.getByRole("list", { name: "Questions" });
    await expect(list.getByRole("listitem")).toHaveCount(2);
    await expect(list).toContainText("At its cost limit, $5.02 of $5.00");
    await expect(panel.getByRole("button", { name: /^4 crewmates at work, 2 stopped, 1 answered/ })).toBeVisible();
    expect(await over(page)).toEqual([]);
    const limited = list.getByRole("button", { name: /^Can we drop/ });
    await limited.press("Enter");
    const more = page.getByRole("dialog", { name: "Crewmate crew-cd34" });
    await expect(more.getByRole("button", { name: "Allow $5.00 more" })).toBeVisible();
    await expect(more.getByRole("textbox")).toHaveCount(0);
    await page.keyboard.press("Escape");
    const found = list.getByRole("button", { name: /^Find out why/ });
    await found.press("Enter");
    const asked = page.getByRole("dialog", { name: "Crewmate crew-ab12" });
    await expect(asked.getByRole("region", { name: "Newest report" })).toContainText("The cache key has no Go version.");
    await expect(asked).toContainText("Answer, how sure: high");
    await expect(asked).toContainText("Look at why CI fails, please.");
    await expect(asked).toContainText("Cost $0.41 of $5.00");
    await expect(asked.getByText("I look into crew-ab12.")).toBeVisible();
    expect(await wide(page).then((all) => all.filter((x) => !/overflow-auto/.test(x)))).toEqual([]);
    if (process.env.BFC_SHOTS) await page.screenshot({ path: join(process.env.BFC_SHOTS, "question.png") });
    await asked.getByRole("button", { name: "Close crewmate" }).press("Enter");
    await expect(asked).toBeHidden();
    await expect(list.getByRole("listitem")).toHaveCount(1);
    expect(existsSync(join(questions, "crew-ab12.reports", `${answer.id}.json`))).toBe(true);
    if (process.env.BFC_SHOTS) await limited.press("Enter").then(() => page.screenshot({ path: join(process.env.BFC_SHOTS!, "limit.png") }));
    await page.keyboard.press("Escape");

    // AC-9: a completed Task has its session too.
    await panel.getByRole("button", { name: /^T-1: Build/ }).click();
    const ended = page.getByRole("dialog", { name: "Crewmate on T-1" });
    await expect(ended).toContainText("Done. Its session ended");
    await expect(ended).toContainText("Built the part 1.");
    await expect(ended).toContainText("its work is merged");
    await expect(ended.getByRole("textbox")).toHaveCount(0);
    await page.keyboard.press("Escape");
  } finally {
    clearInterval(beat);
  }
});

const alive = (pid: number) => {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
};

// AC-5: closing the window ends the turn of the First mate and drops the
// message that waits; the runner that the First mate started goes on.
test("closing the window ends the turn and leaves the runner alive", async () => {
  test.setTimeout(180_000);
  const [home, parent] = [tempDir(), tempDir()];
  const { ana, short } = await newProject(bfc, parent);
  // A Claude Code of its own name, so that the test can end what is left of it.
  const name = `fakeclaude-${process.pid}`;
  const claude = await goBuild(parent, name, "./internal/agent/claude/testdata/fakeclaude");
  const config = join(ana, ".beforecode", "config.yaml");
  const kept = readFileSync(config, "utf8").replace(/^claude:\r?\n(?:[ \t].*\r?\n)*/m, "").replace(/required_approvals: \d+/, "required_approvals: 0");
  writeFileSync(config, `${kept}claude:\n  command: '${claude.replaceAll("\\", "/")}'\n`);
  await runBfc(bfc, ana, ["submit", short]);
  await runBfc(bfc, ana, ["approve", short]);
  mkdirSync(join(configDir(home), "BeforeCode"), { recursive: true });
  writeFileSync(join(configDir(home), "BeforeCode", "settings.json"), JSON.stringify({ repository: ana }));

  const pidOf = (lock: string) => (JSON.parse(readFileSync(lock, "utf8")) as { pid: number }).pid;
  const runner = join(ana, ".git", "beforecode", "run", "lock");
  const turn = join(ana, ".git", "beforecode", "firstmate", "lock");
  try {
    // Each session starts the runner, which is there already for its own, and hangs.
    const started = await start(home, bfc, { FAKECLAUDE_EXEC: `'${bfc.replaceAll("\\", "/")}' run ${short} --background`, FAKECLAUDE_HANG: "1" });
    app = started.app;
    const { page } = started;
    const box = page.getByRole("textbox", { name: "Message to the First mate" });
    await box.fill("Start it");
    await box.press("Enter");
    await expect(page.getByText("First mate is working…")).toBeVisible();
    await expect.poll(() => existsSync(runner), { timeout: 60_000 }).toBe(true);
    await box.fill("This one waits");
    await box.press("Enter");
    await expect(page.getByText("This one waits")).toBeVisible();
    const [runnerPid, turnPid] = [pidOf(runner), pidOf(turn)];
    expect([alive(runnerPid), alive(turnPid)]).toEqual([true, true]);

    await closeWindow();
    expect(alive(turnPid)).toBe(false);
    const beat = statSync(runner).mtimeMs;
    await expect.poll(() => statSync(runner).mtimeMs, { timeout: 15_000 }).toBeGreaterThan(beat);
    expect(alive(runnerPid)).toBe(true);
    expect(await runBfc(bfc, ana, ["firstmate", "log", "--json"])).not.toContain("This one waits");
  } finally {
    if (existsSync(runner)) process.kill(pidOf(runner), "SIGKILL");
    try {
      if (process.platform === "win32") execFileSync("taskkill", ["/F", "/IM", `${name}.exe`], { stdio: "ignore" });
      else execFileSync("pkill", ["-f", name]);
    } catch {
      // none is left
    }
  }
});

// Plan bfc-efwv AC-6, through Electron's own network: without a click nothing
// is downloaded; a download with a wrong checksum is not installed, and the app
// says so and stays usable. No installer runs here.
test("offers an update and refuses a download with a wrong checksum", async () => {
  const asked: string[] = [];
  const installer = Buffer.from("not an installer");
  const sum = Buffer.alloc(64).toString("base64");
  const file = process.platform === "win32" ? "BeforeCode-9.0.0.exe" : "BeforeCode.AppImage";
  const server = createServer((req, res) => {
    const path = new URL(req.url!, "http://localhost").pathname;
    asked.push(path);
    if (path.endsWith(".yml")) return void res.end(`version: 9.0.0\nfiles:\n  - url: ${file}\n    sha512: ${sum}\n    size: ${installer.length}\npath: ${file}\nsha512: ${sum}\n`);
    if (path === `/${file}`) return void res.end(installer);
    res.writeHead(404).end();
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  try {
    const dir = tempDir();
    const config = join(dir, "update.yml");
    writeFileSync(config, `provider: generic\nurl: http://127.0.0.1:${(server.address() as AddressInfo).port}\nupdaterCacheDirName: bfc-e2e\n`);
    // Where electron-updater keeps a download, and the AppImage it would replace.
    const appImage = join(dir, "current.AppImage");
    writeFileSync(appImage, "the installed app");
    const started = await start(tempDir(), bfc, { BFC_TEST_UPDATE_CONFIG: config, LOCALAPPDATA: dir, XDG_CACHE_HOME: dir, APPIMAGE: appImage });
    app = started.app;
    const { page } = started;

    const button = page.getByRole("button", { name: "Update to 9.0.0 and restart" });
    await expect(button).toBeVisible();
    expect(asked).not.toContain(`/${file}`);
    await button.click();
    await expect(page.getByRole("alert")).toContainText("checksum mismatch");
    expect(asked).toContain(`/${file}`);
    await expect(page.getByRole("link", { name: "Release page" })).toBeVisible();
    await expect(button).toBeEnabled();
    await expect(page.getByRole("button", { name: "Open repository…" })).toBeEnabled();
    expect(await page.evaluate(() => Object.keys((window as unknown as { updates: object }).updates).sort())).toEqual(["InstallUpdate", "RestartToUpdate", "Update", "on"]);
    expect(readFileSync(appImage, "utf8")).toBe("the installed app");
  } finally {
    server.closeAllConnections();
    server.close();
  }
});
