<script lang="ts">
  import MessageItem from "./MessageItem.svelte";
  import Composer from "./Composer.svelte";
  import { threads, refLabel } from "./threads";
  import type { Message, Ref } from "./api";
  import { quoteBody, type ClaudeActions } from "./claude";

  // Discussion is the panel next to the plan: every Thread with its
  // replies, and a box to comment on the plan or on the selected part.
  let {
    messages,
    refs,
    selectedRef = $bindable(""),
    onref,
    onsend,
    onreply,
    claude,
    askTarget = $bindable(null),
    onaskclaude,
  }: {
    messages: Message[];
    refs: Ref[];
    selectedRef?: string;
    onref: (ref: string) => void;
    onsend: (ref: string, body: string, to: string[]) => Promise<void>;
    onreply: (id: string, body: string, to: string[]) => Promise<void>;
    claude: ClaudeActions;
    askTarget?: { ref: string; quote: string } | null;
    onaskclaude: (ref: string, body: string) => Promise<void>;
  } = $props();
  const busy = $derived(claude.turn?.status === "running" ? "Claude is answering another Question on this plan." : "");

  const tree = $derived(threads(messages));
</script>

<section class="discussion" aria-label="Discussion">
  <h3>Discussion</h3>
  <div class="threads">
    {#if tree.length === 0}
      <p class="empty">Discuss this plan with your team and ask Claude about any part of it.</p>
    {:else}
      {#each tree as node (node.message.id)}
        <div class="thread"><MessageItem {node} {refs} {onref} {onreply} {claude} /></div>
      {/each}
    {/if}
  </div>
  {#if askTarget}
    <div class="new ask-claude" aria-label="Ask Claude">
      <div class="target">Ask Claude about <span class="mono">{askTarget.ref ? refLabel(askTarget.ref, refs) : "the whole plan"}</span>
        <button class="clear" aria-label="Cancel asking Claude" onclick={() => (askTarget = null)}>×</button></div>
      {#if askTarget.quote}<blockquote class="quote">{askTarget.quote}</blockquote>{/if}
      <Composer placeholder="Your question to Claude" submitLabel="Ask Claude" showAsk={false} disabledReason={busy}
        onsubmit={async (body) => { const t = askTarget!; await onaskclaude(t.ref, quoteBody(t.quote, body)); askTarget = null; }} />
    </div>
  {/if}
  <div class="new">
    <button class="ask-plan" disabled={!!busy} title={busy} onclick={() => (askTarget = { ref: "", quote: "" })}>Ask Claude about the plan</button>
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
  .ask-plan { font-size: 12px; margin-bottom: 8px; }
  .quote { margin: 4px 0 6px; padding: 4px 8px; border-left: 3px solid var(--border); color: var(--muted); font-size: 12px; max-height: 80px; overflow-y: auto; white-space: pre-wrap; }
  .clear { padding: 0 6px; margin-left: 4px; font-size: 12px; }
</style>
