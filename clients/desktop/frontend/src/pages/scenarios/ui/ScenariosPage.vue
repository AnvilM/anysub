<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { errorMessage, invalidate, queryKeys, type Scenario, scenariosApi } from '@/shared/api'
import { FileText } from '@/shared/icons'
import { useDialogFlow } from '@/shared/lib/dialog-flow'
import { UiBadge } from '@/shared/ui/badge'
import { ConfirmDialog } from '@/shared/ui/dialog'
import { RowButton } from '@/shared/ui/list-row'
import { useToast } from '@/shared/ui/toast'
import { EntityList } from '@/widgets/entity-list'
import ScenarioTextDialog from './ScenarioTextDialog.vue'

const { t } = useI18n()
const router = useRouter()
const queries = useQueryClient()
const toast = useToast()
const flow = useDialogFlow<{ kind: 'open' | 'remove'; name: string }>()
const scenarios = useQuery({ queryKey: queryKeys.scenarios, queryFn: scenariosApi.list })

const chip = ref('all')
const search = ref('')
const all = computed(() => scenarios.data.value ?? [])
const shown = computed(() =>
  all.value.filter(
    (item) =>
      (chip.value === 'all' || item.target === chip.value) &&
      item.name.toLowerCase().includes(search.value.toLowerCase()),
  ),
)

const targetName = (target: Scenario['target']) =>
  ({ 'sing-box': 'sing-box', xray: 'Xray', links: t('lists.links'), '': t('scenarios.unreadable') })[target]
const describe = (item: Scenario) =>
  item.builds.length
    ? t('scenarios.usedBy', { target: targetName(item.target), builds: item.builds.join(', ') })
    : t('scenarios.unused', { target: targetName(item.target) })

function open(item: Scenario) {
  if (item.client) void router.push(`/scenarios/${encodeURIComponent(item.name)}`)
  else void flow.open({ kind: 'open', name: item.name })
}

async function done(message: string) {
  await flow.close()
  await invalidate(queries, 'scenarios', 'builds')
  toast.show(message)
}

const remove = useMutation({ mutationFn: scenariosApi.remove, onSuccess: () => done(t('scenarios.deleted')) })
function askRemove(name: string) {
  remove.reset()
  void flow.open({ kind: 'remove', name })
}
</script>

<template>
  <EntityList
    v-model:chip="chip"
    v-model:query="search"
    :title="t('nav.scenarios')"
    :text="t('scenarios.text')"
    :create-label="t('scenarios.create')"
    :empty-text="t('scenarios.empty')"
    :chips="[
      { value: 'all', label: t('lists.all') },
      { value: 'sing-box', label: 'sing-box' },
      { value: 'xray', label: 'Xray' },
      { value: 'links', label: t('lists.links') },
    ]"
    :loading="scenarios.isPending.value"
    :error="scenarios.error.value ? errorMessage(scenarios.error.value) : ''"
    :shown="shown.length"
    :total="all.length"
    @create="router.push('/scenarios/new')"
    @retry="scenarios.refetch()"
  >
    <RowButton
      v-for="item in shown"
      :key="item.name"
      :icon="FileText"
      hue="violet"
      :title="item.name"
      :meta="describe(item)"
      @open="open(item)"
    >
      <template v-if="item.error" #badge><UiBadge tone="error">{{ t('scenarios.error') }}</UiBadge></template>
    </RowButton>
  </EntityList>

  <ScenarioTextDialog
    v-if="flow.dialog.value?.kind === 'open'"
    :name="flow.dialog.value.name"
    @close="flow.close()"
    @remove="askRemove(flow.dialog.value.name)"
    @saved="done(t('scenarios.saved'))"
  />
  <ConfirmDialog
    v-else-if="flow.dialog.value?.kind === 'remove'"
    :title="t('lists.deleteTitle', { name: flow.dialog.value.name })"
    :text="t('lists.undone')"
    :confirm-label="t('common.delete')"
    :busy="remove.isPending.value"
    :error="remove.error.value ? errorMessage(remove.error.value) : ''"
    @confirm="remove.mutate(flow.dialog.value.name)"
    @close="flow.close()"
  />
</template>
