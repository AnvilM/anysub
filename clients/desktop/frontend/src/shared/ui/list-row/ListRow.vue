<script setup lang="ts">
import { useTemplateRef } from 'vue'

// The tinted row of lists and of the builder. A press on its padding opens it.
const row = useTemplateRef('row')

function press(event: MouseEvent) {
  if (event.target === row.value) row.value?.querySelector<HTMLElement>('[data-open]')?.click()
}
</script>

<template>
  <li ref="row" class="row" @click="press">
    <slot />
  </li>
</template>

<style scoped>
.row { position:relative; display:flex; align-items:center; gap:var(--space-3); min-block-size:5rem;
  padding:var(--space-3) var(--space-5); background:var(--bg-subtle); border-radius:var(--radius-lg); cursor:pointer; }
@media (hover:hover) { .row:hover { background:var(--bg-hover); } }
</style>
