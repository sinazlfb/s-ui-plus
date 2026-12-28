<template>
  <ModalShell
    :visible="visible"
    icon="history"
    width="3xl"
    @close="$emit('close')"
  >
    <template #title>
      {{ $t('admin.auditTitle') }}
    </template>

    <div class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-2 flex flex-col sm:flex-row sm:items-end gap-2">
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-1.5 flex-1 min-w-0">
        <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
          <label for="changes-actor" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.actor') }}</label>
          <select
            id="changes-actor"
            :value="user"
            class="w-full max-w-[130px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
            @change="setUser(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option value="DepleteJob">DepleteJob</option>
            <option v-for="a in admins" :key="a" :value="a">{{ a }}</option>
          </select>
        </div>

        <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
          <label for="changes-key" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('admin.key') }}</label>
          <select
            id="changes-key"
            :value="key"
            class="w-full max-w-[130px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
            @change="setKey(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option value="inbounds">inbounds</option>
            <option value="outbounds">outbounds</option>
            <option value="endpoints">endpoints</option>
            <option value="services">services</option>
            <option value="clients">clients</option>
            <option value="tls">tls</option>
            <option value="config">config</option>
            <option value="rules">rules</option>
            <option value="dnsservers">dnsservers</option>
            <option value="dnsrules">dnsrules</option>
            <option value="settings">settings</option>
          </select>
        </div>

        <div class="flex items-center justify-between gap-2 px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
          <label for="changes-count" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('count') }}</label>
          <select
            id="changes-count"
            :value="chngCount"
            class="w-full max-w-[90px] rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm py-0.5 px-2 tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            dir="ltr"
            data-digits="latin"
            @change="setCount(($event.target as HTMLSelectElement).value)"
          >
            <option :value="10">10</option>
            <option :value="20">20</option>
            <option :value="30">30</option>
            <option :value="50">50</option>
            <option :value="100">100</option>
          </select>
        </div>
      </div>

      <div class="flex items-center gap-1 shrink-0 self-end">
        <button
          type="button"
          :aria-label="$t('actions.update')"
          :title="$t('actions.update')"
          :disabled="loading"
          class="sui-icon-btn sui-icon-btn-soft"
          @click="loadData"
        >
          <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span v-else class="material-symbols-outlined" aria-hidden="true">refresh</span>
        </button>
        <button
          type="button"
          :aria-label="$t('admin.delChanges')"
          :title="$t('admin.delChanges')"
          :disabled="loading"
          class="sui-icon-btn sui-icon-btn-error"
          @click="delOverlay = true"
        >
          <span class="material-symbols-outlined" aria-hidden="true">delete_sweep</span>
        </button>
      </div>
    </div>

    <div class="overflow-y-auto overflow-x-auto rounded-lg border border-light-outline-variant dark:border-dark-outline-variant max-h-[62vh]">
      <table class="w-full text-right border-collapse">
        <thead class="sticky top-0 bg-light-surface-container-low dark:bg-dark-surface-container-low border-b border-light-outline-variant dark:border-dark-outline-variant">
          <tr>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">ID</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.date') + '-' + $t('admin.time') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.actor') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.key') }}</th>
            <th class="px-3 py-2 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.action') }}</th>
            <th class="px-2 py-2"></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
          <tr v-if="changes.length === 0">
            <td colspan="6" class="px-3 py-4 text-center font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('admin.noChanges') }}</td>
          </tr>
          <template v-for="item in changes" :key="item.id">
            <tr class="hover:bg-light-surface-container-low/70 dark:hover:bg-dark-surface-container-low/70">
              <td class="px-3 py-2 font-mono text-mono-sm tabular-nums" dir="ltr">{{ item.id }}</td>
              <td class="px-3 py-2 font-body text-body-sm tabular-nums">{{ dateFormatted(item.dateTime) }}</td>
              <td class="px-3 py-2 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr" data-digits="latin">{{ item.actor }}</td>
              <td class="px-3 py-2 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr" data-digits="latin">{{ item.key }}</td>
              <td class="px-3 py-2">
                <span class="inline-flex px-2 py-0.5 rounded-full font-label text-label-sm" :class="actionClass(item.action)">{{ actionLabel(item.action) }}</span>
              </td>
              <td class="px-2 py-1.5 text-left">
                <button
                  type="button"
                  :aria-label="$t('admin.changesDetails') + ' ' + item.id"
                  :title="$t('admin.changesDetails')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="toggleExpanded(item.id)"
                >
                  <span class="material-symbols-outlined transition-transform" :class="expanded.includes(item.id) ? 'rotate-180' : ''" aria-hidden="true">expand_more</span>
                </button>
              </td>
            </tr>
            <tr v-if="expanded.includes(item.id)">
              <td colspan="6" class="px-3 py-2 bg-light-surface-container-low/60 dark:bg-dark-surface-container-low/60">
                <div v-if="(item.index ?? 0) > 0" class="font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant mb-1" dir="ltr">Index: {{ item.index }}</div>
                <pre class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface whitespace-pre-wrap break-words max-h-72 overflow-auto rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface p-2" dir="ltr">{{ item.obj }}</pre>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <!-- Delete all changes confirmation -->
    <div
      v-if="delOverlay"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('admin.delChanges')"
      class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('admin.delChanges') }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg cursor-pointer sui-btn"
            @click="delChanges"
          >
            {{ $t('yes') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg cursor-pointer sui-btn"
            @click="delOverlay = false"
          >
            {{ $t('no') }}
          </button>
        </div>
      </div>
    </div>
  </ModalShell>
</template>

<script lang="ts">
import { i18n } from '@/locales'
import ModalShell from '@/components/ModalShell.vue'
import HttpUtils from '@/plugins/httputil'
import type { PropType } from 'vue'

// One row of api/changes, mirroring the backend's Changes model. The expanded
// row also shows a position inside the changed list, which only some records
// carry.
interface Change {
  id: number
  dateTime: number
  actor: string
  key: string
  action: string
  obj?: unknown
  index?: number
}

export default {
  components: { ModalShell },
  props: {
    admins: { type: Array as PropType<string[]>, required: true },
    actor: { type: String, required: true },
    visible: { type: Boolean, required: true },
  },
  emits: ['close'],
  data() {
    return {
      loading: false,
      changes: <Change[]>[],
      user: '',
      key: '',
      chngCount: 10,
      delOverlay: false,
      expanded: <(string | number)[]>[],
      changesHeaders: [
        { title: 'ID', key: 'id' },
        { title: i18n.global.t('admin.date') + '-' + i18n.global.t('admin.time'), key: 'dateTime' },
        { title: i18n.global.t('admin.actor'), key: 'Actor' },
        { title: i18n.global.t('admin.key'), key: 'key' },
        { title: i18n.global.t('admin.action'), key: 'action' },
      ],
    }
  },
  computed: {
    locale() {
      const l = i18n.global.locale.value
      switch (l) {
        case "zhHans":
          return "zh-cn"
        case "zhHant":
          return "zh-tw"
        default:
          return l
      }
    },
  },
  watch: {
    visible(newValue) {
      this.changes = []
      this.user = this.$props.actor
      this.key = ''
      this.chngCount = 10
      if (newValue) {
        this.loadData()
      }
    },
  },
  methods: {
    setUser(value: string) {
      this.user = value
      this.loadData()
    },
    setKey(value: string) {
      this.key = value
      this.loadData()
    },
    setCount(value: string) {
      this.chngCount = Number(value) || 10
      this.loadData()
    },
    toggleExpanded(id: number) {
      if (this.expanded.includes(id)) {
        this.expanded = this.expanded.filter(e => e !== id)
      } else {
        this.expanded = [...this.expanded, id]
      }
    },
    async loadData() {
      this.loading = true
      const data = await HttpUtils.get<Change[]>('api/changes',{ a: this.user, k: this.key, c: this.chngCount })
      if (data.success) {
        this.changes = data.obj?? []
        this.expanded = []
      }
      this.loading = false
    },
    async delChanges() {
      this.delOverlay = false
      this.loading = true
      const response = await HttpUtils.post('api/delChanges', null)
      this.loading = false
      if (response.success) {
        this.loadData()
      }
    },
    dateFormatted(dt: number): string {
      const date = new Date(dt*1000)
      return date.toLocaleString(this.locale)
    },
    actionLabel(action?: string): string {
      if (!action) return '-'
      const key = 'actions.' + action
      const label = i18n.global.t(key)
      return label == key ? action : label
    },
    actionClass(action?: string): string {
      if (action == 'new') return 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
      if (action == 'set') return 'bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container'
      if (action?.startsWith('del') || action == 'disable') return 'bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container'
      return 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
    },
  },
}
</script>
