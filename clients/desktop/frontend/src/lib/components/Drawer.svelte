<script lang="ts">
  import type { Snippet } from "svelte";
  import Modal from "./Modal.svelte";

  let { title, onclose, children }: { title: string; onclose: () => void; children: Snippet } = $props();
</script>

<Modal drawer {title} {onclose} {children} />
