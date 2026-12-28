<template>
  <div class="min-h-screen flex items-center justify-center p-gutter-md bg-light-background dark:bg-dark-background">
    <div class="w-full max-w-md rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-xl flex flex-col gap-gutter-lg sheet-animate">
      <div class="flex flex-col items-center text-center gap-gutter-sm">
        <div class="w-12 h-12 rounded-2xl bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
          <svg class="w-6 h-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="4" y="4" width="16" height="6" rx="2"></rect>
            <rect x="4" y="14" width="16" height="6" rx="2"></rect>
            <path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"></path>
          </svg>
        </div>
        <h1 class="font-headline text-headline-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('login.title') }}</h1>
        <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('login.subtitle') }}</p>
      </div>

      <form class="flex flex-col gap-gutter-md" @submit.prevent="login">
        <label class="flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('login.username') }}</span>
          <input
            v-model="username"
            type="text"
            dir="ltr"
            autocomplete="username"
            required
            class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3.5 py-2.5 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <span v-if="usernameError" class="text-[12px] text-light-error dark:text-dark-error">{{ usernameError }}</span>
        </label>
        <label class="flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('login.password') }}</span>
          <input
            v-model="password"
            type="password"
            dir="ltr"
            autocomplete="current-password"
            required
            class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3.5 py-2.5 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <span v-if="passwordError" class="text-[12px] text-light-error dark:text-dark-error">{{ passwordError }}</span>
        </label>
        <button
          type="submit"
          :disabled="loading"
          class="w-full py-3 rounded-xl bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 active:scale-[0.98] transition-all inline-flex items-center justify-center gap-2"
        >
          <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span>{{ $t('actions.submit') }}</span>
        </button>
      </form>

      <div class="grid grid-cols-2 gap-2.5">
        <label class="flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('a11y.theme') }}</span>
          <select
            :value="currentTheme"
            class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-body text-body-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary"
            @change="onThemeChange(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="th in themes" :key="th.value" :value="th.value">{{ $t(`theme.${th.value}`) }}</option>
          </select>
        </label>
        <label class="flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('a11y.language') }}</span>
          <select
            :value="currentLocale"
            class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-body text-body-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary"
            @change="changeLocale(($event.target as HTMLSelectElement).value)"
          >
            <option v-for="lang in languages" :key="lang.value" :value="lang.value">{{ lang.title }}</option>
          </select>
        </label>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { useLocale } from 'vuetify'
import { i18n, languages } from '@/locales'
import { useRouter } from 'vue-router'
import HttpUtil from '@/plugins/httputil'
import { setAuthenticated } from '@/plugins/auth'
import { useThemeSwitcher } from '@/composables/useThemeSwitcher'

const locale = useLocale()
const { themes, changeTheme } = useThemeSwitcher()

const currentTheme = ref(localStorage.getItem('theme') ?? 'system')
const currentLocale = ref(locale.current.value)

const username = ref('')
const usernameError = ref('')

const password = ref('')
const passwordError = ref('')

const loading = ref(false)
const router = useRouter()

const login = async () => {
  usernameError.value = username.value.length > 0 ? '' : i18n.global.t('login.unRules')
  passwordError.value = password.value.length > 0 ? '' : i18n.global.t('login.pwRules')
  if (usernameError.value || passwordError.value) return
  loading.value = true
  const response = await HttpUtil.post('api/login', { user: username.value, pass: password.value })
  if (response.success) {
    setAuthenticated()
    setTimeout(() => {
      loading.value = false
      router.push('/')
    }, 500)
  } else {
    loading.value = false
  }
}
const changeLocale = (l: string) => {
  locale.current.value = l
  localStorage.setItem('locale', l)
  window.location.reload()
}
const onThemeChange = (th: string) => {
  currentTheme.value = th
  changeTheme(th)
}
</script>
