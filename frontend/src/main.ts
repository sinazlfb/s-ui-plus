/**
 * main.ts
 *
 * Bootstraps Vuetify and other plugins then mounts the App`
 */

// Base layer first, so the layer order is fixed before Vuetify loads.
import '@/styles/base.css'

// Composables
import { createApp, ref } from 'vue'

// Components
import App from './App.vue'

// Use router
import router from './router'

// Store
import store from './store'

// Theme
import { initTheme } from '@/composables/useThemeSwitcher'

// Plugins
import { registerPlugins } from '@/plugins'

// Locale
import { i18n } from '@/locales'
import Vue3PersianDatetimePicker from 'vue3-persian-datetime-picker'

// Notivue
import { createNotivue } from 'notivue'
import 'notivue/notification.css'
import 'notivue/animations.css'

// Plugin that turns figures into Persian numerals in Persian.
import { initPersianDigits } from '@/plugins/persianDigits'

// The redesigned panel's own styles, after Vuetify's.
import '@/styles/main.css'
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

// Vuetify gives a clickable v-icon role="button" and a tab stop but no key
// handling, so it could be focused from the keyboard and never pressed.
document.addEventListener('keydown', (e) => {
  const el = e.target as HTMLElement
  if ((e.key === 'Enter' || e.key === ' ') && el.classList?.contains('v-icon--clickable')) {
    e.preventDefault()
    el.click()
  }
})

initTheme()

const loading = ref(false)

const app = createApp(App)
app.provide('loading', loading)

registerPlugins(app)

app
  .use(router)
  .use(store)
  .use(i18n)
  .use(notivue)
  .component('DatePicker', Vue3PersianDatetimePicker)
  .mount('#app')

initPersianDigits()
