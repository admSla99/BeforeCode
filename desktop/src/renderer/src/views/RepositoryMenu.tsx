import { useEffect, useRef, useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/action";
import { syncText } from "@/lib/sync";
import { cn } from "@/lib/utils";
import type { BfcStatus, SyncResult } from "@shared/types";
import { BfcVersion } from "./BfcVersion";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  /** The open repository and those opened last, by their folders. */
  repository: string;
  repositories: string[];
  status: BfcStatus | null;
  /** Whether nobody else has an active plan or a Claim. */
  alone: boolean;
  lastSync: SyncResult | null;
  now: Date;
  /** Opens one of the last repositories; it rejects when that one is gone. */
  onReopen: (dir: string) => Promise<void>;
  onChoose: () => Promise<void>;
  onSync: () => Promise<void>;
}

/** nameOf is the last folder of a path of any system. */
export const nameOf = (dir: string) => dir.split(/[\\/]/).filter(Boolean).at(-1) ?? dir;

const row = "flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left hover:bg-accent disabled:opacity-50";

/**
 * RepositoryMenu is the name of the open repository with what belongs to it:
 * the repositories opened last, another one, the version of bfc and the sync.
 * A failed sync shows as a word beside the name, its reason in the menu.
 */
export function RepositoryMenu({ repository, repositories, status, alone, lastSync, now, onReopen, onChoose, onSync }: Props) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const { busy, error, run } = useAction();
  const failed = lastSync !== null && !lastSync.ok;

  function close(focus: boolean) {
    setOpen(false);
    if (focus) button.current?.focus();
  }

  useEffect(() => {
    if (!open) return;
    const outside = (e: Event) => e.target instanceof Node && !root.current?.contains(e.target) && setOpen(false);
    document.addEventListener("pointerdown", outside);
    document.addEventListener("focusin", outside);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("focusin", outside);
    };
  }, [open]);

  /** choice is a row that opens a repository; the menu stays when that fails. */
  const choice = (key: string, action: () => Promise<void>, children: ReactNode, current = false) => (
    <button
      key={key}
      type="button"
      className={row}
      disabled={busy}
      aria-current={current || undefined}
      onClick={() =>
        void run(async () => {
          await action();
          close(true);
        })
      }
    >
      {children}
    </button>
  );

  return (
    <div
      ref={root}
      className="relative"
      onKeyDown={(e) => {
        if (e.key !== "Escape" || !open) return;
        e.stopPropagation();
        close(true);
      }}
    >
      <button ref={button} type="button" className="flex w-full items-center gap-1.5 rounded-lg px-2 py-1.5 text-left hover:bg-accent" aria-expanded={open} onClick={() => setOpen(!open)}>
        <span className="truncate font-semibold">{nameOf(repository)}</span>{" "}
        <svg className="shrink-0 text-muted-foreground" width="9" height="9" viewBox="0 0 9 9" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M1.5 3l3 3 3-3" />
        </svg>
        {failed && <span className="ml-auto shrink-0 text-xs text-warning">Not synced</span>}
      </button>
      {open && (
        <div role="group" aria-label="Repository" className="absolute top-full left-0 z-10 mt-1 w-72 rounded-xl border bg-card p-1.5 shadow-float">
          {repositories.map((dir) =>
            choice(
              dir,
              () => onReopen(dir),
              <>
                <span className="min-w-0 flex-1">
                  <span className="block truncate">{nameOf(dir)}</span>
                  <span className="block truncate text-xs text-muted-foreground" title={dir}>
                    {dir}
                  </span>
                </span>
                {dir === repository && <span aria-hidden="true">✓</span>}
              </>,
              dir === repository,
            ),
          )}
          {choice("open", onChoose, "Open repository…")}
          {error && <ErrorMessage message={error} className="m-1 text-xs" />}
          <hr className="mx-2.5 my-1.5" />
          <div className="flex items-start gap-2 px-2.5 py-1 text-xs text-muted-foreground">
            <div className="min-w-0 flex-1 wrap-anywhere">
              <p role="status" className={cn("first-letter:uppercase", failed && "text-warning")}>
                {syncText(lastSync, now) || "syncing…"}
              </p>
              <BfcVersion status={status} />
              {alone && <p>Working alone</p>}
            </div>
            <Button size="sm" disabled={busy} onClick={() => void run(onSync)}>
              Sync now
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
