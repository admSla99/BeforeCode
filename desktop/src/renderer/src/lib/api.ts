// The calls of the main process, over the bridge of the preload script. Views
// get data as props, so tests render them without it.
import { callNames, type Calls } from "@shared/api";

/** Service holds every call. An error has bfc's own text. */
export const Service = Object.fromEntries(
  callNames.map((name) => [
    name,
    async (...args: unknown[]) => {
      const call = window.bfc.calls[name] as (...args: unknown[]) => ReturnType<typeof window.bfc.calls.Plans>;
      const answer = await call(...args);
      if (!answer.ok) throw new Error(answer.error);
      return answer.value;
    },
  ]),
) as unknown as Calls;

/** on calls listener for each event of this name; the result ends that. */
export const on: typeof window.bfc.on = (name, listener) => window.bfc.on(name, listener);
