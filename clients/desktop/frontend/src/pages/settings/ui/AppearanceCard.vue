<script setup lang="ts">
import { useAppearance } from '@/features/appearance'
import { useI18n } from '@/shared/i18n'
import { UiCard } from '@/shared/ui/card'
import { UiSegmented } from '@/shared/ui/segmented'

const { t } = useI18n()
const { themes, languages, theme, language, chooseTheme, chooseLanguage } = useAppearance()
</script>

<template>
  <UiCard as="section" class="appearance">
    <h2 class="t-h3">{{ t('controls.appearance') }}</h2>
    <UiSegmented caption :model-value="theme" :options="themes" :label="t('controls.theme')" @update:model-value="chooseTheme" />
    <UiSegmented
      caption
      :model-value="language"
      :options="languages"
      :label="t('controls.language')"
      @update:model-value="chooseLanguage"
    />
  </UiCard>
</template>

<style scoped>
.appearance { display:flex; flex-direction:column; gap:var(--space-4); }
@media (min-width:640px) { .appearance { display:none; } }
</style>
