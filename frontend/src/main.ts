/**
 * main.ts
 *
 * Bootstraps the design system, plugins, then mounts the App
 */

// Design system (order matters: tokens first)
import '@fontsource/manrope/400.css'
import '@fontsource/manrope/500.css'
import '@fontsource/manrope/600.css'
import '@fontsource/manrope/700.css'
import '@fontsource/manrope/800.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/500.css'
import '@fontsource/jetbrains-mono/600.css'
import '@fontsource/jetbrains-mono/700.css'
import '@/styles/tokens.css'
import '@/styles/app.css'

// Composables
import { createApp, ref, defineAsyncComponent } from 'vue'

// Components
import App from './App.vue'

// Use router
import router from './router'

// Store
import store from './store'
import AppStore from '@/store/modules/app'

// Locale
import { i18n, initLocale } from '@/locales'
const DatePicker = defineAsyncComponent(() => import('vue3-persian-datetime-picker').then(m => m.default))

// Notivue
import { createNotivue } from 'notivue'
import 'notivue/notification.css'
import 'notivue/animations.css'
const notivue = createNotivue({
  position: 'bottom-center',
  limit: 4,
  enqueue: false,
  avoidDuplicates: true,
  notifications: {
    global: {
      duration: 3000
    }
  },
})

const loading = ref(false)

const app = createApp(App)
app.provide('loading', loading)

async function mountApp() {
  await initLocale()
  app
    .use(router)
    .use(store)
    .use(i18n)
    .use(notivue)
    .component('DatePicker', DatePicker)

  // Apply persisted theme and RTL direction before the first paint.
  AppStore().init()
  app.mount('#app')
}
void mountApp()
