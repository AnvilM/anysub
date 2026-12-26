import { createRouter, createWebHashHistory } from 'vue-router'
import { BuildsPage } from '@/pages/builds'
import { ScenarioBuilderPage } from '@/pages/scenario-builder'
import { ScenariosPage } from '@/pages/scenarios'
import { SettingsPage } from '@/pages/settings'
import { SourcesPage } from '@/pages/sources'

export const router = createRouter({
  // The assets are embedded, so there is no server to answer deep links.
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/builds' },
    { path: '/builds', component: BuildsPage, meta: { title: 'nav.builds' } },
    { path: '/sources', component: SourcesPage, meta: { title: 'nav.sources' } },
    { path: '/scenarios', component: ScenariosPage, meta: { title: 'nav.scenarios' } },
    { path: '/scenarios/new', component: ScenarioBuilderPage, meta: { title: 'nav.newScenario' } },
    { path: '/scenarios/:name', component: ScenarioBuilderPage, meta: { title: 'nav.scenarios' }, props: true },
    { path: '/settings', component: SettingsPage, meta: { title: 'nav.settings' } },
  ],
})
