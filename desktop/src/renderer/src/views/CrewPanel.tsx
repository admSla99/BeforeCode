import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/action";
import { atWork, limitWords, type AnyCrewmate, type CrewPlan, type CrewTask, type Mark, type QuestionLine } from "@/lib/crew";
import { draw, path, sizes } from "@/lib/crewline";
import { cn } from "@/lib/utils";
import type { CrewLimit, Crewmate } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

interface Props {
  /** The plans that have a crewmate of this clone. */
  plans: CrewPlan[];
  /** The open crewmates for a question. */
  questions: QuestionLine[];
  /** The limit of the Claude subscription, while work waits at it. */
  limit: CrewLimit | null;
  now: Date;
  /** Starts what waits at the limit. */
  onResume: () => Promise<void>;
  /** Turns on or off that it goes on by itself. */
  onAutoResume: (on: boolean) => Promise<void>;
  /** Whether the panel shows the line, or its head only. */
  open: boolean;
  onFold: (open: boolean) => void;
  /** Opens the session of a crewmate. */
  onOpen: (crewmate: AnyCrewmate) => void;
}

/** still says that nothing may move. */
const still = () => typeof window.matchMedia !== "function" || window.matchMedia("(prefers-reduced-motion: reduce)").matches;

/** useWidth is the width of an element, as wide as the column of the page at first. */
function useWidth() {
  const element = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    const el = element.current!;
    setWidth(el.clientWidth);
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => setWidth(el.clientWidth));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);
  return { element, width: width || 588 };
}

/** TaskMark tells a state by its form; only what needs the developer has a color. */
function TaskMark({ mark }: { mark: Mark }) {
  return (
    <svg className={cn("block", mark === "needs" ? "text-warning" : mark !== "works" && "text-muted-foreground")} width={sizes.mark} height={sizes.mark} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      {mark === "waits" ? (
        <circle cx="12" cy="12" r="3.5" fill="currentColor" stroke="none" />
      ) : (
        <circle className={mark === "needs" ? undefined : "fill-card"} fill="currentColor" cx="12" cy="12" r="10" strokeOpacity={mark === "works" ? 0.25 : 1} strokeDasharray={mark === "quiet" ? "1.5 4" : undefined} />
      )}
      {mark === "works" && <path className="origin-center animate-spin" d="M12 2a10 10 0 0 1 10 10" />}
      {(mark === "works" || mark === "quiet") && <circle cx="12" cy="12" r="3.5" fill="currentColor" stroke="none" />}
      {mark === "needs" && <path className="stroke-card" d="M12 7v6M12 16.8v.1" />}
      {mark === "stopped" && <path d="M10 9v6M14 9v6" />}
      {mark === "done" && <path d="M8 12.3l2.800 2.800 5.200-5.800" />}
    </svg>
  );
}

/** isKept says that a crewmate ended its turn, but not its work: it is stopped, stuck or Queued. */
const isKept = (c: Crewmate | null) => c?.state === "stopped" || c?.state === "stuck" || c?.state === "queued";

const moves = (task: CrewTask) => task.mark === "works" || task.mark === "quiet";

/** Line is one plan: the First mate, and the line that branches from it along the Tasks. */
function Line({ plan, width, back, onBack, onOpen }: { plan: CrewPlan; width: number; back: string[]; onBack: (task: string) => void; onOpen: Props["onOpen"] }) {
  const shape = plan.tasks.map((t) => `${t.id}<${t.after.join()}${t.waits ? "-" : ""}`).join(" ");
  // The clock ticks every 5 seconds; the line changes with its Tasks only.
  const drawn = useMemo(() => draw(plan.tasks, width), [shape, width]);
  const tasks = new Map(plan.tasks.map((t) => [t.id, t]));
  const kind = (id: string) => (moves(tasks.get(id)!) ? "on" : tasks.get(id)!.waits ? "next" : "past");
  const lines = (which: "on" | "past" | "next", className: string) =>
    drawn.edges
      .filter((e) => kind(e.to) === which)
      .map((e) => <path key={`${e.from} ${e.to}`} d={path(e.points)} pathLength={1} data-line={which === "on" ? "grows" : undefined} className={className} />);
  return (
    <div className="relative" style={{ width: drawn.width, height: drawn.height }}>
      <svg className="pointer-events-none absolute inset-0 size-full overflow-visible" fill="none" strokeWidth="1.5" aria-hidden="true">
        {/* As a group, so that two pale lines on one way are as pale as one. What is at work lies over the rest. */}
        <g className="opacity-35">{lines("next", "stroke-muted-foreground")}</g>
        {lines("past", "stroke-muted-foreground")}
        {lines("on", "crew-grows stroke-foreground")}
      </svg>
      {back.map((id) => (
        <span key={id} data-mark="back" aria-hidden="true" className="crew-back absolute top-0 left-0 size-2 rounded-full bg-foreground" style={{ offsetPath: `path("${path(drawn.way(id))}")` }} onAnimationEnd={() => onBack(id)} />
      ))}
      <div className="absolute text-xs" style={{ left: drawn.start.x, top: drawn.start.y, width: drawn.start.width }}>
        <svg className="block" width={sizes.mark} height={sizes.mark} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
          <circle cx="12" cy="12" r="12" />
          <g className="fill-card">
            <circle cx="8.5" cy="12" r="1.7" />
            <circle cx="15.5" cy="12" r="1.7" />
          </g>
        </svg>
        <span className="mt-1 block font-medium">First mate</span>
      </div>
      <ul aria-label={`Tasks of ${plan.title}`}>
        {drawn.nodes.map((box) => {
          const task = tasks.get(box.id)!;
          return (
            <li key={box.id} className="absolute transition-[left,top] duration-300" style={{ left: box.x, top: box.y, width: box.width }}>
              <button type="button" className="group block w-full rounded-lg text-left text-xs disabled:cursor-default" disabled={!task.crewmate} title={task.title} onClick={() => onOpen(task.crewmate!)}>
                <span key={moves(task) ? "on" : "off"} className={cn("block size-6", moves(task) && "crew-comes")}>
                  <TaskMark mark={task.mark} />
                </span>
                <span className="sr-only">{task.id}: </span>
                <span className={cn("mt-1 line-clamp-2 leading-[17px] wrap-anywhere group-enabled:group-hover:underline", task.waits ? "text-muted-foreground" : "font-medium")}>{task.title}</span>{" "}
                <span className={cn("block truncate leading-4", task.mark === "needs" ? "text-warning" : "text-muted-foreground")}>
                  {task.mark === "works" && task.step ? (
                    <>
                      <span className="sr-only">Working: </span>
                      {task.step}
                    </>
                  ) : (
                    task.state
                  )}
                </span>
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

/**
 * LimitLine says that work waits at the limit of the Claude subscription (#323),
 * whether the panel is folded or not: until when, what comes next, Resume and
 * the switch for auto resume.
 */
function LimitLine({ limit, now, onResume, onAutoResume, onDone }: Pick<Props, "now" | "onResume" | "onAutoResume"> & { limit: CrewLimit; onDone: () => void }) {
  const resume = useAction();
  const auto = useAction();
  const [wanted, setWanted] = useState(false);
  const words = limitWords(limit, now);
  const busy = resume.busy || auto.busy;
  return (
    <div role="group" aria-label="Limit of the Claude subscription" className="border-t px-4 py-2.5 text-xs">
      <div className="flex items-center gap-4">
        <p className="min-w-0 flex-1 wrap-anywhere">
          {words.limit} <span className="text-muted-foreground">{words.next}</span>
        </p>
        <label className="flex shrink-0 items-center gap-1.5" title="Goes on by itself after the limit, in this clone of the repository">
          <input
            type="checkbox"
            role="switch"
            className="size-3.5 accent-primary"
            checked={auto.busy ? wanted : limit.auto_resume}
            // Not disabled, so that it keeps the focus.
            onChange={(e) => {
              if (busy) return;
              const on = e.target.checked;
              setWanted(on);
              void auto.run(() => onAutoResume(on));
            }}
          />
          Auto resume
        </label>
        <Button
          size="sm"
          disabled={busy}
          onClick={() => {
            onDone(); // the line goes when the work goes on
            void resume.run(onResume);
          }}
        >
          {resume.busy ? "Resuming…" : "Resume"}
        </Button>
      </div>
      {[resume, auto].map((x, i) => x.error && <ErrorMessage key={i} message={x.error} className="mt-2" />)}
    </div>
  );
}

/**
 * CrewPanel is above the text box of the First mate while a crewmate works
 * (#322): how many do, and each plan as a line that starts at the First mate
 * and branches along its Tasks, each with at most its last step. When a
 * crewmate ends, a mark goes back along the line to the First mate; the panel
 * waits for the mark of the last one and is gone after it. It also stays while
 * one is stopped, which waits for the developer (#324), or stuck, which waits
 * for the First mate (#325), or Queued (#323). Under the plans is a line for each question that
 * is open (#326), which has no place on a line of Tasks.
 */
export function CrewPanel({ plans, questions, limit, now, onResume, onAutoResume, open, onFold, onOpen }: Props) {
  const [back, setBack] = useState<{ plan: string; task: string }[]>([]);
  const before = useRef(new Set<string>());
  const head = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    const all = plans.flatMap((p) => p.tasks.map((t) => ({ plan: p.short_id, task: t.id, on: t.crewmate?.state === "working", kept: isKept(t.crewmate) })));
    const key = (x: { plan: string; task: string }) => `${x.plan}/${x.task}`;
    const ended = open && !still() ? all.filter((x) => !x.on && !x.kept && before.current.has(key(x))) : [];
    before.current = new Set(all.filter((x) => x.on).map(key));
    if (ended.length) setBack((list) => [...list.filter((x) => !ended.some((e) => key(e) === key(x))), ...ended]);
  }, [plans, open]);
  // Folded, no mark is there to end.
  useEffect(() => {
    if (!open) setBack([]);
  }, [open]);

  const shown = plans.filter((p) => p.working > 0 || p.stopped > 0 || p.stuck > 0 || p.queued > 0 || back.some((x) => x.plan === p.short_id));
  if (!shown.length && !questions.length && !limit) return null;
  const asked = (state: string) => questions.filter((q) => q.question.state === state).length;
  const count = (of: "working" | "stopped" | "stuck" | "queued") => shown.reduce((n, p) => n + p[of], asked(of));
  const busy = shown.flatMap((p) => p.tasks.filter((t) => moves(t) || isKept(t.crewmate)));
  const quiet = [...busy, ...questions].filter((t) => t.mark === "quiet").length;
  const about = open ? [...shown.map((p) => p.title), ...(questions.length ? [questions.length === 1 ? "1 question" : `${questions.length} questions`] : [])] : [...(quiet ? [`${quiet} quiet`] : []), ...busy.map((t) => t.title), ...questions.map((q) => q.question.goal)];
  return (
    // The gutter is that of the text box below, so that both line up.
    <section aria-label="Crewmates" className="flex-none overflow-y-hidden [scrollbar-gutter:stable]">
      <div className="mx-auto max-w-2xl px-7 pt-2">
        <div className="rounded-2xl border bg-card">
          <button ref={head} type="button" className="flex h-9 w-full items-center gap-2.5 rounded-2xl px-4 text-left -outline-offset-2" aria-expanded={open} onClick={() => onFold(!open)}>
            <span className="shrink-0 font-medium">{atWork(count("working"), count("stopped"), count("stuck"), asked("answered"), asked("interrupted"), count("queued"))}</span>{" "}
            <span className="min-w-0 flex-1 truncate text-muted-foreground">{about.join(", ")}</span>
            <svg className={cn("shrink-0 text-muted-foreground transition-transform", open && "rotate-180")} width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M2 8l4-4 4 4" />
            </svg>
          </button>
          {open && (shown.length > 0 || questions.length > 0) && <Lines plans={shown} questions={questions} back={back} onBack={(plan, task) => setBack((list) => list.filter((x) => x.plan !== plan || x.task !== task))} onOpen={onOpen} />}
          {limit && <LimitLine limit={limit} now={now} onResume={onResume} onAutoResume={onAutoResume} onDone={() => head.current?.focus()} />}
        </div>
      </div>
    </section>
  );
}

/** Lines are the plans under each other, in a box that scrolls when they are high or wide. */
function Lines({ plans, questions, back, onBack, onOpen }: { plans: CrewPlan[]; questions: QuestionLine[]; back: { plan: string; task: string }[]; onBack: (plan: string, task: string) => void; onOpen: Props["onOpen"] }) {
  const { element, width } = useWidth();
  const scroller = useRef<HTMLDivElement>(null);
  // A line wider or higher than the box opens where the work is.
  useLayoutEffect(() => {
    const box = scroller.current!;
    const at = box.querySelector<HTMLElement>("[data-line=grows]") && box.querySelector<HTMLElement>("li:has(.crew-comes)");
    if (!at) return;
    box.scrollLeft = at.offsetLeft - sizes.start - sizes.gap;
    if (at.offsetTop + at.offsetHeight > box.clientHeight) box.scrollTop = at.offsetTop;
  }, []);
  return (
    <div ref={scroller} className="mx-4 mb-3 max-h-65 overflow-auto pt-1">
      <div ref={element} className="flex flex-col gap-4">
        {plans.map((p) => (
          <div key={p.short_id}>
            {plans.length > 1 && <p className="mb-2 truncate text-xs text-muted-foreground">{p.title}</p>}
            <Line plan={p} width={width} back={back.filter((x) => x.plan === p.short_id && p.tasks.some((t) => t.id === x.task)).map((x) => x.task)} onBack={(task) => onBack(p.short_id, task)} onOpen={onOpen} />
          </div>
        ))}
        {questions.length > 0 && (
          <ul aria-label="Questions" className="flex flex-col">
            {questions.map((q) => (
              <li key={q.question.id}>
                <button type="button" className="group flex h-8 w-full items-center gap-2.5 rounded-lg text-left text-xs -outline-offset-2" title={q.question.goal} onClick={() => onOpen(q.question)}>
                  <span className="shrink-0">
                    <TaskMark mark={q.mark} />
                  </span>
                  <span className="min-w-0 flex-1 truncate font-medium group-hover:underline">{q.question.goal}</span>{" "}
                  <span className={cn("max-w-1/2 min-w-0 truncate", q.mark === "needs" ? "text-warning" : "text-muted-foreground")}>
                    {q.mark === "works" && <span className="sr-only">Working: </span>}
                    {q.state}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
