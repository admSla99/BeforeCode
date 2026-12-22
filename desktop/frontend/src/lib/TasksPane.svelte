<script lang="ts">
  import type { Work } from "./api";
  import { completed, groups, plansOf, stateWords, stepTitle, stepWords, taskWords, waitsFor, type Group } from "./work";
  // TasksPane shows the work of all plans beside every view (#294): what
  // waits, what is worked on, what nobody has started and what is done. It
  // only reads: a click opens a plan and Copy copies its command. open says
  // whether the pane or its narrow rail shows; over puts it over the content.
  let { work, error = "", now = new Date(), open, over = false, onopen, onshow, onhide, oncopy }: {
    work: Work | null; error?: string; now?: Date; open: boolean; over?: boolean;
    onopen: (id: string) => void; onshow: () => void; onhide: () => void; oncopy: (text: string) => Promise<void>;
  } = $props();

  // What the person folded or unfolded, else the default. A plan starts at
  // the default again when it moves to another group.
  let groupFolds: Partial<Record<Group, boolean>> = $state({});
  let planFolds: Record<string, boolean> = $state({});
  let copied = $state("");
  let hide: HTMLButtonElement | undefined = $state();

  const shown = $derived(groups.map((g) => ({ ...g, folds: g.folded, folded: groupFolds[g.id] ?? g.folded, plans: plansOf(work, g.id) })).filter((g) => g.plans.length));
  const waiting = $derived(plansOf(work, "you").length);
  const working = $derived(plansOf(work, "working").length);
  const problem = $derived(error.includes('unknown command "work"') ? "This bfc cannot show the work of the plans. Update it with bfc update." : error);

  const planFolded = (group: Group, id: string) => planFolds[`${group} ${id}`] ?? group !== "working";

  async function copy(id: string, command: string) {
    await oncopy(command);
    copied = id;
    setTimeout(() => { if (copied === id) copied = ""; }, 2000);
  }

  // Over the content the pane took the place of what had the focus.
  $effect(() => { if (open && over) hide?.focus(); });
</script>

{#if !open || over}
  <button class="rail" inert={open} onclick={onshow} aria-expanded={open} aria-label="Show the Tasks pane: {waiting} waiting for you, {working} working">
    <span class="rail-title">Tasks</span>
    <span class="number" class:you={waiting > 0} title="Waiting for you">{waiting}</span>
    <span class="rail-word">for you</span>
    <span class="number" class:on={working > 0} title="Working">{working}</span>
    <span class="rail-word">working</span>
  </button>
{/if}
{#if open}
  <aside class="pane" class:over aria-label="Tasks">
    <header>
      <h2>Tasks</h2>
      <button class="small" bind:this={hide} onclick={onhide}>Hide</button>
    </header>
    <div class="groups">
      {#if problem}<p class="error" role="alert">{problem}</p>{/if}
      {#if !work && !error}<p class="muted">Loading the work…</p>{/if}
      {#if work && !shown.length}<p class="muted">No plans to work on.</p>{/if}
      {#each shown as g (g.id)}
        <section aria-label={g.title}>
          {#if g.folds}
            <h3><button class="fold" aria-expanded={!g.folded} onclick={() => (groupFolds[g.id] = !g.folded)}><span class="chevron" aria-hidden="true">{g.folded ? "▸" : "▾"}</span>{g.title} ({g.plans.length})</button></h3>
          {:else}
            <h3>{g.title} ({g.plans.length})</h3>
          {/if}
          {#if !g.folded}
            {#each g.plans as p (p.short_id)}
              {@const folded = planFolded(g.id, p.short_id)}
              <article class="group-{g.id}">
                <div class="head">
                  <button class="plan" onclick={() => onopen(p.short_id)}><span class="mono">{p.short_id}</span> {p.title}</button>
                  {#if p.tasks?.length}
                    <button class="small mono" aria-expanded={!folded} aria-label="{completed(p)} Tasks completed" title={folded ? "Show the Tasks" : "Hide the Tasks"} onclick={() => (planFolds[`${g.id} ${p.short_id}`] = !folded)}>{completed(p)}</button>
                  {/if}
                </div>
                {#if g.id === "backlog"}<p class="muted">{stateWords(p)}</p>{/if}
                {#if g.id === "others"}<p class="muted">Waits for {waitsFor(p, work!.viewer)}</p>{/if}
                {#if p.phase}
                  <p>{p.phase.message}</p>
                  {#if p.phase.command}
                    <div class="command"><code>{p.phase.command}</code><button class="small" aria-label="Copy {p.phase.command}" onclick={() => copy(p.short_id, p.phase!.command)}>{copied === p.short_id ? "Copied" : "Copy"}</button></div>
                  {/if}
                {/if}
                {#if !folded}
                  <ul aria-label="Tasks of {p.short_id}">
                    {#each p.tasks ?? [] as t (t.id)}
                      <li class="state-{t.state}"><span class="mono">{t.id}</span> <span class="text">{t.text.split("\n")[0]}</span><span class="words">{taskWords(t, work!.viewer, now)}</span></li>
                    {/each}
                    {#each p.steps ?? [] as s (s.step)}
                      <li class="step state-{s.state}"><span class="text">{stepTitle(s)}</span><span class="words">{stepWords(s)}</span></li>
                    {/each}
                  </ul>
                {/if}
              </article>
            {/each}
          {/if}
        </section>
      {/each}
    </div>
  </aside>
{/if}

<style>
  .rail { display: flex; flex-direction: column; align-items: center; gap: 2px; width: 56px; flex: none; padding: 12px 0; border: 0; border-left: 1px solid var(--border); border-radius: 0; background: var(--panel); }
  .rail:hover { background: color-mix(in srgb, var(--accent) 8%, var(--panel)); }
  .rail-title { font-weight: 600; font-size: 13px; }
  .rail-word { font-size: 11px; color: var(--muted); }
  .number { margin-top: 12px; min-width: 24px; padding: 1px 6px; border-radius: 12px; border: 1px solid var(--border); font-family: var(--mono); }
  .number.you { background: var(--accent); border-color: var(--accent); color: var(--panel); }
  .number.on { border-color: var(--accent); color: var(--accent); }
  .pane { display: flex; flex-direction: column; width: 340px; flex: none; min-height: 0; border-left: 1px solid var(--border); background: var(--panel); }
  .pane.over { position: absolute; top: 0; right: 0; bottom: 0; z-index: 5; box-shadow: -8px 0 24px rgb(0 0 0 / 0.25); }
  header { display: flex; align-items: center; justify-content: space-between; padding: 10px 14px; border-bottom: 1px solid var(--border); }
  h2 { font-size: 15px; margin: 0; }
  .groups { flex: 1; overflow-y: auto; padding: 4px 14px 24px; }
  h3 { font-size: 12px; font-weight: 600; color: var(--muted); margin: 16px 0 6px; }
  .fold { border: 0; padding: 2px 0; background: transparent; color: inherit; font-weight: inherit; }
  .chevron { display: inline-block; width: 14px; }
  article { padding: 8px 0 10px; border-top: 1px solid var(--border); }
  .head { display: flex; align-items: flex-start; gap: 8px; }
  .plan { flex: 1; min-width: 0; padding: 0; border: 0; background: transparent; text-align: left; font-weight: 600; overflow-wrap: anywhere; }
  .plan:hover { color: var(--accent); }
  .plan .mono { font-weight: 400; font-size: 12px; color: var(--muted); }
  .small { padding: 1px 8px; font-size: 12px; }
  p { margin: 4px 0; font-size: 13px; overflow-wrap: anywhere; }
  .muted { color: var(--muted); }
  .error { padding: 6px 8px; border-radius: 4px; background: var(--error-bg); color: var(--error-text); }
  .command { display: flex; align-items: center; gap: 8px; margin-top: 6px; }
  .command code { flex: 1; min-width: 0; font-size: 12px; padding: 3px 6px; background: var(--bg); border-radius: 4px; overflow-wrap: anywhere; }
  ul { list-style: none; margin: 8px 0 0; padding: 0; }
  li { padding: 5px 0 5px 10px; border-left: 2px solid var(--border); font-size: 13px; }
  li .mono { font-size: 12px; color: var(--muted); }
  li.state-claimed, li.state-working { border-left-color: var(--accent); }
  li.state-completed, li.state-passed, li.state-merged { border-left-color: #1d7a3a; }
  li.state-paused, li.state-blocked { border-left-color: #b26a00; }
  .text { display: inline; overflow-wrap: anywhere; }
  li.state-completed .text { color: var(--muted); }
  .words { display: block; font-size: 12px; color: var(--muted); }
</style>
