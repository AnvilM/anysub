<script lang="ts">
  import Button from "./Button.svelte";
  import Modal from "./Modal.svelte";

  let {
    title,
    message,
    action,
    danger = false,
    onanswer,
  }: {
    title: string;
    message: string;
    action: string;
    danger?: boolean;
    onanswer: (yes: boolean) => void;
  } = $props();
</script>

<Modal {title} onclose={() => onanswer(false)}>
  <p>{message}</p>
  {#snippet footer()}
    <Button onclick={() => onanswer(false)}>Cancel</Button>
    <Button variant={danger ? "danger" : "primary"} onclick={() => onanswer(true)}>{action}</Button>
  {/snippet}
</Modal>
