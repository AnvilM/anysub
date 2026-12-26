<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { errorMessage, invalidate, scenariosApi } from '@/shared/api'
import { CircleAlert } from '@/shared/icons'
import { useDelayedFlag } from '@/shared/lib/delayed'
import { ConfirmDialog } from '@/shared/ui/dialog'
import { useToast } from '@/shared/ui/toast'
import { UiButton } from '@/shared/ui/button'
import { UiSegmented } from '@/shared/ui/segmented'
import { UiSkeleton } from '@/shared/ui/skeleton'
import { PageHeader } from '@/shared/ui/page-header'
import { StatusState } from '@/shared/ui/status-state'
import { provideBuilder, type Tab } from '../model/builder'
import BackButton from './BackButton.vue'
import BuilderMessages from './BuilderMessages.vue'
import GeneralTab from './GeneralTab.vue'
import GroupPage from './GroupPage.vue'
import GroupsTab from './GroupsTab.vue'
import OutboundPage from './OutboundPage.vue'
import ResultTab from './ResultTab.vue'
import SubscriptionPage from './SubscriptionPage.vue'
import SubscriptionsTab from './SubscriptionsTab.vue'

const { t } = useI18n()
const props = defineProps<{ name?: string }>()
const router = useRouter()
const builder = provideBuilder(props.name, () => void router.push('/scenarios'))

const tabs = computed<{ value: Tab; label: string }[]>(() =>
  (['groups', 'subscriptions', 'general', 'result'] as const).map((value) => ({ value, label: t(`builder.${value}`) })),
)
const view = builder.view
const detail = computed(() => !!view.node || !!view.source || view.group !== null)
const failure = computed(() => builder.loadError.value || (builder.nodeList.error.value ? errorMessage(builder.nodeList.error.value) : ''))
const pending = computed(() => !builder.loaded.value || builder.nodeList.isPending.value)
const skeleton = useDelayedFlag(pending, 200)

// A page that replaces another one takes the focus to its title.
watch(
  () => [view.node, view.source, view.group],
  async () => {
    await nextTick()
    const title = document.querySelector<HTMLElement>('h1')
    title?.focus({ preventScroll: true })
    title?.scrollIntoView({ block: 'nearest' })
  },
)

const queries = useQueryClient()
const toast = useToast()
const asking = ref(false)
const remove = useMutation({
  mutationFn: () => scenariosApi.remove(builder.draft.value.name),
  onSuccess: async () => {
    await invalidate(queries, 'scenarios')
    toast.show(t('scenarios.deleted'))
    await router.push('/scenarios')
  },
})
function askRemove() {
  remove.reset()
  asking.value = true
}

function retry() {
  void builder.load()
  void builder.nodeList.refetch()
}
</script>

<template>
  <div class="page">
    <template v-if="!detail">
      <BackButton @back="router.push('/scenarios')">{{ t('builder.allScenarios') }}</BackButton>
      <PageHeader :title="name ?? (builder.draft.value.name || t('builder.newScenario'))" :text="t('builder.text')" />
    </template>
    <StatusState v-if="failure" :icon="CircleAlert" :title="t('lists.loadFailed')" :text="failure">
      <UiButton @click="retry">{{ t('common.retry') }}</UiButton>
    </StatusState>
    <template v-else-if="pending">
      <template v-if="skeleton"><UiSkeleton /><UiSkeleton /></template>
    </template>
    <template v-else>
      <UiSegmented
        v-if="!detail"
        tabs
        :model-value="view.tab"
        :label="t('builder.sections')"
        :options="tabs"
        @update:model-value="(tab) => tab && builder.show(tab)"
      />
      <BuilderMessages v-if="!detail" />

      <GroupPage v-if="view.group !== null" />
      <OutboundPage v-else-if="view.node" />
      <SubscriptionPage v-else-if="view.source" />
      <SubscriptionsTab v-else-if="view.tab === 'subscriptions'" />
      <GeneralTab v-else-if="view.tab === 'general'" />
      <ResultTab v-else-if="view.tab === 'result'" />
      <GroupsTab v-else />

      <div v-if="view.group === null" class="bar">
        <UiButton
          v-if="!detail && view.tab === 'general' && !builder.isNew"
          class="delete"
          variant="ghost"
          @click="askRemove"
        >
          {{ t('builder.deleteScenario') }}
        </UiButton>
        <UiButton
          class="save"
          variant="primary"
          :loading="builder.task.running.value === 'save'"
          :loading-label="t('builder.saving')"
          @click="builder.save()"
        >
          {{ t('common.save') }}
        </UiButton>
      </div>
    </template>
    <ConfirmDialog
      v-if="asking"
      :title="t('lists.deleteTitle', { name: builder.draft.value.name })"
      :text="t('lists.undone')"
      :confirm-label="t('common.delete')"
      :busy="remove.isPending.value"
      :error="remove.error.value ? errorMessage(remove.error.value) : ''"
      @confirm="remove.mutate()"
      @close="asking = false"
    />
  </div>
</template>

<style scoped>
.page { display:flex; flex-direction:column; gap:var(--space-6); inline-size:100%; max-inline-size:var(--w-content);
  margin-inline:auto; container-type:inline-size; }
.bar { display:flex; flex-wrap:wrap; align-items:center; gap:var(--space-4); }
.save { margin-inline-start:auto; }
.delete { color:var(--error-fg); }
</style>
