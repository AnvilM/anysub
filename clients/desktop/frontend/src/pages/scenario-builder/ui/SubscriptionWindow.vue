<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
// The choice of one subscription in a group, kept until "Save".
import { computed, ref, shallowRef } from 'vue'
import { UiButton } from '@/shared/ui/button'
import { UiSwitch } from '@/shared/ui/choice'
import { UiDialog } from '@/shared/ui/dialog'
import { UiDisclosure } from '@/shared/ui/disclosure'
import { UiSegmented } from '@/shared/ui/segmented'
import type { NodeName, SourceChoice } from '@/shared/api'
import { type Outbound, type Subscription, useBuilder } from '../model/builder'
import { choice, type Choices, clone, entryOf, type Group, isOn, refKey, withMember } from '../model/draft'

const { t } = useI18n()
const props = defineProps<{
  source: Subscription
  group: Group
  menu: Choices
  waiting: Set<string>
  member: (item: Outbound, set: Choices, waiting: Set<string>) => boolean
  count: (source: Subscription, set: Choices, waiting: Set<string>) => string
}>()
const emit = defineEmits<{ save: [entry: SourceChoice, waiting: Set<string>]; remove: []; close: [] }>()
const builder = useBuilder()

const entry = ref<SourceChoice>(clone(entryOf(props.menu, props.source.name)))
const own = new Set(props.source.outbounds.map((item) => refKey(item.ref)))
const enable = shallowRef(new Set([...props.waiting].filter((key) => own.has(key))))
const set = computed<Choices>(() => ({ sources: { [props.source.name]: entry.value }, other: props.menu.other }))

const modes = computed(() => [
  { value: 'all' as const, label: t('groups.optionAll') },
  { value: 'only' as const, label: t('groups.optionSelected') },
])
/** A new choice starts with an empty list and forgets what waits to be switched on. */
function setMode(mode: 'all' | 'only') {
  if (mode === entry.value.mode) return
  entry.value = choice(mode)
  enable.value = new Set()
}

const rows = computed(() =>
  props.source.outbounds.map((item) => {
    const filtered = entry.value.mode === 'all' && !builder.passes(props.group.name, item.ref)
    const off = !isOn(builder.draft.value, item.ref) && !enable.value.has(refKey(item.ref))
    const note = !item.usable
      ? t('groups.notSupported', { target: builder.draft.value.target })
      : filtered
        ? t('groups.filtered')
        : off
          ? t('groups.off')
          : ''
    return {
      item,
      meta: [item.type, note].filter(Boolean).join(', '),
      disabled: !item.usable || filtered,
      checked: props.member(item, set.value, enable.value),
    }
  }),
)

function toggle(item: Outbound, on: boolean) {
  const key = refKey(item.ref)
  const next = new Set(enable.value)
  if (!on) next.delete(key)
  else if (!isOn(builder.draft.value, item.ref)) next.add(key)
  enable.value = next
  entry.value = withMember(entry.value, item.ref, on)
}

/** Stored names that the subscription no longer has. */
const lost = computed(() =>
  [...entry.value.except, ...entry.value.pick].filter(
    (name) => !props.source.outbounds.some((item) => item.name === name.name && item.n === name.n),
  ),
)
function forget(name: NodeName) {
  const other = (item: NodeName) => item.name !== name.name || item.n !== name.n
  entry.value = { ...entry.value, except: entry.value.except.filter(other), pick: entry.value.pick.filter(other) }
}
</script>

<template>
  <UiDialog :open="true" tall :title="source.name" @update:open="emit('close')">
    <div class="stack">
      <UiSegmented
        :model-value="entry.mode === 'only' ? 'only' : 'all'"
        :label="t('groups.which')"
        :options="modes"
        @update:model-value="(mode) => mode && setMode(mode)"
      />
      <p class="t-meta">{{ count(source, set, enable) }}</p>
      <UiDisclosure :title="t('groups.list')">
        <UiSwitch
          v-for="row in rows"
          :key="refKey(row.item.ref)"
          :checked="row.checked"
          :disabled="row.disabled"
          @change="(on) => toggle(row.item, on)"
        >
          <span class="name">{{ builder.label(row.item.ref) }} <span class="t-meta">{{ row.meta }}</span></span>
        </UiSwitch>
        <div v-for="name in lost" :key="`${name.name} ${name.n}`" class="lost">
          <span class="name">
            {{ name.name }}{{ name.n > 1 ? ` #${name.n}` : '' }} <span class="t-meta">{{ t('groups.lost') }}</span>
          </span>
          <UiButton variant="ghost" size="sm" @click="forget(name)">{{ t('groups.forget') }}</UiButton>
        </div>
      </UiDisclosure>
    </div>
    <template #actions>
      <UiButton class="danger" variant="ghost" @click="emit('remove')">{{ t('common.delete') }}</UiButton>
      <UiButton variant="primary" @click="emit('save', entry, enable)">{{ t('common.save') }}</UiButton>
    </template>
  </UiDialog>
</template>

<style scoped>
.name { min-inline-size:0; overflow-wrap:anywhere; }
.lost { display:flex; align-items:center; justify-content:space-between; gap:var(--space-3); }
</style>
