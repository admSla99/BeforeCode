<script lang="ts">
  import type { BfcStatus } from "./api";
  // BfcVersion shows the bfc version, or that bfc was not found and where
  // to get it.
  let { status }: { status: BfcStatus | null } = $props();
</script>

{#if status === null}
  <span class="muted">Looking for bfc…</span>
{:else if status.found}
  <span class="muted">bfc {status.version}</span>
{:else}
  <span class="missing" role="alert">
    {status.error}
    Install it as the <a href={status.installURL} target="_blank" rel="noreferrer">BeforeCode README</a> says, then restart the app.
  </span>
{/if}

<style>
  .muted { color: var(--muted); }
  .missing { color: var(--error-text); }
</style>
