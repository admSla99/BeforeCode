<script lang="ts">
  import type { PlanDetail } from "./api";
  import { render, withoutFrontMatter, activeHeading } from "./markdown";
  import Outline from "./Outline.svelte";
  import Discussion from "./Discussion.svelte";
  import ApproveBox from "./ApproveBox.svelte";
  import { counts } from "./threads";
  import { tick } from "svelte";
  import { nearestRef, type ClaudeActions } from "./claude";

  // PlanView shows one plan for reading: header, the Plan document or the
  // Intent, and an outline. Nothing here edits the plan.
  let {
    plan,
    onback,
    backLabel = "Plans",
    openURL,
    onsend = async () => {},
    onreply = async () => {},
    syncStatus = "",
    onrefresh,
    claude = { turn: null, answer: async () => {}, stop: async () => {}, askAgain: async () => {} },
    onaskclaude = async () => {},
    onapprove = async () => {},
    onsubmit = async () => {},
  }: {
    plan: PlanDetail;
    onback: () => void;
    backLabel?: string;
    openURL: (url: string) => void;
    onsend?: (ref: string, body: string, to: string[]) => Promise<void>;
    onreply?: (id: string, body: string, to: string[]) => Promise<void>;
    syncStatus?: string;
    onrefresh?: () => void;
    claude?: ClaudeActions;
    onaskclaude?: (ref: string, body: string) => Promise<void>;
    onapprove?: (note: string) => Promise<void>;
    onsubmit?: () => Promise<void>;
  } = $props();

  let askTarget: { ref: string; quote: string } | null = $state(null);
  // The "Ask Claude" button over a text selection in the document.
  let selectionAsk: { ref: string; quote: string; x: number; y: number } | null = $state(null);

  function onmouseup() {
    const sel = window.getSelection();
    const text = sel?.toString().trim() ?? "";
    if (!sel || !text || !scroller || sel.rangeCount === 0 || !scroller.contains(sel.anchorNode)) {
      selectionAsk = null;
      return;
    }
    const range = sel.getRangeAt(0);
    const rect = range.getBoundingClientRect();
    const box = scroller.getBoundingClientRect();
    selectionAsk = {
      ref: nearestRef(scroller, range.startContainer, doc, refs),
      quote: text,
      x: rect.left - box.left + scroller.scrollLeft,
      y: rect.bottom - box.top + scroller.scrollTop + 4,
    };
  }

  let selectedRef = $state("");
  const messages = $derived(plan.messages ?? []);
  const refs = $derived(plan.refs ?? []);

  type Doc = "plan" | "intent";
  let shown: Doc = $state("plan");
  const hasPlan = $derived(plan.plan !== null && plan.plan !== undefined);
  const doc: Doc = $derived(hasPlan ? shown : "intent");
  const rendered = $derived(
    doc === "plan" ? render(plan.plan ?? "", plan.acceptance_criteria ?? []) : render(withoutFrontMatter(plan.intent)),
  );
  const you = $derived(!!plan.viewer?.email && plan.viewer.email.toLowerCase() === plan.author.email.toLowerCase());
  const created = $derived(plan.created ? new Date(plan.created).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" }) : "");

  let scroller: HTMLElement | undefined = $state();
  let active = $state("");
  $effect(() => {
    active = rendered.headings[0]?.id ?? "";
  });

  function onscroll() {
    if (!scroller) return;
    const base = scroller.getBoundingClientRect().top;
    const tops = rendered.headings
      .map((h) => ({ id: h.id, el: scroller!.querySelector(`[id="${CSS.escape(h.id)}"]`) as HTMLElement | null }))
      .filter((h) => h.el)
      .map((h) => ({ id: h.id, top: h.el!.getBoundingClientRect().top - base }));
    active = activeHeading(tops, 0, 16);
  }

  // Each heading and criterion of plan.md gets the number of its Messages
  // and a "Comment on this" button; the ids are those of refs.
  $effect(() => {
    const n = counts(messages);
    const el = scroller;
    if (!el || doc !== "plan") return;
    void rendered;
    el.querySelectorAll(".msg-count, .comment-on, .ask-on").forEach((x) => x.remove());
    for (const target of el.querySelectorAll<HTMLElement>("h1[id], h2[id], h3[id], h4[id], h5[id], h6[id], li.criterion")) {
      const ref = `plan.md#${target.id}`;
      if (!refs.some((r) => r.ref === ref)) continue;
      const c = n.get(ref);
      if (c) {
        const badge = document.createElement("span");
        badge.className = "msg-count";
        badge.title = `${c} Message${c === 1 ? "" : "s"}`;
        badge.textContent = String(c);
        target.appendChild(badge);
      }
      const b = document.createElement("button");
      b.className = "comment-on";
      b.dataset.commentRef = ref;
      b.textContent = "Comment on this";
      target.appendChild(b);
      const a = document.createElement("button");
      a.className = "ask-on";
      a.dataset.askRef = ref;
      a.textContent = "Ask Claude";
      target.appendChild(a);
    }
  });

  // showRef shows the part of the plan a Message points at.
  async function showRef(ref: string) {
    if (ref === "intent.md") {
      shown = "intent";
      return;
    }
    if (!ref.startsWith("plan.md")) return;
    shown = "plan";
    await tick();
    const id = ref.slice("plan.md#".length);
    if (id) select(id);
  }

  function select(id: string) {
    const el = scroller?.querySelector(`[id="${CSS.escape(id)}"]`) as HTMLElement | null;
    el?.scrollIntoView({ behavior: "smooth", block: "start" });
    active = id;
  }

  // Links: external ones open in the system browser, in-document ones
  // scroll; nothing navigates the app's own window.
  function onclick(e: MouseEvent) {
    const askOn = (e.target as HTMLElement).closest<HTMLElement>("[data-ask-ref]");
    if (askOn) {
      askTarget = { ref: askOn.dataset.askRef ?? "", quote: "" };
      return;
    }
    const commentOn = (e.target as HTMLElement).closest<HTMLElement>("[data-comment-ref]");
    if (commentOn) {
      selectedRef = commentOn.dataset.commentRef ?? "";
      return;
    }
    const a = (e.target as HTMLElement).closest("a");
    if (!a) return;
    e.preventDefault();
    const href = a.getAttribute("href") ?? "";
    if (a.dataset.external === "true") openURL(href);
    else if (href.startsWith("#")) select(decodeURIComponent(href.slice(1)));
  }
</script>

<div class="view">
  <header>
    <button onclick={onback} aria-label={backLabel === "Plans" ? "Back to the plans" : "Back to the Inbox"}>← {backLabel}</button>
    <div class="title">
      <h2>{plan.title}</h2>
      <div class="meta">
        <span class="mono">{plan.short_id}</span>
        <span class="state state-{plan.state}">{plan.state}</span>
        <span>by {plan.author.name || plan.author.email}{#if you} <strong>(You)</strong>{/if}</span>
        {#if created}<span>created {created}</span>{/if}
        {#if plan.state === "in-review" || plan.state === "approved"}<span class="approvals">{plan.approvals} of {plan.required_approvals} approvals</span>{/if}
      </div>
    </div>
    <span class="spacer"></span>
    {#if syncStatus}<span class="sync" role="status">{syncStatus}</span>{/if}
    {#if onrefresh}<button onclick={onrefresh} aria-label="Sync now">⟳</button>{/if}
  </header>
  <div class="body">
    <aside>
      <div class="switch" role="tablist">
        {#if hasPlan}
          <button role="tab" aria-selected={doc === "plan"} class:on={doc === "plan"} onclick={() => (shown = "plan")}>Plan document</button>
        {/if}
        <button role="tab" aria-selected={doc === "intent"} class:on={doc === "intent"} onclick={() => (shown = "intent")}>Intent</button>
      </div>
      <Outline headings={rendered.headings} {active} onselect={select} />
    </aside>
    <!-- Clicks only reach links, which the keyboard follows too. -->
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
    <div class="main">
    <article class="doc" bind:this={scroller} {onscroll} {onclick} {onmouseup}>
      {@html rendered.html}
      {#if selectionAsk}
        <button class="selection-ask" style:left="{selectionAsk.x}px" style:top="{selectionAsk.y}px"
          onmousedown={(e) => e.preventDefault()}
          onclick={(e) => { e.stopPropagation(); askTarget = { ref: selectionAsk!.ref, quote: selectionAsk!.quote }; selectionAsk = null; }}>Ask Claude</button>
      {/if}
    </article>
    <ApproveBox {plan} {onapprove} {onsubmit} />
    </div>
    <aside class="panel">
      <Discussion {messages} {refs} bind:selectedRef bind:askTarget onref={showRef} {onsend} {onreply} {claude} {onaskclaude} />
    </aside>
  </div>
</div>

<style>
  .view { display: flex; flex-direction: column; height: 100%; }
  header { display: flex; gap: 16px; align-items: flex-start; padding: 12px 20px; border-bottom: 1px solid var(--border); background: var(--panel); }
  h2 { margin: 0 0 4px; font-size: 18px; }
  .meta { display: flex; gap: 12px; color: var(--muted); font-size: 13px; align-items: center; }
  .state { padding: 1px 8px; border-radius: 10px; border: 1px solid var(--border); font-size: 12px; }
  .spacer { flex: 1; }
  .sync { color: var(--muted); font-size: 12px; align-self: center; }
  .panel { width: 340px; flex: none; border-left: 1px solid var(--border); background: var(--panel); min-height: 0; }
  .doc :global(.msg-count) { margin-left: 8px; font-size: 11px; padding: 0 6px; border-radius: 8px; background: var(--accent); color: #fff; vertical-align: middle; font-family: var(--mono); }
  .doc { position: relative; }
  .selection-ask { position: absolute; z-index: 2; font-size: 12px; padding: 2px 8px; background: var(--accent); color: #fff; border-color: var(--accent); }
  .doc :global(.ask-on) { margin-left: 4px; font-size: 11px; padding: 0 6px; opacity: 0; vertical-align: middle; }
  .doc :global(:hover > .ask-on), .doc :global(.ask-on:focus) { opacity: 1; }
  .doc :global(.comment-on) { margin-left: 8px; font-size: 11px; padding: 0 6px; opacity: 0; vertical-align: middle; }
  .doc :global(:hover > .comment-on), .doc :global(.comment-on:focus) { opacity: 1; }
  .body { display: flex; flex: 1; min-height: 0; }
  aside { width: 240px; flex: none; padding: 12px; border-right: 1px solid var(--border); overflow-y: auto; }
  .switch { display: flex; gap: 4px; margin-bottom: 12px; }
  .switch button { flex: 1; padding: 4px 6px; font-size: 12px; }
  .switch button.on { background: var(--accent); border-color: var(--accent); color: #fff; }
  .main { flex: 1; display: flex; flex-direction: column; min-width: 0; min-height: 0; }
  .doc { flex: 1; overflow-y: auto; padding: 8px 32px 64px; line-height: 1.55; }
  .doc :global(pre) { background: var(--bg); padding: 10px; border-radius: 6px; overflow-x: auto; }
  .doc :global(code) { font-family: var(--mono); font-size: 13px; }
  .doc :global(table) { border-collapse: collapse; }
  .doc :global(th), .doc :global(td) { border: 1px solid var(--border); padding: 4px 8px; }
  .doc :global(li.criterion) { list-style: none; margin: 6px 0 6px -20px; padding: 6px 10px; border-left: 3px solid var(--accent); background: color-mix(in srgb, var(--accent) 7%, transparent); border-radius: 4px; }
  .doc :global(.criterion-id) { font-family: var(--mono); font-weight: 700; color: var(--accent); margin-right: 8px; }
  .doc :global(li.criterion p) { display: inline; margin: 0; }
</style>
