<script lang="ts">
  import { onMount, type Snippet } from "svelte";
  import IconButton from "./IconButton.svelte";

  let {
    title,
    drawer = false,
    onclose,
    children,
    footer,
  }: {
    title: string;
    drawer?: boolean;
    onclose: () => void;
    children: Snippet;
    footer?: Snippet;
  } = $props();

  let dialog: HTMLDialogElement;

  // A modal dialog traps the focus; Esc raises cancel.
  onMount(() => {
    dialog.showModal();
    return () => dialog.close();
  });
</script>

<dialog bind:this={dialog} class:drawer aria-label={title}
  oncancel={(event) => {
    event.preventDefault();
    onclose();
  }}>
  <header class="row">
    <h2 class="grow">{title}</h2>
    <IconButton icon="close" label="Close" onclick={onclose} />
  </header>
  <div class="body">{@render children()}</div>
  {#if footer}<footer class="row">{@render footer()}</footer>{/if}
</dialog>

<style>
  dialog {
    width: min(520px, 90vw);
    max-height: 90vh;
    padding: 16px;
    color: var(--text);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    box-shadow: 0 8px 32px rgb(0 0 0 / 0.25);
  }
  dialog[open] { display: flex; flex-direction: column; gap: 12px; }
  dialog::backdrop { background: rgb(0 0 0 / 0.35); }
  .drawer {
    width: min(720px, 90vw);
    height: 100%;
    max-height: 100%;
    margin: 0 0 0 auto;
    border-radius: 0;
  }
  header h2 { margin: 0; }
  .body { flex: 1 1 auto; min-height: 0; overflow: auto; display: flex; flex-direction: column; gap: 12px; padding: 2px; }
  footer { justify-content: flex-end; }
</style>