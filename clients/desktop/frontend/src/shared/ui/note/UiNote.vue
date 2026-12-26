<script setup lang="ts">
import { CircleAlert } from '@/shared/icons'

defineProps<{ tone: 'error' | 'warning' | 'info' }>()
</script>

<template>
  <div class="note" :class="`is-${tone}`" :role="tone === 'error' ? 'alert' : 'note'">
    <CircleAlert class="icon" aria-hidden="true" />
    <span class="text"><slot /></span>
    <slot name="action" />
  </div>
</template>

<style scoped>
.note { display:flex; flex-wrap:wrap; gap:var(--space-3); align-items:center; padding:var(--space-4);
  border-radius:var(--radius-lg); }
.text { flex:1; min-inline-size:0; overflow-wrap:anywhere; }
.is-error { background:var(--error-bg); color:var(--error-fg); }
.is-warning { background:var(--warning-bg); color:var(--warning-fg); }
.is-info { background:var(--info-bg); color:var(--info-fg); }
@media (max-width:639px) { .note :deep(.btn) { inline-size:100%; } }
</style>
