<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, ref, shallowReactive } from 'vue'
import { errorMessage, invalidate, queryKeys, sourcesApi, type Source, type Warning } from '@/shared/api'
import { RefreshCw, Rss } from '@/shared/icons'
import { useDialogFlow } from '@/shared/lib/dialog-flow'
import { relative } from '@/shared/lib/format'
import { UiBadge } from '@/shared/ui/badge'
import { UiButton } from '@/shared/ui/button'
import { ConfirmDialog } from '@/shared/ui/dialog'
import { RowButton } from '@/shared/ui/list-row'
import { useToast } from '@/shared/ui/toast'
import { EntityList } from '@/widgets/entity-list'
import SourceAddDialog from './SourceAddDialog.vue'
import SourceDialog from './SourceDialog.vue'

type Dialog = { kind: 'add' } | { kind: 'open' | 'remove'; name: string }

const { t } = useI18n()
const queries = useQueryClient()
const toast = useToast()
const flow = useDialogFlow<Dialog>()
const sources = useQuery({ queryKey: queryKeys.sources, queryFn: sourcesApi.list })

const chip = ref('all')
const search = ref('')
// Failures are not stored: they are those of this run of the page.
const failures = shallowReactive(new Map<string, string>())
const all = computed(() => sources.data.value ?? [])
const shown = computed(() =>
  all.value.filter(
    (source) =>
      (chip.value === 'all' || failures.has(source.name)) &&
      source.name.toLowerCase().includes(search.value.toLowerCase()),
  ),
)
const selected = computed(() => {
  const dialog = flow.dialog.value
  return dialog && dialog.kind !== 'add' ? all.value.find((source) => source.name === dialog.name) : undefined
})

const refresh = () => invalidate(queries, 'sources', 'builds', 'scenarios', 'nodes')

const outbounds = (count: number) => t('sources.outbounds', { count }, count)

function describe(source: Source): string {
  if (failures.has(source.name)) return t('sources.failedMeta')
  const content = source.ready ? t('sources.ready') : outbounds(source.nodes)
  return source.updated
    ? t('sources.updated', { content, when: relative(new Date(source.updated)) })
    : content
}

/** Says what the download of a source brought. */
async function report(name: string, warnings: Warning[]) {
  failures.delete(name)
  await refresh()
  const source = all.value.find((item) => item.name === name)
  if (!source) return
  const text = source.ready
    ? t('sources.reportReady', { name })
    : t('sources.report', { name, content: outbounds(source.nodes) })
  const count = warnings.length
  toast.show(count ? t('sources.reportWarnings', { report: text, count }, count) : text)
}

async function done(name: string, warnings: Warning[]) {
  await flow.close()
  await report(name, warnings)
}

// One by one, so that the failed ones are known.
const updateAll = useMutation({
  mutationFn: async () => {
    failures.clear()
    for (const { name } of all.value) {
      try {
        await sourcesApi.update(name)
      } catch (error) {
        failures.set(name, errorMessage(error))
      }
    }
  },
  onSuccess: async () => {
    await refresh()
    if (!failures.size) toast.show(t('sources.updatedAll'))
  },
})

const remove = useMutation({
  mutationFn: (source: Source) => sourcesApi.remove(source.name, source.builds.length > 0),
  onSuccess: async (_, source) => {
    failures.delete(source.name)
    await flow.close()
    await refresh()
    toast.show(t('sources.deleted'))
  },
})

function askRemove(name: string) {
  remove.reset()
  void flow.open({ kind: 'remove', name })
}
</script>

<template>
  <EntityList
    v-model:chip="chip"
    v-model:query="search"
    :title="t('nav.sources')"
    :text="t('sources.text')"
    :create-label="t('sources.create')"
    :empty-text="t('sources.empty')"
    :chips="[{ value: 'all', label: t('lists.all') }, { value: 'error', label: t('sources.withErrors') }]"
    :loading="sources.isPending.value"
    :error="sources.error.value ? errorMessage(sources.error.value) : ''"
    :shown="shown.length"
    :total="all.length"
    @create="flow.open({ kind: 'add' })"
    @retry="sources.refetch()"
  >
    <template #actions>
      <UiButton
        :disabled="!all.length"
        :loading="updateAll.isPending.value"
        :loading-label="t('sources.updatingAll')"
        @click="updateAll.mutate()"
      >
        <RefreshCw class="icon" aria-hidden="true" />{{ t('sources.updateAll') }}
      </UiButton>
    </template>
    <RowButton
      v-for="source in shown"
      :key="source.name"
      :icon="Rss"
      hue="teal"
      :title="source.name"
      :meta="describe(source)"
      @open="flow.open({ kind: 'open', name: source.name })"
    >
      <template v-if="failures.has(source.name)" #badge><UiBadge tone="error">{{ t('sources.error') }}</UiBadge></template>
    </RowButton>
  </EntityList>

  <SourceAddDialog v-if="flow.dialog.value?.kind === 'add'" @close="flow.close()" @added="done" />
  <SourceDialog
    v-else-if="flow.dialog.value?.kind === 'open' && selected"
    :source="selected"
    :failure="failures.get(selected.name) ?? ''"
    @close="flow.close()"
    @remove="askRemove(selected.name)"
    @saved="(warnings) => done(selected!.name, warnings)"
    @failed="(message) => failures.set(selected!.name, message)"
  />
  <ConfirmDialog
    v-else-if="flow.dialog.value?.kind === 'remove' && selected"
    :title="t('lists.deleteTitle', { name: selected.name })"
    :text="
      selected.builds.length
        ? t('sources.usedBy', { builds: selected.builds.join(', ') })
        : t('lists.undone')
    "
    :confirm-label="t('common.delete')"
    :busy="remove.isPending.value"
    :error="remove.error.value ? errorMessage(remove.error.value) : ''"
    @confirm="remove.mutate(selected)"
    @close="flow.close()"
  />
</template>
