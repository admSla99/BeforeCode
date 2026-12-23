import type { TurnEvent } from "@shared/types";

/** The Claude turn of the open plan, as the Thread shows it. */
export interface Turn {
  question: string;
  status: "running" | "failed";
  text: string;
  error: string;
  missingClaude: boolean;
  installURL: string;
}

/**
 * applyTurn folds a turn event into the turn shown: started and text make
 * it running with the streamed lines; failed keeps the error for Retry;
 * answered and stopped end it (a stopped Question stays open).
 */
export function applyTurn(turn: Turn | null, ev: TurnEvent): Turn | null {
  switch (ev.kind) {
    case "started":
      return { question: ev.question, status: "running", text: "", error: "", missingClaude: false, installURL: "" };
    case "text": {
      const t = turn && turn.question === ev.question ? turn : { question: ev.question, status: "running" as const, text: "", error: "", missingClaude: false, installURL: "" };
      return { ...t, text: t.text ? `${t.text}\n${ev.text}` : ev.text };
    }
    case "failed":
      return { question: ev.question, status: "failed", text: turn?.text ?? "", error: ev.error, missingClaude: ev.missingClaude, installURL: ev.installURL };
    case "answered":
    case "stopped":
      return null;
    default:
      return turn;
  }
}

/** What the Thread can do with Claude; one object, passed down the tree. */
export interface ClaudeActions {
  turn: Turn | null;
  answer: (question: string) => Promise<void>;
  stop: () => Promise<void>;
  askAgain: (messageID: string, body: string) => Promise<void>;
}

/** quoteBody puts the selected text as a Markdown blockquote above text. */
export function quoteBody(quote: string, text: string): string {
  const q = quote.trim();
  if (!q) return text;
  return q.split(/\r?\n/).map((l) => `> ${l}`.trimEnd()).join("\n") + "\n\n" + text;
}

const targets = "h1[id], h2[id], h3[id], h4[id], h5[id], h6[id], li.criterion";

/**
 * nearestRef is the ref of the heading or criterion of plan.md at or
 * above node in the rendered document, among refs; "" (the whole plan)
 * when there is none. In the Intent it is intent.md: no ref names a part
 * of the Intent.
 */
export function nearestRef(article: HTMLElement, node: Node, doc: "plan" | "intent", refs: { ref: string }[]): string {
  if (doc === "intent") return "intent.md";
  let found = "";
  for (const el of article.querySelectorAll<HTMLElement>(targets)) {
    const before = el.contains(node) || (el.compareDocumentPosition(node) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
    if (!before) break;
    const ref = `plan.md#${el.id}`;
    if (refs.some((r) => r.ref === ref)) found = ref;
  }
  return found;
}
