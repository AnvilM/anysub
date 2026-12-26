import { createGlobalState } from '@vueuse/core'
import { shallowRef } from 'vue'
import { useI18n } from '@/shared/i18n'

export interface Toast {
  id: number
  tone: 'success' | 'error'
  message: string
  actionLabel?: string
  action?: () => void
}

/** At most one toast at a time. */
export const useToast = createGlobalState(() => {
  const toast = shallowRef<Toast | null>(null)
  let next = 0
  function show(message: string, options: Partial<Omit<Toast, 'id' | 'message'>> = {}) {
    toast.value = { id: ++next, tone: 'success', message, ...options }
  }
  function close() {
    toast.value = null
  }
  return { toast, show, close }
})

/** Says whether a copy to the clipboard worked. */
export function useCopied() {
  const { show } = useToast()
  const { t } = useI18n()
  return (ok: boolean) => show(t(ok ? 'common.copied' : 'common.copyFailed'), { tone: ok ? 'success' : 'error' })
}
