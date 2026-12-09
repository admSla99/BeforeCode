<script lang="ts">
  import MessageItem from "./MessageItem.svelte";
  import Composer from "./Composer.svelte";
  import { render } from "./markdown";
  import { ago, questionStatus, refLabel, refState, type Node } from "./threads";
  import type { Ref } from "./api";

  // MessageItem shows one Message and, nested, the replies to it.
  let {
    node,
    refs,
    onref,
    onreply,
  }: {
    node: Node;
    refs: Ref[];
    onref: (ref: string) => void;
    onreply: (id: string, body: string, to: string[]) => Promise<void>;
  } = $props();

  const m = $derived(node.message);
  const status = $derived(questionStatus(m));
  const refShown = $derived(refState(m.ref, refs));
  const by = $derived(m.agent ? `AI · ${m.agent}` : m.author.name || m.author.email);
  let replying = $state(false);
</script>

<div class="message" class:question={status !== ""} class:open={status === "open"} data-id={m.id}>
  <div class="head">
    <strong>{by}</strong>
    <span class="time" title={m.at}>{ago(m.at)}</span>
    {#if m.to && m.to.length}<span class="to">to {m.to.join(", ")}</span>{/if}
    {#if status}<span class="status status-{status}">{status}</span>{/if}
  </div>
  {#if m.ref}
    <button class="chip" class:stale={refShown === "stale"} disabled={refShown !== "current"}
      title={refShown === "stale" ? "This part is no longer in the plan" : "Show in the document"}
      onclick={() => onref(m.ref)}>{refLabel(m.ref, refs)}{#if refShown === "stale"} (stale){/if}</button>
  {/if}
  <div class="body">{@html render(m.body).html}</div>
  {#if m.options && m.options.length}
    <ul class="options">
      {#each m.options as o (o)}
        <li class:recommended={o === m.recommended}>{o}{#if o === m.recommended} <span class="rec">recommended</span>{/if}</li>
      {/each}
    </ul>
  {/if}
  {#if m.skipped_by}<div class="skip">Skipped by {m.skipped_by.name || m.skipped_by.email}</div>{/if}
  {#if replying}
    <Composer placeholder="Reply" submitLabel="Reply" oncancel={() => (replying = false)}
      onsubmit={async (body, to) => { await onreply(m.id, body, to); replying = false; }} />
  {:else}
    <button class="link" onclick={() => (replying = true)}>Reply</button>
  {/if}
  {#if node.replies.length}
    <div class="replies">
      {#each node.replies as r (r.message.id)}
        <MessageItem node={r} {refs} {onref} {onreply} />
      {/each}
    </div>
  {/if}
</div>

<style>
  .message { padding: 8px 0 4px; }
  .message.open > .head strong { color: var(--accent); }
  .head { display: flex; gap: 8px; align-items: baseline; flex-wrap: wrap; font-size: 12px; }
  .time, .to { color: var(--muted); }
  .status { font-size: 11px; padding: 0 6px; border-radius: 8px; border: 1px solid var(--border); }
  .status-open { color: #fff; background: var(--accent); border-color: var(--accent); font-weight: 600; }
  .status-answered { color: #1d7a3a; border-color: #1d7a3a; }
  .status-skipped { color: var(--muted); }
  .chip { font-size: 11px; padding: 1px 8px; margin: 4px 0; border-radius: 10px; font-family: var(--mono); }
  .chip.stale { text-decoration: line-through; }
  .body :global(p) { margin: 4px 0; }
  .options { margin: 4px 0; padding-left: 18px; font-size: 13px; }
  .recommended { font-weight: 600; }
  .rec { font-size: 11px; color: var(--accent); }
  .skip { color: var(--muted); font-size: 12px; }
  .link { border: none; background: none; padding: 0; color: var(--accent); font-size: 12px; }
  .replies { margin-left: 12px; padding-left: 10px; border-left: 2px solid var(--border); }
</style>
