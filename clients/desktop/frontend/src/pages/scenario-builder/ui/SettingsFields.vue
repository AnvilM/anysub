<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
// Route, connection and field override of a group or of one outbound.
import { computed } from 'vue'
import { UiCard } from '@/shared/ui/card'
import { UiSwitch } from '@/shared/ui/choice'
import { UiSegmented } from '@/shared/ui/segmented'
import { UiSelect } from '@/shared/ui/select'
import { TextField } from '@/shared/ui/text-field'
import { type Outbound, useBuilder } from '../model/builder'
import { type Group, refKey, type Settings } from '../model/draft'

const { t } = useI18n()
const props = defineProps<{ settings: Settings; group?: Group; node?: Outbound }>()
const builder = useBuilder()
const target = computed(() => builder.draft.value.target)

const keep = computed(() =>
  builder.analyzed.value.get(props.node ? refKey(props.node.ref) : '')?.groups.length ? 'asInGroup' : 'keep',
)
const tls = computed(() => !props.node || props.node.security === 'tls')

const routes = computed(() => {
  const own = props.node ? refKey(props.node.ref) : ''
  const options = [
    { value: '', label: props.node ? t(`builder.${keep.value}`) : t('builder.notSet') },
    { value: 'direct', label: t('builder.direct') },
    ...(target.value === 'xray'
      ? []
      : builder.draft.value.groups
          .filter((group) => group !== props.group)
          .map((group) => ({ value: `g:${group.id}`, label: t('builder.groupOption', { name: group.name }) }))),
    ...(builder.analysis.value?.nodes ?? [])
      .filter((node) => node.included && refKey(node.ref) !== own)
      .map((node) => ({ value: `n:${refKey(node.ref)}`, label: builder.label(node.ref) })),
  ]
  // A target that no longer exists stays visible.
  if (!options.some((option) => option.value === route.value)) {
    const link = props.settings.route!
    const name =
      link.kind === 'node' ? builder.label(link.ref) : link.kind === 'text' ? link.text : t('builder.missingGroup')
    options.push({ value: route.value, label: t('builder.unavailable', { name }) })
  }
  return options
})

const route = computed({
  get(): string {
    const link = props.settings.route
    if (!link) return ''
    if (link.kind === 'group') return `g:${link.id}`
    if (link.kind === 'node') return `n:${refKey(link.ref)}`
    return link.kind === 'direct' ? 'direct' : `t:${link.text}`
  },
  set(value: string) {
    const settings = props.settings
    if (!value) settings.route = null
    else if (value === 'direct') settings.route = { kind: 'direct' }
    else if (value.startsWith('g:')) settings.route = { kind: 'group', id: Number(value.slice(2)) }
    else if (value.startsWith('n:')) {
      const [source, name, n] = JSON.parse(value.slice(2)) as [string, string, number]
      settings.route = { kind: 'node', ref: { source, name, n } }
    }
  },
})

function typeRoute(on: boolean) {
  const settings = props.settings
  settings.routeByHand = on
  const link = settings.route
  if (!on || settings.routeText || !link) return
  if (link.kind === 'group') settings.routeText = builder.draft.value.groups.find((g) => g.id === link.id)?.name ?? ''
  else if (link.kind === 'node') settings.routeText = link.ref.name
  else if (link.kind === 'text') settings.routeText = link.text
}

type Flag = 'verifyName' | 'insecure' | 'resolveDns'
type State = 'auto' | 'yes' | 'no'
const options = computed<{ value: State; label: string }[]>(() => [
  { value: 'auto', label: t(props.node && keep.value === 'asInGroup' ? 'builder.inherit' : 'builder.auto') },
  { value: 'yes', label: t('builder.yes') },
  { value: 'no', label: t('builder.no') },
])
const flags = computed(() =>
  (
    [
      { key: 'verifyName', label: t('builder.verify'), shown: target.value === 'xray' && tls.value },
      { key: 'insecure', label: t('builder.insecure'), shown: target.value === 'sing-box' && tls.value },
      { key: 'resolveDns', label: t('builder.resolveDns'), shown: true },
    ] as const
  ).filter((flag) => flag.shown),
)
const state = (key: Flag): State => (props.settings[key] === null ? 'auto' : props.settings[key] ? 'yes' : 'no')
function setState(key: Flag, value: State) {
  // The settings are a part of the draft, which the builder owns.
  const settings = props.settings
  settings[key] = value === 'auto' ? null : value === 'yes'
}

const uuid = computed(() => !props.node || props.node.type === 'vless')
const pass = computed(() => !props.node || props.node.type === 'shadowsocks')
const empty = computed(() => (props.node ? t(`builder.${keep.value}`) : ''))
</script>

<template>
  <component :is="node ? 'div' : UiCard" v-if="target !== 'links'" class="stack">
    <h2>{{ t('builder.routeTitle') }}</h2>
    <UiSwitch v-if="group" :checked="settings.routeByHand" @change="typeRoute">{{ t('builder.byHand') }}</UiSwitch>
    <TextField
      v-if="group && settings.routeByHand"
      :model-value="settings.routeText"
      :label="t('builder.tag')"
      autocomplete="off"
      @update:model-value="(value: string) => (group!.settings.routeText = value)"
    />
    <UiSelect v-else v-model="route" :label="t('builder.through')" :options="routes" />
  </component>
  <component :is="node ? 'div' : UiCard" class="stack">
    <h2>{{ t('builder.connection') }}</h2>
    <TextField
      v-if="tls"
      :model-value="settings.sni"
      :label="t('builder.sni')"
      :placeholder="empty"
      autocomplete="off"
      @update:model-value="(value: string) => (settings as Settings).sni = value"
    />
    <UiSegmented
      v-for="flag in flags"
      :key="flag.key"
      caption
      :model-value="state(flag.key)"
      :label="flag.label"
      :options="options"
      @update:model-value="(value) => value && setState(flag.key, value)"
    />
  </component>
  <component :is="node ? 'div' : UiCard" class="stack">
    <h2>{{ t('builder.override') }}</h2>
    <TextField
      v-if="uuid"
      :model-value="settings.uuid"
      :label="t('builder.uuid')"
      :placeholder="empty"
      autocomplete="off"
      @update:model-value="(value: string) => (settings as Settings).uuid = value"
    />
    <TextField
      v-if="pass"
      :model-value="settings.pass"
      :label="t('builder.ssPass')"
      :placeholder="empty"
      autocomplete="off"
      @update:model-value="(value: string) => (settings as Settings).pass = value"
    />
  </component>
</template>
