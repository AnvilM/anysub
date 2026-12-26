<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, reactive, watch } from 'vue'
import {
  errorMessage,
  invalidate,
  latencyApi,
  preferencesApi,
  queryKeys,
  sessionApi,
  settingsApi,
  type Settings,
  type Target,
} from '@/shared/api'
import { CircleAlert } from '@/shared/icons'
import { useDelayedFlag } from '@/shared/lib/delayed'
import { useTask } from '@/shared/lib/task'
import { UiBadge } from '@/shared/ui/badge'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { UiSwitch } from '@/shared/ui/choice'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { PageHeader } from '@/shared/ui/page-header'
import { UiSkeleton } from '@/shared/ui/skeleton'
import { StatusState } from '@/shared/ui/status-state'
import { TextField } from '@/shared/ui/text-field'
import { useToast } from '@/shared/ui/toast'
import AppearanceCard from './AppearanceCard.vue'

const { t } = useI18n()
const queries = useQueryClient()
const toast = useToast()
const settings = useQuery({ queryKey: queryKeys.settings, queryFn: settingsApi.get })
const preferences = useQuery({ queryKey: queryKeys.preferences, queryFn: preferencesApi.get })
const engines = useQuery({ queryKey: queryKeys.engines, queryFn: settingsApi.engines })
const session = useQuery({ queryKey: queryKeys.session, queryFn: sessionApi.state })
const test = useQuery({ queryKey: queryKeys.latency, queryFn: latencyApi.state })
const skeleton = useDelayedFlag(() => settings.isPending.value || preferences.isPending.value, 200)

const blocked = computed(() => {
  if (session.data.value?.running) return t('settings.stopBuild', { build: session.data.value.build })
  if (test.data.value?.running) return t('settings.waitTest')
  return ''
})

const form = reactive({
  singBox: '',
  xray: '',
  testUrl: '',
  testTimeout: '',
  httpTimeout: '',
  userAgent: '',
  dnsTimeout: '',
  primary: '',
  fallback: '',
})

watch(
  () => settings.data.value,
  (value) => {
    if (!value) return
    const { singBox, xray, httpTimeout, userAgent, dnsTimeout, doh } = value
    Object.assign(form, { singBox, xray, httpTimeout, userAgent, dnsTimeout })
    form.primary = doh[0] ?? ''
    form.fallback = doh[1] ?? ''
  },
  { immediate: true },
)
watch(
  () => [preferences.data.value?.testUrl, preferences.data.value?.testTimeout],
  ([url, timeout]) => Object.assign(form, { testUrl: url ?? '', testTimeout: timeout ?? '' }),
  { immediate: true },
)

const engineTask = useTask()
const testTask = useTask()
const windowTask = useTask()
const networkTask = useTask()

/** Stores the fields of one card over the stored settings. */
function store(task: ReturnType<typeof useTask>, key: string, change: (stored: Settings) => Partial<Settings>) {
  const stored = settings.data.value
  if (!stored || blocked.value) return
  void task.run(key, async () => {
    await settingsApi.save({ ...stored, ...change(stored) })
    await invalidate(queries, 'settings', 'engines', 'builds')
    toast.show(t('settings.saved'))
  })
}

const saveEngines = () => store(engineTask, 'save', () => ({ singBox: form.singBox, xray: form.xray }))
const saveNetwork = () =>
  store(networkTask, 'save', (stored) => ({
    httpTimeout: form.httpTimeout,
    userAgent: form.userAgent,
    dnsTimeout: form.dnsTimeout,
    // The screen shows two servers; the rest of the list is kept.
    doh: [form.primary, form.fallback, ...stored.doh.slice(2)].map((url) => url.trim()).filter(Boolean),
  }))

function saveTest() {
  void testTask.run('save', async () => {
    await preferencesApi.saveTest(form.testUrl.trim(), form.testTimeout)
    await invalidate(queries, 'preferences')
    toast.show(t('settings.saved'))
  })
}

function setTray(enabled: boolean) {
  void windowTask.run('tray', async () => {
    await preferencesApi.setCloseToTray(enabled)
    await invalidate(queries, 'preferences')
  })
}

const engineNames: Record<Target, string> = { 'sing-box': 'sing-box', xray: 'Xray', links: '' }
const engine = (target: Target) => engines.data.value?.find((item) => item.target === target)
</script>

<template>
  <div class="page">
    <PageHeader :title="t('nav.settings')" :text="t('settings.text')" />
    <StatusState
      v-if="settings.error.value || preferences.error.value"
      :icon="CircleAlert"
      :title="t('lists.loadFailed')"
      :text="errorMessage(settings.error.value ?? preferences.error.value)"
    >
      <UiButton @click="settings.refetch(), preferences.refetch()">{{ t('common.retry') }}</UiButton>
    </StatusState>
    <template v-else-if="settings.isPending.value || preferences.isPending.value">
      <template v-if="skeleton"><UiSkeleton /><UiSkeleton /></template>
    </template>
    <template v-else>
      <p v-if="blocked" class="t-meta">{{ blocked }}</p>
      <div class="grid">
      <AppearanceCard />
      <UiCard as="form" class="section" @submit.prevent="saveEngines">
        <h2 class="t-h3">{{ t('settings.engines') }}</h2>
        <template v-for="target in (['sing-box', 'xray'] as const)" :key="target">
          <TextField
            v-if="target === 'sing-box'"
            v-model="form.singBox"
            :label="t('settings.singBoxPath')"
            :hint="t('settings.pathHint')"
          />
          <TextField v-else v-model="form.xray" :label="t('settings.xrayPath')" :hint="t('settings.pathHint')" />
          <div v-if="engine(target)" class="engine">
            <UiBadge :tone="engine(target)!.found ? 'success' : 'error'">
              {{ engine(target)!.found
                ? t('settings.found', { version: engine(target)!.version })
                : t('settings.notFound', { engine: engineNames[target] }) }}
            </UiBadge>
            <p v-if="engine(target)!.error" class="t-meta">{{ engine(target)!.error }}</p>
          </div>
        </template>
        <UiNote v-if="engineTask.error.value" tone="error">{{ engineTask.error.value }}</UiNote>
        <UiButton type="submit" size="sm" block :disabled="!!blocked" :loading="!!engineTask.running.value" :loading-label="t('settings.saving')">
          {{ t('common.save') }}
        </UiButton>
      </UiCard>

      <UiCard as="form" class="section" @submit.prevent="saveTest">
        <h2 class="t-h3">{{ t('settings.latency') }}</h2>
        <TextField v-model="form.testUrl" :label="t('settings.testUrl')" :hint="t('settings.testUrlHint')" />
        <TextField v-model="form.testTimeout" :label="t('settings.testTimeout')" :hint="t('settings.testTimeoutHint')" />
        <UiNote v-if="testTask.error.value" tone="error">{{ testTask.error.value }}</UiNote>
        <UiButton type="submit" size="sm" block :loading="!!testTask.running.value" :loading-label="t('settings.saving')">{{ t('common.save') }}</UiButton>
      </UiCard>

      <UiCard as="section" class="section">
        <h2 class="t-h3">{{ t('settings.window') }}</h2>
        <UiSwitch
          :checked="!!preferences.data.value?.closeToTray"
          :busy="!!windowTask.running.value"
          @change="setTray"
        >
          {{ t('settings.tray') }}
        </UiSwitch>
        <UiNote v-if="windowTask.error.value" tone="error">{{ windowTask.error.value }}</UiNote>
      </UiCard>

      <UiCard as="section">
        <UiDisclosure :title="t('settings.network')" heading="h2" plain>
          <form class="stack" @submit.prevent="saveNetwork">
            <TextField v-model="form.httpTimeout" :label="t('settings.httpTimeout')" />
            <TextField v-model="form.userAgent" :label="t('settings.userAgent')" />
            <TextField v-model="form.dnsTimeout" :label="t('settings.dnsTimeout')" />
            <TextField v-model="form.primary" :label="t('settings.dohPrimary')" />
            <TextField v-model="form.fallback" :label="t('settings.dohFallback')" />
            <UiNote v-if="networkTask.error.value" tone="error">{{ networkTask.error.value }}</UiNote>
            <UiButton
              type="submit"
              size="sm"
              block
              :disabled="!!blocked"
              :loading="networkTask.running.value === 'save'"
              :loading-label="t('settings.saving')"
            >
              {{ t('common.save') }}
            </UiButton>
          </form>
          <UiSwitch
            :checked="!!settings.data.value?.followRedirects"
            :busy="!!blocked || !!networkTask.running.value"
            @change="(on) => store(networkTask, 'redirects', () => ({ followRedirects: on }))"
          >
            {{ t('settings.redirects') }}
          </UiSwitch>
          <UiSwitch
            :checked="!!settings.data.value?.gzip"
            :busy="!!blocked || !!networkTask.running.value"
            @change="(on) => store(networkTask, 'gzip', () => ({ gzip: on }))"
          >
            {{ t('settings.gzip') }}
          </UiSwitch>
        </UiDisclosure>
      </UiCard>
      </div>
    </template>
  </div>
</template>

<style scoped>
.page { display:flex; flex-direction:column; gap:var(--space-6); inline-size:100%; max-inline-size:var(--w-content);
  margin-inline:auto; container-type:inline-size; }
.grid { display:grid; grid-template-columns:minmax(0,1fr); gap:var(--space-5); align-items:start; }
@media (min-width:1024px) { .grid { grid-template-columns:repeat(2,minmax(0,1fr)); } }
.section { display:flex; flex-direction:column; gap:var(--space-4); }
.engine { display:flex; flex-direction:column; align-items:flex-start; gap:var(--space-1); }
</style>
