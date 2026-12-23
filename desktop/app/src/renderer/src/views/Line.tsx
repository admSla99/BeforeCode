import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

/**
 * Line is a row of the Inbox that opens the plan id; kind says what it is
 * about, and label stands in for the ID.
 */
export function Line({ id, kind, label = id, onOpen, className, children }: { id: string; kind?: string; label?: string; onOpen: (id: string) => void; className?: string; children: ReactNode }) {
  return (
    <button
      type="button"
      className={cn(
        "flex w-full flex-wrap items-baseline gap-2.5 rounded-sm bg-card px-2.5 py-2 text-left -outline-offset-2 outline-primary hover:bg-accent hover:outline-2 focus-visible:bg-accent focus-visible:outline-2",
        className,
      )}
      onClick={() => onOpen(id)}
    >
      {kind && <span className="min-w-16 text-primary">{kind}</span>}
      <span className="mono">{label}</span>
      {children}
    </button>
  );
}
