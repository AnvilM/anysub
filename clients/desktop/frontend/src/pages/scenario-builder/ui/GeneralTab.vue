<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { queryKeys, scenariosApi, type Target, type Templates } from '@/shared/api'
import { UiCard } from '@/shared/ui/card'
import { UiCopyField } from '@/shared/ui/copy-field'
import { PageColumns } from '@/shared/ui/page-columns'
import { UiSegmented } from '@/shared/ui/segmented'
import { UiSelect } from '@/shared/ui/select'
import { TextField } from '@/shared/ui/text-field'
import { useCopied } from '@/shared/ui/toast'
import { useBuilder } from '../model/builder'
import { emptyTemplates, type Link, refKey } from '../model/draft'

const { t } = useI18n()
const builder = useBuilder()
const draft = builder.draft
const copied = useCopied()
const templates = useQuery({ queryKey: queryKeys.templates, queryFn: scenariosApi.templates })

const targets = computed<{ value: Target; label: string }[]>(() => [
  { value: 'sing-box', label: 'sing-box' },
  { value: 'xray', label: 'Xray' },
  { value: 'links', label: t('lists.links') },
])
function setTarget(target: Target) {
  if (target === draft.value.target) return
  draft.value.target = target
  draft.value.templates = emptyTemplates()
}

const templateNames = computed<Record<keyof Templates, string>>(() => ({
  base: t('builder.tplBase'),
  outbound: t('builder.tplOutbound'),
  urltest: t('builder.tplUrltest'),
  balancer: t('builder.tplBalancer'),
  observatory: t('builder.tplObservatory'),
}))
const kinds = computed<(keyof Templates)[]>(() => {
  if (draft.value.target === 'links') return []
  return draft.value.target === 'xray' ? ['base', 'outbound', 'balancer', 'observatory'] : ['base', 'outbound', 'urltest']
})
function templateOptions(kind: keyof Templates) {
  const folder = draft.value.target === 'xray' ? 'templates/xray/' : 'templates/singbox/'
  const current = draft.value.templates[kind]
  const paths = (templates.data.value ?? []).filter((path) => path.startsWith(folder))
  if (current && !paths.includes(current)) paths.push(current)
  return [{ value: '', label: t('builder.noTemplate') }, ...paths.map((path) => ({ value: path, label: path.slice(folder.length) || path }))]
}

const value = (link: Link) =>
  !link ? '' : link.kind === 'group' ? `g:${link.id}` : link.kind === 'node' ? `n:${refKey(link.ref)}` : 't'
const uses = computed(() => {
  const outbound = new Set((builder.analysis.value?.groups ?? []).filter((g) => g.outbound).map((g) => g.name))
  const options = [
    { value: '', label: t('builder.noChoice') },
    ...draft.value.groups
      .filter((group) => outbound.has(group.name))
      .map((group) => ({ value: `g:${group.id}`, label: t('builder.groupOption', { name: group.name }) })),
    ...(builder.analysis.value?.nodes ?? [])
      .filter((node) => node.included)
      .map((node) => ({ value: `n:${refKey(node.ref)}`, label: builder.label(node.ref) })),
  ]
  if (!options.some((option) => option.value === value(draft.value.use))) {
    options.push({ value: value(draft.value.use), label: t('builder.unavailableChoice') })
  }
  return options
})
const use = computed({
  get: () => value(draft.value.use),
  set(next: string) {
    if (!next) draft.value.use = null
    else if (next.startsWith('g:')) draft.value.use = { kind: 'group', id: Number(next.slice(2)) }
    else if (next.startsWith('n:')) {
      const [source, name, n] = JSON.parse(next.slice(2)) as [string, string, number]
      draft.value.use = { kind: 'node', ref: { source, name, n } }
    }
  },
})
</script>

<template>
  <component :is="kinds.length ? PageColumns : 'div'">
    <UiCard as="section" class="stack">
      <TextField
        v-if="builder.isNew"
        v-model="draft.name"
        :label="t('builder.name')"
        :hint="t('builder.nameHint')"
        autocomplete="off"
      />
      <UiCopyField v-else :caption="t('builder.name')" :value="draft.name" @copied="copied" />
      <UiSegmented
        caption
        :model-value="draft.target"
        :label="t('builder.target')"
        :options="targets"
        @update:model-value="(next) => next && setTarget(next)"
      />
      <template v-if="draft.target !== 'links'">
        <UiSelect v-model="use" :label="t('builder.sendAll')" :options="uses" />
        <p class="t-meta">{{ t('builder.needsAdmin') }}</p>
      </template>
    </UiCard>
    <UiCard v-if="kinds.length" as="section" class="stack">
      <h2>{{ t('builder.templates') }}</h2>
      <UiSelect
        v-for="kind in kinds"
        :key="kind"
        v-model="draft.templates[kind]"
        :label="templateNames[kind]"
        :options="templateOptions(kind)"
      />
    </UiCard>
  </component>
</template>
