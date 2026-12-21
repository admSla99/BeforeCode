<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { Service, openURL, type BfcStatus, type Plan, type PlanDetail, type SyncResult, type InboxData, type FirstmateEvent, type FirstmateTurn } from "./lib/api";
  import { applyFirstmate, type Exchange } from "./lib/firstmate";
  import type { Decide } from "./lib/decide";
  import Conversation from "./lib/Conversation.svelte";
  import { syncText } from "./lib/sync";
  import { applyTurn, type ClaudeActions, type Turn } from "./lib/claude";
  import type { TurnEvent } from "./lib/api";
  import PlanView from "./lib/PlanView.svelte";
  import BfcVersion from "./lib/BfcVersion.svelte";
  import Inbox from "./lib/Inbox.svelte";
  import PlanList from "./lib/PlanList.svelte";
  import ErrorMessage from "./lib/ErrorMessage.svelte";

  let status: BfcStatus | null = $state(null);
  let repository = $state("");
  let plans: Plan[] | null = $state(null);
  let inbox: InboxData | null = $state(null);
  let tab: "inbox" | "plans" | "conversation" = $state("inbox");
  let exchanges: Exchange[] = $state([]);
  let conversation: FirstmateTurn[] = $state([]);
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
      const [nextPlans, nextInbox] = await Promise.all([Service.Plans(repository), Service.Inbox(repository)]);
      plans = nextPlans ?? [];
      inbox = nextInbox;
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

  async function loadConversation() {
    try {
      conversation = (await Service.FirstmateLog(repository)) ?? [];
    } catch (e) {
      error = e instanceof Error ? e.message : String(e);
    }
  }

  async function showConversation() {
    tab = "conversation";
    await loadConversation();
  }

  const firstmate = {
    get exchanges() { return exchanges; },
    onsend: async (text: string) => { await Service.SendToFirstmate(repository, text); },
    onstop: async () => { await Service.StopFirstmate(); },
  };

  // The Inbox decides its own items (#265); each write reloads the Inbox
  // either way, so an item follows the plan's new state, and the service
  // wakes the First mate after it.
  let submitted: string[] = $state([]);
  async function thenReload(f: () => Promise<unknown>) {
    try {
      await f();
    } finally {
      await reload();
    }
  }
  const decide: Decide = {
    get submitted() { return submitted; },
    answer: (id, body) => thenReload(() => Service.AnswerQuestion(repository, id, body)),
    skip: (id) => thenReload(() => Service.SkipQuestion(repository, id)),
    submit: (id) => thenReload(async () => { await Service.Submit(repository, id); submitted = [...submitted, id]; }),
    approve: (id) => thenReload(() => Service.Approve(repository, id, "")),
  };

  let turn: Turn | null = $state(null);
  const claude: ClaudeActions = $derived({
    turn,
    answer: async (q: string) => { if (current) await Service.Answer(repository, current.short_id, q); },
    stop: async () => { if (current) await Service.StopAnswer(current.short_id); },
    askAgain: async (id: string, body: string) => {
      if (!current) return;
      await Service.AskClaudeAgain(repository, current.short_id, id, body);
      await reload();
    },
  });

  async function onaskclaude(ref: string, body: string) {
    if (!current) return;
    await Service.AskClaude(repository, current.short_id, ref, body);
    await reload();
  }

  // onapprove approves through bfc; on a refusal the plan reloads too, so
  // the box follows the current rules, and the error stays in the box.
  async function onapprove(note: string) {
    if (!current) return;
    try {
      await Service.Approve(repository, current.short_id, note);
    } finally {
      await reload();
    }
  }

  // onsubmit sends the draft to review through bfc (ADR 0033); the plan
  // reloads either way, so the box follows the new state: under
  // self-approval the author sees Approve next.
  async function onsubmit() {
    if (!current) return;
    try {
      await Service.Submit(repository, current.short_id);
    } finally {
      await reload();
    }
  }

  // Leaving the plan view stops its turn (AC-8).
  async function back() {
    if (current) await Service.StopAnswer(current.short_id);
    turn = null;
    current = null;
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
    inbox = null;
    exchanges = [];
    conversation = [];
    submitted = [];
    tab = "inbox";
    error = "";
    loading = true;
    try {
      await reload();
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
    Events.On("turn", (ev: { data: TurnEvent }) => {
      const e = ev.data;
      if (!current || e.plan !== current.short_id) return;
      turn = applyTurn(turn, e);
      if (e.kind === "answered" || e.kind === "stopped") void reload();
    });
    Events.On("firstmate", (ev: { data: FirstmateEvent }) => {
      const e = ev.data;
      if (e.repository !== repository) return;
      exchanges = applyFirstmate(exchanges, e);
      // A turn may have written plans, and its turn is in the log.
      if (e.kind === "answered" || e.kind === "failed" || e.kind === "stopped") {
        void reload();
        if (tab === "conversation") void loadConversation();
      }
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
  <PlanView plan={current} onback={back} backLabel={tab === "inbox" ? "Inbox" : "Plans"} {openURL} {onsend} {onreply} {syncStatus} onrefresh={refresh} {claude} {onaskclaude} {onapprove} {onsubmit} />
{:else}
<header>
  <h1>BeforeCode</h1>
  <BfcVersion {status} />
  {#if repository}
    <nav aria-label="Repository views">
      <button class:active={tab === "inbox"} aria-current={tab === "inbox" ? "page" : undefined} onclick={() => tab = "inbox"}>Inbox</button>
      <button class:active={tab === "plans"} aria-current={tab === "plans" ? "page" : undefined} onclick={() => tab = "plans"}>Plans</button>
      <button class:active={tab === "conversation"} aria-current={tab === "conversation" ? "page" : undefined} onclick={showConversation}>Conversation</button>
    </nav>
  {/if}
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
    <p class="muted">Loading repository…</p>
  {:else if plans}
    {#if tab === "inbox" && inbox}
      <Inbox {inbox} onopen={openPlan} {firstmate} {decide} />
    {:else if tab === "conversation"}
      <Conversation turns={conversation} />
    {:else}
      <PlanList {plans} onopen={openPlan} />
    {/if}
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
  nav { display: flex; gap: 4px; }
  nav button { border: 0; background: transparent; }
  nav button.active { color: var(--accent); border-bottom: 2px solid var(--accent); border-radius: 0; }
  h1 { font-size: 16px; margin: 0; }
  .spacer { flex: 1; }
  main { padding: 16px 20px; }
  .repo { color: var(--muted); margin: 0 0 12px; }
  .muted { color: var(--muted); }
</style>
