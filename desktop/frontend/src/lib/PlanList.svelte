<script lang="ts">
  import type { Plan } from "./api";
  // PlanList lists the plans in the order bfc list --json gives them,
  // newest activity first.
  let { plans, onopen = () => {} }: { plans: Plan[]; onopen?: (id: string) => void } = $props();
</script>

{#if plans.length === 0}
  <p class="empty">This repository has no plans yet. Create one with <code>bfc new</code> or in the TUI.</p>
{:else}
  <table>
    <thead>
      <tr><th>ID</th><th>Title</th><th>State</th><th>Author</th></tr>
    </thead>
    <tbody>
      {#each plans as plan (plan.short_id)}
        <tr class="plan" tabindex="0" onclick={() => onopen(plan.short_id)} onkeydown={(e) => e.key === "Enter" && onopen(plan.short_id)}>
          <td class="mono">{plan.short_id}</td>
          <td>{plan.title}</td>
          <td><span class="state state-{plan.state}">{plan.state}</span></td>
          <td>{plan.author.name || plan.author.email}</td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  table { width: 100%; border-collapse: collapse; background: var(--panel); }
  th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--border); }
  th { color: var(--muted); font-weight: 600; }
  .empty { color: var(--muted); }
  tr.plan { cursor: pointer; }
  tr.plan:hover, tr.plan:focus { background: color-mix(in srgb, var(--accent) 8%, transparent); outline: none; }
  .state { padding: 1px 8px; border-radius: 10px; border: 1px solid var(--border); font-size: 12px; }
  .state-approved, .state-done { color: #1d7a3a; border-color: #1d7a3a; }
  .state-in-review { color: var(--accent); border-color: var(--accent); }
  .state-in-progress { color: #8a5a00; border-color: #8a5a00; }
  .state-closed { color: var(--muted); }
</style>
