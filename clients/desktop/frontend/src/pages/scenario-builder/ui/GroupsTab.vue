<script setup lang="ts">
import { useI18n } from '@/shared/i18n'
import { useEventListener } from '@vueuse/core'
import { useTemplateRef } from 'vue'
import { GripVertical, Plus } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { UiCard } from '@/shared/ui/card'
import { UiMenu } from '@/shared/ui/menu'
import { useBuilder } from '../model/builder'
import { type Group, moveGroup } from '../model/draft'
import ObjectRow from './ObjectRow.vue'

const { t } = useI18n()
const builder = useBuilder()
const draft = builder.draft
const list = useTemplateRef<HTMLElement>('list')

function meta(group: Group): string {
  const result = builder.analysis.value?.groups.find((item) => item.name === group.name)
  const links = draft.value.target === 'links'
  const route = group.settings.route
  const via =
    route?.kind === 'group'
      ? draft.value.groups.find((item) => item.id === route.id)?.name
      : route?.kind === 'node'
        ? builder.label(route.ref)
        : ''
  const typed = group.settings.routeByHand ? group.settings.routeText : via
  return [
    t('groups.meta', { count: (result?.members.length ?? 0) + (result?.nested ?? 0) }),
    !links && group.urltest && 'urltest',
    !links && typed && t('groups.via', { name: typed }),
  ]
    .filter(Boolean)
    .join(', ')
}

const menu = (index: number) => [
  { id: 'up', label: t('groups.up'), disabled: index === 0 },
  { id: 'down', label: t('groups.down'), disabled: index === draft.value.groups.length - 1 },
  { id: 'top', label: t('groups.top'), disabled: index === 0 },
]
function move(id: number, index: number, action: string) {
  moveGroup(draft.value, id, action === 'up' ? index - 1 : action === 'down' ? index + 1 : 0)
}

// Dragging: by the whole row with a mouse, by the handle with a finger.
let drag: { id: number; y: number; moved: boolean } | null = null
let dropped = false

function press(event: PointerEvent, id: number) {
  dropped = false
  const target = event.target as Element
  if (event.button || target.closest('.menu-root')) return
  if (event.pointerType !== 'mouse' && !target.closest('.handle')) return
  drag = { id, y: event.clientY, moved: false }
}

useEventListener(window, 'pointermove', (event: PointerEvent) => {
  if (!drag || (!drag.moved && Math.abs(event.clientY - drag.y) < 6)) return
  drag.moved = true
  const others = [...(list.value?.querySelectorAll<HTMLElement>('[data-id]') ?? [])].filter(
    (row) => Number(row.dataset.id) !== drag!.id,
  )
  const above = others.filter((row) => {
    const box = row.getBoundingClientRect()
    return box.top + box.height / 2 < event.clientY
  }).length
  moveGroup(draft.value, drag.id, above)
})

useEventListener(window, ['pointerup', 'pointercancel'], () => {
  dropped = !!drag?.moved
  drag = null
})

// The click that ends a drag must not open the group.
function swallow(event: Event) {
  if (!dropped) return
  dropped = false
  event.stopPropagation()
  event.preventDefault()
}
</script>

<template>
  <section class="groups">
    <div class="bar">
      <h2>{{ t('groups.title') }}</h2>
      <UiButton size="sm" @click="builder.createGroup()">
        <Plus class="icon" aria-hidden="true" />{{ t('groups.create') }}
      </UiButton>
    </div>
    <template v-if="draft.groups.length">
      <p class="t-meta">{{ t('groups.priority') }}</p>
      <UiCard list>
        <ul ref="list" class="rows" @click.capture="swallow">
          <ObjectRow
            v-for="(group, index) in draft.groups"
            :key="group.id"
            :data-id="group.id"
            class="group"
            :title="group.name"
            :meta="meta(group)"
            @pointerdown="(event: PointerEvent) => press(event, group.id)"
            @open="builder.openGroup(group.id)"
          >
            <template #start>
              <span class="handle" aria-hidden="true"><GripVertical class="icon" /></span>
            </template>
            <template #end>
              <UiMenu :label="t('groups.order')" :items="menu(index)" @select="(action) => move(group.id, index, action)" />
            </template>
          </ObjectRow>
        </ul>
      </UiCard>
    </template>
    <p v-else class="t-meta">{{ t('groups.empty') }}</p>
  </section>
</template>

<style scoped>
.groups { display:flex; flex-direction:column; gap:var(--space-4); }
.bar { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:var(--space-3); }
.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
.group { user-select:none; }
.handle { display:grid; place-items:center; flex:none; inline-size:var(--control-sm); block-size:var(--control-sm);
  cursor:grab; touch-action:none; color:var(--text-tertiary); }
</style>
