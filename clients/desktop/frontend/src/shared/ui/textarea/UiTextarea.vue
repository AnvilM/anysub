<script setup lang="ts">
import { useId } from 'vue'

defineProps<{ label: string }>()
const value = defineModel<string>({ required: true })
const id = useId()
</script>

<template>
  <div class="field">
    <label :for="id">{{ label }}</label>
    <textarea :id="id" v-model="value" class="input" spellcheck="false" autocomplete="off" />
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
textarea.input { min-block-size:8rem; resize:vertical; }
</style>
