import { useState } from "react";

/** errorText is the text of an error, which is bfc's own. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));

/**
 * useAction runs an action of a form or a button: busy while it runs, and
 * error with the text of its failure until the next one starts.
 */
export function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function run(action: () => Promise<void>): Promise<void> {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  return { busy, error, run };
}
