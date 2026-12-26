<script setup lang="ts">
import { nextTick } from 'vue'
import { RouterView, START_LOCATION, useRouter } from 'vue-router'
import { useTheme } from '@/shared/theme'

useTheme()

useRouter().afterEach(async (to, from) => {
  if (from === START_LOCATION || to.path === from.path) return
  await nextTick()
  document.querySelector<HTMLElement>('h1')?.focus()
})
</script>

<template>
  <RouterView />
</template>
