import { useState, type FormEvent, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/lib/action";
import { limitWords } from "@/lib/crew";
import { cn } from "@/lib/utils";
import type { CrewLimit, InboxFinding, InboxMerge, InboxQuestion } from "@shared/types";
import { ErrorMessage } from "./ErrorMessage";

type Open = (id: string) => void;

function Card({ label, className, children }: { label: string; className?: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label} className={cn("flex flex-col gap-2.5 rounded-2xl p-4", className)}>
      {children}
    </div>
  );
}

const waits = "bg-warning-background";

/** PlanLink names the plan of a card and leads to it. */
const PlanLink = ({ plan, onOpen }: { plan: { short_id: string; title: string }; onOpen: Open }) => (
  <Button variant="link" size="text" className="min-w-0 shrink text-left whitespace-normal underline" onClick={() => onOpen(plan.short_id)}>
    {plan.title}
  </Button>
);

interface QuestionProps {
  question: InboxQuestion;
  onOpen: Open;
  onAnswer: (id: string, body: string) => Promise<void>;
  onSkip: (id: string) => Promise<void>;
  /** Set when the Question waits no more but bfc refused the answer: takes the card away. */
  onDismiss?: () => void;
}

/**
 * QuestionCard is a Question to the developer: one click on an option records
 * it, the recommended one is marked and none is picked, and a field takes an
 * answer of their own, word for word. Skip shows only on a Grill Question, the
 * only kind bfc reply --skip takes. A Grill Question says Grill, not its
 * author: the agent asked it as the developer. When bfc refuses, the card stays
 * with its reason and what was typed.
 */
export function QuestionCard({ question, onOpen, onAnswer, onSkip, onDismiss }: QuestionProps) {
  const [text, setText] = useState("");
  const { busy, error, run } = useAction();

  function own(e: FormEvent) {
    e.preventDefault();
    if (text.trim()) void run(() => onAnswer(question.id, text));
  }

  return (
    <Card label={`Question on ${question.title}`} className={waits}>
      <p className="flex flex-wrap items-baseline gap-x-1.5 text-xs text-muted-foreground">
        <PlanLink plan={question} onOpen={onOpen} />
        <span>· {question.grill ? "Grill" : `from ${question.author.name || question.author.email}`}</span>
      </p>
      <p className="text-base whitespace-pre-wrap">{question.body}</p>
      {question.options.length > 0 && (
        <div className="flex flex-col gap-1.5" role="group" aria-label="Choices">
          {question.options.map((option, i) => (
            <Button key={i} className="h-auto min-h-8 justify-between py-1.5 text-left font-normal whitespace-normal" disabled={busy} onClick={() => void run(() => onAnswer(question.id, option))}>
              {option}
              {option === question.recommended && <span className="text-xs text-muted-foreground"> Recommended</span>}
            </Button>
          ))}
        </div>
      )}
      <form className="flex gap-1.5" onSubmit={own}>
        <Input value={text} onChange={(e) => setText(e.target.value)} placeholder="Your own answer" aria-label="Your own answer" disabled={busy} />
        <Button type="submit" disabled={busy || !text.trim()}>
          Answer
        </Button>
        {question.grill && (
          <Button variant="ghost" disabled={busy} onClick={() => void run(() => onSkip(question.id))}>
            Skip
          </Button>
        )}
      </form>
      {error && <ErrorMessage message={error} className="border p-2 text-xs" />}
      {onDismiss && !busy && (
        <p className="flex items-center gap-3 text-xs text-muted-foreground">
          This Question does not wait for you any more.
          <Button size="sm" onClick={onDismiss}>
            Dismiss
          </Button>
        </p>
      )}
    </Card>
  );
}

/** MergeCard is a pull request that waits for the developer's merge, which happens on GitHub. */
export function MergeCard({ merge, onOpen, onPullRequest }: { merge: InboxMerge; onOpen: Open; onPullRequest: (number: number) => Promise<void> }) {
  const { busy, error, run } = useAction();
  return (
    <Card label={`Pull request #${merge.pr}`} className="border">
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1">
          <p className="font-medium">Pull request #{merge.pr} waits for your merge</p>
          <PlanLink plan={merge} onOpen={onOpen} />
        </div>
        <Button variant="default" disabled={busy} onClick={() => void run(() => onPullRequest(merge.pr))}>
          Open on GitHub
        </Button>
      </div>
      {error && <ErrorMessage message={error} className="text-xs" />}
    </Card>
  );
}

/** LimitCard is all the work of the clone that waits at the limit of the Claude subscription, until the developer resumes it (#323). */
export function LimitCard({ limit, now, onResume }: { limit: CrewLimit; now: Date; onResume: () => Promise<void> }) {
  const { busy, error, run } = useAction();
  return (
    <Card label="Limit of the Claude subscription" className={waits}>
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1 wrap-anywhere">
          <p className="text-base">{limitWords(limit, now).limit}</p>
          <p className="text-xs text-muted-foreground">
            {limit.waiting.slice(0, 3).join(", ")}
            {limit.waiting.length > 3 && ` and ${limit.waiting.length - 3} more`} {limit.waiting.length === 1 ? "waits" : "wait"} with all work kept.
          </p>
        </div>
        <Button variant="default" disabled={busy} onClick={() => void run(onResume)}>
          {busy ? "Resuming…" : "Resume"}
        </Button>
      </div>
      {error && <ErrorMessage message={error} className="text-xs" />}
    </Card>
  );
}

/** FindingCard is a mismatch that a plan check found. Accepting it is a person's step in the TUI. */
export function FindingCard({ finding, onOpen }: { finding: InboxFinding; onOpen: Open }) {
  const { pr, criterion, out_of_scope } = finding;
  return (
    <Card label={`Finding on pull request #${pr}`} className={waits}>
      <p className="text-base">
        {criterion ? `Pull request #${pr} does not meet ${criterion}.` : `Pull request #${pr} has a change that is out of scope: ${out_of_scope}`}
      </p>
      <p className="text-xs text-muted-foreground">
        Fix the pull request, or accept the Finding in the TUI: open the plan in <code>bfc</code>, select it on the checks tab and press K.
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <Button className="h-auto min-h-8 max-w-full py-1 text-left whitespace-normal" onClick={() => onOpen(finding.short_id)}>
          Open {finding.title}
        </Button>
      </div>
    </Card>
  );
}
