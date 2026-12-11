<script lang="ts">
  import type { PlanDetail } from "./api";
  import { render, withoutFrontMatter, activeHeading } from "./markdown";
  import Outline from "./Outline.svelte";

  // PlanView shows one plan for reading: header, the Plan document or the
  // Intent, and an outline. Nothing here edits the plan.
  let { plan, onback, openURL }: { plan: PlanDetail; onback: () => void; openURL: (url: string) => void } = $props();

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

  function select(id: string) {
    const el = scroller?.querySelector(`[id="${CSS.escape(id)}"]`) as HTMLElement | null;
    el?.scrollIntoView({ behavior: "smooth", block: "start" });
    active = id;
  }

  // Links: external ones open in the system browser, in-document ones
  // scroll; nothing navigates the app's own window.
  function onclick(e: MouseEvent) {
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
    <button onclick={onback} aria-label="Back to the plans">← Plans</button>
    <div class="title">
      <h2>{plan.title}</h2>
      <div class="meta">
        <span class="mono">{plan.short_id}</span>
        <span class="state state-{plan.state}">{plan.state}</span>
        <span>by {plan.author.name || plan.author.email}{#if you} <strong>(You)</strong>{/if}</span>
        {#if created}<span>created {created}</span>{/if}
      </div>
    </div>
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
    <article class="doc" bind:this={scroller} {onscroll} {onclick}>
      {@html rendered.html}
    </article>
  </div>
</div>

<style>
  .view { display: flex; flex-direction: column; height: 100%; }
  header { display: flex; gap: 16px; align-items: flex-start; padding: 12px 20px; border-bottom: 1px solid var(--border); background: var(--panel); }
  h2 { margin: 0 0 4px; font-size: 18px; }
  .meta { display: flex; gap: 12px; color: var(--muted); font-size: 13px; align-items: center; }
  .state { padding: 1px 8px; border-radius: 10px; border: 1px solid var(--border); font-size: 12px; }
  .body { display: flex; flex: 1; min-height: 0; }
  aside { width: 240px; flex: none; padding: 12px; border-right: 1px solid var(--border); overflow-y: auto; }
  .switch { display: flex; gap: 4px; margin-bottom: 12px; }
  .switch button { flex: 1; padding: 4px 6px; font-size: 12px; }
  .switch button.on { background: var(--accent); border-color: var(--accent); color: #fff; }
  .doc { flex: 1; overflow-y: auto; padding: 8px 32px 64px; line-height: 1.55; }
  .doc :global(pre) { background: var(--bg); padding: 10px; border-radius: 6px; overflow-x: auto; }
  .doc :global(code) { font-family: var(--mono); font-size: 13px; }
  .doc :global(table) { border-collapse: collapse; }
  .doc :global(th), .doc :global(td) { border: 1px solid var(--border); padding: 4px 8px; }
  .doc :global(li.criterion) { list-style: none; margin: 6px 0 6px -20px; padding: 6px 10px; border-left: 3px solid var(--accent); background: color-mix(in srgb, var(--accent) 7%, transparent); border-radius: 4px; }
  .doc :global(.criterion-id) { font-family: var(--mono); font-weight: 700; color: var(--accent); margin-right: 8px; }
  .doc :global(li.criterion p) { display: inline; margin: 0; }
</style>
