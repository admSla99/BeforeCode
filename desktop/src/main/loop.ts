import { setTimeout as sleep } from "node:timers/promises";

/** Lock runs one task at a time, in the order they came. */
export class Lock {
  private last: Promise<unknown> = Promise.resolve();

  run<T>(task: () => Promise<T>): Promise<T> {
    const next = this.last.then(task);
    this.last = next.catch(() => {});
    return next;
  }
}

/**
 * every runs tick each interval ms until signal is aborted. A tick that takes
 * longer than the interval delays the next one; ticks never overlap or pile up.
 */
export async function every(interval: number, signal: AbortSignal, tick: () => Promise<void>): Promise<void> {
  let next = Date.now() + interval;
  while (!signal.aborted) {
    try {
      await sleep(Math.max(0, next - Date.now()), undefined, { signal });
    } catch {
      return; // aborted
    }
    await tick();
    next = Math.max(next + interval, Date.now());
  }
}
