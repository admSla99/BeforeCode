import { memo, useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent as BoxKeyEvent, type RefObject } from "react";
import { Button } from "@/components/ui/button";
import { errorText, useAction } from "@/lib/action";
import { canSteer, crewmateWords, noWords, speaker, titleOf, unreadWords, wordsIn, type Sent } from "@/lib/crew";
import { cn } from "@/lib/utils";
import { entryWords, sessionEntries } from "@/lib/steps";
import type { Crewmate, CrewEntry, CrewLog, CrewWords, Steered } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  crewmate: Crewmate;
  now: Date;
  /** Reads the session from the offset after on; -1 begins at its tail. */
  read: (id: string, after: number) => Promise<CrewLog>;
  /** Says something to the crewmate; the words are in the session once it read them. */
  onSay: (id: string, text: string) => Promise<Steered>;
  /** Ends its turn and keeps its work. */
  onStop: (id: string) => Promise<void>;
  onClose: () => void;
}

/** How often the open session is read, in ms. */
const interval = 2000;

/**
 * useSession reads a session until the sheet goes: at once, then every 2
 * seconds what was written since. entries is null until the first answer, and
 * unread are the words that the crewmate has not read. A failure stays until a
 * read works.
 */
function useSession(id: string, read: Props["read"]) {
  const [entries, setEntries] = useState<CrewEntry[] | null>(null);
  const [unread, setUnread] = useState<CrewWords[]>([]);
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
        setUnread((known) => (known.length || part.unread?.length ? (part.unread ?? []) : known));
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
  return { entries, unread, error };
}

/** Words are what someone said to the crewmate, and whether it has read them. */
function Words({ from, text, read }: { from: string | undefined; text: string; read: boolean }) {
  return (
    <div className={cn("rounded-lg bg-muted px-3 py-1.5", !read && "text-muted-foreground")}>
      <p className="text-xs text-muted-foreground">
        {speaker(from)}
        {!read && ", not read yet"}
      </p>
      <p className="whitespace-pre-wrap">{text.trim()}</p>
    </div>
  );
}

/** Entry is a text as text, or a tool call in one line with its whole input in a fold. */
const Entry = memo(function Entry({ entry }: { entry: CrewEntry }) {
  if (entry.kind === "error") return <ErrorMessage message={entry.text} />;
  if (entry.kind === "words") return <Words from={entry.from} text={entry.text} read />;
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
 * WordsBox is the text box at the foot of the sheet (#324). Enter sends the
 * text exactly as it was typed, and Shift+Enter breaks the line. Words that
 * bfc did not take come back into it.
 */
function WordsBox({ box, stopped, onSend }: { box: RefObject<HTMLTextAreaElement | null>; stopped: boolean; onSend: (text: string) => Promise<void> }) {
  const [text, setText] = useState("");
  const { error, run } = useAction();

  function send() {
    if (!text.trim()) return;
    setText("");
    box.current?.focus();
    void run(async () => {
      try {
        await onSend(text);
      } catch (e) {
        setText((typed) => (typed ? `${text}\n${typed}` : text));
        throw e;
      }
    });
  }

  function keyDown(e: BoxKeyEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      send();
    }
  }

  return (
    <>
      {error && <ErrorMessage message={error} className="mb-2" />}
      <div className="flex items-end gap-2 rounded-2xl border bg-card py-1.5 pr-1.5 pl-4 focus-within:border-foreground">
        <textarea
          ref={box}
          className="field-sizing-content max-h-40 min-h-7 min-w-0 flex-1 resize-none py-1 outline-none placeholder:text-muted-foreground"
          rows={1}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={keyDown}
          placeholder={stopped ? "Say what it should do now" : "Say something to this crewmate"}
          aria-label="Message to this crewmate"
        />
        <Button variant="default" size="icon" aria-label="Send to this crewmate" title="Send" disabled={!text.trim()} onClick={send}>
          <svg width="13" height="13" viewBox="0 0 13 13" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M6.5 11.5v-10M2.5 5.5l4-4 4 4" />
          </svg>
        </Button>
      </div>
    </>
  );
}

/**
 * CrewSheet is the session of a crewmate at the right of the window (#322). It
 * follows the session and stays at its end, unless the developer scrolled up.
 * At its foot the developer says something to the crewmate, and Stop in its
 * head ends the turn (#324); a bfc that cannot do that gets neither. Escape
 * closes it.
 */
export function CrewSheet({ crewmate, now, read, onSay, onStop, onClose }: Props) {
  const { entries, unread, error } = useSession(crewmate.id, read);
  const [sent, setSent] = useState<Sent[]>([]);
  const shown = useMemo(() => sessionEntries(entries ?? []), [entries]);
  const waiting = useMemo(() => unreadWords(entries ?? [], unread, sent), [entries, unread, sent]);
  const stop = useAction();
  const words = useRef<HTMLTextAreaElement>(null);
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
  }, [shown, waiting]);

  function scrolled() {
    const el = box.current!;
    atEnd.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
  }

  /** say shows the words at once; bfc answers only after some seconds. */
  async function say(text: string) {
    const mine: Sent = { key: Math.random(), text, id: "", before: wordsIn(entries ?? [], [...unread, ...sent.map((s) => ({ id: s.id, from: "", text: "" }))]) };
    atEnd.current = true;
    setSent((list) => [...list, mine]);
    try {
      const { words: id } = await onSay(crewmate.id, text);
      setSent((list) => list.map((s) => (s.key === mine.key ? { ...s, id } : s)));
    } catch (e) {
      setSent((list) => list.filter((s) => s.key !== mine.key));
      throw e;
    }
  }

  const steer = canSteer(crewmate);
  const refusal = noWords(crewmate);
  return (
    <aside role="dialog" aria-label={`Crewmate on ${crewmate.task}`} className="crew-sheet fixed inset-y-0 right-0 z-20 flex w-96 flex-col border-l bg-card shadow-float">
      <header className="flex items-start gap-3 px-5 pt-4 pb-3">
        <div className="min-w-0 flex-1 wrap-anywhere">
          <h2 className="text-base font-semibold">{titleOf(crewmate.text)}</h2>
          <p className="text-xs text-muted-foreground">{crewmateWords(crewmate, now)}</p>
          {crewmate.last_report && <p className="mt-1.5 line-clamp-3 text-xs">Last report: {crewmate.last_report}</p>}
        </div>
        {steer && crewmate.state === "working" && (
          <Button
            size="sm"
            disabled={stop.busy}
            title="End its turn and keep its work"
            onClick={() => {
              words.current?.focus(); // the button goes when it is stopped
              void stop.run(() => onStop(crewmate.id));
            }}
          >
            {stop.busy ? "Stopping…" : "Stop"}
          </Button>
        )}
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
        {waiting.map((w) => (
          <Words key={w.key} from={w.from} text={w.text} read={false} />
        ))}
        {entries && !shown.length && !waiting.length && <p className="text-muted-foreground">Nothing said yet.</p>}
      </div>
      {error && <ErrorMessage message={error} className="mx-5 mb-4" />}
      {steer && (
        <footer className="px-4 pt-2 pb-4">
          {stop.error && <ErrorMessage message={stop.error} className="mb-2" />}
          {refusal ? <p className="px-1 text-xs text-muted-foreground">{refusal}</p> : <WordsBox box={words} stopped={crewmate.state === "stopped" || crewmate.state === "stuck"} onSend={say} />}
        </footer>
      )}
    </aside>
  );
}
