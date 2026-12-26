<script setup lang="ts">
import { computed, useId } from 'vue'
import { UiSegmented } from '@/shared/ui/segmented'

const props = defineProps<{
  label: string
  options: { value: string; label: string }[]
}>()
const value = defineModel<string>({ required: true })
const id = useId()

// Few short choices are all shown; the length is that of the translated label.
const segmented = computed(() => props.options.length <= 4 && props.options.every((o) => o.label.length < 12))
</script>

<template>
  <UiSegmented v-if="segmented" v-model="value" :label="label" :options="options" caption />
  <div v-else class="field">
    <label :for="id">{{ label }}</label>
    <select :id="id" v-model="value" class="input">
      <option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option>
    </select>
  </div>
</template>

<style scoped>
.field { display:flex; flex-direction:column; gap:var(--space-2); }
.field label { align-self:flex-start; font-size:var(--text-label); font-weight:500; }
.input { inline-size:100%; min-block-size:var(--control-md); padding:var(--space-3) var(--space-4);
  background:var(--bg-surface); border:1px solid var(--border-control); border-radius:var(--radius-md);
  font-size:var(--text-body); box-shadow:0 0 0 0 transparent;
  transition:border-color var(--dur-focus) ease-out,box-shadow var(--dur-focus) ease-out; }
.input:focus, .input:focus-visible { outline:2px solid transparent; outline-offset:0; border-color:var(--accent);
  box-shadow:0 0 0 1px var(--accent); }
select.input { appearance:auto; }
</style>
