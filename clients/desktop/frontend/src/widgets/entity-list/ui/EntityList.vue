<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useDelayedFlag } from '@/shared/lib/delayed'
import { CircleAlert, Plus, Search } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { UiChip } from '@/shared/ui/chip'
import { PageHeader } from '@/shared/ui/page-header'
import { SearchField } from '@/shared/ui/search-field'
import { UiSkeleton } from '@/shared/ui/skeleton'
import { StatusState } from '@/shared/ui/status-state'

const { t } = useI18n()
const props = defineProps<{
  title: string
  text: string
  createLabel: string
  chips: { value: string; label: string }[]
  loading: boolean
  error: string
  /** How many rows pass the chip and the search, and how many there are. */
  shown: number
  total: number
  emptyText: string
}>()
const emit = defineEmits<{ create: []; retry: [] }>()
const chip = defineModel<string>('chip', { required: true })
const query = defineModel<string>('query', { required: true })
const skeleton = useDelayedFlag(() => props.loading)

function reset() {
  chip.value = 'all'
  query.value = ''
}
</script>

<template>
  <div class="page">
    <PageHeader :title="title" :text="text" />
    <div class="toolbar">
    <div class="bar">
      <div class="chips">
        <UiChip v-for="item in chips" :key="item.value" :pressed="chip === item.value" @click="chip = item.value">
          {{ item.label }}
        </UiChip>
      </div>
      <div class="chips">
        <slot name="actions" />
        <UiButton variant="primary" @click="emit('create')">
          <Plus class="icon" aria-hidden="true" />{{ createLabel }}
        </UiButton>
      </div>
    </div>
    <SearchField v-model="query" :label="t('lists.find')" :placeholder="t('lists.find')" />
    </div>
    <StatusState v-if="error" :icon="CircleAlert" :title="t('lists.loadFailed')" :text="error">
      <UiButton @click="emit('retry')">{{ t('common.retry') }}</UiButton>
    </StatusState>
    <template v-else-if="loading">
      <template v-if="skeleton"><UiSkeleton /><UiSkeleton /></template>
    </template>
    <StatusState v-else-if="!total" :icon="Plus" :title="t('lists.nothingYet')" :text="emptyText" />
    <StatusState v-else-if="!shown" :icon="Search" :title="t('lists.nothingFound')">
      <UiButton @click="reset">{{ t('lists.reset') }}</UiButton>
    </StatusState>
    <UiCard v-else list><ul class="rows"><slot /></ul></UiCard>
  </div>
</template>

<style scoped>
.page { display:flex; flex-direction:column; gap:var(--space-6); inline-size:100%; max-inline-size:var(--w-content);
  margin-inline:auto; container-type:inline-size; }
.toolbar { display:flex; flex-direction:column; gap:var(--space-4); }
.bar { display:flex; flex-wrap:wrap; justify-content:space-between; gap:var(--space-4); }
.chips { display:flex; flex-wrap:wrap; align-items:center; gap:var(--space-2); }
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
</style>
