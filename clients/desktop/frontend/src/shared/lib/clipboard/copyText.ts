import { Clipboard } from '@wailsio/runtime'

/** Copies text through the system clipboard. False when that failed. */
export async function copyText(text: string): Promise<boolean> {
  try {
    await Clipboard.SetText(text)
    return true
  } catch {
    return false
  }
}
