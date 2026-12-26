<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed } from 'vue'
import { settingsApi } from '@/shared/api'
import { RefreshCw } from '@/shared/icons'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { CodeBlock } from '@/shared/ui/code-block'
import { PageColumns } from '@/shared/ui/page-columns'
import { useCopied } from '@/shared/ui/toast'
import { useBuilder } from '../model/builder'
import { isOn, refKey } from '../model/draft'
import ObjectRow from './ObjectRow.vue'

const { t } = useI18n()
const builder = useBuilder()
const copied = useCopied()
const task = useTask()
const nodes = computed(() => builder.analysis.value?.nodes ?? [])
const included = computed(() => nodes.value.filter((node) => node.included))
const unsupported = computed(() =>
  builder.subscriptions.value
    .flatMap((s) => s.outbounds)
    .filter((o) => !o.usable && isOn(builder.draft.value, o.ref)),
)

const groups = computed(() =>
  builder.draft.value.groups.flatMap((group) => {
    const result = builder.analysis.value?.groups.find((item) => item.name === group.name)
    if (!result?.outbound) return []
    const members = [
      ...result.members.map((i) => (nodes.value[i] ? builder.label(nodes.value[i].ref) : '')),
      ...group.nested.map((id) => builder.draft.value.groups.find((item) => item.id === id)?.name),
    ]
    return [{ id: group.id, name: group.name, meta: members.filter(Boolean).join(', ') }]
  }),
)

function route(key: string): string {
  const own = builder.draft.value.nodes.find((node) => refKey(node.ref) === key)?.settings.route
  const names = builder.analyzed.value.get(key)?.groups ?? []
  const link =
    own ?? builder.draft.value.groups.find((g) => names.includes(g.name) && g.settings.route)?.settings.route
  if (builder.draft.value.target === 'links' || !link) return ''
  if (link.kind === 'node') return t('builder.via', { name: builder.label(link.ref) })
  if (link.kind !== 'group') return ''
  return t('builder.via', { name: builder.draft.value.groups.find((g) => g.id === link.id)?.name ?? '' })
}

const resolves = computed(() =>
  [...builder.draft.value.groups, ...builder.draft.value.nodes].some((item) => item.settings.resolveDns),
)
function resolveAgain() {
  void task.run('resolve', async () => {
    await settingsApi.resolveAgain()
    await builder.analysisQuery.refetch()
  })
}
</script>

<template>
  <UiNote v-for="item in unsupported" :key="refKey(item.ref)" tone="warning">
    {{ t('builder.unsupportedItem', { name: builder.label(item.ref), target: builder.draft.value.target, reason: item.reason }) }}
  </UiNote>
  <div v-if="resolves">
    <UiButton size="sm" :loading="!!task.running.value" :loading-label="t('builder.resolving')" @click="resolveAgain">
      <RefreshCw class="icon" aria-hidden="true" />{{ t('builder.resolveAgain') }}
    </UiButton>
  </div>
  <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
  <PageColumns>
    <UiCard as="section" class="stack">
      <h2>{{ t('builder.config') }}</h2>
      <p v-if="!included.length" class="t-meta">{{ t('builder.noOutboundsYet') }}</p>
      <ul v-else class="rows">
        <ObjectRow
          v-for="group in groups"
          :key="group.id"
          :title="group.name"
          :meta="group.meta"
          @open="builder.openGroup(group.id)"
        />
        <ObjectRow
          v-for="node in included"
          :key="refKey(node.ref)"
          :title="builder.label(node.ref)"
          :meta="route(refKey(node.ref)) || node.type"
          @open="builder.view.node = node.ref"
        />
      </ul>
    </UiCard>
    <UiCard as="section" class="stack">
      <h2>YAML</h2>
      <CodeBlock v-if="builder.analysis.value?.yaml" :text="builder.analysis.value.yaml" @copied="copied" />
      <p v-else class="t-meta">{{ t('builder.fixForYaml') }}</p>
    </UiCard>
  </PageColumns>
</template>

<style scoped>
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
</style>
