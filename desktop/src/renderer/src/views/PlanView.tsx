import { useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent, type MouseEvent } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { nearestRef, type ClaudeActions } from "@/lib/claude";
import { activeHeading, render, withoutFrontMatter } from "@/lib/markdown";
import { counts } from "@/lib/threads";
import { cn } from "@/lib/utils";
import type { Message, PlanDetail, Ref, WorkPlan } from "@shared/types";
import { ApproveBox } from "./ApproveBox";
import { Discussion, type AskTarget } from "./Discussion";
import { Outline } from "./Outline";
import { Copy, PhaseLine, TaskList } from "./PlanWork";

type Doc = "plan" | "intent";

const ok = async () => {};
const noClaude: ClaudeActions = { turn: null, answer: ok, stop: ok, askAgain: ok };

/**
 * decorate gives each heading and criterion of plan.md that a Message may
 * point at the number of its Messages, "Comment on this" and "Ask Claude"; the
 * ids are those of refs.
 */
function decorate(article: HTMLElement, messages: Message[], refs: Ref[]): void {
  const n = counts(messages);
  article.querySelectorAll(".msg-count, .part-action").forEach((x) => x.remove());
  for (const target of article.querySelectorAll<HTMLElement>("h1[id], h2[id], h3[id], h4[id], h5[id], h6[id], li.criterion")) {
    const ref = `plan.md#${target.id}`;
    if (!refs.some((r) => r.ref === ref)) continue;
    const count = n.get(ref);
    if (count) {
      const badge = document.createElement("span");
      badge.className = "msg-count";
      badge.title = `${count} Message${count === 1 ? "" : "s"}`;
      badge.textContent = String(count);
      target.append(badge);
    }
    for (const [name, text] of [["commentRef", "Comment on this"], ["askRef", "Ask Claude"]]) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "part-action";
      button.dataset[name] = ref;
      button.textContent = text;
      target.append(button);
    }
  }
}

/** still says that the person asked the system for less motion. */
const still = () => !!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;

const find = (article: HTMLElement | null, id: string) => article?.querySelector<HTMLElement>(`[id="${CSS.escape(id)}"]`) ?? null;

interface Props {
  plan: PlanDetail;
  onBack: () => void;
  openURL: (url: string) => void;
  onSend?: (ref: string, body: string, to: string[]) => Promise<void>;
  onReply?: (id: string, body: string, to: string[]) => Promise<void>;
  claude?: ClaudeActions;
  onAskClaude?: (ref: string, body: string) => Promise<void>;
  onApprove?: (note: string) => Promise<void>;
  onSubmit?: () => Promise<void>;
  /** What goes on with the plan, from bfc work; null when bfc does not say. */
  work?: WorkPlan | null;
  now?: Date;
  /** What the last Handoff of each Paused Task says, by its ID. */
  notes?: Record<string, string>;
  onCopy?: (text: string) => Promise<void>;
}

/**
 * PlanView is the page of one plan: what goes on with it, its Tasks, the Plan
 * document or the Intent with an outline, the Discussion and its Gates.
 * Nothing here edits the plan.
 */
export function PlanView({
  plan,
  onBack,
  openURL,
  onSend = ok,
  onReply = ok,
  claude = noClaude,
  onAskClaude = ok,
  onApprove = ok,
  onSubmit = ok,
  work = null,
  now = new Date(),
  notes = {},
  onCopy = ok,
}: Props) {
  const { messages, refs } = plan;
  const [askTarget, setAskTarget] = useState<AskTarget | null>(null);
  const [selectedRef, setSelectedRef] = useState("");
  // The "Ask Claude" button over a text selection in the document.
  const [selection, setSelection] = useState<(AskTarget & { x: number; y: number }) | null>(null);

  const [shown, setShown] = useState<Doc>("plan");
  const hasPlan = plan.plan !== null;
  const doc: Doc = hasPlan ? shown : "intent";
  // A reload brings the same text in new objects; the document is made anew
  // only for another text.
  const criteria = plan.acceptance_criteria.join("\n");
  const rendered = useMemo(
    () => (doc === "plan" ? render(plan.plan ?? "", criteria.split("\n")) : render(withoutFrontMatter(plan.intent))),
    [doc, plan.plan, plan.intent, criteria],
  );
  const html = useMemo(() => ({ __html: rendered.html }), [rendered]);

  const scroller = useRef<HTMLDivElement>(null);
  const article = useRef<HTMLElement>(null);
  const [active, setActive] = useState("");
  useEffect(() => setActive(rendered.headings[0]?.id ?? ""), [rendered]);

  useLayoutEffect(() => {
    if (article.current && doc === "plan") decorate(article.current, messages, refs);
  }, [doc, rendered, messages, refs]);

  // The part of the plan to scroll to once its document is shown.
  const [target, setTarget] = useState<{ id: string } | null>(null);
  useEffect(() => {
    if (!target) return;
    find(article.current, target.id)?.scrollIntoView({ behavior: still() ? "auto" : "smooth", block: "start" });
    setActive(target.id);
  }, [target]);
  const select = (id: string) => setTarget({ id });

  /** showRef shows the part of the plan a Message points at. */
  function showRef(ref: string) {
    if (ref === "intent.md") return setShown("intent");
    if (!ref.startsWith("plan.md")) return;
    setShown("plan");
    const id = ref.slice("plan.md#".length);
    if (id) select(id);
  }

  function scrolled() {
    const el = article.current!;
    const base = scroller.current!.getBoundingClientRect().top;
    const tops = rendered.headings.flatMap((h) => {
      const heading = find(el, h.id);
      return heading ? [{ id: h.id, top: heading.getBoundingClientRect().top - base }] : [];
    });
    setActive(activeHeading(tops, 0, 16));
  }

  /** selected offers Ask Claude under the text that is selected in the document. */
  function selected() {
    const el = article.current!;
    const chosen = window.getSelection();
    const quote = chosen?.toString().trim() ?? "";
    if (!chosen || !quote || chosen.rangeCount === 0 || !el.contains(chosen.anchorNode)) return setSelection(null);
    const range = chosen.getRangeAt(0);
    const rect = range.getBoundingClientRect();
    const box = el.getBoundingClientRect();
    setSelection({
      ref: nearestRef(el, range.startContainer, doc, refs),
      quote,
      x: Math.max(0, Math.min(rect.left - box.left, box.width - 100)),
      y: rect.bottom - box.top + 4,
    });
  }

  function askSelection() {
    if (!selection) return;
    setAskTarget({ ref: selection.ref, quote: selection.quote });
    setSelection(null);
  }

  // Without a mouse: Shift and the arrows select from the heading in view on,
  // with Ctrl word by word, and Enter asks Claude about it. Chromium extends a
  // selection only where one can write.
  function keyDown(e: KeyboardEvent) {
    const el = article.current!;
    if (e.target !== el) return;
    if (e.key === "Enter" && selection) {
      e.preventDefault();
      return askSelection();
    }
    const [direction, unit] = { ArrowRight: ["forward", "character"], ArrowLeft: ["backward", "character"], ArrowDown: ["forward", "line"], ArrowUp: ["backward", "line"] }[e.key] ?? [];
    const chosen = window.getSelection();
    if (!e.shiftKey || !direction || !chosen) return;
    e.preventDefault();
    if (!chosen.anchorNode || !el.contains(chosen.anchorNode)) chosen.collapse(find(el, active) ?? el.querySelector(".markdown"), 0);
    chosen.modify("extend", direction, unit === "character" && (e.ctrlKey || e.altKey) ? "word" : unit);
    selected();
  }

  // Links: external ones open in the system browser, in-document ones scroll;
  // nothing navigates the app's own window.
  function click(e: MouseEvent) {
    const at = e.target as HTMLElement;
    const ask = at.closest<HTMLElement>("[data-ask-ref]");
    if (ask) return setAskTarget({ ref: ask.dataset.askRef!, quote: "" });
    const comment = at.closest<HTMLElement>("[data-comment-ref]");
    if (comment) return setSelectedRef(comment.dataset.commentRef!);
    const link = at.closest("a");
    if (!link) return;
    e.preventDefault();
    const href = link.getAttribute("href") ?? "";
    if (link.dataset.external === "true") openURL(href);
    else if (href.startsWith("#")) select(decodeAnchor(href.slice(1)));
  }

  const you = !!plan.viewer.email && plan.viewer.email.toLowerCase() === plan.author.email.toLowerCase();
  const created = plan.created ? new Date(plan.created).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" }) : "";

  const tab = (name: Doc, label: string) => (
    <Button role="tab" aria-selected={doc === name} variant={doc === name ? "outline" : "ghost"} className={cn("h-7 flex-1 px-1.5 text-xs", doc !== name && "font-normal text-muted-foreground")} onClick={() => setShown(name)}>
      {label}
    </Button>
  );

  const person = plan.author.name || plan.author.email;
  const quiet = "h-auto bg-transparent px-1 py-0 font-normal";

  return (
    <div className="flex h-full flex-col">
      <header className="flex flex-none flex-col gap-2 border-b px-7 pt-4 pb-3">
        <div className="flex items-start gap-2">
          <Button variant="ghost" size="icon" className="-ml-4 shrink-0" aria-label="Back to the First mate" title="Back to the First mate" onClick={onBack}>
            <svg width="9" height="13" viewBox="0 0 9 13" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M7 1.500l-5 5 5 5" />
            </svg>
          </Button>
          <h2 className="min-w-0 text-xl font-semibold tracking-tight wrap-anywhere">{plan.title}</h2>
        </div>
        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-muted-foreground">
          <Badge variant="muted">{plan.state}</Badge>
          <span>
            by {person}
            {you && (
              <>
                {" "}
                <strong className="font-medium">(You)</strong>
              </>
            )}
          </span>
          {created && <span>created {created}</span>}
          {(plan.state === "in-review" || plan.state === "approved") && (
            <span>
              {plan.approvals} of {plan.required_approvals} approvals
            </span>
          )}
          {plan.labels.length > 0 && <span>{plan.labels.join(", ")}</span>}
          <Copy text={plan.short_id} label={`Copy ${plan.short_id}`} onCopy={onCopy} className={quiet}>
            {plan.short_id}
          </Copy>
        </div>
        {work?.phase && <PhaseLine plan={work} phase={work.phase} viewer={plan.viewer} onCopy={onCopy} />}
      </header>
      {/* A narrow window has the outline above the Discussion, a wide one has it at the left. */}
      <div className="grid min-h-0 flex-1 grid-cols-[minmax(0,1fr)_18.5rem] grid-rows-[fit-content(35%)_minmax(0,1fr)] min-[1400px]:grid-cols-[13rem_minmax(0,1fr)_20rem] min-[1400px]:grid-rows-[minmax(0,1fr)]">
        <aside aria-label="Document" className="col-start-2 row-start-1 min-h-0 overflow-y-auto border-b border-l p-3 min-[1400px]:col-start-1 min-[1400px]:border-0">
          <div className="mb-2 flex gap-1" role="tablist">
            {hasPlan && tab("plan", "Plan document")}
            {tab("intent", "Intent")}
          </div>
          <Outline headings={rendered.headings} active={active} onSelect={select} />
        </aside>
        <div className="col-start-1 row-span-2 row-start-1 flex min-h-0 min-w-0 flex-col min-[1400px]:col-start-2 min-[1400px]:row-span-1">
          <div ref={scroller} className="min-h-0 flex-1 overflow-y-auto" onScroll={scrolled}>
            {work && work.tasks.length > 0 && (work.phase || work.state === "done") && <TaskList plan={work} viewer={plan.viewer} now={now} notes={notes} />}
            <article ref={article} tabIndex={0} aria-label="Document" aria-description="Shift and the arrow keys select text, Enter asks Claude about it" className="relative -outline-offset-2 mx-auto max-w-3xl px-7 pt-1 pb-12 text-base" onClick={click} onMouseUp={selected} onKeyDown={keyDown}>
              <div className="markdown" dangerouslySetInnerHTML={html} />
              {selection && (
                <Button
                  variant="default"
                  size="sm"
                  className="absolute z-2"
                  style={{ left: selection.x, top: selection.y }}
                  onMouseDown={(e) => e.preventDefault()}
                  onMouseUp={(e) => e.stopPropagation()}
                  onClick={(e) => {
                    e.stopPropagation();
                    askSelection();
                  }}
                >
                  Ask Claude
                </Button>
              )}
            </article>
          </div>
          <ApproveBox plan={plan} onApprove={onApprove} onSubmit={onSubmit} />
        </div>
        <aside className="col-start-2 row-start-2 min-h-0 overflow-y-auto border-l min-[1400px]:col-start-3 min-[1400px]:row-start-1">
          <Discussion
            messages={messages}
            refs={refs}
            viewer={plan.viewer.email}
            selectedRef={selectedRef}
            onSelectRef={setSelectedRef}
            onRef={showRef}
            onSend={onSend}
            onReply={onReply}
            claude={claude}
            askTarget={askTarget}
            onAskTarget={setAskTarget}
            onAskClaude={onAskClaude}
          />
        </aside>
      </div>
    </div>
  );
}

/** decodeAnchor decodes the anchor of a link; one that is not encoded well stays as it is. */
function decodeAnchor(anchor: string): string {
  try {
    return decodeURIComponent(anchor);
  } catch {
    return anchor;
  }
}
