<script setup lang="ts" generic="T extends string">
import { onClickOutside } from '@vueuse/core'
import { type Component, useId, useTemplateRef } from 'vue'
import { Check, ChevronDown, ChevronUp } from '@/shared/icons'

const props = defineProps<{
  icon: Component
  label: string
  options: { value: T; label: string; icon?: Component; code?: string }[]
  selected: T
  collapsed: boolean
  open: boolean
}>()
const emit = defineEmits<{ toggle: []; close: []; choose: [value: T] }>()

const root = useTemplateRef<HTMLElement>('root')
const button = useTemplateRef<HTMLButtonElement>('button')
const listId = useId()

onClickOutside(root, () => props.open && emit('close'))

function dismiss() {
  if (!props.open) return
  emit('close')
  button.value?.focus()
}

function choose(value: T) {
  emit('choose', value)
  dismiss()
}
</script>

<template>
  <div ref="root" class="control" @keydown.esc="dismiss">
    <button
      ref="button"
      type="button"
      class="item"
      :class="{ 'is-collapsed': collapsed }"
      :title="label"
      :aria-label="label"
      :aria-expanded="open"
      :aria-controls="listId"
      @click="emit('toggle')"
    >
      <component :is="icon" class="icon icon-md" aria-hidden="true" />
      <span class="label">{{ label }}</span>
      <component :is="open ? ChevronUp : ChevronDown" v-if="!collapsed" class="icon icon-md end" aria-hidden="true" />
    </button>
    <div :id="listId" class="drawer" :class="{ 'is-open': open }" :inert="!open">
      <div class="clip">
        <div class="options">
          <button
            v-for="option in options"
            :key="option.value"
            type="button"
            class="item option"
            :class="{ 'is-collapsed': collapsed }"
            :title="option.label"
            :aria-label="option.label"
            :aria-pressed="selected === option.value"
            @click="choose(option.value)"
          >
            <component :is="option.icon" v-if="option.icon" class="icon icon-md" aria-hidden="true" />
            <span v-else class="code icon-md" aria-hidden="true">{{ option.code }}</span>
            <span class="label">{{ option.label }}</span>
            <Check v-if="selected === option.value && !collapsed" class="icon end" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.control { display:flex; flex-direction:column; }
.item { display:flex; align-items:center; gap:var(--space-3); min-block-size:3rem; min-inline-size:0;
  padding:0 .875rem; border:1px solid transparent; border-radius:var(--radius-md); background:none;
  color:var(--text-secondary); font-size:var(--text-label); font-weight:500; line-height:1.4;
  text-align:start; white-space:nowrap; cursor:pointer; }
.item[aria-pressed="true"] { background:var(--bg-subtle); color:var(--text-primary); }
.end { margin-inline-start:auto; }
.code { display:inline-grid; place-items:center; flex:none; font-size:var(--text-label); font-weight:500; }
.drawer { display:grid; grid-template-rows:0fr; transition:grid-template-rows var(--dur-base) var(--ease-out); }
.drawer.is-open { grid-template-rows:1fr; }
.clip { min-block-size:0; overflow:hidden; }
.options { display:flex; flex-direction:column; gap:var(--space-1); padding-block-start:var(--space-1); }
/* The list clips what leaves it, so the focus ring is drawn inside. */
.option:focus-visible { outline-offset:-3px; }
@media (hover:hover) { .item:hover { background:var(--bg-hover); } }
@media (min-width:640px) {
  .item.is-collapsed { justify-content:center; padding:0; }
  .item.is-collapsed .label { display:none; }
  .item.is-collapsed[aria-pressed="true"] { border-color:var(--border-control); }
}
</style>
