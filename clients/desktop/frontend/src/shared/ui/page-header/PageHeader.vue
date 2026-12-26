<script setup lang="ts">
defineProps<{ title: string; text?: string }>()
</script>

<template>
  <header class="header">
    <h1 tabindex="-1">{{ title }}</h1>
    <p v-if="text" class="sub">{{ text }}</p>
  </header>
</template>

<style scoped>
.header { display:flex; flex-direction:column; gap:var(--space-2); min-inline-size:0; }
h1 { overflow-wrap:anywhere; }
.sub { color:var(--text-secondary); max-inline-size:68ch; }
</style>
