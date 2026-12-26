<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { computed, onMounted, ref } from 'vue'
import { sourcesApi, type Source, type Warning } from '@/shared/api'
import { RefreshCw } from '@/shared/icons'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCopyField } from '@/shared/ui/copy-field'
import { UiDialog } from '@/shared/ui/dialog'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { TextField } from '@/shared/ui/text-field'
import { useCopied } from '@/shared/ui/toast'

const { t } = useI18n()
const props = defineProps<{ source: Source; failure: string }>()
const emit = defineEmits<{ close: []; remove: []; saved: [warnings: Warning[]]; failed: [message: string] }>()

const copied = useCopied()
const task = useTask()
// The URL is a secret, so it stays out of the query cache.
const url = ref('')
const next = ref('')
const message = computed(() => task.error.value || props.failure)

onMounted(() => task.run('url', async () => (url.value = await sourcesApi.url(props.source.name))))

async function download(key: 'save' | 'update', call: () => Promise<Warning[]>) {
  let warnings: Warning[] = []
  const ok = await task.run(key, async () => (warnings = await call()))
  if (ok) emit('saved', warnings)
  else if (key === 'update') emit('failed', task.error.value)
}

const save = () => next.value.trim() && download('save', () => sourcesApi.edit(props.source.name, next.value))
const update = () => download('update', () => sourcesApi.update(props.source.name))
</script>

<template>
  <UiDialog
    :open="true"
    tall
    :title="source.name"
   
    :busy="task.running.value === 'save' || task.running.value === 'update'"
    @update:open="emit('close')"
  >
    <div class="stack">
      <UiNote v-if="message" tone="error">{{ message }}</UiNote>
      <UiCopyField
        :caption="t('sources.url')"
        :value="url"
        secret
        @copied="copied"
      />
      <form @submit.prevent="save">
        <TextField
          v-model="next"
          :label="t('sources.newUrl')"
          :hint="t('sources.newUrlHint')"
          autocomplete="off"
        />
      </form>
      <UiDisclosure :title="t('lists.technical')">
        <UiButton block :loading="task.running.value === 'update'" :loading-label="t('sources.updating')" @click="update">
          <RefreshCw class="icon" aria-hidden="true" />{{ t('sources.update') }}
        </UiButton>
      </UiDisclosure>
    </div>
    <template #actions>
      <UiButton class="danger" variant="ghost" :disabled="!!task.running.value" @click="emit('remove')">{{ t('common.delete') }}</UiButton>
      <UiButton variant="ghost" :disabled="!!task.running.value" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
      <UiButton
        variant="primary"
        :disabled="!next.trim()"
        :loading="task.running.value === 'save'"
        :loading-label="t('sources.saving')"
        @click="save"
      >
        {{ t('common.save') }}
      </UiButton>
    </template>
  </UiDialog>
</template>
