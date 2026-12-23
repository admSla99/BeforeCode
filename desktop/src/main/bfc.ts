// Runs the bfc command line for the Desktop app. The app reaches plans only
// through bfc with --json (ADR 0008, 0027): every call to bfc goes through
// this module.
import { spawn, type ChildProcessByStdio, type SpawnOptionsWithStdioTuple, type StdioNull, type StdioPipe } from "node:child_process";
import { existsSync } from "node:fs";
import type { Readable } from "node:stream";
import { setImmediate } from "node:timers/promises";

/** How long one call may take, in ms. */
const defaultTimeout = 30_000;

/** How long a stopped stream lets bfc end after the interrupt, in ms. */
const interruptGrace = 10_000;

/** NotFoundError says that there is no bfc to run. */
export class NotFoundError extends Error {
  constructor(places: string[] = []) {
    super("bfc was not found next to the app or on PATH" + (places.length ? `: looked in ${places.join(", ")}` : ""));
  }
}

/** Stopped is the end of a stream whose signal was aborted. */
export class Stopped extends Error {
  constructor() {
    super("stopped");
  }
}

/**
 * BfcError is a run of bfc that failed. Its text is what bfc wrote to stderr,
 * without bfc's "Error: " before it.
 */
export class BfcError extends Error {
  constructor(
    args: readonly string[],
    readonly exitCode: number,
    stderr: string,
  ) {
    super(stderr.trim().replace(/^Error:/, "").trim() || `bfc ${args.join(" ")} exited with code ${exitCode}`);
  }
}

export interface BfcOptions {
  /** The bfc executable; without one every call fails with notFound. */
  path?: string;
  /** Arguments before those of the call; the tests run a script with them. */
  prefix?: readonly string[];
  notFound?: NotFoundError;
  timeout?: number;
  grace?: number;
}

/**
 * spawnOptions are those of every call: in dir, without a shell, without
 * stdin, and on Windows without a console window. The app has no console, so
 * Windows would open one for each bfc.exe.
 */
export function spawnOptions(dir: string): SpawnOptionsWithStdioTuple<StdioNull, StdioPipe, StdioPipe> {
  return { cwd: dir || undefined, windowsHide: true, shell: false, stdio: ["ignore", "pipe", "pipe"] };
}

type Child = ChildProcessByStdio<null, Readable, Readable>;

/**
 * onceExited calls then when child has exited, at once when it has already.
 * What bfc started may hold its pipes open, so "close" may come much later;
 * for a call that is stopped, the exit is the end.
 */
function onceExited(child: Child, then: () => void): void {
  if (child.exitCode !== null || child.signalCode !== null) then();
  else child.once("exit", then);
}

/** Bfc runs one bfc executable. */
export class Bfc {
  private readonly running = new Set<Promise<unknown>>();

  constructor(private readonly options: BfcOptions) {}

  /**
   * run runs bfc with args in dir and returns its stdout. It fails with a
   * BfcError when bfc does, and stops a run past the timeout.
   */
  run(dir: string, args: readonly string[]): Promise<string> {
    const timeout = this.options.timeout ?? defaultTimeout;
    return this.track(
      this.start(dir, args, (child, settle) => {
        let stderr = "";
        child.stderr.setEncoding("utf8").on("data", (data: string) => (stderr += data));
        const timer = setTimeout(() => {
          onceExited(child, () => settle.fail(new Error(`bfc ${args.join(" ")} took longer than ${timeout / 1000}s`)));
          child.kill("SIGKILL");
        }, timeout);
        return { stderr: () => stderr, end: () => clearTimeout(timer) };
      }),
    );
  }

  /**
   * stream runs bfc with args in dir without a time limit, until it ends or
   * signal is aborted, and passes each line bfc writes to stderr to line as
   * it comes, up to bfc's error ("Error: …" and the lines after it). It
   * returns stdout; the text of a failure is that error, else all of stderr.
   */
  stream(dir: string, args: readonly string[], line: (text: string) => void, signal: AbortSignal): Promise<string> {
    return this.track(
      this.start(dir, args, (child, settle) => {
        const all: string[] = [];
        let errorAt = -1; // bfc's error comes last; its lines are not passed on
        let rest = "";
        const take = (text: string) => {
          all.push(text);
          if (errorAt < 0 && text.startsWith("Error:")) errorAt = all.length - 1;
          if (errorAt < 0 && !signal.aborted) line(text);
        };
        child.stderr.setEncoding("utf8").on("data", (data: string) => {
          const lines = (rest + data).split(/\r?\n/);
          rest = lines.pop()!;
          lines.forEach(take);
        });

        // An interrupt first: a turn then stops the Claude Code it started,
        // which a kill would leave running. Windows has no interrupt to send;
        // there this kills bfc at once.
        let timer: NodeJS.Timeout | undefined;
        const stop = () => {
          onceExited(child, () => settle.fail(new Stopped()));
          child.kill("SIGINT");
          if (child.exitCode === null) timer = setTimeout(() => child.kill("SIGKILL"), this.options.grace ?? interruptGrace);
        };
        signal.addEventListener("abort", stop, { once: true });
        return {
          stderr: () => {
            if (rest) take(rest);
            return (errorAt < 0 ? all : all.slice(errorAt)).join("\n");
          },
          end: () => {
            clearTimeout(timer);
            signal.removeEventListener("abort", stop);
          },
        };
      }, signal),
    );
  }

  /** json runs bfc like run and decodes its stdout. */
  async json<T>(dir: string, args: readonly string[], decode: (value: unknown) => T): Promise<T> {
    const out = await this.run(dir, args);
    let value: unknown;
    try {
      value = JSON.parse(out);
    } catch (e) {
      throw new Error(`bfc ${args.join(" ")} printed no valid JSON: ${(e as Error).message}`);
    }
    try {
      return decode(value);
    } catch (e) {
      throw new Error(`bfc ${args.join(" ")} printed JSON of another form: ${(e as Error).message}`);
    }
  }

  /**
   * idle waits until no bfc runs. On Windows Node.js ends the processes it
   * started when it ends itself, so the app waits here before it closes: a
   * write or a sync is not cut off. What follows a call at once, such as the
   * sync after a write, counts too.
   */
  async idle(): Promise<void> {
    await setImmediate();
    while (this.running.size) {
      await Promise.allSettled(this.running);
      await setImmediate();
    }
  }

  private track<T>(call: Promise<T>): Promise<T> {
    this.running.add(call);
    const done = () => this.running.delete(call);
    call.then(done, done);
    return call;
  }

  /** start runs bfc and settles once: with stdout, a failure of bfc, or what watch decides. */
  private start(
    dir: string,
    args: readonly string[],
    watch: (child: Child, settle: { fail: (error: Error) => void }) => { stderr: () => string; end: () => void },
    signal?: AbortSignal,
  ): Promise<string> {
    const { path, prefix = [], notFound } = this.options;
    if (!path) return Promise.reject(notFound ?? new NotFoundError());
    if (signal?.aborted) return Promise.reject(new Stopped());
    return new Promise((resolve, reject) => {
      const child = spawn(path, [...prefix, ...args], spawnOptions(dir));
      let stdout = "";
      child.stdout.setEncoding("utf8").on("data", (data: string) => (stdout += data));
      const fail = (error: Error) => {
        watched.end();
        child.stdout.destroy();
        child.stderr.destroy();
        reject(error);
      };
      const watched = watch(child, { fail });
      child.once("error", (error) => {
        // Node.js reports a missing working directory as a missing program.
        fail(dir && !existsSync(dir) ? new Error(`${dir} is not there any more`) : error);
      });
      child.once("close", (code) => {
        watched.end();
        if (code === 0) resolve(stdout);
        else reject(new BfcError(args, code ?? -1, watched.stderr()));
      });
    });
  }
}
