<script lang="ts">
  import type { PlanDetail } from "./api";
  // ApproveBox holds the Gates of the Desktop app: submit for a draft
  // (ADR 0033) and approve for a plan in review (ADR 0027). bfc decides
  // through actions whether the viewer may take them now; the box only
  // follows it.
  let {
    plan,
    onapprove,
    onsubmit = async () => {},
  }: { plan: PlanDetail; onapprove: (note: string) => Promise<void>; onsubmit?: () => Promise<void> } = $props();

  const action = $derived(plan.actions?.find((a) => a.name === "approve"));
  const submitAction = $derived(plan.actions?.find((a) => a.name === "submit"));
  // Under Self-approval bfc lets the author approve their draft in one step,
  // which submits it too (ADR 0049).
  const oneStep = $derived(plan.state === "draft" && action?.allowed === true);
  // Only the plan author is told why a draft cannot be submitted (AC-2, AC-3).
  const viewerIsAuthor = $derived(plan.viewer.email.toLowerCase() === plan.author.email.toLowerCase());
  let note = $state("");
  let error = $state("");
  let busy = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    busy = true;
    error = "";
    try {
      await onsubmit();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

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

{#if plan.approvals_in_words?.length}
  <div class="words" role="note" aria-label="Approved in words">
    {#each plan.approvals_in_words as a}<div>Approved by {a.email} through {a.agent}: <q>{a.words}</q></div>{/each}
  </div>
{/if}
{#if plan.state === "draft" && submitAction && !oneStep}
  {#if submitAction.allowed}
    <form class="approve" aria-label="Submit this plan for review" onsubmit={submit}>
      <strong>Submit for review</strong>
      <div class="row">
        <span class="who">The Approvals the review needs come from the repository's config. Submitting as {plan.viewer.name} &lt;{plan.viewer.email}&gt;</span>
        <button type="submit" class="primary" disabled={busy}>Submit</button>
      </div>
      {#if error}<div class="error" role="alert">{error}</div>{/if}
    </form>
  {:else if viewerIsAuthor}
    <div class="blocked" role="note">You cannot submit this plan now: {submitAction.reason}</div>
  {/if}
{:else if (plan.state === "in-review" || oneStep) && action}
  {#if action.allowed}
    <form class="approve" aria-label="Approve this plan" onsubmit={approve}>
      <strong>Approve this plan</strong>
      <textarea bind:value={note} rows="2" placeholder="Note (optional)" aria-label="Note"></textarea>
      <div class="row">
        <span class="who">{oneStep ? "Approve submits the draft too. " : ""}Approving as {plan.viewer.name} &lt;{plan.viewer.email}&gt;</span>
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
  .words { padding: 8px 32px; border-top: 1px solid var(--border); color: var(--muted); font-size: 13px; }
  .blocked { padding: 8px 32px; border-top: 1px solid var(--border); color: var(--muted); font-size: 13px; white-space: pre-wrap; }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 8px; border-radius: 6px; font-size: 12px; white-space: pre-wrap; }
</style>
