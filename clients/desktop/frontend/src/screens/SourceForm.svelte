<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { Sources, type Cancellable } from "../lib/api";
  import { call, errorMessage } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import IconButton from "../lib/components/IconButton.svelte";
  import Modal from "../lib/components/Modal.svelte";
  import SecretInput from "../lib/components/SecretInput.svelte";
  import { success } from "../lib/toasts.svelte";
  import type { Result, SourceInput, Warning } from "../lib/types";

  let {
    name,
    onclose,
    onwarnings,
  }: { name: string | null; onclose: () => void; onwarnings?: (warnings: Warning[]) => void } = $props();

  // The form lives as long as the dialog, and its secrets with it.
  let input = $state<SourceInput>({ name: "", url: "", userAgent: "", hwid: "", headers: [] });
  let error = $state("");
  let loading = $state(false);
  let pending: Cancellable<Result> | null = null;

  onMount(async () => {
    if (name === null) return;
    loading = true;
    const stored = await call(() => Sources.Get(name));
    if (!stored) return onclose();
    input = stored;
    loading = false;
  });

  // Closing the dialog abandons the download.
  onDestroy(() => pending?.cancel());

  async function save() {
    error = "";
    try {
      const plain = $state.snapshot(input);
      pending = name === null ? Sources.Add(plain) : Sources.Save(plain);
      const result = await pending;
      if (result.error) {
        error = result.error;
        return;
      }
      pending = null;
      onwarnings?.(result.warnings);
      success(`Source “${plain.name}” saved`);
      onclose();
    } catch (cause) {
      error = errorMessage(cause);
    }
  }
</script>

<Modal title={name === null ? "Add source" : "Edit source"} {onclose}>
  <label class="field">Name <input readonly={name !== null} bind:value={input.name} /></label>
  <div class="field">URL <SecretInput label="URL" bind:value={input.url} /></div>
  <details>
    <summary>Advanced</summary>
    <div class="form">
      <label class="field">User-Agent <input bind:value={input.userAgent} /></label>
      <div class="field">HWID <SecretInput label="HWID" bind:value={input.hwid} /></div>
      <div class="field">
        Headers
        {#each input.headers as header, i}
          <div class="row">
            <input aria-label="Header name" placeholder="Name" bind:value={header.name} />
            <span class="grow"><SecretInput label="header value" bind:value={header.value} /></span>
            <IconButton icon="close" label="Remove header" onclick={() => input.headers.splice(i, 1)} />
          </div>
        {/each}
        <div><Button onclick={() => input.headers.push({ name: "", value: "" })}>Add header</Button></div>
      </div>
    </div>
  </details>
  {#if error}<ErrorText text={error} />{/if}
  {#snippet footer()}
    <Button onclick={onclose}>Cancel</Button>
    <Button variant="primary" disabled={loading || !input.name || !input.url} onclick={save}>Save</Button>
  {/snippet}
</Modal>
