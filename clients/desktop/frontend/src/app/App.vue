<script setup lang="ts">
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { nextTick, onUnmounted, ref, watch, watchEffect } from 'vue'
import { RouterView, START_LOCATION, useRoute, useRouter } from 'vue-router'
import { onSession, onTest, preferencesApi, queryKeys } from '@/shared/api'
import { useI18n, useLanguage } from '@/shared/i18n'
import { useTheme } from '@/shared/theme'
import { SkipLink } from '@/shared/ui/skip-link'
import { ToastHost } from '@/shared/ui/toast'
import { AppSidebar } from '@/widgets/sidebar'

useTheme()
const collapsed = ref(false)

const { set: setLanguage } = useLanguage()
const preferences = useQuery({ queryKey: queryKeys.preferences, queryFn: preferencesApi.get })
watch(() => preferences.data.value?.language, (language) => language !== undefined && setLanguage(language), { immediate: true })

const { t } = useI18n()
const route = useRoute()
watchEffect(() => {
  const name = typeof route.params.name === 'string' ? route.params.name : ''
  const title = name || (typeof route.meta.title === 'string' ? t(route.meta.title) : '')
  document.title = title ? `${title} — anysub` : 'anysub'
})

// Long work reports through events; the queries hold what it reports.
const queries = useQueryClient()
const offSession = onSession((state) => queries.setQueryData(queryKeys.session, state))
const offTest = onTest(() => void queries.invalidateQueries({ queryKey: queryKeys.latency }))
onUnmounted(() => {
  offSession()
  offTest()
})

useRouter().afterEach(async (to, from) => {
  if (from === START_LOCATION || to.path === from.path) return
  await nextTick()
  document.querySelector<HTMLElement>('h1')?.focus()
})

// The router owns the hash, so the link moves the focus itself.
function skip(event: Event) {
  event.preventDefault()
  document.getElementById('main')?.focus()
}
</script>

<template>
  <SkipLink href="#main" @click="skip">{{ t('controls.skip') }}</SkipLink>
  <div class="app" :class="{ 'is-collapsed': collapsed }">
    <AppSidebar v-model:collapsed="collapsed" />
    <main id="main" class="main" tabindex="-1">
      <RouterView :key="$route.path" />
    </main>
  </div>
  <ToastHost />
</template>

<style scoped>
.app { display:grid; grid-template-columns:264px minmax(0,1fr); min-block-size:100vh; min-block-size:100dvh;
  transition:grid-template-columns var(--dur-base) var(--ease-out); }
.main { inline-size:100%; min-inline-size:0; max-inline-size:calc(var(--w-wide) + 2 * var(--gutter)); margin-inline:auto;
  padding:var(--space-7) var(--gutter); display:flex; flex-direction:column; gap:var(--space-6); }
@media (min-width:640px) { .app.is-collapsed { grid-template-columns:84px minmax(0,1fr); } }
@media (max-width:639px) {
  .app { display:block; }
  .main { padding-block-end:calc(104px + env(safe-area-inset-bottom)); }
}
</style>
