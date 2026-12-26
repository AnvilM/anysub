import { createI18n } from 'vue-i18n'
import { en } from './locales/en'
import { ru } from './locales/ru'

export type Language = 'ru' | 'en'

/** The first language of the device that the interface has, else English. */
export function deviceLanguage(): Language {
  for (const tag of navigator.languages) {
    const prefix = tag.slice(0, 2)
    if (prefix === 'ru' || prefix === 'en') return prefix
  }
  return 'en'
}

export const i18n = createI18n({
  legacy: false,
  locale: deviceLanguage() as Language,
  fallbackLocale: 'en',
  messages: { en, ru },
})
