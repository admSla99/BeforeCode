import type { FirstmateTurn } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

function when(at: string): string {
  const date = new Date(at);
  return isNaN(date.getTime()) ? at : date.toLocaleString();
}

/**
 * Conversation is the log of bfc firstmate log --json, oldest turn first: what
 * the developer said, the reply, and in a fold what the First mate did.
 */
export function Conversation({ turns }: { turns: FirstmateTurn[] }) {
  return (
    <section aria-label="Conversation with the First mate">
      {turns.length === 0 && <p className="text-muted-foreground">No conversation yet. Write to the First mate on the Inbox.</p>}
      {turns.map((turn, i) => {
        const did = turn.events.filter((e) => e.kind === "text" || e.kind === "tool_use");
        return (
          <article key={i} className="flex flex-col gap-1 border-b py-2.5 whitespace-pre-wrap">
            <p className="text-xs text-muted-foreground">{when(turn.at)}</p>
            <p className="rounded-md bg-primary/10 px-2.5 py-1.5">{turn.message}</p>
            {turn.reply && <p className="border-l-2 border-primary pl-2.5">{turn.reply}</p>}
            {turn.error && <ErrorMessage message={turn.error} />}
            {did.length > 0 && (
              <details className="text-muted-foreground">
                <summary>What it did</summary>
                <ul className="list-disc pl-10">
                  {did.map((e, j) => (
                    <li key={j}>{e.kind === "tool_use" ? `ran ${e.tool}` : e.text}</li>
                  ))}
                </ul>
              </details>
            )}
          </article>
        );
      })}
    </section>
  );
}
