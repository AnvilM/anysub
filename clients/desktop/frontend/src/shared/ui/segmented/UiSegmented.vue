<script setup lang="ts" generic="T extends string">
import { useId } from 'vue'

defineProps<{
  options: { value: T; label: string }[]
  label: string
  /** Show the label above the track. */
  caption?: boolean
  /** Buttons that switch the sections of a page, not radios for a value. */
  tabs?: boolean
}>()
const model = defineModel<T>({ required: true })
const name = useId()
</script>

<template>
  <div class="wrap">
    <span v-if="caption" :id="`${name}-caption`" class="t-label">{{ label }}</span>
    <div
      class="seg"
      :role="tabs ? 'group' : 'radiogroup'"
      :aria-label="caption ? undefined : label"
      :aria-labelledby="caption ? `${name}-caption` : undefined"
    >
      <template v-for="option in options" :key="option.value">
        <button v-if="tabs" type="button" :aria-pressed="model === option.value" @click="model = option.value">
          {{ option.label }}
        </button>
        <label v-else>
          <input v-model="model" type="radio" :name="name" :value="option.value" />
          {{ option.label }}
        </label>
      </template>
    </div>
  </div>
</template>

<style scoped>
.wrap { display:flex; flex-direction:column; gap:var(--space-2); min-inline-size:0; }
.seg { display:flex; gap:var(--space-1); padding:var(--space-1); background:var(--bg-subtle);
  border-radius:var(--radius-full); overflow-x:auto; }
.seg label, .seg button { flex:1 0 auto; position:relative; display:flex; justify-content:center; align-items:center;
  min-block-size:var(--control-sm); padding-inline:var(--space-3); border:0; border-radius:var(--radius-full);
  background:none; cursor:pointer; white-space:nowrap; }
.seg input { position:absolute; opacity:0; }
.seg label:has(:checked), .seg button[aria-pressed="true"] { background:var(--bg-surface); font-weight:500; }
/* The track clips what leaves it, so the ring is drawn inside. */
.seg label:has(:focus-visible), .seg button:focus-visible { outline:3px solid var(--accent); outline-offset:-3px; }
@media (max-width:439px) { .seg label, .seg button { font-size:var(--text-meta); padding-inline:var(--space-2); } }
</style>
