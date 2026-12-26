<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
// Membership of a group in three draft levels: the window of one subscription
// saves into this menu, the menu saves into the draft of the group. Closing a
// level drops what was done in it.
import { computed, nextTick, reactive, ref, shallowRef } from 'vue'
import { Plus } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { UiSwitch } from '@/shared/ui/choice'
import { UiDialog } from '@/shared/ui/dialog'
import { type Outbound, type Subscription, useBuilder } from '../model/builder'
import { choice, type Choices, chosen, clone, entryOf, type Group, isOn, refKey } from '../model/draft'
import ObjectRow from './ObjectRow.vue'
import SubscriptionWindow from './SubscriptionWindow.vue'

const { t } = useI18n()
const props = defineProps<{ group: Group }>()
const emit = defineEmits<{ close: [] }>()
const builder = useBuilder()

const menu = reactive<Choices>({ sources: clone(props.group.sources), other: props.group.other })
/** Outbounds to switch on in the scenario when the menu is saved. */
const enable = shallowRef(new Set<string>())
const adding = ref(false)
const opened = ref('')

const used = computed(() => builder.subscriptions.value.filter((s) => builder.inScenario(s.name)))
const explicit = (name: string) => !!menu.sources[name] && menu.sources[name].mode !== 'none'
const listed = computed(() => used.value.filter((s) => explicit(s.name)))
const free = computed(() => used.value.filter((s) => !explicit(s.name)))

function member(item: Outbound, set: Choices, waiting: Set<string>): boolean {
  const entry = entryOf(set, item.source)
  return (
    item.usable &&
    (isOn(builder.draft.value, item.ref) || waiting.has(refKey(item.ref))) &&
    chosen(entry, item.ref) &&
    (entry.mode !== 'all' || builder.passes(props.group.name, item.ref))
  )
}
const count = (source: Subscription, set: Choices, waiting: Set<string>) =>
  t('groups.count', {
    n: source.outbounds.filter((item) => member(item, set, waiting)).length,
    total: source.outbounds.length,
  })

async function add(name: string) {
  menu.sources[name] = choice('all')
  adding.value = false
  await nextTick()
  document.querySelector<HTMLElement>(`[data-source="${CSS.escape(name)}"] button`)?.focus()
}

const keysOf = (name: string) => new Set(builder.subscription(name)?.outbounds.map((item) => refKey(item.ref)))

function saveWindow(entry: Choices['sources'][string], waiting: Set<string>) {
  const own = keysOf(opened.value)
  menu.sources[opened.value] = entry
  enable.value = new Set([...[...enable.value].filter((key) => !own.has(key)), ...waiting])
  opened.value = ''
}
/** Takes the subscription out of the group, never out of the scenario. */
const removeFromGroup = () => saveWindow(choice('none'), new Set())

function save() {
  // The settings are a part of the draft of the group, which the builder owns.
  const group = props.group
  group.sources = clone(menu.sources)
  group.other = menu.other
  for (const key of enable.value) {
    const item = builder.outbounds.value.get(key)
    if (item) builder.switchOutbound(item.ref, true)
  }
  emit('close')
}
</script>

<template>
  <UiDialog :open="true" tall :title="t('groups.members')" @update:open="emit('close')">
    <div class="stack">
      <ul v-if="listed.length" class="rows">
        <ObjectRow
          v-for="source in listed"
          :key="source.name"
          :data-source="source.name"
          :title="source.name"
          :meta="t(menu.sources[source.name]!.mode === 'all' ? 'groups.modeAll' : 'groups.modeSelected', { count: count(source, menu, enable) })"
          @open="opened = source.name"
        />
      </ul>
      <p v-else class="t-meta">
        {{ t(used.length ? 'groups.noneYet' : 'groups.addOnTab') }}
      </p>
      <UiButton block size="sm" aria-haspopup="dialog" :disabled="!free.length" @click="adding = true">
        <Plus class="icon" aria-hidden="true" />{{ t('groups.addSubscription') }}
      </UiButton>
      <UiSwitch :checked="menu.other === 'all'" @change="(on) => (menu.other = on ? 'all' : '')">
        {{ t('groups.takeNew') }}
      </UiSwitch>
    </div>
    <template #actions>
      <UiButton variant="primary" @click="save">{{ t('common.save') }}</UiButton>
    </template>
  </UiDialog>

  <UiDialog v-if="adding" :open="true" tall :title="t('groups.addSubscription')" @update:open="adding = false">
    <ul class="rows">
      <ObjectRow
        v-for="source in free"
        :key="source.name"
        :title="source.name"
        :meta="t('groups.outbounds', { count: source.outbounds.length }, source.outbounds.length)"
        @open="add(source.name)"
      />
    </ul>
  </UiDialog>

  <SubscriptionWindow
    v-if="opened && builder.subscription(opened)"
    :source="builder.subscription(opened)!"
    :group="group"
    :menu="menu"
    :waiting="enable"
    :member="member"
    :count="count"
    @save="saveWindow"
    @remove="removeFromGroup"
    @close="opened = ''"
  />
</template>

<style scoped>
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
</style>
