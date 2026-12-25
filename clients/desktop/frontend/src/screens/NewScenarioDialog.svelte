<script lang="ts">
  import { Scenarios } from "../lib/api";
  import { errorMessage } from "../lib/call";
  import Button from "../lib/components/Button.svelte";
  import ErrorText from "../lib/components/ErrorText.svelte";
  import Modal from "../lib/components/Modal.svelte";

  let { onclose }: { onclose: (created: string | null) => void } = $props();

  const starters = [
    ["singbox-local", "Local proxy, sing-box (recommended)"],
    ["xray-local", "Local proxy, Xray"],
    ["links", "Link list"],
    ["singbox-empty", "Empty sing-box"],
  ];

  let name = $state("");
  let starter = $state("singbox-local");
  let error = $state("");

  async function create() {
    error = "";
    try {
      await Scenarios.Create(name, starter);
      onclose(name);
    } catch (cause) {
      error = errorMessage(cause);
    }
  }
</script>

<Modal title="New scenario" onclose={() => onclose(null)}>
  <label class="field">Name <input bind:value={name} /></label>
  <fieldset class="field">
    <legend>Starter</legend>
    {#each starters as [value, label]}
      <label class="check"><input type="radio" {value} bind:group={starter} /> {label}</label>
    {/each}
  </fieldset>
  {#if error}<ErrorText text={error} />{/if}
  {#snippet footer()}
    <Button onclick={() => onclose(null)}>Cancel</Button>
    <Button variant="primary" disabled={!name} onclick={create}>Create</Button>
  {/snippet}
</Modal>
