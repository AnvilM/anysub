import '@fontsource-variable/geist'
import '@fontsource-variable/geist-mono'
import './styles/tokens.css'
import './styles/base.css'
import { VueQueryPlugin, type VueQueryPluginOptions } from '@tanstack/vue-query'
import { createApp } from 'vue'
import { i18n } from '@/shared/i18n'
import App from './App.vue'
import { router } from './router'

// Queries call Go inside the process: the network state and window focus say
// nothing about them.
const query: VueQueryPluginOptions = {
  queryClientConfig: {
    defaultOptions: {
      queries: { networkMode: 'always', refetchOnWindowFocus: false, retry: false },
      mutations: { networkMode: 'always' },
    },
  },
}

createApp(App).use(i18n).use(router).use(VueQueryPlugin, query).mount('#app')
