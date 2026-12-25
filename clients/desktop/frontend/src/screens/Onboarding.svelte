<script lang="ts">
  import Button from "../lib/components/Button.svelte";
  import Icon from "../lib/components/Icon.svelte";

  let { steps }: { steps: { title: string; action: string; done: boolean; open: () => void }[] } = $props();
</script>

<ol>
  {#each steps as step, i (step.title)}
    <li class="card row">
      <strong>{i + 1}.</strong>
      <span class="grow">{step.title}</span>
      {#if step.done}<span class="good"><Icon name="check" /> Done</span>{/if}
      <Button variant={step.done ? "default" : "primary"} onclick={step.open}>{step.action}</Button>
    </li>
  {/each}
</ol>

<style>
  ol { display: flex; flex-direction: column; gap: 8px; max-width: 640px; margin: 0; padding: 0; list-style: none; }
</style>
