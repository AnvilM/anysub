<script lang="ts">
  let { text }: { text: string } = $props();
  const lines = $derived(text.trim().split("\n"));
</script>

{#if lines.length > 1}
  <details>
    <summary class="bad">{lines[0]} — Details</summary>
    <pre>{lines.slice(1).join("\n")}</pre>
  </details>
{:else}
  <p class="bad" role="alert">{text}</p>
{/if}
