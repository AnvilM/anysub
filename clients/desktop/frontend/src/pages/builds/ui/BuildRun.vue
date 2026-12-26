<script setup lang="ts">
import { useI18n, warningText } from '@/shared/i18n'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { computed, ref, shallowRef } from 'vue'
import {
  invalidate,
  latencyApi,
  preferencesApi,
  queryKeys,
  sessionApi,
  systemApi,
  type Preparation,
  type SessionState,
} from '@/shared/api'
import { Gauge, Play, Square, X } from '@/shared/icons'
import { useDelayedFlag } from '@/shared/lib/delayed'
import { number } from '@/shared/lib/format'
import { useTask } from '@/shared/lib/task'
import { UiNote } from '@/shared/ui/note'
import { UiButton } from '@/shared/ui/button'
import { UiCopyField } from '@/shared/ui/copy-field'
import { DialogActions, UiDialog } from '@/shared/ui/dialog'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { useCopied } from '@/shared/ui/toast'

type Question = 'bypass' | 'tun' | 'elevate'

const { t } = useI18n()
const props = defineProps<{ build: string }>()
const queries = useQueryClient()
const copied = useCopied()
const task = useTask()
const session = useQuery({ queryKey: queryKeys.session, queryFn: sessionApi.state })
const test = useQuery({ queryKey: queryKeys.latency, queryFn: latencyApi.state })

const prepared = shallowRef<Preparation | null>(null)
const question = ref<Question | ''>('')
const failed = shallowRef<SessionState | null>(null)

const running = computed(() => !!session.data.value?.running && session.data.value.build === props.build)
const result = computed(() => (test.data.value?.build === props.build ? test.data.value : null))
const testing = computed(() => !!result.value?.running)
const cancellable = useDelayedFlag(testing, 5000)
/** Why the last start failed or the core ended by itself. */
const ended = computed(() => {
  if (running.value) return null
  if (failed.value) return failed.value
  const state = session.data.value
  return state?.build === props.build && state.error ? state : null
})
const warnings = computed(() => [...(prepared.value?.warnings ?? []), ...(result.value?.warnings ?? [])])
// Open at first sight when something is going on.
const open = running.value || testing.value

async function launch() {
  question.value = ''
  const state = await sessionApi.start(props.build)
  if (state.running) queries.setQueryData(queryKeys.session, state)
  else failed.value = state
}

/** Asks what is left to ask, then starts. */
async function proceed(passed: Question[]) {
  const state = prepared.value!
  const wanted: Record<Question, boolean> = { bypass: state.bypass, tun: state.tunNotice, elevate: state.elevate }
  const next = (['bypass', 'tun', 'elevate'] as const).find((key) => wanted[key] && !passed.includes(key))
  if (next) question.value = next
  else await launch()
}

function start() {
  failed.value = null
  question.value = ''
  void task.run('start', async () => {
    prepared.value = await sessionApi.prepare(props.build)
    await invalidate(queries, 'preferences')
    if (prepared.value.error) throw new Error(prepared.value.error)
    await proceed([])
  })
}

function confirm() {
  const asked = question.value as Question
  void task.run('start', async () => {
    if (asked === 'elevate') return systemApi.restartElevated()
    if (asked === 'tun') await preferencesApi.confirmTun()
    await proceed(asked === 'tun' ? ['bypass', 'tun'] : ['bypass'])
  })
}

function stop() {
  void task.run('stop', async () => {
    await sessionApi.stop()
    await invalidate(queries, 'session')
  })
}

function runTest() {
  void task.run('test', async () => {
    await latencyApi.start(props.build)
    await invalidate(queries, 'latency', 'preferences')
  })
}

const cancelTest = () => task.run('cancel', latencyApi.cancel)
</script>

<template>
  <div class="stack">
    <UiNote v-if="warnings.length" tone="warning">
      <span v-for="(warning, index) in warnings" :key="index" class="line">{{ warningText(warning, t) }}</span>
    </UiNote>
    <UiDisclosure :title="t('lists.technical')" :open="open">
      <UiButton
        v-if="running"
        block
        :loading="task.running.value === 'stop'"
        :loading-label="t('run.stopping')"
        @click="stop"
      >
        <Square class="icon" aria-hidden="true" />{{ t('run.stop') }}
      </UiButton>
      <UiButton v-else block :loading="task.running.value === 'start'" :loading-label="t('run.starting')" @click="start">
        <Play class="icon" aria-hidden="true" />{{ t('run.start') }}
      </UiButton>

      <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
      <UiNote v-if="ended" tone="error">{{ ended.error }}</UiNote>
      <template v-if="ended?.command">
        <p class="t-meta">{{ t('run.giveRights') }}</p>
        <UiCopyField :caption="t('run.command')" :value="ended.command" @copied="copied" />
      </template>
      <UiNote v-if="prepared?.tun && prepared.note" tone="info">{{ prepared.note }}</UiNote>

      <UiButton v-if="testing && cancellable" block @click="cancelTest">
        <X class="icon" aria-hidden="true" />{{ t('common.cancel') }}
      </UiButton>
      <UiButton
        v-else
        block
        :loading="testing || task.running.value === 'test'"
        :loading-label="t('run.testing')"
        @click="runTest"
      >
        <Gauge class="icon" aria-hidden="true" />{{ t('run.test') }}
      </UiButton>
      <p v-if="testing" class="t-meta" role="status">{{ t('run.running') }}</p>
      <UiNote v-if="result?.error" tone="error">{{ result.error }}</UiNote>
      <ul v-if="result?.results.length" class="results" aria-live="polite">
        <li v-for="item in result.results" :key="item.tag">
          <span class="tag">{{ item.tag }}</span>
          <span :class="{ failed: item.error }">{{ item.error || t('run.ms', { ms: number(item.ms) }) }}</span>
        </li>
      </ul>
    </UiDisclosure>

    <UiDialog
      v-if="question"
      :key="question"
      :open="true"
      :title="t(`run.${question}Title`)"
      :busy="task.running.value === 'start'"
      @update:open="question = ''"
    >
      <div class="stack">
        <p>{{ t(`run.${question}`) }}</p>
        <UiNote v-if="task.error.value" tone="error">{{ task.error.value }}</UiNote>
      </div>
      <template #actions>
        <DialogActions>
          <UiButton variant="ghost" :disabled="task.running.value === 'start'" @click="question = ''">
            {{ t('run.doNotStart') }}
          </UiButton>
          <UiButton
            variant="primary"
            :loading="task.running.value === 'start'"
            :loading-label="t('run.starting')"
            @click="confirm"
          >
            {{ t(`run.${question}Action`) }}
          </UiButton>
        </DialogActions>
      </template>
    </UiDialog>
  </div>
</template>

<style scoped>
.line { display:block; }
.results { list-style:none; margin:0; padding:0; }
.results li { display:flex; justify-content:space-between; gap:var(--space-3); padding-block:var(--space-2);
  overflow-wrap:anywhere; }
.results li + li { border-block-start:1px solid var(--border-subtle); }
.tag { min-inline-size:0; }
.failed { color:var(--error-fg); }
</style>
