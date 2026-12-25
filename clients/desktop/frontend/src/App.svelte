<script lang="ts">
  import { onMount } from "svelte";
  import ConfirmDialog from "./lib/components/ConfirmDialog.svelte";
  import Icon from "./lib/components/Icon.svelte";
  import Spinner from "./lib/components/Spinner.svelte";
  import Toast from "./lib/components/Toast.svelte";
  import { app, init, navigate, type Screen } from "./lib/store.svelte";
  import Builds from "./screens/Builds.svelte";
  import Home from "./screens/Home.svelte";
  import Logs from "./screens/Logs.svelte";
  import Scenarios from "./screens/Scenarios.svelte";
  import Settings from "./screens/Settings.svelte";
  import Sources from "./screens/Sources.svelte";

  const screens = {
    home: { title: "Home", component: Home },
    sources: { title: "Sources", component: Sources },
    builds: { title: "Builds", component: Builds },
    scenarios: { title: "Scenarios", component: Scenarios },
    logs: { title: "Logs", component: Logs },
    settings: { title: "Settings", component: Settings },
  };

  const Current = $derived(screens[app.screen].component);

  onMount(init);

  $effect(() => {
    const theme = app.prefs?.theme;
    if (theme === "light" || theme === "dark") document.documentElement.dataset.theme = theme;
    else delete document.documentElement.dataset.theme;
  });
</script>

<div class="layout">
  <nav aria-label="Screens">
    <strong>anysub</strong>
    {#each Object.entries(screens) as [id, screen] (id)}
      <button type="button" aria-current={app.screen === id ? "page" : undefined}
        onclick={() => navigate(id as Screen)}>
        <Icon name={id as Screen} />
        {screen.title}
      </button>
    {/each}
  </nav>
  <main>
    {#if app.loaded}<Current />{:else}<Spinner />{/if}
  </main>
</div>

{#if app.question}
  <ConfirmDialog {...app.question} onanswer={app.question.answer} />
{/if}
<Toast />

<style>
  .layout { display: flex; height: 100%; }
  nav {
    width: 200px;
    flex: none;
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 12px 8px;
    border-right: 1px solid var(--border);
    background: var(--surface);
  }
  strong { padding: 4px 8px 12px; font-size: 18px; }
  nav button {
    display: flex;
    align-items: center;
    gap: 8px;
    font: inherit;
    color: var(--text);
    background: none;
    border: 0;
    border-radius: 6px;
    padding: 8px;
    text-align: left;
    cursor: pointer;
  }
  nav button[aria-current] { background: var(--bg); color: var(--accent); font-weight: 600; }
  main { flex: 1; min-width: 0; overflow: auto; padding: 16px; display: flex; flex-direction: column; }
</style>
