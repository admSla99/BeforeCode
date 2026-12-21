<script lang="ts">
  import type { FirstmateTurn } from "./api";
  // The log of bfc firstmate log --json, oldest turn first: what the
  // developer said, the reply, and in a fold what the First mate did.
  let { turns }: { turns: FirstmateTurn[] } = $props();
  function when(at: string): string {
    const d = new Date(at);
    return isNaN(d.getTime()) ? at : d.toLocaleString();
  }
</script>

<section aria-label="Conversation with the First mate">
  {#each turns as t}
    <article class="turn">
      <p class="when muted">{when(t.at)}</p>
      <p class="mine">{t.message}</p>
      {#if t.reply}<p class="reply">{t.reply}</p>{/if}
      {#if t.error}<p class="error" role="alert">{t.error}</p>{/if}
      {#if t.events?.some((e) => e.kind === "text" || e.kind === "tool_use")}
        <details>
          <summary>What it did</summary>
          <ul>
            {#each t.events.filter((e) => e.kind === "text" || e.kind === "tool_use") as e}
              <li>{e.kind === "tool_use" ? `ran ${e.tool}` : e.text}</li>
            {/each}
          </ul>
        </details>
      {/if}
    </article>
  {:else}
    <p class="muted">No conversation yet. Write to the First mate on the Inbox.</p>
  {/each}
</section>

<style>
  .turn { border-bottom: 1px solid var(--border); padding: 10px 0; }
  p { margin: 4px 0; white-space: pre-wrap; }
  .when { font-size: 12px; }
  .mine { background: color-mix(in srgb, var(--accent) 10%, var(--panel)); border-radius: 6px; padding: 6px 10px; }
  .reply { border-left: 2px solid var(--accent); padding-left: 10px; }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 10px; border-radius: 6px; }
  .muted { color: var(--muted); }
  details { color: var(--muted); }
</style>
