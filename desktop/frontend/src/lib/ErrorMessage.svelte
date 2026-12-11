<script lang="ts">
  // ErrorMessage shows bfc's own error text; the app keeps running.
  let { message }: { message: string } = $props();
</script>

<div class="error" role="alert">{message}</div>

<style>
  .error {
    padding: 10px 12px;
    border-radius: 6px;
    background: var(--error-bg);
    color: var(--error-text);
    white-space: pre-wrap;
  }
</style>
