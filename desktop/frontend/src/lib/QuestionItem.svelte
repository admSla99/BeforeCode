<script lang="ts">
  import type { InboxQuestion } from "./api";
  // A Question to the developer, decided in the Inbox (#265): each option
  // is one click that records it, the recommended one marked and none
  // picked beforehand; a field takes an answer of their own. Skip shows
  // only on a Grill Question, the only kind bfc reply --skip takes. A Grill
  // Question says Grill, not its author: the agent asked it as the
  // developer, so its author is the developer themself.
  let { question, onopen, onanswer, onskip }: { question: InboxQuestion; onopen: (id: string) => void; onanswer: (id: string, body: string) => Promise<void>; onskip: (id: string) => Promise<void> } = $props();
  let text = $state("");
  let error = $state("");
  let busy = $state(false);

  async function run(f: () => Promise<void>) {
    busy = true;
    error = "";
    try {
      await f();
      text = "";
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }
  function own(e: Event) {
    e.preventDefault();
    const body = text.trim();
    if (body) void run(() => onanswer(question.id, body));
  }
</script>

<div class="item" role="group" aria-label={`Question in ${question.short_id}`}>
  <button class="line" onclick={() => onopen(question.short_id)}><span class="kind">Question</span><span class="mono">{question.short_id}</span><span>{question.title} · {question.grill ? "Grill" : `from ${question.author.name || question.author.email}`}</span></button>
  <p class="body">{question.body}</p>
  {#if question.options?.length}
    <div class="choices" role="group" aria-label="Choices">
      {#each question.options as option}
        <button class="choice" disabled={busy} onclick={() => void run(() => onanswer(question.id, option))}>{option}{#if option === question.recommended}<span class="recommended">recommended</span>{/if}</button>
      {/each}
    </div>
  {/if}
  <form class="own" onsubmit={own}>
    <input bind:value={text} placeholder="Your own answer" aria-label="Your own answer" disabled={busy} />
    <button type="submit" disabled={busy || !text.trim()}>Answer</button>
    {#if question.grill}<button type="button" disabled={busy} onclick={() => void run(() => onskip(question.id))}>Skip</button>{/if}
  </form>
  {#if error}<div class="error" role="alert">{error}</div>{/if}
</div>

<style>
  .item { background: var(--panel); border-radius: 3px; padding-bottom: 8px; margin-bottom: 4px; }
  .line { display: flex; align-items: baseline; flex-wrap: wrap; gap: 10px; width: 100%; text-align: left; padding: 8px 10px; background: transparent; border: 0; color: var(--text); }
  .line:hover, .line:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
  .kind { min-width: 65px; color: var(--accent); }
  .body { margin: 0 10px 8px 85px; white-space: pre-wrap; }
  .choices { display: flex; flex-wrap: wrap; gap: 6px; margin: 0 10px 8px 85px; }
  .choice { display: inline-flex; align-items: baseline; gap: 6px; }
  .recommended { font-size: 11px; color: var(--accent); border: 1px solid var(--accent); border-radius: 8px; padding: 0 6px; }
  .own { display: flex; gap: 6px; margin: 0 10px 0 85px; }
  input { flex: 1; font: inherit; padding: 4px 8px; border: 1px solid var(--border); border-radius: 6px; background: var(--panel); color: var(--text); }
  .error { color: var(--error-text); background: var(--error-bg); padding: 6px 8px; border-radius: 6px; font-size: 12px; white-space: pre-wrap; margin: 6px 10px 0 85px; }
</style>
