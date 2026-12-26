<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed } from 'vue'
import { FactList } from '@/shared/ui/fact-list'
import { PageColumns } from '@/shared/ui/page-columns'
import { UiNote } from '@/shared/ui/note'
import { UiCard } from '@/shared/ui/card'
import { UiSwitch } from '@/shared/ui/choice'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { useBuilder } from '../model/builder'
import { chosen, emptySettings, entryOf, type Group, isOn, refKey, sameRef, withMember } from '../model/draft'
import BackButton from './BackButton.vue'
import BuilderMessages from './BuilderMessages.vue'
import SettingsFields from './SettingsFields.vue'

const { t } = useI18n()
const builder = useBuilder()
const item = computed(() => builder.view.node!)
const node = computed(() => builder.outbounds.value.get(refKey(item.value)))
const analyzed = computed(() => builder.analyzed.value.get(refKey(item.value)))
const settings = computed(
  () => builder.draft.value.nodes.find((node) => sameRef(node.ref, item.value))?.settings,
)

// The entry is made by the first change, so that looking changes nothing.
const blank = computed(() => {
  const value = emptySettings()
  return new Proxy(value, {
    get: (_, key) => Reflect.get(settings.value ?? value, key),
    set: (_, key, next) => Reflect.set(builder.nodeSettings(item.value), key, next),
  })
})

// Groups held by the draft of the scenario: the switches apply to it at once.
const groups = computed(() =>
  builder.draft.value.groups.map((group) => {
    const entry = entryOf(group, item.value.source)
    const filtered = entry.mode === 'all' && !builder.passes(group.name, item.value)
    const member = isOn(builder.draft.value, item.value) && chosen(entry, item.value) && !filtered
    return { group, member, filtered }
  }),
)
function setMember(group: Group, on: boolean) {
  if (on) builder.switchOutbound(item.value, true)
  group.sources[item.value.source] = withMember(entryOf(group, item.value.source), item.value, on)
}

const names = computed<Record<string, string>>(() => ({
  route: t('builder.route'),
  sni: 'SNI',
  uuid: 'UUID',
  pass: t('builder.password'),
  resolve_dns: 'IP',
  insecure: t('builder.certificate'),
  verify_name: t('builder.verifyShort'),
}))
const facts = computed(() =>
  node.value
    ? [
        { term: t('builder.subscription'), value: node.value.source },
        { term: t('builder.protocol'), value: node.value.type },
        { term: t('builder.security'), value: node.value.security || t('builder.none') },
      ]
    : [],
)
</script>

<template>
  <BackButton @back="builder.view.node = null">{{ t('builder.back') }}</BackButton>
  <h1 tabindex="-1">{{ builder.label(item) }}</h1>
  <BuilderMessages />
  <UiNote v-for="conflict in analyzed?.conflicts" :key="conflict.key" tone="info">
    {{ t('builder.conflict', { setting: names[conflict.key], group: conflict.group }) }}
  </UiNote>
  <PageColumns v-if="node">
    <div class="col">
      <UiCard as="section">
        <UiSwitch
          v-if="node.usable"
          :checked="isOn(builder.draft.value, node.ref)"
          @change="(on) => builder.switchOutbound(node!.ref, on)"
        >
          {{ t('builder.use') }}
        </UiSwitch>
        <p v-else>{{ t('builder.unsupportedReason', { target: builder.draft.value.target, reason: node.reason }) }}</p>
      </UiCard>
      <UiCard v-if="node.usable && groups.length" as="section" class="stack">
        <h2>{{ t('builder.groups') }}</h2>
        <UiSwitch
          v-for="row in groups"
          :key="row.group.id"
          :checked="row.member"
          :disabled="row.filtered"
          @change="(on) => setMember(row.group, on)"
        >
          <span class="name">
            {{ row.group.name }}
            <span v-if="row.filtered" class="t-meta">{{ t('builder.filteredOut') }}</span>
          </span>
        </UiSwitch>
      </UiCard>
    </div>
    <div class="col">
      <UiCard as="section" class="stack">
        <h2>{{ t('builder.about') }}</h2>
        <FactList :items="facts" />
      </UiCard>
      <UiCard v-if="node.usable">
        <UiDisclosure :title="t('builder.advanced')" heading="h2" plain>
          <SettingsFields :settings="blank" :node="node" />
        </UiDisclosure>
      </UiCard>
    </div>
  </PageColumns>
  <p v-else class="t-meta">{{ t('builder.gone') }}</p>
</template>

<style scoped>
h1 { overflow-wrap:anywhere; }
.name { min-inline-size:0; overflow-wrap:anywhere; }
.col { display:flex; flex-direction:column; gap:var(--space-5); }
</style>
