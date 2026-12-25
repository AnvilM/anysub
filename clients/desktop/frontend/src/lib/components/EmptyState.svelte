<script lang="ts">
  let { message }: { message: string } = $props();
</script>

<div class="card empty">
  <p class="muted">{message}</p>
</div>

<style>
  .empty { padding: 24px; text-align: center; }
</style>
