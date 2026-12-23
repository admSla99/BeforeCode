import { existsSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it, vi } from "vitest";
import { fakeBfc, tempDir, write } from "../../test/fake";
import { Bfc, type BfcOptions, BfcError, NotFoundError, spawnOptions, Stopped } from "./bfc";

// The cases of desktop/internal/bfccli/bfccli_test.go and console_windows_test.go.
describe("run", () => {
  it("runs bfc in the directory with its arguments", async () => {
    const dir = tempDir();
    const out = await fakeBfc().run(dir, ["args", "list", "--json"]);
    expect(out.trim().split("\n")).toEqual([dir, "list", "--json"]);
  });

  it("passes an argument unchanged", async () => {
    const text = 'Say "hi" & %PATH% $(x)\n\n> two\\ lines ž';
    const out = await fakeBfc().run(tempDir(), ["args", text]);
    expect(out.split("\n").slice(1).join("\n")).toBe(text + "\n");
  });

  it("opens no console window on Windows", () => {
    expect(spawnOptions("C:/repo")).toMatchObject({ cwd: "C:/repo", windowsHide: true, shell: false });
    expect(spawnOptions("").cwd).toBeUndefined();
  });

  it("carries bfc's text when bfc fails, without its prefix", async () => {
    const dir = tempDir();
    write(dir, { "list_--json.err": "Error: not a git repository; run bfc in a clone\n" });
    const error = await fakeBfc().run(dir, ["list", "--json"]).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(BfcError);
    expect(error).toMatchObject({ exitCode: 1, message: "not a git repository; run bfc in a clone" });
  });

  it("names the command when bfc fails without a word", async () => {
    const dir = tempDir();
    write(dir, { "list_--json.err": "" });
    await expect(fakeBfc().run(dir, ["list", "--json"])).rejects.toThrow("bfc list --json exited with code 1");
  });

  it("fails without a bfc", async () => {
    await expect(new Bfc({}).run(".", ["version"])).rejects.toBeInstanceOf(NotFoundError);
    await expect(new Bfc({ path: join(tempDir(), "no-bfc") }).run(tempDir(), ["version"])).rejects.toThrow("no-bfc");
  });

  it("reports where it looked for bfc", async () => {
    const notFound = new NotFoundError(["/Applications", "PATH"]);
    const bfc = new Bfc({ notFound });
    await expect(bfc.run(".", ["version"])).rejects.toBe(notFound);
    await expect(bfc.stream(".", ["version"], () => {}, new AbortController().signal)).rejects.toBe(notFound);
  });

  // Node.js reports a missing working directory as a missing program.
  it("names a folder that is gone", async () => {
    const gone = join(tempDir(), "gone");
    await expect(fakeBfc().run(gone, ["list"])).rejects.toThrow(`${gone} is not there any more`);
  });

  it("stops a call that takes too long", async () => {
    const start = Date.now();
    await expect(fakeBfc({ timeout: 300 }).run(tempDir(), ["sleep"])).rejects.toThrow("bfc sleep took longer than 0.3s");
    expect(Date.now() - start).toBeLessThan(5000);
  });

  it("says when no call runs any more", async () => {
    const dir = tempDir();
    const bfc = fakeBfc();
    let done = false;
    // A second call follows the first at once, as a sync follows a write.
    void bfc
      .run(dir, ["args"])
      .then(() => bfc.run(dir, ["args"]))
      .then(() => (done = true));
    await bfc.idle();
    expect(done).toBe(true);
  });
});

// bfc has ended, but a process it started still holds its pipes, so neither
// "exit" nor "close" comes any more.
describe("a bfc that ended before its pipes did", () => {
  // It runs elsewhere, so that it does not hold the directory of the test.
  const leaves = `import { spawn } from "node:child_process";
import { tmpdir } from "node:os";
spawn(process.execPath, ["-e", "setTimeout(() => {}, 4000)"], { cwd: tmpdir(), stdio: ["ignore", "inherit", "inherit"], detached: true, windowsHide: true }).unref();
console.error("gone");
`;
  const leaving = (options: BfcOptions = {}) => {
    const dir = tempDir();
    write(dir, { "leaves.mjs": leaves });
    return { dir, bfc: new Bfc({ path: process.execPath, prefix: ["leaves.mjs"], ...options }) };
  };

  it("ends at the time limit", async () => {
    const { dir, bfc } = leaving({ timeout: 1500 });
    const start = Date.now();
    await expect(bfc.run(dir, [])).rejects.toThrow("took longer than 1.5s");
    expect(Date.now() - start).toBeLessThan(3000);
  });

  it("ends when stopped", async () => {
    const { dir, bfc } = leaving();
    const stop = new AbortController();
    const start = Date.now();
    setTimeout(() => stop.abort(), 1500);
    await expect(bfc.stream(dir, [], () => {}, stop.signal)).rejects.toBeInstanceOf(Stopped);
    expect(Date.now() - start).toBeLessThan(3000);
  });
});

describe("json", () => {
  const titles = (value: unknown) => (value as { title: string }[]).map((p) => p.title);

  it("decodes what bfc prints", async () => {
    const dir = tempDir();
    write(dir, { "list_--json.json": '[{"short_id":"bfc-1abc","title":"Pay"}]' });
    expect(await fakeBfc().json(dir, ["list", "--json"], titles)).toEqual(["Pay"]);
  });

  it("says when bfc printed no JSON, or JSON of another form", async () => {
    const dir = tempDir();
    await expect(fakeBfc().json(dir, ["args"], titles)).rejects.toThrow("bfc args printed no valid JSON");
    write(dir, { "list.json": "{}" });
    await expect(fakeBfc().json(dir, ["list"], titles)).rejects.toThrow("bfc list printed JSON of another form");
  });
});

describe("stream", () => {
  const signal = () => new AbortController().signal;

  it("passes each line as it comes and returns stdout", async () => {
    const dir = tempDir();
    write(dir, { "answer.stream": "Reading ž.\r\nWriting.\n", "answer.json": '{"id":"01R"}' });
    const lines: string[] = [];
    expect(await fakeBfc().stream(dir, ["answer", "01Q"], (l) => lines.push(l), signal())).toBe('{"id":"01R"}');
    expect(lines).toEqual(["Reading ž.", "Writing."]);
  });

  it("passes the lines before the error and keeps the error with the lines after it", async () => {
    const dir = tempDir();
    write(dir, { "answer.stream": "Reading.\nError: the turn failed:\n  rate limited\n", "answer.err": "" });
    const lines: string[] = [];
    await expect(fakeBfc().stream(dir, ["answer", "01Q"], (l) => lines.push(l), signal())).rejects.toThrow("the turn failed:\n  rate limited");
    expect(lines).toEqual(["Reading."]);
  });

  it("carries all of stderr when bfc names no error", async () => {
    const dir = tempDir();
    write(dir, { "answer.err": "panic\nat x\n" });
    await expect(fakeBfc().stream(dir, ["answer"], () => {}, signal())).rejects.toThrow("panic\nat x");
  });

  it("interrupts bfc when stopped, and kills it where there is no interrupt", async () => {
    const dir = tempDir();
    write(dir, { "firstmate.hang": "" });
    const stop = new AbortController();
    const running = fakeBfc().stream(dir, ["firstmate", "-m", "x", "--json"], () => {}, stop.signal);
    const ended = expect(running).rejects.toBeInstanceOf(Stopped);
    await vi.waitFor(() => expect(existsSync(join(dir, "firstmate.trace"))).toBe(true), 10_000);
    stop.abort();
    await ended;
    expect(existsSync(join(dir, "firstmate.interrupted"))).toBe(process.platform !== "win32");
  });

  it.skipIf(process.platform === "win32")("kills a bfc that does not end after the interrupt", async () => {
    const dir = tempDir();
    write(dir, { "stubborn.mjs": "process.on('SIGINT', () => {}); console.error('up'); setInterval(() => {}, 1000);" });
    const stop = new AbortController();
    const start = Date.now();
    const bfc = new Bfc({ path: process.execPath, prefix: ["stubborn.mjs"], grace: 200 });
    await expect(bfc.stream(dir, [], () => stop.abort(), stop.signal)).rejects.toBeInstanceOf(Stopped);
    expect(Date.now() - start).toBeGreaterThanOrEqual(200);
  });

  it("starts nothing when stopped before", async () => {
    const dir = tempDir();
    await expect(fakeBfc().stream(dir, ["answer"], () => {}, AbortSignal.abort())).rejects.toBeInstanceOf(Stopped);
    expect(existsSync(join(dir, "calls.log"))).toBe(false);
  });
});
