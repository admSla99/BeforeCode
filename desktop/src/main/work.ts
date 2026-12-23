import * as decode from "@shared/decode";
import type { Work } from "@shared/types";
import type { Bfc } from "./bfc";
import type { Emit } from "./emit";
import { Lock } from "./loop";

/**
 * WorkReader reads the work of the open repository: when the window asks, and
 * when the loop beside the sync loop sees that it changed.
 */
export class WorkReader {
  private readonly lock = new Lock();
  private seq = 0;
  // The repository that local, merging and readAt belong to. local is the last
  // answer of bfc work --json --local, null when the next one must count as a
  // change; merging says that a plan waited for its merge in the last full
  // answer, and readAt when that was asked for.
  private dir = "";
  private local: string | null = null;
  private merging = false;
  private readAt = 0;

  /**
   * mergeInterval is how often, in ms, the loop asks GitHub while a plan waits
   * for its merge, which changes nothing in the clone. watched says whether
   * the window has the focus and shows dir.
   */
  constructor(
    private readonly bfc: Bfc,
    private readonly emit: Emit,
    private readonly mergeInterval: number,
    private readonly watched: (dir: string) => boolean,
    private readonly now: () => number = Date.now,
  ) {}

  /** read runs bfc work --json, which may ask GitHub for pull requests. */
  read(dir: string): Promise<Work> {
    return this.lock.run(async () => {
      this.turnTo(dir);
      // The clone is read first, so that a change after this answer differs
      // from what the loop compares with. A failure shows in the full read.
      this.local = await this.readLocal(dir).catch(() => null);
      return this.readFull(dir);
    });
  }

  /**
   * check asks the clone alone, which starts no gh, and only when the answer
   * differs from the last one, or a merge may have happened on GitHub, asks
   * for everything and reports it. A failure is not reported: the window keeps
   * what it shows, and the next check tries again.
   */
  check(dir: string): Promise<void> {
    return this.lock.run(async () => {
      if (!this.watched(dir)) return;
      this.turnTo(dir);
      try {
        const local = await this.readLocal(dir);
        const mergeDue = this.merging && this.now() - this.readAt >= this.mergeInterval;
        if (local === this.local && !mergeDue) return;
        this.local = local;
        this.emit("work", await this.readFull(dir));
      } catch {
        // tried again
      }
    });
  }

  /** turnTo forgets what is known of another repository. */
  private turnTo(dir: string): void {
    if (this.dir === dir) return;
    Object.assign(this, { dir, local: null, merging: false, readAt: 0 });
  }

  private readLocal(dir: string): Promise<string> {
    return this.bfc.run(dir, ["work", "--json", "--local"]);
  }

  /** readFull runs bfc work --json and numbers the answer. */
  private async readFull(dir: string): Promise<Work> {
    const seq = ++this.seq;
    this.readAt = this.now();
    try {
      const work = await this.bfc.json(dir, ["work", "--json"], decode.work);
      this.merging = work.plans.some((plan) => plan.phase?.name === "merge");
      return { ...work, repository: dir, seq };
    } catch (e) {
      this.local = null; // the loop asks again
      throw e;
    }
  }
}
