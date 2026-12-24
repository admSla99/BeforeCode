import * as decode from "@shared/decode";
import type { Bfc } from "./bfc";
import type { Emit } from "./emit";

/** What a bfc without crew says: it reads the flags before the command. */
const olderBfc = /^unknown (flag: --json|command "crew)/;

/**
 * CrewReader looks at the crewmates of the open repository and sends the crew
 * event when they changed (#322). It is apart from WorkReader, because the
 * last activity of a crewmate changes all the time.
 */
export class CrewReader {
  /** The repository that the rest belongs to. */
  private dir = "";
  /** The last answer of bfc crew status. */
  private last = "";
  /** Set when bfc is older than bfc crew: there is nothing to ask again. */
  private unknown = false;
  private running = false;

  /** watched says whether the window has the focus and shows dir. */
  constructor(
    private readonly bfc: Bfc,
    private readonly emit: Emit,
    private readonly watched: (dir: string) => boolean,
  ) {}

  /** open is called when dir opens: the window knows nothing of it yet. */
  open(dir: string): void {
    Object.assign(this, { dir, last: "", unknown: false });
  }

  /**
   * check reads this clone alone. A failure is not reported: the window keeps
   * what it shows, and the next check tries again.
   */
  async check(dir: string): Promise<void> {
    if (this.running || this.unknown || !this.watched(dir)) return;
    this.running = true;
    try {
      const out = await this.bfc.run(dir, ["crew", "status", "--json"]);
      if (dir !== this.dir || out === this.last) return;
      const { crewmates } = decode.crew(JSON.parse(out));
      this.last = out;
      this.emit("crew", { repository: dir, crewmates });
    } catch (e) {
      if (dir === this.dir && olderBfc.test((e as Error).message)) this.unknown = true;
    } finally {
      this.running = false;
    }
  }
}
