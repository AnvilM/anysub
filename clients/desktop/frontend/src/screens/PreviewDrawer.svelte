<script lang="ts">
  import { Clipboard } from "@wailsio/runtime";
  import { onMount } from "svelte";
  import type { Cancellable } from "../lib/api";
  import { call } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import Drawer from "../lib/components/Drawer.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import Spinner from "../lib/components/Spinner.svelte";
  import WarningList from "../lib/components/WarningList.svelte";
  import { success } from "../lib/toasts.svelte";
  import type { PreviewResult } from "../lib/types";

  let {
    title,
    load,
    onclose,
  }: { title: string; load: () => Cancellable<PreviewResult>; onclose: () => void } = $props();

  let result = $state<PreviewResult | null>(null);
  let tab = $state<"Outbounds" | "Config">("Outbounds");
  let revealed = $state(false);

  onMount(() => {
    const request = load();
    void call(() => request).then((value) => {
      if (value) result = value;
      else onclose();
    });
    return () => request.cancel();
  });

  async function copy() {
    const config = result?.config ?? "";
    if (await call(() => Clipboard.SetText(config))) success("Config copied");
  }
</script>

<Drawer {title} {onclose}>
  <div class="row" role="tablist">
    {#each ["Outbounds", "Config"] as const as item}
      <button type="button" role="tab" aria-selected={tab === item} onclick={() => (tab = item)}>{item}</button>
    {/each}
  </div>
  {#if !result}
    <Spinner />
  {:else}
    {#if result.error}<ErrorText text={result.error} />{/if}
    <WarningList warnings={result.warnings} />
    {#if tab === "Outbounds"}
      <table>
        <thead><tr><th>Tag</th><th>Type</th><th>Server</th></tr></thead>
        <tbody>
          {#each result.nodes as node (node.tag)}
            <tr>
              <td>{node.tag}</td>
              <td>{node.type}</td>
              <td>{node.server ? `${node.server}:${node.port}` : "-"}</td>
            </tr>
          {:else}
            <tr><td colspan="3" class="muted">No outbounds. See the Config tab.</td></tr>
          {/each}
        </tbody>
      </table>
    {:else if !revealed}
      <p>The config contains passwords and keys</p>
      <div><Button onclick={() => (revealed = true)}>Show</Button></div>
    {:else}
      <div><Button onclick={copy}>Copy</Button></div>
      <pre>{result.config}</pre>
    {/if}
  {/if}
</Drawer>

<style>
  [role="tab"] {
    font: inherit;
    color: var(--muted);
    background: none;
    border: 0;
    border-bottom: 2px solid transparent;
    padding: 4px 8px;
    cursor: pointer;
  }
  [aria-selected="true"] { color: var(--text); border-color: var(--accent); }
</style>
