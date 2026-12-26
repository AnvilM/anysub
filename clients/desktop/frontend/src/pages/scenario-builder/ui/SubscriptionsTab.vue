<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed } from 'vue'
import { ChevronRight } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { type Subscription, useBuilder } from '../model/builder'
import { addSource, removeSource } from '../model/draft'
import ObjectRow from './ObjectRow.vue'

const { t } = useI18n()
const builder = useBuilder()
const blocks = computed(() => [
  {
    title: t('builder.inScenario'),
    items: builder.subscriptions.value.filter((s) => builder.inScenario(s.name)),
    empty: t('builder.addFromBelow'),
  },
  { title: t('builder.notAdded'), items: builder.subscriptions.value.filter((s) => !builder.inScenario(s.name)), empty: '' },
])

const usable = (item: Subscription) => item.outbounds.filter((o) => o.usable).length
const partly = (item: Subscription) => {
  const used = builder.used(item.name)
  return used > 0 && used < usable(item)
}
function meta(item: Subscription): string {
  if (item.error) return item.error
  if (item.ready) return t('builder.ready')
  return partly(item)
    ? t('builder.partly', { used: builder.used(item.name), total: usable(item) })
    : t('builder.outbounds', { count: item.outbounds.length })
}
</script>

<template>
  <template v-for="block in blocks" :key="block.title">
    <section v-if="block.items.length || block.empty" class="block">
      <h2>{{ block.title }}</h2>
      <UiCard v-if="block.items.length" list>
        <ul class="rows">
          <ObjectRow
            v-for="item in block.items"
            :key="item.name"
            :title="item.name"
            :meta="meta(item)"
            :dim="partly(item)"
            @open="builder.view.source = item.name"
          >
            <template #end>
              <UiButton
                v-if="builder.inScenario(item.name)"
                size="sm"
                :aria-label="t('builder.removeNamed', { name: item.name })"
                @click="removeSource(builder.draft.value, item.name)"
              >
                {{ t('builder.remove') }}
              </UiButton>
              <UiButton
                v-else-if="usable(item)"
                size="sm"
                :aria-label="t('builder.addNamed', { name: item.name })"
                @click="addSource(builder.draft.value, item.name)"
              >
                {{ t('builder.add') }}
              </UiButton>
              <ChevronRight class="icon" aria-hidden="true" />
            </template>
          </ObjectRow>
        </ul>
      </UiCard>
      <p v-else class="t-meta">
        {{ builder.subscriptions.value.length ? block.empty : t('builder.noSources') }}
      </p>
    </section>
  </template>
</template>

<style scoped>
.block { display:flex; flex-direction:column; gap:var(--space-4); }
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
</style>
