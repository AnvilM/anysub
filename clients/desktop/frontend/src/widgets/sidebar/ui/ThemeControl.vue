<script setup lang="ts">
import { useAppearance } from '@/features/appearance'
import { useI18n } from '@/shared/i18n'
import { SunMoon } from '@/shared/icons'
import DrawerControl from './DrawerControl.vue'

defineProps<{ collapsed: boolean; open: boolean }>()
defineEmits<{ toggle: []; close: [] }>()

const { t } = useI18n()
const { themes, theme, chooseTheme } = useAppearance()
</script>

<template>
  <DrawerControl
    :icon="SunMoon"
    :label="t('controls.theme')"
    :options="themes"
    :selected="theme"
    :collapsed="collapsed"
    :open="open"
    @toggle="$emit('toggle')"
    @close="$emit('close')"
    @choose="chooseTheme"
  />
</template>
