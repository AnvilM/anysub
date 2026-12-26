import { createGlobalState } from '@vueuse/core'
import { computed, watchEffect } from 'vue'
import { deviceLanguage, i18n, type Language } from './instance'

/**
 * The language of the interface; <html lang> follows it. Nothing is stored
 * here: desktop.yaml holds the choice.
 */
export const useLanguage = createGlobalState(() => {
  const locale = i18n.global.locale
  const language = computed<Language>(() => locale.value)

  watchEffect(() => {
    document.documentElement.lang = locale.value
  })

  /** An empty value means not set: the language of the device. */
  function set(next: Language | '') {
    locale.value = next || deviceLanguage()
  }

  return { language, set }
})
