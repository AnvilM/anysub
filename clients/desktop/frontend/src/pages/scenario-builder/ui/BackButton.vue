<script setup lang="ts">
import { ChevronRight } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'

defineEmits<{ back: [] }>()
</script>

<template>
  <div>
    <UiButton variant="ghost" size="sm" @click="$emit('back')">
      <ChevronRight class="icon turned" aria-hidden="true" /><slot />
    </UiButton>
  </div>
</template>

<style scoped>
.turned { rotate:180deg; }
</style>
