<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useQuery } from '@tanstack/vue-query'
import { computed, ref } from 'vue'
import { buildsApi, queryKeys, sessionApi, type Build, type Scenario, type Source } from '@/shared/api'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCopyField } from '@/shared/ui/copy-field'
import { UiDialog } from '@/shared/ui/dialog'
import { useCopied } from '@/shared/ui/toast'
import BuildFields from './BuildFields.vue'
import BuildRun from './BuildRun.vue'

const { t } = useI18n()
const props = defineProps<{ build: Build; allSources: Source[]; scenarios: Scenario[] }>()
const emit = defineEmits<{ close: []; remove: []; saved: [] }>()

const copied = useCopied()
const task = useTask()
const session = useQuery({ queryKey: queryKeys.session, queryFn: sessionApi.state })
const sources = ref([...props.build.sources])
const scenario = ref(props.build.scenario)
const missing = ref(false)
const running = computed(() => !!session.data.value?.running && session.data.value.build === props.build.name)

async function save() {
  missing.value = !sources.value.length
  if (missing.value) return
  const ok = await task.run('save', () =>
    buildsApi.update(props.build.name, {
      sources: sources.value,
      scenario: scenario.value,
      output: props.build.output,
    }),
  )
  if (ok) emit('saved')
}
</script>

<template>
  <UiDialog
    :open="true"
    tall
    :title="build.name"
   
    :busy="!!task.running.value"
    @update:open="emit('close')"
  >
    <div class="stack">
      <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
      <UiCopyField
        :caption="t('builds.output')"
        :value="build.output"
        @copied="copied"
      />
      <BuildFields
        v-model:sources="sources"
        v-model:scenario="scenario"
        :all-sources="allSources"
        :scenarios="scenarios"
        :error="missing && !sources.length ? t('builds.sourcesMissing') : ''"
      />
      <BuildRun v-if="build.target !== 'links'" :build="build.name" />
      <p v-if="running" class="t-meta">{{ t('builds.stopFirst') }}</p>
    </div>
    <template #actions>
      <UiButton class="danger" variant="ghost" :disabled="running || !!task.running.value" @click="emit('remove')">
        {{ t('common.delete') }}
      </UiButton>
      <UiButton variant="ghost" :disabled="!!task.running.value" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
      <UiButton
        variant="primary"
        :disabled="running"
        :loading="task.running.value === 'save'"
        :loading-label="t('builds.saving')"
        @click="save"
      >
        {{ t('common.save') }}
      </UiButton>
    </template>
  </UiDialog>
</template>
