<script lang="ts">
  import type { InboxData, InboxTask } from "./api";
  import FirstmateBox from "./FirstmateBox.svelte";
  import type { Exchange } from "./firstmate";
  // firstmate is the First mate's text box and its last exchange; without
  // it the Inbox only lists.
  let { inbox, onopen, firstmate }: { inbox: InboxData; onopen: (id: string) => void; firstmate?: { exchanges: Exchange[]; onsend: (text: string) => Promise<void>; onstop: () => Promise<void> } } = $props();
  const readyCount = $derived((inbox.findings?.length ?? 0) + (inbox.reviews?.length ?? 0) + (inbox.merges?.length ?? 0) + (inbox.questions?.length ?? 0));
  function holder(task: InboxTask): string {
    const p = task.holder;
    const name = p?.email.toLowerCase() === inbox.identity.email.toLowerCase() ? "you" : p?.name || p?.email || "";
    return name + (task.agent ? ` (${task.agent})` : "");
  }
</script>

{#if firstmate}<FirstmateBox exchanges={firstmate.exchanges} onsend={firstmate.onsend} onstop={firstmate.onstop} />{/if}
<section aria-labelledby="ready-for-you">
  <h2 id="ready-for-you">Ready for you ({readyCount || "nothing ready"})</h2>
  {#each inbox.findings as f}
    <button class="line" onclick={() => onopen(f.short_id)}><span class="kind">Finding</span><span class="mono">{f.short_id}</span><span>PR #{f.pr} · {f.criterion ? `${f.criterion} is not met` : `out of scope: ${f.out_of_scope}`} · {f.title}</span></button>
  {/each}
  {#each inbox.reviews as r}
    <button class="line" onclick={() => onopen(r.short_id)}><span class="kind">Review</span><span class="mono">{r.short_id}</span><span>{r.title}</span></button>
  {/each}
  {#each inbox.merges as m}
    <button class="line" onclick={() => onopen(m.short_id)}><span class="kind">Merge</span><span class="mono">{m.short_id}</span><span>PR #{m.pr} · {m.title}</span></button>
  {/each}
  {#each inbox.questions as q}
    <button class="line" onclick={() => onopen(q.short_id)}><span class="kind">Question</span><span class="mono">{q.short_id}</span><span>{q.body.split("\n")[0]} · {q.title}</span></button>
  {/each}
</section>
<section aria-labelledby="your-work">
  <h2 id="your-work">Your work ({(inbox.work.yours?.length ?? 0) || "nothing claimed"})</h2>
  {#each inbox.work.yours as p}
    <div class="work-plan">
      <button class="line" onclick={() => onopen(p.short_id)}><span class="mono">{p.short_id}</span><strong>{p.title}</strong><span class="muted">{(p.labels ?? []).join(" · ")} · {p.state}</span></button>
      <div class="tasks">
        {#if (p.done?.length ?? 0)}<p class="muted">Done ({(p.done?.length ?? 0)}) · {p.done?.[0]?.text}</p>{/if}
        {#if (p.now?.length ?? 0)}<p class="stage">Now</p>{/if}
        {#each p.now as task}
          <button class="line" onclick={() => onopen(p.short_id)}><span class="mono">{task.id}</span><span>{task.text}</span><span class="muted">claimed · {holder(task)}</span></button>
        {/each}
        {#if (p.next?.length ?? 0)}<p class="muted">Next ({(p.next?.length ?? 0)}) · {(p.next ?? []).map(t => t.text).join(" → ")}</p>{/if}
      </div>
    </div>
  {/each}
</section>
<section aria-labelledby="ready-for-agent">
  <h2 id="ready-for-agent">Ready for an agent ({(inbox.work.ready?.length ?? 0) || "nothing ready"})</h2>
  {#each inbox.work.ready as r}
    <button class="line" onclick={() => onopen(r.short_id)}><span class="mono">{r.short_id}</span><span class="mono">{r.task.id}</span><span>{r.task.text}</span></button>
  {/each}
</section>
<section aria-labelledby="paused">
  <h2 id="paused">Paused ({(inbox.work.paused?.length ?? 0) || "nothing paused"})</h2>
  {#each inbox.work.paused as p}
    <button class="line" onclick={() => onopen(p.short_id)}><span class="mono">{p.short_id}</span><span class="mono">{p.task.id}</span><span>{p.task.text} · by {holder(p.task)}{p.note ? ` · ${p.note}` : ""}</span></button>
  {/each}
</section>
{#if inbox.work.alone}<footer class="muted">Working alone</footer>{/if}

<style>
  section { margin-bottom: 20px; }
  h2 { font-size: 14px; font-weight: 600; color: var(--muted); border-bottom: 1px solid var(--border); padding-bottom: 8px; margin: 0 0 6px; }
  .line { display: flex; align-items: baseline; flex-wrap: wrap; gap: 10px; width: 100%; text-align: left; padding: 8px 10px; background: var(--panel); border: 0; border-radius: 3px; color: var(--text); }
  .line:hover, .line:focus-visible { background: color-mix(in srgb, var(--accent) 8%, var(--panel)); outline: 2px solid var(--accent); outline-offset: -2px; }
  .kind { min-width: 65px; color: var(--accent); }
  .tasks { border-left: 2px solid var(--border); margin: 4px 0 12px 18px; padding-left: 12px; }
  p { margin: 8px 10px; }
  .stage { font-weight: 600; }
  .muted { color: var(--muted); }
  footer { font-size: 13px; padding: 8px 0; }
</style>
