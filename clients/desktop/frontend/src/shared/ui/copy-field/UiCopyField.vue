<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from '@/shared/i18n'
import { Copy, Eye, EyeOff } from '@/shared/icons'
import { copyText } from '@/shared/lib/clipboard'
import { UiButton } from '@/shared/ui/button'

const props = defineProps<{
  caption: string
  value: string
  /** Masked until revealed. */
  secret?: boolean
}>()
const emit = defineEmits<{ copied: [ok: boolean] }>()

const { t } = useI18n()
const revealed = ref(false)
const masked = computed(() => props.secret && !revealed.value)

async function copy() {
  emit('copied', await copyText(props.value))
}
</script>

<template>
  <div class="copy">
    <div class="copy-text">
      <span class="t-meta">{{ caption }}</span>
      <template v-if="masked">
        <span class="copy-value" aria-hidden="true">{{ '•'.repeat(value.length) }}</span>
        <span class="hidden-label">{{ t('common.hidden') }}</span>
      </template>
      <span v-else class="copy-value">{{ value }}</span>
    </div>
    <UiButton
      v-if="secret"
      variant="ghost"
      size="sm"
      icon-only
      :aria-pressed="revealed"
      :aria-label="t(revealed ? 'common.hide' : 'common.show')"
      :title="t(revealed ? 'common.hide' : 'common.show')"
      @click="revealed = !revealed"
    >
      <EyeOff v-if="revealed" class="icon" aria-hidden="true" />
      <Eye v-else class="icon" aria-hidden="true" />
    </UiButton>
    <UiButton
      variant="ghost"
      size="sm"
      icon-only
      :aria-label="t('common.copyNamed', { name: caption })"
      :title="t('common.copy')"
      @click="copy"
    >
      <Copy class="icon" aria-hidden="true" />
    </UiButton>
  </div>
</template>

<style scoped>
.copy { display:flex; align-items:center; gap:var(--space-3); padding:var(--space-3);
  padding-inline-start:var(--space-4); background:var(--bg-subtle); border-radius:var(--radius-lg); }
.copy-text { flex:1; min-inline-size:0; display:flex; flex-direction:column; }
.copy-value { font-family:var(--font-mono); font-size:var(--text-meta); line-height:1.6; overflow-wrap:anywhere; }
.hidden-label { position:absolute; inline-size:1px; block-size:1px; overflow:hidden; clip-path:inset(50%);
  white-space:nowrap; }
.btn { flex:none; }
</style>
