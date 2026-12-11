<script lang="ts">
  import { addressees } from "./threads";
  // Composer writes a comment or a reply. An error from bfc is shown under
  // the box and the text stays.
  let {
    placeholder,
    submitLabel = "Comment",
    onsubmit,
    oncancel,
    showAsk = true,
    disabledReason = "",
  }: {
    placeholder: string;
    submitLabel?: string;
    onsubmit: (body: string, to: string[]) => Promise<void>;
    oncancel?: () => void;
    showAsk?: boolean;
    disabledReason?: string;
  } = $props();

  let body = $state("");
  let ask = $state("");
  let error = $state("");
  let busy = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    if (!body.trim() || busy) return;
    busy = true;
    error = "";
    try {
      await onsubmit(body, addressees(ask));
      body = "";
      ask = "";
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<form class="composer" onsubmit={submit}>
  <textarea bind:value={body} {placeholder} rows="3" aria-label={placeholder}></textarea>
  {#if showAsk}<input bind:value={ask} placeholder="Ask (optional): email addresses" aria-label="Ask" />{/if}
  {#if disabledReason}<div class="reason">{disabledReason}</div>{/if}
  {#if error}<div class="error" role="alert">{error}</div>{/if}
  <div class="buttons">
    {#if oncancel}<button type="button" onclick={oncancel}>Cancel</button>{/if}
    <button type="submit" class="primary" disabled={busy || !body.trim() || !!disabledReason}>{ask.trim() ? "Ask" : submitLabel}</button>
  </div>
</form>

<style>
  .composer { display: flex; flex-direction: column; gap: 6px; }
  textarea, input { font: inherit; padding: 6px 8px; border: 1px solid var(--border); border-radius: 6px; background: var(--panel); color: var(--text); resize: vertical; }
  input { font-size: 12px; }
  .buttons { display: flex; justify-content: flex-end; gap: 6px; }
  .reason { color: var(--muted); font-size: 12px; }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 8px; border-radius: 6px; font-size: 12px; white-space: pre-wrap; }
</style>
