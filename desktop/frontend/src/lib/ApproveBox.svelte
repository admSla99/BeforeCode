<script lang="ts">
  import type { PlanDetail } from "./api";
  // ApproveBox ends a review: the only Gate of the Desktop app (ADR 0027).
  // bfc decides through actions whether the viewer may approve now; the
  // box only follows it.
  let { plan, onapprove }: { plan: PlanDetail; onapprove: (note: string) => Promise<void> } = $props();

  const action = $derived(plan.actions?.find((a) => a.name === "approve"));
  let note = $state("");
  let error = $state("");
  let busy = $state(false);

  async function approve(e: Event) {
    e.preventDefault();
    busy = true;
    error = "";
    try {
      await onapprove(note.trim());
      note = "";
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

{#if plan.state === "in-review" && action}
  {#if action.allowed}
    <form class="approve" aria-label="Approve this plan" onsubmit={approve}>
      <strong>Approve this plan</strong>
      <textarea bind:value={note} rows="2" placeholder="Note (optional)" aria-label="Note"></textarea>
      <div class="row">
        <span class="who">Approving as {plan.viewer.name} &lt;{plan.viewer.email}&gt;</span>
        <button type="submit" class="primary" disabled={busy}>Approve</button>
      </div>
      {#if error}<div class="error" role="alert">{error}</div>{/if}
    </form>
  {:else}
    <div class="blocked" role="note">You cannot approve this plan now: {action.reason}</div>
  {/if}
{/if}

<style>
  .approve { display: flex; flex-direction: column; gap: 6px; padding: 10px 32px; border-top: 1px solid var(--border); background: var(--panel); }
  textarea { font: inherit; padding: 6px 8px; border: 1px solid var(--border); border-radius: 6px; background: var(--panel); color: var(--text); resize: vertical; }
  .row { display: flex; align-items: center; gap: 12px; }
  .who { flex: 1; color: var(--muted); font-size: 12px; }
  .blocked { padding: 8px 32px; border-top: 1px solid var(--border); color: var(--muted); font-size: 13px; white-space: pre-wrap; }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 8px; border-radius: 6px; font-size: 12px; white-space: pre-wrap; }
</style>
