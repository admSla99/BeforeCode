import { memo, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { errorText } from "@/lib/action";
import { crewmateWords, titleOf } from "@/lib/crew";
import { entryWords, sessionEntries } from "@/lib/steps";
import type { Crewmate, CrewEntry, CrewLog } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  crewmate: Crewmate;
  now: Date;
  /** Reads the session from the offset after on; -1 begins at its tail. */
  read: (id: string, after: number) => Promise<CrewLog>;
  onClose: () => void;
}

/** How often the open session is read, in ms. */
const interval = 2000;

/**
 * useSession reads a session until the sheet goes: at once, then every 2
 * seconds what was written since. entries is null until the first answer. A
 * failure stays until a read works.
 */
function useSession(id: string, read: Props["read"]) {
  const [entries, setEntries] = useState<CrewEntry[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let open = true;
    let next = -1;
    let timer: ReturnType<typeof setTimeout>;
    async function look() {
      try {
        const part = await read(id, next);
        if (!open) return;
        // bfc begins anew when the log is shorter than the offset.
        const anew = next < 0 || part.next < next;
        if (anew || part.entries.length) setEntries((known) => (anew ? part.entries : [...(known ?? []), ...part.entries]));
        next = part.next;
        setError("");
      } catch (e) {
        if (!open) return;
        setError(/no session log/.test(errorText(e)) ? "The log of this session is gone." : errorText(e));
      }
      timer = setTimeout(() => void look(), interval);
    }
    void look();
    return () => {
      open = false;
      clearTimeout(timer);
    };
  }, [id, read]);
  return { entries, error };
}

/** Entry is a text as text, or a tool call in one line with its whole input in a fold. */
const Entry = memo(function Entry({ entry }: { entry: CrewEntry }) {
  if (entry.kind === "error") return <ErrorMessage message={entry.text} />;
  if (entry.kind !== "tool_use") return <p className={entry.kind === "bfc" ? "text-xs text-muted-foreground" : "whitespace-pre-wrap"}>{entry.text.trim()}</p>;
  return (
    <details className="text-muted-foreground">
      <summary className="truncate rounded-sm">{entryWords(entry)}</summary>
      <dl className="mt-1.5 rounded-lg bg-muted px-3 py-2 text-xs">
        {Object.entries(entry.input).map(([name, value]) => (
          <div key={name} className="mb-1.5 last:mb-0">
            <dt>{name}</dt>
            <dd>
              <pre className="mono whitespace-pre-wrap text-foreground">{typeof value === "string" ? value : JSON.stringify(value, null, 2)}</pre>
            </dd>
          </div>
        ))}
      </dl>
    </details>
  );
});

/**
 * CrewSheet is the session of a crewmate at the right of the window (#322). It
 * follows the session and stays at its end, unless the developer scrolled up.
 * Escape closes it.
 */
export function CrewSheet({ crewmate, now, read, onClose }: Props) {
  const { entries, error } = useSession(crewmate.id, read);
  const shown = useMemo(() => sessionEntries(entries ?? []), [entries]);
  const close = useRef<HTMLButtonElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const atEnd = useRef(true);

  useEffect(() => close.current?.focus(), []);
  useEffect(() => {
    const escape = (e: KeyboardEvent) => e.key === "Escape" && !e.defaultPrevented && onClose();
    document.addEventListener("keydown", escape);
    return () => document.removeEventListener("keydown", escape);
  }, [onClose]);
  useLayoutEffect(() => {
    if (atEnd.current) box.current!.scrollTop = box.current!.scrollHeight;
  }, [shown]);

  function scrolled() {
    const el = box.current!;
    atEnd.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
  }

  return (
    <aside role="dialog" aria-label={`Crewmate on ${crewmate.task}`} className="crew-sheet fixed inset-y-0 right-0 z-20 flex w-96 flex-col border-l bg-card shadow-float">
      <header className="flex items-start gap-3 px-5 pt-4 pb-3">
        <div className="min-w-0 flex-1 wrap-anywhere">
          <h2 className="text-base font-semibold">{titleOf(crewmate.text)}</h2>
          <p className="text-xs text-muted-foreground">{crewmateWords(crewmate, now)}</p>
          {crewmate.last_report && <p className="mt-1.5 line-clamp-3 text-xs">Last report: {crewmate.last_report}</p>}
        </div>
        <Button ref={close} size="icon" aria-label="Close" title="Close" onClick={onClose}>
          <svg width="10" height="10" viewBox="0 0 10 10" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" aria-hidden="true">
            <path d="M1.5 1.5l7 7M8.5 1.5l-7 7" />
          </svg>
        </Button>
      </header>
      <div ref={box} role="region" aria-label="Session" tabIndex={0} onScroll={scrolled} className="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto px-5 pt-1 pb-5 -outline-offset-2 wrap-anywhere">
        {shown.map((entry, i) => (
          <Entry key={i} entry={entry} />
        ))}
        {entries && !shown.length && <p className="text-muted-foreground">Nothing said yet.</p>}
      </div>
      {error && <ErrorMessage message={error} className="mx-5 mb-4" />}
    </aside>
  );
}
