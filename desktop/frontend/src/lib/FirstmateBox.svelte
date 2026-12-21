<script lang="ts">
  import { working, type Exchange } from "./firstmate";
  // The First mate's text box: Enter sends, Shift+Enter breaks the line.
  // The box stays usable during a turn; a message sent then waits in the
  // queue of the app. Only the last exchange shows: the developer's
  // message and, when the turn ends, the reply under it; while it runs,
  // only that it works, never its text or tools.
  let { exchanges, onsend, onstop }: { exchanges: Exchange[]; onsend: (text: string) => Promise<void>; onstop: () => Promise<void> } = $props();
  let text = $state("");
  let error = $state("");
  const last = $derived(exchanges.at(-1));
  const busy = $derived(working(exchanges));

  async function send() {
    const message = text.trim();
    if (!message) return;
    text = "";
    error = "";
    try {
      await onsend(message);
    } catch (e) {
      text = message;
      error = e instanceof Error ? e.message : String(e);
    }
  }
  function keydown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      void send();
    }
  }
</script>

<section class="firstmate" aria-label="First mate">
  <textarea bind:value={text} onkeydown={keydown} rows="2" placeholder="Tell the First mate what you want (Enter sends)" aria-label="Message to the First mate"></textarea>
  {#if error}<div class="error" role="alert">{error}</div>{/if}
  {#if last}
    <div class="exchange">
      {#if last.message}<p class="mine">{last.message}</p>{/if}
      {#if last.status === "answered"}
        <p class="reply" aria-label="First mate's reply">{last.reply}</p>
      {:else if last.status === "failed"}
        <p class="error" role="alert">{last.error}</p>
      {:else if last.status === "stopped"}
        <p class="muted">Stopped.</p>
      {:else if last.status === "queued" && !busy}
        <p class="muted">Waiting for its turn…</p>
      {/if}
    </div>
  {/if}
  {#if busy}
    <p class="muted working" role="status">First mate is working… <button onclick={() => void onstop()}>Stop</button></p>
  {:else if last?.status === "queued"}
    <span class="sr-only" role="status">Queued</span>
  {/if}
</section>

<style>
  .firstmate { margin-bottom: 20px; display: flex; flex-direction: column; gap: 6px; }
  textarea { font: inherit; padding: 8px 10px; border: 1px solid var(--border); border-radius: 6px; background: var(--panel); color: var(--text); resize: vertical; }
  .exchange p { margin: 4px 0; white-space: pre-wrap; }
  .mine { background: color-mix(in srgb, var(--accent) 10%, var(--panel)); border-radius: 6px; padding: 6px 10px; align-self: flex-end; }
  .reply { border-left: 2px solid var(--accent); padding-left: 10px; }
  .muted { color: var(--muted); }
  .working { margin: 0; display: flex; align-items: center; gap: 10px; }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 10px; border-radius: 6px; margin: 0; white-space: pre-wrap; }
  .sr-only { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
