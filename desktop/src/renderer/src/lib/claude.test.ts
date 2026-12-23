import { describe, expect, it } from "vitest";
import { applyTurn, nearestRef, quoteBody } from "./claude";
import { render as renderMarkdown } from "./markdown";
import type { TurnEvent } from "@shared/types";

const ev = (kind: TurnEvent["kind"], over: Partial<TurnEvent> = {}): TurnEvent => ({ plan: "bfc-1aaa", question: "01Q", kind, text: "", error: "", missingClaude: false, installURL: "", reply: null, ...over });

describe("applyTurn", () => {
  // AC-3, AC-4, AC-5
  it("follows a turn", () => {
    let t = applyTurn(null, ev("started"));
    t = applyTurn(t, ev("text", { text: "Reading." }));
    t = applyTurn(t, ev("text", { text: "Writing." }));
    expect(t).toMatchObject({ question: "01Q", status: "running", text: "Reading.\nWriting." });
    expect(applyTurn(t, ev("answered"))).toBeNull();
    expect(applyTurn(t, ev("stopped"))).toBeNull();
    expect(applyTurn(t, ev("failed", { error: "rate limited" }))).toMatchObject({ status: "failed", error: "rate limited" });
  });
});

const refs = [{ label: "## Context", ref: "plan.md#context" }, { label: "## Acceptance criteria", ref: "plan.md#acceptance-criteria" }, { label: "AC-1: It works.", ref: "plan.md#AC-1" }];

describe("quoteBody and nearestRef", () => {
  // AC-2: the selection as a blockquote at the top of the body.
  it("quotes the selection", () => {
    expect(quoteBody("Stripe only.\nNo PayPal.", "Why?")).toBe("> Stripe only.\n> No PayPal.\n\nWhy?");
    expect(quoteBody("  ", "Why?")).toBe("Why?");
  });

  // AC-2: the ref of the nearest heading or criterion above.
  it("finds the heading or criterion above a node", () => {
    const article = document.createElement("article");
    article.innerHTML = renderMarkdown("Intro text.\n\n## Context\n\nCards fail.\n\n## Acceptance criteria\n\n- AC-1: It works well.\n", ["AC-1"]).html;
    const textIn = (s: string) => {
      const walker = document.createTreeWalker(article, NodeFilter.SHOW_TEXT);
      for (let n = walker.nextNode(); n; n = walker.nextNode()) if (n.textContent?.includes(s)) return n;
      throw new Error(s);
    };
    expect(nearestRef(article, textIn("Intro"), "plan", refs)).toBe("");
    expect(nearestRef(article, textIn("Cards fail"), "plan", refs)).toBe("plan.md#context");
    expect(nearestRef(article, textIn("It works well"), "plan", refs)).toBe("plan.md#AC-1");
    expect(nearestRef(article, textIn("Cards fail"), "intent", refs)).toBe("intent.md");
  });
});
