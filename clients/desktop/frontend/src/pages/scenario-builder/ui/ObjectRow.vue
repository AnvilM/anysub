<script setup lang="ts">
import { ChevronRight } from '@/shared/icons'
import { ListRow } from '@/shared/ui/list-row'

// One row is one object: it opens on press and holds at most one action.
defineProps<{ title: string; meta: string; dim?: boolean }>()
defineEmits<{ open: [] }>()
</script>

<template>
  <ListRow :class="{ 'is-dim': dim }">
    <slot name="start" />
    <button type="button" class="open" data-open @click="$emit('open')">
      <span class="title">{{ title }}</span>
      <span class="t-meta">{{ meta }}</span>
    </button>
    <slot name="end"><ChevronRight class="icon" aria-hidden="true" /></slot>
  </ListRow>
</template>

<style scoped>
.open { display:flex; flex:1; flex-direction:column; justify-content:center; align-items:flex-start;
  min-inline-size:0; min-block-size:var(--control-sm); padding:0; border:0; background:none; text-align:start;
  cursor:pointer; line-height:1.4; overflow-wrap:anywhere; }
.title { font-weight:500; }
.is-dim .open, .is-dim .open .t-meta { color:var(--text-tertiary); }
.is-dim .title { font-weight:400; }
</style>
