<template>
  <ModalShell
    :visible="visible"
    icon="analytics"
    width="xl"
    @close="$emit('update:visible', false)"
  >
    <template #title>
      {{ $t('main.stats.title') }}
    </template>
    <template #actions>
      <button
        type="button"
        :aria-label="$t('actions.update')"
        :title="$t('actions.update')"
        class="inline-flex items-center justify-center w-8 h-8 rounded-full text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer"
        @click="refresh"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
      </button>
    </template>

    <div class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
      <div
        v-for="row in tableRows"
        :key="row.key"
        class="flex items-center justify-between gap-3 px-3 py-2.5"
      >
        <div class="flex items-center gap-2 min-w-0">
          <span class="material-symbols-outlined text-[18px]" :class="row.colorClass" aria-hidden="true">{{ row.icon }}</span>
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ row.label }}</span>
        </div>
        <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums" dir="ltr">{{ row.value }}</span>
      </div>
    </div>
  </ModalShell>
</template>

<script lang="ts">
import { computed, ref, watch } from 'vue'
import ModalShell from '@/components/ModalShell.vue'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import { i18n } from '@/locales'

export default {
  components: { ModalShell },
  props: {
    visible: { type: Boolean, default: false },
  },
  emits: ['update:visible'],
  setup(props) {
    const loading = ref(false)
    // api/status?r=db answers either with the counts directly or wrapped in a
    // `db` key, so the response type carries both shapes.
    interface DbUsage {
      clients?: number
      inbounds?: number
      outbounds?: number
      services?: number
      endpoints?: number
      clientUp?: number
      clientDown?: number
    }

    const info = ref<DbUsage>({})

    const clientUp = computed(() => HumanReadable.sizeFormat(info.value.clientUp ?? 0))
    const clientDown = computed(() => HumanReadable.sizeFormat(info.value.clientDown ?? 0))
    const totalUsage = computed(() => {
      const up = info.value.clientUp ?? 0
      const down = info.value.clientDown ?? 0
      return HumanReadable.sizeFormat(up + down)
    })

    const neutral = 'text-light-on-surface-variant dark:text-dark-on-surface-variant'
    const tableRows = computed(() => {
      const t = (key: string) => i18n.global.t(key)
      return [
        { key: 'clients', icon: 'group', label: t('pages.clients'), value: info.value.clients ?? 0, colorClass: neutral },
        { key: 'inbounds', icon: 'login', label: t('pages.inbounds'), value: info.value.inbounds ?? 0, colorClass: neutral },
        { key: 'outbounds', icon: 'logout', label: t('pages.outbounds'), value: info.value.outbounds ?? 0, colorClass: neutral },
        { key: 'services', icon: 'dns', label: t('pages.services'), value: info.value.services ?? 0, colorClass: neutral },
        { key: 'endpoints', icon: 'router', label: t('pages.endpoints'), value: info.value.endpoints ?? 0, colorClass: neutral },
        { key: 'clientUp', icon: 'arrow_upward', label: t('stats.upload'), value: clientUp.value, colorClass: 'text-light-warning dark:text-dark-warning' },
        { key: 'clientDown', icon: 'arrow_downward', label: t('stats.download'), value: clientDown.value, colorClass: 'text-light-success dark:text-dark-success' },
        { key: 'totalUsage', icon: 'analytics', label: t('main.stats.totalUsage'), value: totalUsage.value, colorClass: 'text-light-primary dark:text-dark-primary' },
      ]
    })

    const refresh = async () => {
      loading.value = true
      const data = await HttpUtils.get<DbUsage & { db?: DbUsage }>('api/status', { r: 'db' })
      if (data.success && data.obj) {
        info.value = data.obj.db ?? data.obj
      }
      loading.value = false
    }

    watch(() => props.visible, (v) => {
      if (v) refresh()
    })

    return {
      loading,
      info,
      clientUp,
      clientDown,
      totalUsage,
      tableRows,
      refresh,
    }
  },
}
</script>
