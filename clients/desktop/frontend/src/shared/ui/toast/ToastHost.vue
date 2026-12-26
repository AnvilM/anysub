<script setup lang="ts">
import { useMutationObserver } from '@vueuse/core'
import { shallowRef, watch } from 'vue'
import UiToast from './UiToast.vue'
import { useToast } from './useToast'

const { toast, close } = useToast()
const target = shallowRef<HTMLElement>(document.body)

// A modal dialog covers the page, so the toast goes inside the topmost one, and
// moves when a dialog opens or goes away.
function place() {
  const dialogs = document.querySelectorAll<HTMLElement>('dialog[open]')
  target.value = dialogs[dialogs.length - 1] ?? document.body
}
watch(toast, place, { flush: 'post' })
useMutationObserver(document.body, () => toast.value && place(), {
  subtree: true,
  childList: true,
  attributeFilter: ['open'],
})

function act() {
  toast.value?.action?.()
  close()
}
</script>

<template>
  <Teleport :to="target">
    <UiToast
      v-if="toast"
      :key="toast.id"
      :tone="toast.tone"
      :message="toast.message"
      :action-label="toast.actionLabel"
      @action="act"
      @close="close"
    />
  </Teleport>
</template>
