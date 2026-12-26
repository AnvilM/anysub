<script setup lang="ts">
import { useAppearance } from '@/features/appearance'
import { useI18n } from '@/shared/i18n'
import { Languages } from '@/shared/icons'
import DrawerControl from './DrawerControl.vue'

defineProps<{ collapsed: boolean; open: boolean }>()
defineEmits<{ toggle: []; close: [] }>()

const { t } = useI18n()
const { languages, language, chooseLanguage } = useAppearance()
</script>

<template>
  <DrawerControl
    :icon="Languages"
    :label="t('controls.language')"
    :options="languages"
    :selected="language"
    :collapsed="collapsed"
    :open="open"
    @toggle="$emit('toggle')"
    @close="$emit('close')"
    @choose="chooseLanguage"
  />
</template>
