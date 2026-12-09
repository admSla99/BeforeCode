<script lang="ts">
  import MessageItem from "./MessageItem.svelte";
  import Composer from "./Composer.svelte";
  import { render } from "./markdown";
  import { ago, questionStatus, refLabel, refState, type Node } from "./threads";
  import type { Ref } from "./api";
  import type { ClaudeActions } from "./claude";

  // MessageItem shows one Message and, nested, the replies to it.
  let {
    node,
    refs,
    onref,
    onreply,
    claude,
  }: {
    node: Node;
    refs: Ref[];
    onref: (ref: string) => void;
    onreply: (id: string, body: string, to: string[]) => Promise<void>;
    claude: ClaudeActions;
  } = $props();

  const m = $derived(node.message);
  const status = $derived(questionStatus(m));
  const refShown = $derived(refState(m.ref, refs));
  const by = $derived(m.agent ? `AI · ${m.agent}` : m.author.name || m.author.email);
  let replying = $state(false);
  let askingAgain = $state(false);
  const turn = $derived(claude.turn && claude.turn.question === m.id ? claude.turn : null);
  const busy = $derived(claude.turn?.status === "running" ? "Claude is answering another Question on this plan." : "");
  const toAI = $derived(!!m.to && m.to.includes("ai"));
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
  {#if turn && turn.status === "running"}
    <div class="turn" role="status">
      <div class="answering">Claude is answering…</div>
      {#if turn.text}<pre class="stream">{turn.text}</pre>{/if}
      <button onclick={() => claude.stop()}>Stop</button>
    </div>
  {:else if turn && turn.status === "failed"}
    <div class="turn failed" role="alert">
      {#if turn.missingClaude}
        Claude Code is not installed. <a href={turn.installURL} target="_blank" rel="noreferrer">Install Claude Code</a>, then try again.
      {:else}
        {turn.error}
      {/if}
      <button onclick={() => claude.answer(m.id)}>Retry</button>
    </div>
  {:else if toAI && status === "open"}
    <button class="link" disabled={!!busy} title={busy} onclick={() => claude.answer(m.id)}>Answer with Claude</button>
  {/if}
  {#if m.agent}
    {#if askingAgain}
      <Composer placeholder="Ask Claude again" submitLabel="Ask Claude" showAsk={false} disabledReason={busy} oncancel={() => (askingAgain = false)}
        onsubmit={async (body) => { await claude.askAgain(m.id, body); askingAgain = false; }} />
    {:else}
      <button class="link" disabled={!!busy} title={busy} onclick={() => (askingAgain = true)}>Ask Claude again</button>
    {/if}
  {/if}
  {#if replying}
    <Composer placeholder="Reply" submitLabel="Reply" oncancel={() => (replying = false)}
      onsubmit={async (body, to) => { await onreply(m.id, body, to); replying = false; }} />
  {:else}
    <button class="link" onclick={() => (replying = true)}>Reply</button>
  {/if}
  {#if node.replies.length}
    <div class="replies">
      {#each node.replies as r (r.message.id)}
        <MessageItem node={r} {refs} {onref} {onreply} {claude} />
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
  .turn { margin: 6px 0; padding: 6px 8px; border-radius: 6px; background: var(--bg); font-size: 12px; }
  .turn.failed { color: var(--error-text); background: var(--error-bg); }
  .answering { color: var(--accent); font-weight: 600; }
  .stream { white-space: pre-wrap; font-size: 12px; margin: 4px 0; max-height: 160px; overflow-y: auto; }
  .link + .link { margin-left: 10px; }
  .replies { margin-left: 12px; padding-left: 10px; border-left: 2px solid var(--border); }
</style>
