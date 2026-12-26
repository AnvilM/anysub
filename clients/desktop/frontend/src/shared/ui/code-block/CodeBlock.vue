<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { Copy } from '@/shared/icons'
import { copyText } from '@/shared/lib/clipboard'
import { UiButton } from '@/shared/ui/button'

const props = defineProps<{ text: string }>()
const emit = defineEmits<{ copied: [ok: boolean] }>()
const { t } = useI18n()

async function copy() {
  emit('copied', await copyText(props.text))
}
</script>

<template>
  <div class="block">
    <pre tabindex="0">{{ text }}</pre>
    <UiButton size="sm" @click="copy"><Copy class="icon" aria-hidden="true" />{{ t('common.copy') }}</UiButton>
  </div>
</template>

<style scoped>
.block { display:flex; flex-direction:column; align-items:flex-start; gap:var(--space-3); min-inline-size:0; }
pre { align-self:stretch; margin:0; padding:var(--space-4); background:var(--bg-subtle); border-radius:var(--radius-lg);
  font:var(--text-meta)/1.6 var(--font-mono); white-space:pre-wrap; overflow-wrap:anywhere; }
</style>
