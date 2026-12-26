import { shallowRef } from 'vue'
import { errorMessage } from '@/shared/api'

/** One action of a view at a time: which one runs and why the last one failed. */
export function useTask() {
  const running = shallowRef('')
  const error = shallowRef('')

  /** False when the action failed or another one is running. */
  async function run(key: string, action: () => Promise<unknown>): Promise<boolean> {
    if (running.value) return false
    running.value = key
    error.value = ''
    try {
      await action()
      return true
    } catch (cause) {
      error.value = errorMessage(cause)
      return false
    } finally {
      running.value = ''
    }
  }

  return { running, error, run }
}
