<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { onMounted, ref } from 'vue'
import { scenariosApi } from '@/shared/api'
import { Check } from '@/shared/icons'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCopyField } from '@/shared/ui/copy-field'
import { UiDialog } from '@/shared/ui/dialog'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { UiTextarea } from '@/shared/ui/textarea'
import { useCopied, useToast } from '@/shared/ui/toast'

const { t } = useI18n()
const props = defineProps<{ name: string }>()
const emit = defineEmits<{ close: []; remove: []; saved: [] }>()
const toast = useToast()
const copied = useCopied()
const task = useTask()
const text = ref('')
const path = ref('')
const loaded = ref(false)

onMounted(() =>
  task.run('load', async () => {
    const scenario = await scenariosApi.readText(props.name)
    text.value = scenario.text
    path.value = scenario.path
    loaded.value = true
  }),
)

async function check() {
  if (await task.run('check', () => scenariosApi.checkText(text.value))) toast.show(t('scenarios.valid'))
}
async function save() {
  if (await task.run('save', () => scenariosApi.saveText(props.name, text.value))) emit('saved')
}
</script>

<template>
  <UiDialog
    :open="true"
    tall
    :title="name"
   
    :busy="task.running.value === 'save'"
    @update:open="emit('close')"
  >
    <div class="stack">
      <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
      <template v-if="loaded">
        <UiCopyField
          :caption="t('scenarios.file')"
          :value="path"
          @copied="copied"
        />
        <UiTextarea v-model="text" :label="t('scenarios.text_label')" />
        <UiDisclosure :title="t('lists.technical')">
          <UiButton block :loading="task.running.value === 'check'" :loading-label="t('scenarios.checking')" @click="check">
            <Check class="icon" aria-hidden="true" />{{ t('scenarios.check') }}
          </UiButton>
        </UiDisclosure>
      </template>
    </div>
    <template #actions>
      <UiButton class="danger" variant="ghost" :disabled="!!task.running.value" @click="emit('remove')">{{ t('common.delete') }}</UiButton>
      <UiButton variant="ghost" :disabled="!!task.running.value" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
      <UiButton
        variant="primary"
        :disabled="!loaded"
        :loading="task.running.value === 'save'"
        :loading-label="t('scenarios.saving')"
        @click="save"
      >
        {{ t('common.save') }}
      </UiButton>
    </template>
  </UiDialog>
</template>
