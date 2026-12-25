<script lang="ts">
  import { Clipboard } from "@wailsio/runtime";
  import { Session } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import EmptyState from "../lib/components/EmptyState.svelte";
  import { app } from "../lib/store.svelte";
  import { success } from "../lib/toasts.svelte";

  let filter = $state("");
  let output = $state<HTMLPreElement>();
  // Scrolling up pauses the following; scrolling to the end resumes it.
  let following = true;

  const lines = $derived.by(() => {
    const needle = filter.trim().toLowerCase();
    return needle ? app.logs.filter((line) => line.toLowerCase().includes(needle)) : app.logs;
  });
  const text = $derived(lines.join("\n"));

  $effect(() => {
    void text;
    if (output && following) output.scrollTop = output.scrollHeight;
  });

  function scrolled() {
    if (output) following = output.scrollHeight - output.scrollTop - output.clientHeight < 4;
  }

  async function copy() {
    if (await call(() => Clipboard.SetText(app.logs.join("\n")))) success("Logs copied");
  }

  async function clear() {
    if (await call(() => Session.ClearLogs())) app.logs = [];
  }
</script>

<div class="screen full">
  <div class="row">
    <h1 class="grow">Logs</h1>
    <input type="search" placeholder="Filter..." aria-label="Filter logs" bind:value={filter} />
    <Button disabled={!app.logs.length} onclick={copy}>Copy all</Button>
    <Button disabled={!app.logs.length} onclick={clear}>Clear</Button>
  </div>
  {#if !app.logs.length}
    <EmptyState message="No output yet. Start a build on Home." />
  {:else if !lines.length}
    <EmptyState message="No line matches. Change the filter." />
  {:else}
    <!-- svelte-ignore a11y_no_noninteractive_tabindex (the keyboard scrolls the output) -->
    <pre class="card" tabindex="0" aria-label="Output of the proxy core" bind:this={output} onscroll={scrolled}>{text}</pre>
  {/if}
</div>

<style>
  .full { flex: 1; min-height: 0; }
  pre { flex: 1; min-height: 0; overflow: auto; }
</style>
