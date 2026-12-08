<script lang="ts">
  import type { Heading } from "./markdown";
  // Outline lists the headings of the shown document, indented by level;
  // the heading in view is highlighted.
  let { headings, active, onselect }: { headings: Heading[]; active: string; onselect: (id: string) => void } = $props();
  const top = $derived(Math.min(...headings.map((h) => h.level)));
</script>

<nav aria-label="Outline">
  <ul>
    {#each headings as h (h.id)}
      <li style:padding-left="{(h.level - top) * 12}px">
        <a href="#{h.id}" class:active={h.id === active} aria-current={h.id === active ? "location" : undefined}
          onclick={(e) => { e.preventDefault(); onselect(h.id); }}>{h.text}</a>
      </li>
    {/each}
  </ul>
</nav>

<style>
  ul { list-style: none; margin: 0; padding: 0; }
  li { margin: 2px 0; }
  a { display: block; padding: 3px 8px; border-radius: 4px; color: var(--muted); text-decoration: none; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  a:hover { color: var(--text); }
  a.active { color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, transparent); font-weight: 600; }
</style>
