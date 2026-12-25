<script lang="ts">
  import IconButton from "./IconButton.svelte";

  let { value = $bindable(), label }: { value: string; label: string } = $props();
  let shown = $state(false);
</script>

<span class="row">
  <input class="grow" type={shown ? "text" : "password"} aria-label={label}
    autocomplete="off" spellcheck="false" bind:value />
  <IconButton icon={shown ? "eyeOff" : "eye"} label={shown ? `Hide ${label}` : `Show ${label}`}
    onclick={() => (shown = !shown)} />
</span>
