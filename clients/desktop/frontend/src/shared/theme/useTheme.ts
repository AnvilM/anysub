import { createGlobalState, useColorMode } from '@vueuse/core'
import { computed, shallowRef } from 'vue'

/** The values of `theme` in desktop.yaml. */
export type ThemePreference = 'system' | 'light' | 'dark'

/**
 * Keeps data-theme in step with the preference and, for "system", with the OS.
 * Nothing is stored here: desktop.yaml holds the choice.
 */
export const useTheme = createGlobalState(() => {
  const mode = shallowRef<'auto' | 'light' | 'dark'>('auto')
  useColorMode({ attribute: 'data-theme', storageRef: mode })

  const preference = computed<ThemePreference>(() => (mode.value === 'auto' ? 'system' : mode.value))

  function set(next: ThemePreference) {
    mode.value = next === 'system' ? 'auto' : next
  }

  return { preference, set }
})
