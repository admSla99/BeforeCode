<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { Service, openURL, type BfcStatus, type Plan, type PlanDetail, type SyncResult } from "./lib/api";
  import { syncText } from "./lib/sync";
  import PlanView from "./lib/PlanView.svelte";
  import BfcVersion from "./lib/BfcVersion.svelte";
  import PlanList from "./lib/PlanList.svelte";
  import ErrorMessage from "./lib/ErrorMessage.svelte";

  let status: BfcStatus | null = $state(null);
  let repository = $state("");
  let plans: Plan[] | null = $state(null);
  let error = $state("");
  let loading = $state(false);
  let current: PlanDetail | null = $state(null);
  let lastSync: SyncResult | null = $state(null);
  let now = $state(new Date());
  const syncStatus = $derived(syncText(lastSync, now));

  // reload re-reads the list and the open plan, keeping what is shown when
  // bfc fails (offline reading keeps working).
  async function reload() {
    if (!repository) return;
    try {
      plans = (await Service.Plans(repository)) ?? [];
      if (current) current = await Service.Plan(repository, current.short_id);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function onsend(ref: string, body: string, to: string[]) {
    if (!current) return;
    if (to.length) await Service.Ask(repository, current.short_id, to, ref, body);
    else await Service.Comment(repository, current.short_id, ref, body);
    await reload();
  }

  async function onreply(id: string, body: string, to: string[]) {
    await Service.Reply(repository, id, to, body);
    await reload();
  }

  async function refresh() {
    await Service.SyncNow(repository);
  }

  async function openPlan(id: string) {
    error = "";
    try {
      current = await Service.Plan(repository, id);
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function open(dir: string) {
    repository = dir;
    current = null;
    plans = null;
    error = "";
    loading = true;
    try {
      plans = (await Service.Plans(dir)) ?? [];
      void Service.OpenRepository(dir);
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
    Events.On("sync", (ev: { data: SyncResult }) => {
      const r = ev.data;
      if (r.repository !== repository) return;
      lastSync = r;
      if (r.changed) void reload();
    });
    window.addEventListener("focus", () => void Service.SetFocused(true));
    window.addEventListener("blur", () => void Service.SetFocused(false));
    setInterval(() => (now = new Date()), 5000);
    status = await Service.Bfc();
    const last = await Service.LastRepository();
    if (last && status.found) await open(last);
  });
</script>

{#if current}
  <PlanView plan={current} onback={() => (current = null)} {openURL} {onsend} {onreply} {syncStatus} onrefresh={refresh} />
{:else}
<header>
  <h1>BeforeCode</h1>
  <BfcVersion {status} />
  <span class="spacer"></span>
  {#if repository}<span class="muted" role="status">{syncStatus}</span>
    <button onclick={refresh} aria-label="Sync now">⟳</button>{/if}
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
    <PlanList {plans} onopen={openPlan} />
  {:else if status?.found}
    <p class="muted">Open a clone of a repository to see its plans.</p>
  {/if}
</main>
{/if}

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
