<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { ref } from 'vue'
import { sourcesApi, type Warning } from '@/shared/api'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { DialogActions, UiDialog } from '@/shared/ui/dialog'
import { TextField } from '@/shared/ui/text-field'

const { t } = useI18n()
const emit = defineEmits<{ close: []; added: [name: string, warnings: Warning[]] }>()
const name = ref('')
const url = ref('')
const missing = ref(false)
const task = useTask()

async function save() {
  missing.value = !name.value.trim() || !url.value.trim()
  if (missing.value) return
  let warnings: Warning[] = []
  const ok = await task.run('add', async () => {
    warnings = await sourcesApi.add(name.value.trim(), url.value)
  })
  if (ok) emit('added', name.value.trim(), warnings)
}
</script>

<template>
  <UiDialog :open="true" :title="t('sources.create')" :busy="!!task.running.value" @update:open="emit('close')">
    <form id="source-add" class="stack" @submit.prevent="save">
      <TextField
        v-model="name"
        :label="t('lists.name')"
        :hint="t('lists.nameHint')"
        :error="missing && !name.trim() ? t('lists.nameMissing') : ''"
        autocomplete="off"
      />
      <TextField
        v-model="url"
        :label="t('sources.url')"
        :error="missing && !url.trim() ? t('sources.urlMissing') : ''"
        autocomplete="off"
      />
      <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
    </form>
    <template #actions>
      <DialogActions>
        <UiButton variant="ghost" :disabled="!!task.running.value" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="primary" :loading="!!task.running.value" :loading-label="t('sources.adding')" @click="save">
          {{ t('sources.create') }}
        </UiButton>
      </DialogActions>
    </template>
  </UiDialog>
</template>
