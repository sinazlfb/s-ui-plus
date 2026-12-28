/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Styles
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles/main.css'

import { fa, en, vi, zhHans, zhHant, ru } from 'vuetify/locale'

// Composables
import { createVuetify } from 'vuetify'

// The pages are redesigned with their own type, radii and palette; the
// Vuetify pieces still in use (fields, dialogs, menus) take the same ones.
const font = 'Vazirmatn, system-ui, -apple-system, "Segoe UI", Tahoma, sans-serif'

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  defaults: {
    VRow: { density: 'compact' },
    VTextField: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VSelect: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VCombobox: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VTextarea: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VFileInput: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VSwitch: {
      color: 'primary',
      density: 'compact',
      hideDetails: 'auto',
    },
    VBtn: { rounded: 'xl' },
    VCard: { rounded: 'xl' },
    VDialog: { maxWidth: 720 },
    VList: { density: 'compact' },
    VListItem: { rounded: 'lg' },
  },
  theme: {
    defaultTheme: localStorage.getItem('theme') ?? 'system',
    themes: {
      light: {
        dark: false,
        colors: {
          primary: '#2563EB',
          secondary: '#3B82F6',
          error: '#DC2626',
          info: '#2563EB',
          success: '#059669',
          warning: '#D97706',
          background: '#F8FAFC',
          surface: '#FFFFFF',
          'on-surface': '#0F172A',
          'on-background': '#0F172A',
          'surface-variant': '#F1F5F9',
          'on-surface-variant': '#475569',
          'surface-bright': '#FFFFFF',
          'surface-light': '#F1F5F9',
          'primary-darken-1': '#1D4ED8',
        },
        variables: {
          'font-body': font,
          'font-heading': font,
          'border-radius-root': '12px',
          'border-color': '#E2E8F0',
          'high-emphasis-opacity': 1,
          'medium-emphasis-opacity': 1,
          'disabled-opacity': 0.55,
        },
      },
      dark: {
        dark: true,
        colors: {
          primary: '#60A5FA',
          secondary: '#3B82F6',
          error: '#F87171',
          info: '#60A5FA',
          success: '#34D399',
          warning: '#FBBF24',
          background: '#0B0F19',
          surface: '#1E293B',
          'on-surface': '#F8FAFC',
          'on-background': '#F8FAFC',
          'surface-variant': '#273549',
          'on-surface-variant': '#94A3B8',
          'surface-bright': '#334155',
          'surface-light': '#273549',
          'primary-darken-1': '#3B82F6',
        },
        variables: {
          'font-body': font,
          'font-heading': font,
          'border-radius-root': '12px',
          'border-color': '#334155',
          'high-emphasis-opacity': 1,
          'medium-emphasis-opacity': 1,
          'disabled-opacity': 0.55,
        },
      },
    },
  },
  locale: {
    locale: localStorage.getItem('locale') ?? 'en',
    fallback: 'en',
    rtl: { fa: true },
    messages: { en, fa, vi, zhHans, zhHant, ru },
  },
})
