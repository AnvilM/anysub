<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import {
  buildsApi,
  errorMessage,
  invalidate,
  queryKeys,
  scenariosApi,
  sessionApi,
  sourcesApi,
  type Build,
} from '@/shared/api'
import { Layers } from '@/shared/icons'
import { useDialogFlow } from '@/shared/lib/dialog-flow'
import { UiBadge } from '@/shared/ui/badge'
import { ConfirmDialog } from '@/shared/ui/dialog'
import { RowButton } from '@/shared/ui/list-row'
import { useToast } from '@/shared/ui/toast'
import { EntityList } from '@/widgets/entity-list'
import BuildAddDialog from './BuildAddDialog.vue'
import BuildDialog from './BuildDialog.vue'

type Dialog = { kind: 'add' } | { kind: 'open' | 'remove'; name: string }

const { t } = useI18n()
const queries = useQueryClient()
const toast = useToast()
const flow = useDialogFlow<Dialog>()
const builds = useQuery({ queryKey: queryKeys.builds, queryFn: buildsApi.list })
const sources = useQuery({ queryKey: queryKeys.sources, queryFn: sourcesApi.list })
const scenarios = useQuery({ queryKey: queryKeys.scenarios, queryFn: scenariosApi.list })
const session = useQuery({ queryKey: queryKeys.session, queryFn: sessionApi.state })

const chip = ref('all')
const search = ref('')
const all = computed(() => builds.data.value ?? [])
const shown = computed(() =>
  all.value.filter(
    (build) =>
      (chip.value === 'all' || build.target === chip.value) &&
      build.name.toLowerCase().includes(search.value.toLowerCase()),
  ),
)
const selected = computed(() => {
  const dialog = flow.dialog.value
  return dialog && dialog.kind !== 'add' ? all.value.find((build) => build.name === dialog.name) : undefined
})

const targetName = (target: Build['target']) =>
  ({ 'sing-box': 'sing-box', xray: 'Xray', links: t('lists.links'), '': t('builds.unreadable') })[target]
const describe = (build: Build) =>
  t('builds.meta', { target: targetName(build.target), count: build.sources.length }, build.sources.length)
const runs = (name: string) => !!session.data.value?.running && session.data.value.build === name

async function done(message: string) {
  await flow.close()
  await invalidate(queries, 'builds', 'sources', 'scenarios')
  toast.show(message)
}

const remove = useMutation({
  mutationFn: buildsApi.remove,
  onSuccess: () => done(t('builds.deleted')),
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
    :title="t('nav.builds')"
    :text="t('builds.text')"
    :create-label="t('builds.create')"
    :empty-text="t('builds.empty')"
    :chips="[
      { value: 'all', label: t('lists.all') },
      { value: 'sing-box', label: 'sing-box' },
      { value: 'xray', label: 'Xray' },
      { value: 'links', label: t('lists.links') },
    ]"
    :loading="builds.isPending.value"
    :error="builds.error.value ? errorMessage(builds.error.value) : ''"
    :shown="shown.length"
    :total="all.length"
    @create="flow.open({ kind: 'add' })"
    @retry="builds.refetch()"
  >
    <RowButton
      v-for="build in shown"
      :key="build.name"
      :icon="Layers"
      hue="pink"
      :title="build.name"
      :meta="describe(build)"
      @open="flow.open({ kind: 'open', name: build.name })"
    >
      <template v-if="runs(build.name)" #badge><UiBadge tone="success">{{ t('builds.running') }}</UiBadge></template>
    </RowButton>
  </EntityList>

  <BuildAddDialog
    v-if="flow.dialog.value?.kind === 'add'"
    :all-sources="sources.data.value ?? []"
    :scenarios="scenarios.data.value ?? []"
    @close="flow.close()"
    @added="done(t('builds.created'))"
  />
  <BuildDialog
    v-else-if="flow.dialog.value?.kind === 'open' && selected"
    :build="selected"
    :all-sources="sources.data.value ?? []"
    :scenarios="scenarios.data.value ?? []"
    @close="flow.close()"
    @remove="askRemove(selected.name)"
    @saved="done(t('builds.saved'))"
  />
  <ConfirmDialog
    v-else-if="flow.dialog.value?.kind === 'remove' && selected"
    :title="t('lists.deleteTitle', { name: selected.name })"
    :text="t('lists.undone')"
    :confirm-label="t('common.delete')"
    :busy="remove.isPending.value"
    :error="remove.error.value ? errorMessage(remove.error.value) : ''"
    @confirm="remove.mutate(selected.name)"
    @close="flow.close()"
  />
</template>
