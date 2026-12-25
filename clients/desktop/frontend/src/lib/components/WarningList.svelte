<script lang="ts">
  import type { Warning } from "../types";
  import Icon from "./Icon.svelte";

  let { warnings }: { warnings: Warning[] } = $props();

  const groups = $derived.by(() => {
    const byCode = new Map<string, Warning[]>();
    for (const warning of warnings) {
      byCode.set(warning.code, [...(byCode.get(warning.code) ?? []), warning]);
    }
    return [...byCode];
  });
</script>

{#if warnings.length}
  <details class="card">
    <summary><span class="medium"><Icon name="warning" /></span> {warnings.length} warnings</summary>
    {#each groups as [code, list] (code)}
      <details>
        <summary>{code} ({list.length})</summary>
        <ul>
          {#each list as warning}
            <li>{[warning.source, warning.tag, warning.message].filter(Boolean).join(": ")}</li>
          {/each}
        </ul>
      </details>
    {/each}
  </details>
{/if}
