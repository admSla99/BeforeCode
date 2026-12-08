<script lang="ts">
  import { onMount } from "svelte";
  import { Service, type BfcStatus, type Plan } from "./lib/api";
  import BfcVersion from "./lib/BfcVersion.svelte";
  import PlanList from "./lib/PlanList.svelte";
  import ErrorMessage from "./lib/ErrorMessage.svelte";

  let status: BfcStatus | null = $state(null);
  let repository = $state("");
  let plans: Plan[] | null = $state(null);
  let error = $state("");
  let loading = $state(false);

  async function open(dir: string) {
    repository = dir;
    plans = null;
    error = "";
    loading = true;
    try {
      plans = (await Service.Plans(dir)) ?? [];
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      loading = false;
    }
  }

  async function choose() {
    try {
      const dir = await Service.ChooseRepository();
      if (dir) await open(dir);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  onMount(async () => {
    status = await Service.Bfc();
    const last = await Service.LastRepository();
    if (last && status.found) await open(last);
  });
</script>

<header>
  <h1>BeforeCode</h1>
  <BfcVersion {status} />
  <span class="spacer"></span>
  <button class="primary" onclick={choose} disabled={!status?.found}>Open repository…</button>
</header>

<main>
  {#if repository}
    <p class="repo mono">{repository}</p>
  {/if}
  {#if error}
    <ErrorMessage message={error} />
  {:else if loading}
    <p class="muted">Loading plans…</p>
  {:else if plans}
    <PlanList {plans} />
  {:else if status?.found}
    <p class="muted">Open a clone of a repository to see its plans.</p>
  {/if}
</main>

<style>
  header {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 10px 20px;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
  }
  h1 { font-size: 16px; margin: 0; }
  .spacer { flex: 1; }
  main { padding: 16px 20px; }
  .repo { color: var(--muted); margin: 0 0 12px; }
  .muted { color: var(--muted); }
</style>
