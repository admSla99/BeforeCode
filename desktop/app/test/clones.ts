import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { mkdirSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import type { TestContext } from "vitest";
import type { Message } from "../src/shared/types";
import { Bfc } from "../src/main/bfc";
import { newService, tempDir } from "./fake";

// Two clones of one bare remote with the real bfc of this repository, as in
// desktop/internal/service/clones_test.go.
const run = promisify(execFile);
const repository = resolve(import.meta.dirname, "../../..");
const exe = process.platform === "win32" ? ".exe" : "";

/** goBuild builds a package of this repository and returns the binary. */
export async function goBuild(name: string, pkg: string): Promise<string> {
  const out = join(tempDir(), name + exe);
  await run("go", ["build", "-o", out, pkg], { cwd: repository });
  return out;
}

/** Git without a global or system config; the developers are people, not agents. */
export function plainEnvironment(): void {
  const config = join(tempDir(), "gitconfig");
  writeFileSync(config, "");
  process.env.GIT_CONFIG_GLOBAL = config;
  process.env.GIT_CONFIG_NOSYSTEM = "1";
  delete process.env.CLAUDECODE;
}

export async function git(dir: string, ...args: string[]): Promise<string> {
  return (await run("git", ["-C", dir, ...args])).stdout.trim();
}

const planMD = `## Context

Cards fail.

## Approach

Stripe.

## Affected areas

payments/

## Out of scope

Refunds.

## Tasks

- T-1: Add the client.

## Acceptance criteria

- AC-1: A card payment succeeds.
`;

/** Clone is one developer's clone and the service of their app. */
export class Clone {
  readonly service;
  readonly sent;

  constructor(
    readonly dir: string,
    private readonly path: string,
    test: TestContext,
    timing: { work?: number; sync?: number },
  ) {
    ({ service: this.service, sent: this.sent } = newService({ bfc: new Bfc({ path }), timing }, test.onTestFinished));
  }

  /** bfc runs bfc as in a terminal. */
  async bfc(args: string[], stdin = ""): Promise<string> {
    const running = run(this.path, args, { cwd: this.dir });
    running.child.stdin!.end(stdin);
    return (await running).stdout.trim();
  }

  async sync() {
    const result = await this.service.SyncNow(this.dir);
    if (!result.ok) throw new Error(`sync in ${this.dir}: ${result.error}`);
    return result;
  }

  async message(plan: string, body: string): Promise<Message> {
    const { messages } = await this.service.Plan(this.dir, plan);
    const found = messages.find((m) => m.body === body);
    if (!found) throw new Error(`no Message ${body} in ${JSON.stringify(messages)}`);
    return found;
  }

  async action(plan: string, name: string) {
    return (await this.service.Plan(this.dir, plan)).actions.find((a) => a.name === name)!;
  }
}

async function clone(bare: string, name: string): Promise<string> {
  const dir = join(tempDir(), name);
  await git(".", "clone", "-q", bare, dir);
  await git(dir, "config", "user.name", name);
  await git(dir, "config", "user.email", `${name.toLowerCase()}@example.com`);
  return dir;
}

/**
 * twoClones is Ana, who set up BeforeCode with one plan and pushed it, and
 * Ben, who joined, with the plan's Short ID.
 */
export async function twoClones(test: TestContext, bfc: string, timing: { work?: number; sync?: number } = {}) {
  const bare = join(tempDir(), "remote.git");
  mkdirSync(bare);
  await git(bare, "init", "-q", "--bare", "-b", "main");
  const ana = new Clone(await clone(bare, "Ana"), bfc, test, timing);
  await git(ana.dir, "checkout", "-q", "-b", "main");
  await git(ana.dir, "commit", "-q", "--allow-empty", "-m", "Start");
  await ana.bfc(["init"]);
  await git(ana.dir, "add", ".beforecode");
  await git(ana.dir, "commit", "-q", "-m", "Set up BeforeCode");
  await git(ana.dir, "push", "-q", "origin", "main");
  const short = (await ana.bfc(["new", "--no-edit", "Payments"])).split(/\s+/)[0];
  await ana.bfc(["edit", short, "--stdin"], planMD);
  await ana.sync();
  const ben = new Clone(await clone(bare, "Ben"), bfc, test, timing);
  await ben.bfc(["bootstrap"]);
  return { ana, ben, short, bare };
}
