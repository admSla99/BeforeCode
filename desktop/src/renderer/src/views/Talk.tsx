import { memo, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { oldestFirst, type cardsOf, type Item } from "@/lib/conversation";
import type { InboxQuestion } from "@shared/types";
import { FindingCard, LimitCard, MergeCard, QuestionCard } from "./Cards";
import { ErrorMessage } from "./ErrorMessage";
import { Start } from "./Start";

interface Props {
  items: Item[];
  cards: ReturnType<typeof cardsOf>;
  /** Whether the repository has plans. */
  plans: boolean;
  /** Why the log could not be read. */
  error?: string;
  onOpen: (id: string) => void;
  onAnswer: (id: string, body: string) => Promise<void>;
  onSkip: (id: string) => Promise<void>;
  onPullRequest: (number: number) => Promise<void>;
  /** Starts what waits at the limit of the subscription. */
  onResume: () => Promise<void>;
  now: Date;
  /** Called when the last card that had the focus is decided. */
  onDone?: () => void;
}

/** How many turns are drawn at first, and how many more a click shows. */
const drawnTurns = 50;

function when(at: string): string {
  const date = new Date(at);
  return isNaN(date.getTime()) ? at : date.toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });
}

const Turn = memo(function Turn({ item }: { item: Item }) {
  const { message, reply, error, did, state, at } = item;
  // The line above the text box says that a turn runs.
  if (!message && (state === "working" || state === "queued")) return null;
  const ended = state !== "working" && state !== "queued";
  return (
    <article className="flex flex-col gap-2.5 wrap-anywhere">
      {message && (
        <>
          <h2 className="sr-only">You</h2>
          <p className="ml-auto w-fit max-w-4/5 rounded-2xl bg-muted px-3.5 py-2 text-base whitespace-pre-wrap">{message}</p>
        </>
      )}
      {reply && (
        <>
          <h2 className="sr-only">First mate</h2>
          <p className="text-base whitespace-pre-wrap">{reply}</p>
        </>
      )}
      {error && <ErrorMessage message={error} />}
      {state === "stopped" && <p className="text-muted-foreground">Stopped.</p>}
      {state === "queued" && <p className="text-right text-xs text-muted-foreground">Waits for its turn</p>}
      {ended &&
        (did.length > 0 ? (
          <details className="text-xs text-muted-foreground">
            <summary className="w-fit rounded-sm">
              {when(at)} · {did.length === 1 ? "1 step" : `${did.length} steps`}
            </summary>
            <ul aria-label="What it did" className="mt-1.5 flex list-disc flex-col gap-1 pl-5">
              {did.map((step, i) => (
                <li key={i} className="whitespace-pre-wrap">
                  {step}
                </li>
              ))}
            </ul>
          </details>
        ) : (
          <p className="text-xs text-muted-foreground">{when(at)}</p>
        ))}
    </article>
  );
});

/**
 * Talk is the conversation with the First mate, the start screen: its turns,
 * and after them a card for each thing the developer decides here. It opens at
 * its end and stays there while the developer reads there; elsewhere nothing
 * moves what they read.
 */
export function Talk({ items, cards, plans, error = "", onOpen, onAnswer, onSkip, onPullRequest, onResume, now, onDone = () => {} }: Props) {
  const [turns, setTurns] = useState(drawnTurns);
  const [allQuestions, setAllQuestions] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const waiting = useRef<HTMLDivElement>(null);
  const atEnd = useRef(true);
  /** The distance from the end to keep when earlier turns come above. */
  const keep = useRef<number | null>(null);
  const sent = useRef(0);

  // A message that was just sent shows, wherever the developer was reading.
  const own = items.filter((x) => x.message && (x.state === "queued" || x.state === "working")).length;

  useLayoutEffect(() => {
    const el = box.current!;
    if (own > sent.current) atEnd.current = true;
    sent.current = own;
    if (keep.current !== null) el.scrollTop = el.scrollHeight - keep.current;
    else if (atEnd.current) el.scrollTop = el.scrollHeight;
    keep.current = null;
  }, [items, own, cards, turns, allQuestions]);

  // The box gets lower when the text box under it grows.
  useEffect(() => {
    if (typeof ResizeObserver === "undefined") return;
    const el = box.current!;
    const observer = new ResizeObserver(() => atEnd.current && (el.scrollTop = el.scrollHeight));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  function scrolled() {
    const el = box.current!;
    atEnd.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
  }

  function earlier() {
    const el = box.current!;
    keep.current = el.scrollHeight - el.scrollTop;
    setTurns(turns + drawnTurns);
  }

  // The Questions whose answer runs or was refused. A reload may drop one that
  // was answered elsewhere, and its card stays with the reason and the text.
  const [held, setHeld] = useState<InboxQuestion[]>([]);
  const release = (id: string) => setHeld((list) => list.filter((q) => q.id !== id));

  // The card that had the focus goes: it moves to what waits next, else to the text box.
  const moveFocus = useRef(false);
  useEffect(() => {
    if (!moveFocus.current) return;
    moveFocus.current = false;
    if (waiting.current!.childElementCount) waiting.current!.focus();
    else onDone();
  });

  async function decided(q: InboxQuestion, action: () => Promise<void>) {
    setHeld((list) => [...list.filter((other) => other.id !== q.id), q]);
    await action();
    moveFocus.current = true;
    release(q.id);
  }

  const waits = new Set(cards.questions.map((q) => q.id));
  const questions = [...cards.questions, ...held.filter((q) => !waits.has(q.id))].sort(oldestFirst);
  const others = questions.length - 1;
  // One list with keys, so that a card keeps what was typed when it becomes the first.
  const asked = questions
    .filter((q, i) => i === 0 || allQuestions || held.some((h) => h.id === q.id))
    .map((q) => (
      <QuestionCard
        key={q.id}
        question={q}
        onOpen={onOpen}
        onAnswer={(id, body) => decided(q, () => onAnswer(id, body))}
        onSkip={(id) => decided(q, () => onSkip(id))}
        onDismiss={waits.has(q.id) ? undefined : () => release(q.id)}
      />
    ));
  if (others > 0) {
    asked.splice(
      1,
      0,
      <Button key="more" variant="link" size="text" className="self-start" aria-expanded={allQuestions} onClick={() => setAllQuestions(!allQuestions)}>
        {others === 1 ? "1 more Question follows" : `${others} more Questions follow`}
      </Button>,
    );
  }
  const empty = !items.length && !cards.count && !held.length && !error;
  return (
    // relative: an sr-only text is absolute, and without it would make the window scroll.
    <div ref={box} onScroll={scrolled} className="relative min-h-0 flex-1 overflow-y-auto [scrollbar-gutter:stable]">
      <div className="mx-auto flex min-h-full max-w-2xl flex-col gap-7 px-7 pt-7 pb-4">
        {empty && (
          <Start title={plans ? "What do you want to build?" : "No plans yet"}>
            <p>{plans ? "Tell the First mate below. It asks what it needs to know, writes the plan and builds it." : "Tell the First mate below what you want to build. It writes the first plan with you."}</p>
          </Start>
        )}
        {error && <ErrorMessage message={error} />}
        {items.length > turns && (
          <Button className="self-center" onClick={earlier}>
            Show earlier messages
          </Button>
        )}
        <div role="log" aria-label="Conversation with the First mate" className="flex flex-col gap-7 empty:hidden">
          {items.slice(-turns).map((item) => (
            <Turn key={item.key} item={item} />
          ))}
        </div>
        <div ref={waiting} tabIndex={-1} aria-label="For you to decide" role="region" className="flex flex-col gap-3 rounded-2xl empty:hidden">
          {asked}
          {cards.limit && (
            <LimitCard
              limit={cards.limit}
              now={now}
              onResume={async () => {
                await onResume();
                moveFocus.current = true;
                release(""); // draws it again without the card
              }}
            />
          )}
          {cards.merges.map((m) => (
            <MergeCard key={`${m.short_id} ${m.pr}`} merge={m} onOpen={onOpen} onPullRequest={onPullRequest} />
          ))}
          {cards.findings.map((f, i) => (
            <FindingCard key={i} finding={f} onOpen={onOpen} />
          ))}
        </div>
      </div>
    </div>
  );
}
