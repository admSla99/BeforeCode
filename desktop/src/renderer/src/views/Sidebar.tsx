import { useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Input } from "@/components/ui/input";
import { searchPlans, stateWord, type PlanGroup, type PlanRow } from "@/lib/plans";
import { cn } from "@/lib/utils";
import type { Plan } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  groups: PlanGroup[];
  /** Every plan that is not closed, for the search. */
  plans: Plan[];
  /** How many cards wait in the conversation. */
  cards: number;
  /** The Short ID of the open plan, "" on the conversation. */
  current: string;
  /** Why bfc could not say what goes on with the plans. */
  error?: string;
  onHome: () => void;
  onOpen: (id: string) => void;
  /** The repository above the list and the offer of an update below it. */
  top?: ReactNode;
  bottom?: ReactNode;
}

const heading = "mt-4 mb-1 px-2 text-xs font-medium";

/**
 * Sidebar is the list at the left: the First mate, then each plan once, in the
 * group of what goes on with it. The search takes the place of the groups and
 * finds the plans they do not have.
 */
export function Sidebar({ groups, plans, cards, current, error = "", onHome, onOpen, top, bottom }: Props) {
  const [query, setQuery] = useState("");
  const search = useRef<HTMLInputElement>(null);
  const found = query.trim() ? searchPlans(plans, query) : null;
  const problem = error.includes('unknown command "work"') ? "This bfc cannot show the work of the plans. Update it with bfc update." : error;

  /** openFound opens a plan of the search, which ends; its row goes, so the field takes the focus. */
  function openFound(id: string) {
    setQuery("");
    search.current?.focus();
    onOpen(id);
  }

  function keyDown(e: KeyboardEvent) {
    if (e.key === "Escape") setQuery("");
    if (e.key === "Enter" && !e.nativeEvent.isComposing && found?.length) openFound(found[0].short_id);
  }

  const row = (key: string, title: string, chosen: boolean, open: () => void, word: ReactNode = null) => (
    <button
      key={key}
      type="button"
      className={cn("flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left -outline-offset-2 hover:bg-accent", chosen && "bg-accent")}
      aria-current={chosen ? "page" : undefined}
      title={title}
      onClick={open}
    >
      <span className="min-w-0 flex-1 truncate">{title}</span>{" "}
      {word}
    </button>
  );

  const quiet = "shrink-0 text-xs text-muted-foreground tabular-nums";
  const waits = (n: number, what: string) => (
    <span className="shrink-0 text-xs font-semibold text-warning tabular-nums">
      {n}
      <span className="sr-only"> {what}</span>
    </span>
  );

  function wordOf({ word, need }: PlanRow) {
    if (!word) return null;
    if (need) return waits(Number(word), word === "1" ? "open Question" : "open Questions");
    return (
      <span className={quiet}>
        {word}
        {word.includes("/") && <span className="sr-only"> Tasks done</span>}
      </span>
    );
  }

  return (
    <div className="flex w-58 flex-none flex-col border-r bg-sidebar">
      <div className="flex flex-col gap-2 px-2.5 pt-3 pb-1">
        {top}
        <Input ref={search} type="search" className="h-7" value={query} onChange={(e) => setQuery(e.target.value)} onKeyDown={keyDown} placeholder="Find a plan" aria-label="Find a plan" />
      </div>
      {/* relative: an sr-only text is absolute, and without it would make the window scroll. */}
      <nav aria-label="Plans" className="relative min-h-0 flex-1 overflow-y-auto px-2.5 pt-1 pb-3">
        {found ? (
          <section aria-label="Found">
            <h2 className={cn(heading, "mt-1 text-muted-foreground")} role="status">
              {found.length === 1 ? "1 plan found" : `${found.length || "No"} plans found`}
            </h2>
            {found.map((p) => row(p.short_id, p.title, p.short_id === current, () => openFound(p.short_id), <span className={quiet}>{stateWord(p)}</span>))}
          </section>
        ) : (
          <>
            {row("home", "First mate", !current, onHome, cards > 0 && waits(cards, cards === 1 ? "thing waits for you" : "things wait for you"))}
            {problem && <ErrorMessage message={problem} className="mt-3 text-xs" />}
            {groups.map((g) => (
              <section key={g.id} aria-label={g.title}>
                <h2 className={cn(heading, g.id === "you" ? "text-warning" : "text-muted-foreground")}>{g.title}</h2>
                {g.rows.map((p) => row(p.short_id, p.title, p.short_id === current, () => onOpen(p.short_id), wordOf(p)))}
              </section>
            ))}
          </>
        )}
      </nav>
      {bottom}
    </div>
  );
}
