import { execFile } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { promisify } from "node:util";

// Repositories with the real bfc of this repository, for the tests of vitest
// and of Playwright.
const run = promisify(execFile);
const repository = resolve(import.meta.dirname, "../..");
const exe = process.platform === "win32" ? ".exe" : "";

/** goBuild builds a package of this repository into dir and returns the binary. */
export async function goBuild(dir: string, name: string, pkg: string): Promise<string> {
  const out = join(dir, name + exe);
  await run("go", ["build", "-o", out, pkg], { cwd: repository });
  return out;
}

/**
 * plainEnvironment gives this process git without the developer's global or
 * system config; its own is kept in dir. Maintenance is off: it outlives the
 * git command that starts it, and changes a repository while a test removes
 * it (issue #338). The developers are people, not agents.
 */
export function plainEnvironment(dir: string): void {
  const config = join(dir, "gitconfig");
  writeFileSync(config, "[maintenance]\n\tauto = false\n");
  process.env.GIT_CONFIG_GLOBAL = config;
  process.env.GIT_CONFIG_NOSYSTEM = "1";
  delete process.env.CLAUDECODE;
}

export async function git(dir: string, ...args: string[]): Promise<string> {
  return (await run("git", ["-C", dir, ...args])).stdout.trim();
}

/** runBfc runs bfc in dir as in a terminal. */
export async function runBfc(bfc: string, dir: string, args: string[], stdin = ""): Promise<string> {
  const running = run(bfc, args, { cwd: dir });
  running.child.stdin!.end(stdin);
  return (await running).stdout.trim();
}

export const planMD = `## Context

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

/** clone clones the remote into parent/name for the developer name. */
export async function clone(remote: string, parent: string, name: string): Promise<string> {
  const dir = join(parent, name);
  await git(parent, "clone", "-q", remote, dir);
  await git(dir, "config", "user.name", name);
  await git(dir, "config", "user.email", `${name.toLowerCase()}@example.com`);
  return dir;
}

/**
 * newProject makes a bare remote in parent and Ana's clone of it, where she set
 * up BeforeCode and wrote one draft, Payments, with this plan.md. The draft is
 * not pushed yet.
 */
export async function newProject(bfc: string, parent: string, plan = planMD) {
  const remote = join(parent, "remote.git");
  mkdirSync(remote);
  await git(remote, "init", "-q", "--bare", "-b", "main");
  const ana = await clone(remote, parent, "Ana");
  await git(ana, "checkout", "-q", "-b", "main");
  await git(ana, "commit", "-q", "--allow-empty", "-m", "Start");
  await runBfc(bfc, ana, ["init"]);
  await git(ana, "add", ".beforecode");
  await git(ana, "commit", "-q", "-m", "Set up BeforeCode");
  await git(ana, "push", "-q", "origin", "main");
  const short = (await runBfc(bfc, ana, ["new", "--no-edit", "Payments"])).split(/\s+/)[0];
  await runBfc(bfc, ana, ["edit", short, "--stdin"], plan);
  return { remote, ana, short };
}
