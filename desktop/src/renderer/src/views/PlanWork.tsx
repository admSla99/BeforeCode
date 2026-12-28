import { useState } from "react";
import { Button } from "@/components/ui/button";
import { useAction } from "@/lib/action";
import { cn } from "@/lib/utils";
import { completed, stepTitle, stepWords, taskWords, waitsFor, waitsOn } from "@/lib/work";
import type { Person, WorkPhase, WorkPlan } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

/** Copy is a button that puts text on the clipboard and says so for a moment. */
export function Copy({ text, label, onCopy, children = "Copy", className }: { text: string; label: string; onCopy: (text: string) => Promise<void>; children?: string; className?: string }) {
  const [copied, setCopied] = useState(false);
  const { error, run } = useAction();
  const copy = () =>
    void run(async () => {
      await onCopy(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    });
  return (
    <>
      <Button size="sm" className={className} aria-label={label} title={label} onClick={copy}>
        {copied ? "Copied" : children}
      </Button>
      {error && <ErrorMessage message={error} className="px-2 py-1 text-xs" />}
    </>
  );
}

/** PhaseLine says what goes on with the plan, whom it waits for, and the command that takes it on. */
export function PhaseLine({ plan, phase, viewer, onCopy }: { plan: WorkPlan; phase: WorkPhase; viewer: Person; onCopy: (text: string) => Promise<void> }) {
  const mine = waitsOn(plan, viewer);
  const others = !mine && waitsFor(plan, viewer);
  return (
    <div role="group" aria-label="Plan phase" className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
      <p className={cn("wrap-anywhere", mine && "font-medium text-warning")}>
        {mine ? "Waits for you. " : others && `Waits for ${others}. `}
        {phase.message}
      </p>
      {phase.command && (
        <span className="flex min-w-0 items-center gap-2">
          <code className="mono min-w-0 rounded-md bg-muted px-2 py-0.5 text-xs wrap-anywhere">{phase.command}</code>
          <Copy text={phase.command} label={`Copy ${phase.command}`} onCopy={onCopy} />
        </span>
      )}
    </div>
  );
}

type Mark = "done" | "works" | "failed" | "waits";

const marks: Record<string, Mark> = { completed: "done", passed: "done", merged: "done", claimed: "works", working: "works", blocked: "failed" };

/** StateMark tells a state by its form; the words beside it say the same. */
function StateMark({ mark }: { mark: Mark }) {
  return (
    <svg className={cn("mt-0.5 shrink-0", mark === "works" && "animate-spin", mark === "failed" ? "text-warning" : mark !== "works" && "text-muted-foreground")} width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="10" opacity={mark === "works" || mark === "waits" ? 0.35 : 1} />
      {mark === "done" && <path d="M8 12.300l2.800 2.800 5.200-5.800" />}
      {mark === "works" && <path d="M12 2a10 10 0 0 1 10 10" />}
      {mark === "failed" && <path d="M12 7v6M12 16.800v.1" />}
    </svg>
  );
}

/** TaskList has the Tasks of a plan that is worked on or done, and the steps after them, each with its state, holder and since when; notes are what the last Handoff of a Paused Task says, by its ID. */
export function TaskList({ plan, viewer, now, notes }: { plan: WorkPlan; viewer: Person; now: Date; notes: Record<string, string> }) {
  const row = (key: string, mark: Mark, title: string, words: string, note = "") => (
    <li key={key} className="flex gap-2.5 border-t py-2 first:border-t-0">
      <StateMark mark={mark} />
      <span className="min-w-0 flex-1 wrap-anywhere">
        <span className={cn("block", mark === "done" && "text-muted-foreground")}>{title}</span>
        <span className={cn("block text-xs", mark === "failed" ? "text-warning" : "text-muted-foreground")}>{words}</span>
        {note && <span className="block text-xs text-muted-foreground">{note}</span>}
      </span>
    </li>
  );
  return (
    <details open={plan.state !== "done"} className="mx-7 mt-4 rounded-2xl border px-4 py-2.5">
      <summary className="rounded-sm font-medium">
        Tasks <span className="font-normal text-muted-foreground">{completed(plan)}</span>
      </summary>
      <ul aria-label="Tasks" className="mt-1.5">
        {plan.tasks.map((t) => row(t.id, (!t.queued && marks[t.state]) || "waits", `${t.id}: ${t.text.split("\n")[0]}`, taskWords(t, viewer, now), t.state === "paused" ? notes[t.id] : ""))}
        {plan.steps.map((s) => row(s.step, marks[s.state] ?? "waits", stepTitle(s), stepWords(s)))}
      </ul>
    </details>
  );
}
