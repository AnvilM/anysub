<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import DialogActions from './DialogActions.vue'
import UiDialog from './UiDialog.vue'

defineProps<{ title: string; text: string; confirmLabel: string; busy?: boolean; error?: string }>()
const emit = defineEmits<{ confirm: []; close: [] }>()
const { t } = useI18n()
</script>

<template>
  <UiDialog :open="true" :title="title" :busy="busy" @update:open="emit('close')">
    <div class="stack">
      <p>{{ text }}</p>
      <UiNote v-if="error" tone="error">{{ error }}</UiNote>
    </div>
    <template #actions>
      <DialogActions>
        <UiButton variant="ghost" @click="emit('close')">{{ t('common.cancel') }}</UiButton>
        <UiButton variant="danger" :loading="busy" :loading-label="confirmLabel" @click="emit('confirm')">
          {{ confirmLabel }}
        </UiButton>
      </DialogActions>
    </template>
  </UiDialog>
</template>
