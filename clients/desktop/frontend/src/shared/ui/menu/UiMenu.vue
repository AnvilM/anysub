<script setup lang="ts">
import { onClickOutside } from '@vueuse/core'
import { nextTick, ref, useId, useTemplateRef } from 'vue'
import { EllipsisVertical } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'

defineProps<{
  label: string
  items: { id: string; label: string; disabled?: boolean }[]
}>()
const emit = defineEmits<{ select: [id: string] }>()

const open = ref(false)
const root = useTemplateRef<HTMLElement>('root')
const menuId = useId()
const enabled = () => [...(root.value?.querySelectorAll<HTMLElement>('[role="menuitem"]:not(:disabled)') ?? [])]
const trigger = () => root.value?.querySelector<HTMLElement>('[aria-haspopup]')

onClickOutside(root, () => (open.value = false))

async function toggle() {
  open.value = !open.value
  if (!open.value) return
  await nextTick()
  enabled()[0]?.focus()
}

function close() {
  open.value = false
  trigger()?.focus()
}

function move(step: number) {
  const items = enabled()
  const at = items.indexOf(document.activeElement as HTMLElement)
  items[(at + step + items.length) % items.length]?.focus()
}

function select(id: string) {
  close()
  emit('select', id)
}
</script>

<template>
  <div ref="root" class="menu-root" @keydown.esc.stop="close" @focusout="(e) => !root?.contains(e.relatedTarget as Node) && (open = false)">
    <UiButton
      variant="ghost"
      size="sm"
      icon-only
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-controls="menuId"
      :aria-label="label"
      :title="label"
      @click="toggle"
    >
      <EllipsisVertical class="icon icon-md" aria-hidden="true" />
    </UiButton>
    <div v-if="open" :id="menuId" class="menu" role="menu" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)">
      <UiButton
        v-for="item in items"
        :key="item.id"
        variant="ghost"
        size="sm"
        role="menuitem"
        :disabled="item.disabled"
        @click="select(item.id)"
      >
        {{ item.label }}
      </UiButton>
    </div>
  </div>
</template>

<style scoped>
/* The popup hangs under the row that holds the menu, which is positioned. */
.menu { position:absolute; inset-inline-end:var(--space-4); inset-block-start:calc(100% - var(--space-3));
  z-index:var(--z-overlay); display:flex; flex-direction:column; min-inline-size:13rem; padding:var(--space-2);
  background:var(--bg-surface); border:1px solid var(--border-subtle); border-radius:var(--radius-lg);
  box-shadow:var(--shadow-float); }
.menu :deep(.btn) { justify-content:flex-start; }
</style>
