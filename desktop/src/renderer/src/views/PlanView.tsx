import { useEffect, useLayoutEffect, useMemo, useRef, useState, type MouseEvent } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { nearestRef, type ClaudeActions } from "@/lib/claude";
import { activeHeading, render, withoutFrontMatter } from "@/lib/markdown";
import { counts } from "@/lib/threads";
import type { Message, PlanDetail, Ref } from "@shared/types";
import { ApproveBox } from "./ApproveBox";
import { Discussion, type AskTarget } from "./Discussion";
import { Outline } from "./Outline";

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

const find = (article: HTMLElement | null, id: string) => article?.querySelector<HTMLElement>(`[id="${CSS.escape(id)}"]`) ?? null;

interface Props {
  plan: PlanDetail;
  onBack: () => void;
  backLabel?: string;
  openURL: (url: string) => void;
  onSend?: (ref: string, body: string, to: string[]) => Promise<void>;
  onReply?: (id: string, body: string, to: string[]) => Promise<void>;
  syncStatus?: string;
  onRefresh?: () => void;
  claude?: ClaudeActions;
  onAskClaude?: (ref: string, body: string) => Promise<void>;
  onApprove?: (note: string) => Promise<void>;
  onSubmit?: () => Promise<void>;
}

/**
 * PlanView shows one plan for reading: header, the Plan document or the
 * Intent, an outline and the Discussion. Nothing here edits the plan.
 */
export function PlanView({
  plan,
  onBack,
  backLabel = "Plans",
  openURL,
  onSend = ok,
  onReply = ok,
  syncStatus = "",
  onRefresh,
  claude = noClaude,
  onAskClaude = ok,
  onApprove = ok,
  onSubmit = ok,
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
    find(article.current, target.id)?.scrollIntoView({ behavior: "smooth", block: "start" });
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
    const base = el.getBoundingClientRect().top;
    const tops = rendered.headings.flatMap((h) => {
      const heading = find(el, h.id);
      return heading ? [{ id: h.id, top: heading.getBoundingClientRect().top - base }] : [];
    });
    setActive(activeHeading(tops, 0, 16));
  }

  function mouseUp() {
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
      x: rect.left - box.left + el.scrollLeft,
      y: rect.bottom - box.top + el.scrollTop + 4,
    });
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
    <Button role="tab" aria-selected={doc === name} variant={doc === name ? "default" : "outline"} className="h-7 flex-1 px-1.5 text-xs" onClick={() => setShown(name)}>
      {label}
    </Button>
  );

  return (
    <div className="flex h-full flex-col">
      <header className="flex items-start gap-4 border-b bg-card px-5 py-3">
        <Button aria-label={backLabel === "Plans" ? "Back to the plans" : "Back to the Inbox"} onClick={onBack}>
          ← {backLabel}
        </Button>
        <div>
          <h2 className="mb-1 text-lg font-bold">{plan.title}</h2>
          <div className="flex flex-wrap items-center gap-3 text-[13px] text-muted-foreground">
            <span className="mono">{plan.short_id}</span>
            <Badge>{plan.state}</Badge>
            <span>
              by {plan.author.name || plan.author.email}
              {you && (
                <>
                  {" "}
                  <strong>(You)</strong>
                </>
              )}
            </span>
            {created && <span>created {created}</span>}
            {(plan.state === "in-review" || plan.state === "approved") && (
              <span>
                {plan.approvals} of {plan.required_approvals} approvals
              </span>
            )}
          </div>
        </div>
        <span className="flex-1" />
        {syncStatus && (
          <span className="self-center text-xs text-muted-foreground" role="status">
            {syncStatus}
          </span>
        )}
        {onRefresh && (
          <Button aria-label="Sync now" onClick={onRefresh}>
            ⟳
          </Button>
        )}
      </header>
      <div className="flex min-h-0 flex-1">
        <aside className="w-60 flex-none overflow-y-auto border-r p-3">
          <div className="mb-3 flex gap-1" role="tablist">
            {hasPlan && tab("plan", "Plan document")}
            {tab("intent", "Intent")}
          </div>
          <Outline headings={rendered.headings} active={active} onSelect={select} />
        </aside>
        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          <article ref={article} className="relative flex-1 overflow-y-auto px-8 pt-2 pb-16" onScroll={scrolled} onClick={click} onMouseUp={mouseUp}>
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
                  setAskTarget({ ref: selection.ref, quote: selection.quote });
                  setSelection(null);
                }}
              >
                Ask Claude
              </Button>
            )}
          </article>
          <ApproveBox plan={plan} onApprove={onApprove} onSubmit={onSubmit} />
        </div>
        <aside className="min-h-0 w-85 flex-none overflow-y-auto border-l bg-card">
          <Discussion
            messages={messages}
            refs={refs}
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
