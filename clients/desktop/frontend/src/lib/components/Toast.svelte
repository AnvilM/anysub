<script lang="ts">
  import { dismiss, toasts } from "../toasts.svelte";
  import ErrorText from "./ErrorText.svelte";
  import IconButton from "./IconButton.svelte";
</script>

<div class="toasts" aria-live="polite">
  {#each toasts as toast (toast.id)}
    <div class="card row">
      <div class="grow">
        {#if toast.error}<ErrorText text={toast.message} />{:else}{toast.message}{/if}
      </div>
      <IconButton icon="close" label="Dismiss" onclick={() => dismiss(toast.id)} />
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: 16px;
    bottom: 16px;
    width: min(420px, 90vw);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .card { flex-wrap: nowrap; align-items: flex-start; }
</style>
