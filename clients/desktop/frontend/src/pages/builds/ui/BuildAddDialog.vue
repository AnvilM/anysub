<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { ref, watch } from 'vue'
import { buildsApi, type Scenario, type Source } from '@/shared/api'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { DialogActions, UiDialog } from '@/shared/ui/dialog'
import { TextField } from '@/shared/ui/text-field'
import BuildFields from './BuildFields.vue'

const { t } = useI18n()
const props = defineProps<{ allSources: Source[]; scenarios: Scenario[] }>()
const emit = defineEmits<{ close: []; added: [] }>()

const name = ref('')
const output = ref('')
const sources = ref<string[]>([])
const scenario = ref('')
const missing = ref(false)
const task = useTask()

watch(scenario, (chosen) => {
  const named = props.scenarios.find((item) => item.name === chosen)?.sources ?? []
  const stored = named.filter((source) => props.allSources.some((item) => item.name === source))
  if (stored.length) sources.value = stored
})

async function save() {
  missing.value = !name.value.trim() || !output.value.trim() || !sources.value.length
  if (missing.value) return
  const ok = await task.run('add', () =>
    buildsApi.add(name.value.trim(), {
      sources: sources.value,
      scenario: scenario.value,
      output: output.value.trim(),
    }),
  )
  if (ok) emit('added')
}
</script>

<template>
  <UiDialog :open="true" :title="t('builds.create')" :busy="!!task.running.value" @update:open="emit('close')">
    <form class="stack" @submit.prevent="save">
      <TextField
        v-model="name"
        :label="t('lists.name')"
        :hint="t('lists.nameHint')"
        :error="missing && !name.trim() ? t('lists.nameMissing') : ''"
        autocomplete="off"
      />
      <TextField
        v-model="output"
        :label="t('builds.output')"
        :hint="t('builds.outputHint')"
        :error="missing && !output.trim() ? t('builds.outputMissing') : ''"
        autocomplete="off"
      />
      <BuildFields
        v-model:sources="sources"
        v-model:scenario="scenario"
        :all-sources="allSources"
        :scenarios="scenarios"
        :error="missing && !sources.length ? t('builds.sourcesMissing') : ''"
      />
      <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
    </form>
    <template #actions>
      <DialogActions>
        <UiButton variant="ghost" :disabled="!!task.running.value" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="primary" :loading="!!task.running.value" :loading-label="t('builds.creating')" @click="save">
          {{ t('builds.create') }}
        </UiButton>
      </DialogActions>
    </template>
  </UiDialog>
</template>
