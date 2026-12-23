import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { completed, groups, plansOf, stateWords, stepTitle, stepWords, taskWords, waitsFor, type Group } from "@/lib/work";
import type { Work, WorkPlan } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  work: Work | null;
  error?: string;
  now?: Date;
  /** Whether the pane or its narrow rail shows; over puts it over the content. */
  open: boolean;
  over?: boolean;
  onOpen: (id: string) => void;
  onShow: () => void;
  onHide: () => void;
  onCopy: (text: string) => Promise<void>;
}

const small = "h-auto px-2 py-px text-xs";

/** The color at the left of a Task or a step, by its state. */
const marks: Record<string, string> = {
  claimed: "border-foreground",
  working: "border-foreground",
  completed: "border-muted-foreground",
  passed: "border-muted-foreground",
  merged: "border-muted-foreground",
  paused: "border-warning",
  blocked: "border-warning",
};

/**
 * TasksPane shows the work of all plans beside every view (#294): what waits,
 * what is worked on, what nobody has started and what is done. It only reads:
 * a click opens a plan and Copy copies its command.
 */
export function TasksPane({ work, error = "", now = new Date(), open, over = false, onOpen, onShow, onHide, onCopy }: Props) {
  // What the person folded or unfolded, else the default. A plan starts at the
  // default again when it moves to another group.
  const [groupFolds, setGroupFolds] = useState<Partial<Record<Group, boolean>>>({});
  const [planFolds, setPlanFolds] = useState<Record<string, boolean>>({});
  const [copied, setCopied] = useState("");
  const hide = useRef<HTMLButtonElement>(null);

  // Over the content the pane took the place of what had the focus.
  useEffect(() => {
    if (open && over) hide.current?.focus();
  }, [open, over]);

  const shown = groups.map((g) => ({ ...g, folds: g.folded, folded: groupFolds[g.id] ?? g.folded, plans: plansOf(work, g.id) })).filter((g) => g.plans.length);
  const waiting = plansOf(work, "you").length;
  const working = plansOf(work, "working").length;
  const problem = error.includes('unknown command "work"') ? "This bfc cannot show the work of the plans. Update it with bfc update." : error;

  async function copy(id: string, command: string) {
    await onCopy(command);
    setCopied(id);
    setTimeout(() => setCopied((now) => (now === id ? "" : now)), 2000);
  }

  function plan(group: Group, p: WorkPlan) {
    const key = `${group} ${p.short_id}`;
    const folded = planFolds[key] ?? group !== "working";
    const command = p.phase?.command;
    return (
      <article key={p.short_id} className="border-t pt-2 pb-2.5 text-[13px] wrap-anywhere">
        <div className="flex items-start gap-2">
          <button type="button" className="min-w-0 flex-1 text-left text-sm font-semibold hover:underline" onClick={() => onOpen(p.short_id)}>
            <span className="mono text-xs font-normal text-muted-foreground">{p.short_id}</span> {p.title}
          </button>
          {p.tasks.length > 0 && (
            <Button
              className={`mono ${small}`}
              aria-expanded={!folded}
              aria-label={`${completed(p)} Tasks completed`}
              title={folded ? "Show the Tasks" : "Hide the Tasks"}
              onClick={() => setPlanFolds({ ...planFolds, [key]: !folded })}
            >
              {completed(p)}
            </Button>
          )}
        </div>
        {group === "backlog" && <p className="my-1 text-muted-foreground">{stateWords(p)}</p>}
        {group === "others" && <p className="my-1 text-muted-foreground">Waits for {waitsFor(p, work!.viewer)}</p>}
        {p.phase && <p className="my-1">{p.phase.message}</p>}
        {command && (
          <div className="mt-1.5 flex items-center gap-2">
            <code className="mono min-w-0 flex-1 rounded-sm bg-muted px-1.5 py-0.5 text-xs">{command}</code>
            <Button className={small} aria-label={`Copy ${command}`} onClick={() => void copy(p.short_id, command)}>
              {copied === p.short_id ? "Copied" : "Copy"}
            </Button>
          </div>
        )}
        {!folded && (
          <ul className="mt-2" aria-label={`Tasks of ${p.short_id}`}>
            {p.tasks.map((t) => (
              <li key={t.id} className={cn("border-l-2 py-1.5 pl-2.5", marks[t.state])}>
                <span className="mono text-xs text-muted-foreground">{t.id}</span> <span className={cn(t.state === "completed" && "text-muted-foreground")}>{t.text.split("\n")[0]}</span>
                <span className="block text-xs text-muted-foreground">{taskWords(t, work!.viewer, now)}</span>
              </li>
            ))}
            {p.steps.map((s) => (
              <li key={s.step} className={cn("border-l-2 py-1.5 pl-2.5", marks[s.state])}>
                <span>{stepTitle(s)}</span>
                <span className="block text-xs text-muted-foreground">{stepWords(s)}</span>
              </li>
            ))}
          </ul>
        )}
      </article>
    );
  }

  const number = "mono mt-3 min-w-6 rounded-full border px-1.5 py-px";
  return (
    <>
      {(!open || over) && (
        <button
          type="button"
          className="flex w-14 flex-none flex-col items-center gap-0.5 border-l bg-card py-3 hover:bg-accent"
          inert={open}
          onClick={onShow}
          aria-expanded={open}
          aria-label={`Show the Tasks pane: ${waiting} waiting for you, ${working} working`}
        >
          <span className="text-[13px] font-semibold">Tasks</span>
          <span className={cn(number, waiting > 0 && "bg-warning-background font-semibold text-warning")} title="Waiting for you">
            {waiting}
          </span>
          <span className="text-[11px] text-muted-foreground">for you</span>
          <span className={cn(number, working > 0 && "border-foreground")} title="Working">
            {working}
          </span>
          <span className="text-[11px] text-muted-foreground">working</span>
        </button>
      )}
      {open && (
        <aside className={cn("flex min-h-0 w-85 flex-none flex-col border-l bg-card", over && "over absolute inset-y-0 right-0 z-5 shadow-2xl")} aria-label="Tasks">
          <header className="flex items-center justify-between border-b px-3.5 py-2.5">
            <h2 className="text-[15px] font-bold">Tasks</h2>
            <Button className={small} ref={hide} onClick={onHide}>
              Hide
            </Button>
          </header>
          <div className="flex-1 overflow-y-auto px-3.5 pt-1 pb-6">
            {problem && <ErrorMessage message={problem} className="my-1 px-2 py-1.5 text-[13px]" />}
            {!work && !error && <p className="my-1 text-[13px] text-muted-foreground">Loading the work…</p>}
            {work && !shown.length && <p className="my-1 text-[13px] text-muted-foreground">No plans to work on.</p>}
            {shown.map((g) => (
              <section key={g.id} aria-label={g.title}>
                <h3 className="mt-4 mb-1.5 text-xs font-semibold text-muted-foreground">
                  {g.folds ? (
                    <button type="button" aria-expanded={!g.folded} onClick={() => setGroupFolds({ ...groupFolds, [g.id]: !g.folded })}>
                      <span className="inline-block w-3.5 text-left" aria-hidden="true">
                        {g.folded ? "▸" : "▾"}
                      </span>
                      {g.title} ({g.plans.length})
                    </button>
                  ) : (
                    `${g.title} (${g.plans.length})`
                  )}
                </h3>
                {!g.folded && g.plans.map((p) => plan(g.id, p))}
              </section>
            ))}
          </div>
        </aside>
      )}
    </>
  );
}
