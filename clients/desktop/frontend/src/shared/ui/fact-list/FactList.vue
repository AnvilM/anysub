<script setup lang="ts">
defineProps<{ items: { term: string; value: string }[] }>()
</script>

<template>
  <dl class="facts">
    <template v-for="item in items" :key="item.term">
      <dt>{{ item.term }}</dt>
      <dd>{{ item.value }}</dd>
    </template>
  </dl>
</template>

<style scoped>
.facts { display:grid; grid-template-columns:auto minmax(0,1fr); gap:var(--space-3) var(--space-5); margin:0; }
dt { color:var(--text-tertiary); }
dd { margin:0; overflow-wrap:anywhere; }
</style>
