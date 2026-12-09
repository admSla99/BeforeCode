<script lang="ts">
  import MessageItem from "./MessageItem.svelte";
  import Composer from "./Composer.svelte";
  import { threads, refLabel } from "./threads";
  import type { Message, Ref } from "./api";

  // Discussion is the panel next to the plan: every Thread with its
  // replies, and a box to comment on the plan or on the selected part.
  let {
    messages,
    refs,
    selectedRef = $bindable(""),
    onref,
    onsend,
    onreply,
  }: {
    messages: Message[];
    refs: Ref[];
    selectedRef?: string;
    onref: (ref: string) => void;
    onsend: (ref: string, body: string, to: string[]) => Promise<void>;
    onreply: (id: string, body: string, to: string[]) => Promise<void>;
  } = $props();

  const tree = $derived(threads(messages));
</script>

<section class="discussion" aria-label="Discussion">
  <h3>Discussion</h3>
  <div class="threads">
    {#if tree.length === 0}
      <p class="empty">Discuss this plan with your team and ask Claude about any part of it.</p>
    {:else}
      {#each tree as node (node.message.id)}
        <div class="thread"><MessageItem {node} {refs} {onref} {onreply} /></div>
      {/each}
    {/if}
  </div>
  <div class="new">
    {#if selectedRef}
      <div class="target">On <span class="mono">{refLabel(selectedRef, refs)}</span>
        <button class="clear" aria-label="Comment on the whole plan" onclick={() => (selectedRef = "")}>×</button></div>
    {:else}
      <div class="target muted">On the whole plan</div>
    {/if}
    <Composer placeholder="Comment" onsubmit={(body, to) => onsend(selectedRef, body, to)} />
  </div>
</section>

<style>
  .discussion { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  h3 { margin: 0; padding: 12px 14px 6px; font-size: 14px; }
  .threads { flex: 1; overflow-y: auto; padding: 0 14px; }
  .thread { border-bottom: 1px solid var(--border); }
  .empty { color: var(--muted); }
  .new { padding: 10px 14px; border-top: 1px solid var(--border); }
  .target { font-size: 12px; margin-bottom: 4px; }
  .muted { color: var(--muted); }
  .clear { padding: 0 6px; margin-left: 4px; font-size: 12px; }
</style>
