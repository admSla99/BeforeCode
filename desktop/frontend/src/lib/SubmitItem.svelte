<script lang="ts">
  import type { InboxPlan } from "./api";
  // A draft the developer wrote that waits only for them to submit it
  // (#265). Where bfc says so (oneStep, under Self-approval) one Approve
  // submits and approves it (ADR 0049). A draft submitted from this item
  // offers Approve next: inReview says the plan is in review and the
  // developer may approve it now.
  // Approve takes no note here; the plan view's box takes one. Both are
  // Gates the person takes in the app, never the First mate (ADR 0011).
  let { plan, inReview, oneStep = false, onopen, onsubmit, onapprove }: { plan: InboxPlan; inReview: boolean; oneStep?: boolean; onopen: (id: string) => void; onsubmit: (id: string) => Promise<void>; onapprove: (id: string) => Promise<void> } = $props();
  const approves = $derived(inReview || oneStep);
  let error = $state("");
  let busy = $state(false);

  async function run(f: () => Promise<void>) {
    busy = true;
    error = "";
    try {
      await f();
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="item" role="group" aria-label={`${approves ? "Approve" : "Submit"} ${plan.short_id}`}>
  <button class="line" onclick={() => onopen(plan.short_id)}><span class="kind">{inReview ? "Review" : oneStep ? "Approve" : "Submit"}</span><span class="mono">{plan.short_id}</span><span>{plan.title} · {inReview ? "submitted; under Self-approval you approve it" : oneStep ? "Grill finished, plan.md valid; Approve submits it too" : "Grill finished, plan.md valid"}</span></button>
  {#if approves}
    <button class="primary" disabled={busy} onclick={() => void run(() => onapprove(plan.short_id))}>Approve</button>
  {:else}
    <button class="primary" disabled={busy} onclick={() => void run(() => onsubmit(plan.short_id))}>Submit</button>
  {/if}
  {#if error}<div class="error" role="alert">{error}</div>{/if}
</div>

<style>
  .item { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; background: var(--panel); border-radius: 3px; padding-right: 10px; margin-bottom: 4px; }
  .line { flex: 1; display: flex; align-items: baseline; flex-wrap: wrap; gap: 10px; text-align: left; padding: 8px 10px; background: transparent; border: 0; color: var(--text); }
  .line:hover, .line:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
  .kind { min-width: 65px; color: var(--accent); }
  .error { flex-basis: 100%; color: var(--error-text); background: var(--error-bg); padding: 6px 8px; border-radius: 6px; font-size: 12px; white-space: pre-wrap; margin: 0 0 8px 85px; }
</style>
