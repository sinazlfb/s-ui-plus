<template>
  <UpdateModal v-model="updateVisible" />
  <div class="min-h-screen flex bg-light-background dark:bg-dark-background text-light-on-surface dark:text-dark-on-surface">
    <!-- Mobile sidebar backdrop -->
    <div
      v-if="sidebarOpen"
      class="fixed inset-0 z-40 bg-light-on-background/30 dark:bg-dark-background/60 backdrop-blur-xs lg:hidden"
      @click="sidebarOpen = false"
    />

    <!-- Fixed end-side sidebar (desktop, and slide-over on mobile) -->
    <aside
      id="app-sidebar"
      class="fixed top-0 start-0 bottom-0 z-50 w-64 lg:w-60 shrink-0 bg-light-surface/95 dark:bg-dark-surface/95 backdrop-blur-xl border-e border-light-outline-variant dark:border-dark-outline-variant flex flex-col justify-between p-gutter-md pb-24 overflow-y-auto transition-transform duration-200"
      :class="sidebarOpen ? 'translate-x-0' : 'sui-sidebar-closed'"
    >
      <div class="flex flex-col gap-gutter-lg">
        <!-- Brand -->
        <div class="flex items-center justify-between px-2 py-1">
          <RouterLink to="/" class="flex items-center gap-gutter-sm" @click="sidebarOpen = false">
            <span class="w-9 h-9 rounded-2xl bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
              <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <rect x="4" y="4" width="16" height="6" rx="2"></rect>
                <rect x="4" y="14" width="16" height="6" rx="2"></rect>
                <path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"></path>
              </svg>
            </span>
            <span class="flex flex-col">
              <span class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">S-UI Plus</span>
              <span class="font-mono text-[11px] text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Sing-box</span>
            </span>
          </RouterLink>
          <button
            type="button"
            class="lg:hidden p-2 rounded-xl text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high"
            :aria-label="$t('actions.close')"
            @click="sidebarOpen = false"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
          </button>
        </div>

        <!-- Navigation -->
        <nav :aria-label="$t('main.menu')" class="flex flex-col gap-1">
          <RouterLink
            v-for="item in menu"
            :key="item.title"
            :to="item.path"
            class="w-full h-10 text-start flex items-center gap-3 px-3 rounded-xl transition-colors font-label text-label-lg"
            :class="isActive(item.path)
              ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
              : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high hover:text-light-on-surface dark:hover:text-dark-on-surface'"
            @click="sidebarOpen = false"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{{ item.icon }}</span>
            <span>{{ $t(item.title) }}</span>
          </RouterLink>
        </nav>
      </div>

      <!-- Bottom exit action -->
      <div class="pt-gutter-md border-t border-light-outline-variant dark:border-dark-outline-variant">
        <button
          type="button"
          class="w-full h-10 text-start flex items-center gap-3 px-3 rounded-xl text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container transition-colors font-label text-label-lg"
          @click="Logout"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">power_settings_new</span>
          <span class="font-label text-label-lg">{{ $t('menu.logout') }}</span>
        </button>
      </div>
    </aside>

    <!-- Main workspace -->
    <div class="flex-1 min-w-0 flex flex-col lg:ps-60">
      <!-- Sticky glass header -->
      <header class="sticky top-0 z-20 bg-light-surface/85 dark:bg-dark-surface/85 backdrop-blur-xl border-b border-light-outline-variant dark:border-dark-outline-variant px-gutter-md lg:px-gutter-xl py-3 flex items-center justify-between gap-gutter-md">
        <div class="flex items-center gap-gutter-sm min-w-0">
          <button
            type="button"
            class="lg:hidden inline-flex items-center justify-center w-10 h-10 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface active:scale-95 transition-transform"
            :aria-label="$t('main.menu')"
            @click="sidebarOpen = true"
          >
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">menu</span>
          </button>
          <div class="flex flex-col min-w-0">
            <h1 class="font-headline text-headline-md text-light-on-surface dark:text-dark-on-surface truncate">{{ pageTitle }}</h1>
          </div>
        </div>

        <!-- Desktop quick actions -->
        <div class="hidden xl:flex items-center gap-1.5 bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant rounded-xl p-1">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface dark:hover:bg-dark-surface hover:text-light-on-surface dark:hover:text-dark-on-surface transition-colors"
            @click="usageStatsOpen = true"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">analytics</span>
            <span class="font-label text-label-sm">{{ $t('main.stats.title') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface dark:hover:bg-dark-surface hover:text-light-on-surface dark:hover:text-dark-on-surface transition-colors"
            @click="logModal.visible = true"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">description</span>
            <span class="font-label text-label-sm">{{ $t('basic.log.title') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface dark:hover:bg-dark-surface hover:text-light-on-surface dark:hover:text-dark-on-surface transition-colors"
            @click="backupModal.visible = true"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">backup</span>
            <span class="font-label text-label-sm">{{ $t('main.backup.title') }}</span>
          </button>
        </div>

        <!-- Header utilities -->
        <div class="flex items-center gap-2 shrink-0">
          <span
            v-if="maintenance"
            v-tooltip:top="$t('setting.maintenanceOnHint')"
            class="hidden sm:inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">build</span>
            <span class="font-label text-label-sm">{{ $t('setting.maintenance') }}</span>
          </span>
          <button
            v-if="update"
            v-tooltip:top="$t('update.hint', { current: update.current })"
            type="button"
            class="hidden sm:inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container"
            @click="updateVisible = true"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">system_update</span>
            <span class="font-label text-label-sm">{{ $t('update.available', { version: update.latest }) }}</span>
          </button>
          <v-btn
            v-tooltip="$t('donate')"
            :aria-label="$t('donate')"
            icon
            variant="text"
            href="https://donate.alireza0.dev"
            target="_blank"
            rel="noopener"
            size="small"
          >
            <v-icon icon="mdi-heart" color="error" size="20" />
          </v-btn>

          <v-menu>
            <template #activator="{ props }">
              <button
                type="button"
                :aria-label="$t('a11y.language')"
                class="hidden sm:inline-flex items-center gap-1 px-2.5 h-10 rounded-full border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface transition-colors"
                v-bind="props"
              >
                <span class="material-symbols-outlined text-[16px]" aria-hidden="true">translate</span>
                <span class="font-label text-label-sm">{{ currentLanguageName }}</span>
              </button>
            </template>
            <v-list>
              <v-list-item
                v-for="lang in languages"
                :key="lang.value"
                :active="isActiveLocale(lang.value)"
                @click="changeLocale(lang.value)"
              >
                <v-list-item-title>{{ lang.title }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </v-menu>

          <v-menu>
            <template #activator="{ props }">
              <button
                type="button"
                :aria-label="$t('a11y.theme')"
                class="inline-flex items-center justify-center w-10 h-10 rounded-full border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface transition-colors"
                v-bind="props"
              >
                <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{{ isDark ? 'light_mode' : 'dark_mode' }}</span>
              </button>
            </template>
            <v-list>
              <v-list-item
                v-for="th in themes"
                :key="th.value"
                :prepend-icon="th.icon"
                :active="isActiveTheme(th.value)"
                @click="changeTheme(th.value)"
              >
                <v-list-item-title>{{ $t(`theme.${th.value}`) }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </v-menu>
        </div>
      </header>

      <!-- Pages -->
      <main class="flex-1 w-full max-w-[1440px] mx-auto p-gutter-md lg:p-gutter-xl pb-28 lg:pb-gutter-xl flex flex-col gap-gutter-lg">
        <RouterView v-slot="{ Component }">
          <component :is="Component" class="sui-view-enter" />
        </RouterView>
      </main>
    </div>

    <!-- Mobile bottom tab bar -->
    <nav
      :aria-label="$t('main.menu')"
      class="lg:hidden fixed bottom-0 start-0 end-0 z-30 bg-light-surface/90 dark:bg-dark-surface/90 backdrop-blur-xl border-t border-light-outline-variant dark:border-dark-outline-variant px-2 py-1.5 grid grid-cols-5 items-center"
    >
      <RouterLink
        v-for="tab in mobileTabs"
        :key="tab.path"
        :to="tab.path"
        class="flex flex-col items-center justify-center gap-0.5 min-w-[56px] py-1 rounded-xl"
        :class="isActive(tab.path) ? 'text-light-primary dark:text-dark-primary bg-light-primary-container dark:bg-dark-primary-container' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
      >
        <span class="material-symbols-outlined text-[20px]" aria-hidden="true">{{ tab.icon }}</span>
        <span class="font-label text-[11px]">{{ $t(tab.title) }}</span>
      </RouterLink>
      <button
        type="button"
        class="flex flex-col items-center justify-center gap-0.5 min-w-[56px] py-1 rounded-xl text-light-on-surface-variant dark:text-dark-on-surface-variant"
        @click="moreOpen = true"
      >
        <span class="material-symbols-outlined text-[20px]" aria-hidden="true">grid_view</span>
        <span class="font-label text-[11px]">{{ $t('main.more') }}</span>
      </button>
    </nav>

    <!-- More sections sheet on mobile -->
    <div
      v-if="moreOpen"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('main.more')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="moreOpen = false"
    >
      <div class="w-full sm:max-w-md max-h-[85vh] overflow-y-auto rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto sm:hidden" />
        <div class="flex items-center justify-between">
          <h2 class="font-headline text-title-md">{{ $t('main.menu') }}</h2>
          <button
            type="button"
            :aria-label="$t('actions.close')"
            class="p-1.5 rounded-full text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high"
            @click="moreOpen = false"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
          </button>
        </div>
        <div class="grid grid-cols-3 gap-2.5">
          <RouterLink
            v-for="item in menu"
            :key="item.title"
            :to="item.path"
            class="p-3 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant flex flex-col items-center gap-1.5 text-label-sm"
            :class="isActive(item.path) ? 'text-light-primary dark:text-dark-primary bg-light-primary-container dark:bg-dark-primary-container' : 'text-light-on-surface dark:text-dark-on-surface'"
            @click="moreOpen = false"
          >
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">{{ item.icon }}</span>
            <span class="font-label text-label-sm">{{ $t(item.title) }}</span>
          </RouterLink>
          <button
            type="button"
            class="p-3 rounded-xl border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error flex flex-col items-center gap-1.5"
            @click="Logout"
          >
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">power_settings_new</span>
            <span class="font-label text-label-sm">{{ $t('menu.logout') }}</span>
          </button>
        </div>
      </div>
    </div>

    <LogsModal v-model="logModal.visible" :control="logModal" :visible="logModal.visible" />
    <BackupModal v-model="backupModal.visible" :control="backupModal" :visible="backupModal.visible" />
    <UsageStatsModal v-model:visible="usageStatsOpen" />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useTheme } from 'vuetify'
import Data from '@/store/modules/data'
import { storeToRefs } from 'pinia'
import UpdateModal from '@/layouts/modals/Update.vue'
import LogsModal from '@/layouts/modals/Logs.vue'
import BackupModal from '@/layouts/modals/Backup.vue'
import UsageStatsModal from '@/layouts/modals/UsageStats.vue'
import { languages } from '@/locales'
import { logout } from '@/plugins/httputil'
import { useThemeSwitcher } from '@/composables/useThemeSwitcher'

const route = useRoute()
const { locale: i18nLocale, t } = useI18n()
const { themes, changeTheme, isActiveTheme } = useThemeSwitcher()
const theme = useTheme()
const isDark = computed((): boolean => theme.global.current.value.dark)

const { updateVisible, maintenance, update } = storeToRefs(Data())

const sidebarOpen = ref(false)
const moreOpen = ref(false)
const logModal = ref({ visible: false })
const backupModal = ref({ visible: false })
const usageStatsOpen = ref(false)

// The redesigned navigation, in the same order as the pages.
const menu = [
  { title: 'pages.home', icon: 'home', path: '/' },
  { title: 'pages.inbounds', icon: 'login', path: '/inbounds' },
  { title: 'pages.clients', icon: 'group', path: '/clients' },
  { title: 'pages.outbounds', icon: 'logout', path: '/outbounds' },
  { title: 'pages.endpoints', icon: 'router', path: '/endpoints' },
  { title: 'pages.services', icon: 'dns', path: '/services' },
  { title: 'pages.nodes', icon: 'hub', path: '/nodes' },
  { title: 'pages.tls', icon: 'enhanced_encryption', path: '/tls' },
  { title: 'pages.basics', icon: 'balance', path: '/basics' },
  { title: 'pages.rules', icon: 'rule', path: '/rules' },
  { title: 'pages.dns', icon: 'language', path: '/dns' },
  { title: 'pages.admins', icon: 'admin_panel_settings', path: '/admins' },
  { title: 'pages.settings', icon: 'settings', path: '/settings' },
]

const mobileTabs = [
  { title: 'pages.home', icon: 'home', path: '/' },
  { title: 'pages.inbounds', icon: 'login', path: '/inbounds' },
  { title: 'pages.clients', icon: 'group', path: '/clients' },
  { title: 'pages.outbounds', icon: 'logout', path: '/outbounds' },
]

const isActive = (path: string): boolean => {
  return route.path === path
}

const pageTitle = computed((): string => {
  return t(String(route.name || 'pages.home'))
})

const currentLanguageName = computed((): string => {
  return languages.find(lang => lang.value === i18nLocale.value)?.title ?? ''
})

const changeLocale = (l: string) => {
  i18nLocale.value = l
  localStorage.setItem('locale', l)
  window.location.reload()
}
const isActiveLocale = (l: string) => i18nLocale.value === l

const Logout = async () => {
  sidebarOpen.value = false
  moreOpen.value = false
  await logout()
}

watch(() => route.fullPath, () => {
  sidebarOpen.value = false
  moreOpen.value = false
})

onMounted(() => {
  Data().checkUpdate()
})
</script>
