<script lang="ts">
  import type { Snippet } from "svelte";
  import Spinner from "./Spinner.svelte";

  let {
    variant = "default",
    disabled = false,
    onclick,
    children,
  }: {
    variant?: "default" | "primary" | "danger";
    disabled?: boolean;
    onclick: () => unknown;
    children: Snippet;
  } = $props();

  let running = $state(false);

  // A button cannot be pressed again while its call runs.
  async function press() {
    running = true;
    try {
      await onclick();
    } finally {
      running = false;
    }
  }
</script>

<button type="button" class={variant} disabled={disabled || running} onclick={press}>
  {#if running}<Spinner />{/if}
  {@render children()}
</button>

<style>
  button {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font: inherit;
    color: var(--text);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 4px 12px;
    cursor: pointer;
  }
  button:disabled { opacity: 0.55; cursor: default; }
  .primary { background: var(--accent); border-color: var(--accent); color: var(--surface); }
  .danger { color: var(--bad); border-color: var(--bad); }
</style>
