import { useMutation, useQuery } from '@tanstack/vue-query'
import { computed, watch } from 'vue'
import { errorMessage, preferencesApi, queryKeys } from '@/shared/api'
import { type Language, useI18n, useLanguage } from '@/shared/i18n'
import { Monitor, Moon, Sun } from '@/shared/icons'
import { type ThemePreference, useTheme } from '@/shared/theme'
import { useToast } from '@/shared/ui/toast'

/** The choice of the theme and the language: applied at once, then saved. */
export function useAppearance() {
  const { t } = useI18n()
  const { preference, set: setTheme } = useTheme()
  const { language, set: setLanguage } = useLanguage()
  const toast = useToast()
  const onError = (error: unknown) => toast.show(errorMessage(error), { tone: 'error' })

  const stored = useQuery({ queryKey: queryKeys.preferences, queryFn: preferencesApi.get })
  watch(() => stored.data.value?.theme, (theme) => theme && setTheme(theme), { immediate: true })

  const saveTheme = useMutation({ mutationFn: preferencesApi.setTheme, onError })
  const saveLanguage = useMutation({ mutationFn: preferencesApi.setLanguage, onError })

  const themes = computed(() => [
    { value: 'light' as const, label: t('controls.light'), icon: Sun },
    { value: 'dark' as const, label: t('controls.dark'), icon: Moon },
    { value: 'system' as const, label: t('controls.device'), icon: Monitor },
  ])
  // Each language is named in itself, so these names are not catalog strings.
  const ownName = (code: Language) => {
    const name = new Intl.DisplayNames([code], { type: 'language' }).of(code) ?? code
    return name.charAt(0).toLocaleUpperCase(code) + name.slice(1)
  }
  const languages = (['ru', 'en'] as const).map((value) => ({ value, label: ownName(value), code: value.toUpperCase() }))

  function chooseTheme(theme: ThemePreference) {
    setTheme(theme)
    saveTheme.mutate(theme)
  }

  function chooseLanguage(next: Language) {
    setLanguage(next)
    saveLanguage.mutate(next)
  }

  return { themes, languages, theme: preference, language, chooseTheme, chooseLanguage }
}
