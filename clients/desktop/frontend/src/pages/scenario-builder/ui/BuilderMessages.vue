<script setup lang="ts">
import { nextTick, useTemplateRef, watch } from 'vue'
import { UiNote } from '@/shared/ui/note'
import { useBuilder } from '../model/builder'

const builder = useBuilder()
const messages = useTemplateRef<HTMLElement>('messages')
watch(builder.refused, async () => {
  await nextTick()
  messages.value?.scrollIntoView({ block: 'nearest' })
})
</script>

<template>
  <div ref="messages" class="messages" aria-live="polite">
    <UiNote v-if="builder.task.error.value" tone="error">{{ builder.task.error.value }}</UiNote>
    <UiNote v-for="(problem, index) in builder.problems.value" :key="`p${index}`" tone="error">{{ problem }}</UiNote>
    <UiNote v-for="(warning, index) in builder.warnings.value" :key="`w${index}`" tone="warning">{{ warning }}</UiNote>
  </div>
</template>

<style scoped>
.messages { display:flex; flex-direction:column; gap:var(--space-2); }
.messages:empty { display:none; }
</style>
