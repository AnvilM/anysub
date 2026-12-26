<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from '@/shared/i18n'
import { FileText, Layers, PanelLeft, Rss, Settings, Waypoints } from '@/shared/icons'
import { UiButton } from '@/shared/ui/button'
import { IconTile } from '@/shared/ui/icon-tile'
import LanguageControl from './LanguageControl.vue'
import ThemeControl from './ThemeControl.vue'

const items = [
  { to: '/builds', label: 'nav.builds', icon: Layers },
  { to: '/sources', label: 'nav.sources', icon: Rss },
  { to: '/scenarios', label: 'nav.scenarios', icon: FileText },
  { to: '/settings', label: 'nav.settings', icon: Settings },
]

const { t } = useI18n()
const collapsed = defineModel<boolean>('collapsed', { required: true })
const narrow = useMediaQuery('(max-width: 1023px)')
watch(narrow, (value) => (collapsed.value = value), { immediate: true })

// One drawer is open at a time.
const drawer = ref<'theme' | 'language' | null>(null)
const toggle = (name: 'theme' | 'language') => (drawer.value = drawer.value === name ? null : name)
const close = (name: 'theme' | 'language') => {
  if (drawer.value === name) drawer.value = null
}
</script>

<template>
  <aside class="side" :class="{ 'is-collapsed': collapsed }">
    <div class="top">
      <div class="brand">
        <IconTile><Waypoints class="icon icon-md" /></IconTile>
        <span>anysub</span>
      </div>
      <UiButton
        variant="ghost"
        size="sm"
        icon-only
        :aria-expanded="!collapsed"
        :aria-label="t(collapsed ? 'controls.expand' : 'controls.collapse')"
        @click="collapsed = !collapsed"
      >
        <PanelLeft class="icon icon-md" aria-hidden="true" />
      </UiButton>
    </div>
    <nav class="menu">
      <RouterLink v-for="item in items" :key="item.to" v-slot="{ href, navigate, isActive }" :to="item.to" custom>
        <a
          :href="href"
          class="item"
          :class="{ 'is-collapsed': collapsed }"
          :title="t(item.label)"
          :aria-current="isActive ? 'page' : undefined"
          @click="navigate"
        >
          <component :is="item.icon" class="icon icon-md" aria-hidden="true" />
          <span class="label">{{ t(item.label) }}</span>
        </a>
      </RouterLink>
    </nav>
    <div class="foot">
      <ThemeControl :collapsed="collapsed" :open="drawer === 'theme'" @toggle="toggle('theme')" @close="close('theme')" />
      <LanguageControl
        :collapsed="collapsed"
        :open="drawer === 'language'"
        @toggle="toggle('language')"
        @close="close('language')"
      />
    </div>
  </aside>
</template>

<style scoped>
.side { position:sticky; inset-block-start:0; block-size:100vh; block-size:100dvh; display:flex;
  flex-direction:column; gap:var(--space-5); padding:var(--space-4); background:var(--bg-surface);
  border-inline-end:1px solid var(--border-subtle); overflow:hidden auto; }
.top { display:flex; align-items:center; justify-content:space-between; gap:var(--space-2); }
.brand { display:flex; align-items:center; gap:var(--space-3); font-size:var(--text-h3); font-weight:600; }
.menu, .foot { display:flex; flex-direction:column; gap:var(--space-1); }
.foot { margin-block-start:auto; }
.item { display:flex; align-items:center; gap:var(--space-3); min-block-size:3rem; min-inline-size:0;
  padding:0 .875rem; border:1px solid transparent; border-radius:var(--radius-md);
  color:var(--text-secondary); font-size:var(--text-label); font-weight:500; line-height:1.4;
  text-decoration:none; white-space:nowrap; }
.item[aria-current] { background:var(--bg-subtle); color:var(--text-primary); }
@media (hover:hover) { .item:hover { background:var(--bg-hover); } }
@media (min-width:640px) {
  .side.is-collapsed .top { justify-content:center; }
  .side.is-collapsed .brand { display:none; }
  .item.is-collapsed { justify-content:center; padding:0; }
  .item.is-collapsed .label { display:none; }
}
@media (max-width:639px) {
  .side { position:fixed; z-index:var(--z-header); inset:auto 0 0; block-size:auto;
    padding:var(--space-2) var(--space-2) calc(var(--space-2) + env(safe-area-inset-bottom));
    border:0; border-block-start:1px solid var(--border-subtle); }
  .top, .foot { display:none; }
  .menu { flex-direction:row; }
  .menu > :nth-child(n + 5) { display:none; }
  .item { flex:1; flex-direction:column; justify-content:center; gap:.125rem; min-block-size:3.5rem; padding:0; }
  .label { font-size:var(--text-meta); }
}
</style>
