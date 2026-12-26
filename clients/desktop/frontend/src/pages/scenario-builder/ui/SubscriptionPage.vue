<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed } from 'vue'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { type Outbound, useBuilder } from '../model/builder'
import { addSource, isOn, refKey, removeSource } from '../model/draft'
import BackButton from './BackButton.vue'
import BuilderMessages from './BuilderMessages.vue'
import ObjectRow from './ObjectRow.vue'

const { t } = useI18n()
const builder = useBuilder()
const source = computed(() => builder.subscription(builder.view.source!))
const full = computed(() =>
  source.value?.outbounds.filter((o) => o.usable).every((o) => isOn(builder.draft.value, o.ref)),
)

function meta(item: Outbound): string {
  const analyzed = builder.analyzed.value.get(refKey(item.ref))
  const state = !item.usable
    ? t('builder.notSupported', { target: builder.draft.value.target })
    : !isOn(builder.draft.value, item.ref)
      ? t('builder.off')
      : analyzed?.groups.join(' + ')
  return [item.type, state, analyzed?.conflicts.length && t('builder.conflicts')].filter(Boolean).join(', ')
}
</script>

<template>
  <BackButton @back="builder.view.source = null">{{ t('builder.allSubscriptions') }}</BackButton>
  <h1 tabindex="-1">{{ builder.view.source }}</h1>
  <BuilderMessages />
  <template v-if="source">
    <div v-if="source.outbounds.some((o) => o.usable)">
      <UiButton v-if="full" size="sm" @click="removeSource(builder.draft.value, source.name)">
        {{ t('builder.removeSubscription') }}
      </UiButton>
      <UiButton v-else size="sm" @click="addSource(builder.draft.value, source.name)">{{ t('builder.addAll') }}</UiButton>
    </div>
    <UiCard v-if="source.outbounds.length" list>
      <ul class="rows">
        <ObjectRow
          v-for="item in source.outbounds"
          :key="refKey(item.ref)"
          :title="builder.label(item.ref)"
          :meta="meta(item)"
          :dim="!item.usable || !isOn(builder.draft.value, item.ref)"
          @open="builder.view.node = item.ref"
        />
      </ul>
    </UiCard>
    <p v-else class="t-meta">
      {{ source.error || t(source.ready ? 'builder.readyLong' : 'builder.noOutbounds') }}
    </p>
  </template>
</template>

<style scoped>
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
h1 { overflow-wrap:anywhere; }
</style>
