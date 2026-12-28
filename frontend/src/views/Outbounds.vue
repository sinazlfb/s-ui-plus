<template>
  <OutboundVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :data="modal.data"
    :tags="outboundTags"
    @close="closeModal"
  />
  <OutboundBulk
    v-model="bulkModal.visible"
    :visible="bulkModal.visible"
    :outbound-tags="outboundTags"
    @close="closeBulkModal"
  />
  <Stats
    v-model="stats.visible"
    :visible="stats.visible"
    :resource="stats.resource"
    :tag="stats.tag"
    @close="closeStats"
  />
  <Sessions
    v-model="sessions.visible"
    :visible="sessions.visible"
    resource="outbound"
    :tag="sessions.tag"
    @close="closeSessions"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with custom test URL and filters -->
      <section :aria-label="$t('out.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showBulkModal"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">library_add</span>
            <span class="font-label text-label-lg">{{ $t('actions.addbulk') }}</span>
          </button>
          <button
            type="button"
            :disabled="testingAll || outbounds.length === 0"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-light-success dark:border-dark-success bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-success-container dark:text-dark-on-success-container hover:bg-light-success-container dark:hover:bg-dark-success-container transition-colors cursor-pointer shrink-0 sui-btn"
            @click="checkAllOutbounds"
          >
            <svg v-if="testingAll" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
            <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">speed</span>
            <span class="font-label text-label-lg">{{ $t('actions.testAll') }}</span>
          </button>
          <UrlTestTarget />
        </div>

        <div class="flex items-center gap-1 overflow-x-auto max-w-full">
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'all' }"
            :aria-pressed="activeFilter === 'all'"
            @click="activeFilter = 'all'"
          >{{ $t('all') }} ({{ outbounds.length }})</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'proxy' }"
            :aria-pressed="activeFilter === 'proxy'"
            @click="activeFilter = 'proxy'"
          >{{ $t('out.proxy') }} ({{ proxyCount }})</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'system' }"
            :aria-pressed="activeFilter === 'system'"
            @click="activeFilter = 'system'"
          >{{ $t('out.system') }} ({{ systemCount }})</button>
        </div>
      </section>

      <UrlTestPanel />

      <!-- Row 2: summary strip -->
      <section :aria-label="$t('out.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.totalOutbounds') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ outbounds.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.onlineOutbounds') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ onlineCount }} {{ $t('online') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.avgDelay') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ avgDelayText }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.totalTraffic') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ totalTrafficText }}</span>
        </div>
      </section>

      <!-- Row 3: dense outbound bento tiles -->
      <section :aria-label="$t('out.list')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredOutbounds.length === 0"
          icon="logout"
          :title="outbounds.length === 0 ? $t('out.empty') : $t('out.noMatch')"
          :hint="outbounds.length === 0 ? $t('out.emptyHint') : ''"
        />

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredOutbounds"
            :key="item.tag"
            data-outbound-card
            :data-category="outboundCategory(item)"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div
                  class="w-7 h-7 shrink-0 rounded-lg flex items-center justify-center"
                  :class="isBlock(item)
                    ? 'bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container'
                    : 'bg-light-primary-container dark:bg-dark-primary-container text-light-primary dark:text-dark-primary'"
                >
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ typeIcon(item) }}</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">{{ item.tag }}</h2>
                  <span class="px-1.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm shrink-0" dir="ltr">{{ item.type }}</span>
                </div>
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <template v-if="isBlock(item)">
                  <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0">{{ $t('out.blocked') }}</span>
                  <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant font-mono text-label-sm tabular-nums shrink-0" dir="ltr">0 ms</span>
                </template>
                <template v-else>
                  <button
                    v-if="onlines.includes(item.tag)"
                    type="button"
                    class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm shrink-0 cursor-pointer"
                    :title="$t('sessions.title')"
                    :aria-label="$t('sessions.title')"
                    @click="showSessions(item.tag)"
                  >
                    <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success"></span>
                    <span>{{ $t('online') }}</span>
                  </button>
                  <span
                    v-else
                    class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0"
                  >{{ $t('node.offline') }}</span>
                  <button
                    type="button"
                    :disabled="checkResults[item.tag]?.loading"
                    :aria-label="$t('out.testDelay') + ' ' + item.tag"
                    :title="testTitle(item.tag)"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low font-mono text-label-sm tabular-nums hover:border-light-primary dark:hover:border-dark-primary transition-colors cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed"
                    :class="testTextClass(item.tag)"
                    @click="checkOutbound(item.tag)"
                  >
                    <svg v-if="checkResults[item.tag]?.loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
                    <template v-else>
                      <span class="material-symbols-outlined text-[14px]" aria-hidden="true">speed</span>
                      <span class="delay-value" dir="ltr">{{ testText(item.tag) }}</span>
                    </template>
                  </button>
                </template>
              </div>
            </header>

            <dl class="grid grid-cols-3 gap-1.5">
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5 min-w-0">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.addr') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" :title="item.server">{{ item.server || '-' }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.port') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ item.server_port ?? '-' }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('objects.tls') }}</dt>
                <dd
                  class="font-mono text-mono-sm shrink-0"
                  :class="encryptionText(item) !== '-' ? 'text-light-primary dark:text-dark-primary' : 'text-light-on-surface dark:text-dark-on-surface'"
                  dir="ltr"
                >{{ encryptionText(item) }}</dd>
              </div>
            </dl>

            <!-- Collapsible recent traffic panel -->
            <button
              v-if="statsOpen[item.tag]"
              type="button"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low px-2.5 py-1.5 flex items-center justify-between gap-3 text-start transition-colors cursor-pointer hover:border-light-primary dark:hover:border-dark-primary"
              :title="$t('out.statsChart') + ' ' + item.tag"
              :aria-label="$t('out.statsChart') + ' ' + item.tag"
              @click="showStats(item.tag)"
            >
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('out.recentTraffic') }}:</span>
              <svg
                class="flex-1 h-5 shrink-0"
                :class="usageTotal(item.tag) > 0 ? 'text-light-primary dark:text-dark-primary' : 'text-light-outline dark:text-dark-outline'"
                viewBox="0 0 180 24"
                fill="none"
                dir="ltr"
                aria-hidden="true"
              >
                <polyline :points="sparkline(item.tag)" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
              <span class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ usageText(item.tag) }}</span>
            </button>

            <footer class="pt-1.5 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2">
              <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr">{{ footerDetail(item) }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  v-if="Data().enableTraffic"
                  type="button"
                  :aria-label="$t('out.statsChart') + ' ' + item.tag"
                  :title="$t('out.stats')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  :class="{ 'sui-icon-btn-soft-active': statsOpen[item.tag] }"
                  @click="toggleStats(item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">show_chart</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('out.editOutbound') + ' ' + item.tag"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('out.deleteOutbound') + ' ' + item.tag"
                  :title="$t('actions.del')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                  @click="delOverlay[item.tag] = true"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                </button>
              </div>
            </footer>
          </article>
        </div>
      </section>
    </div>
  </div>

  <!-- Delete confirmation -->
  <template v-for="item in outbounds" :key="'del-' + item.tag">
    <div
      v-if="delOverlay[item.tag]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay[item.tag] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.del') }} — {{ item.tag }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn"
            @click="delOutbound(item.tag)"
          >{{ $t('yes') }}</button>
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn"
            @click="delOverlay[item.tag] = false"
          >{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>
</template>

<script lang="ts" setup>
import EmptyState from '@/components/EmptyState.vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import OutboundVue from '@/layouts/modals/Outbound.vue'
import OutboundBulk from '@/layouts/modals/OutboundBulk.vue'
import Stats from '@/layouts/modals/Stats.vue'
import Sessions from '@/layouts/modals/Sessions.vue'
import UrlTestTarget from '@/components/UrlTestTarget.vue'
import UrlTestPanel from '@/components/UrlTestPanel.vue'
import { Outbound } from '@/types/outbounds'
import { computed, ref, watch } from 'vue'
import { useUrlTestTarget } from '@/composables/useUrlTestTarget'
import { i18n } from '@/locales'

// What api/checkOutbound answers with.
interface CheckReply {
  OK: boolean
  Delay?: number
  Error?: string
}

interface CheckResult {
  loading?: boolean
  success: boolean
  data?: CheckReply | null
  errorMessage?: string
}

interface StatsResponse {
  stats: Record<string, [number, number]>
  startTime: number
  bucketSpan: number
  numBuckets?: number
}

interface OutboundUsage {
  total: number
  points: number[]
}

const outbounds = computed((): Outbound[] => {
  return <Outbound[]> Data().outbounds
})

const outboundTags = computed((): string[] => {
  return [...(Data().outbounds?.map((o:Outbound) => o.tag) ?? []), ...(Data().endpoints?.map(e => e.tag) ?? [])]
})

const onlines = computed(() => {
  return Data().onlines.outbound?? []
})

const onlineCount = computed((): number => onlines.value.length)

const SYSTEM_TYPES = ['direct', 'block']
const outboundCategory = (item: Outbound): 'system' | 'proxy' => {
  return SYSTEM_TYPES.includes(item.type) ? 'system' : 'proxy'
}
const isBlock = (item: Outbound): boolean => item.type === 'block'

const proxyCount = computed((): number => outbounds.value.filter(o => outboundCategory(o) === 'proxy').length)
const systemCount = computed((): number => outbounds.value.filter(o => outboundCategory(o) === 'system').length)

const activeFilter = ref('all')
const filteredOutbounds = computed((): Outbound[] => {
  if (activeFilter.value === 'all') return outbounds.value
  return outbounds.value.filter(o => outboundCategory(o) === activeFilter.value)
})
watch([proxyCount, systemCount], () => {
  if (activeFilter.value === 'proxy' && proxyCount.value === 0) activeFilter.value = 'all'
  if (activeFilter.value === 'system' && systemCount.value === 0) activeFilter.value = 'all'
})

const typeIcon = (item: Outbound): string => {
  switch (item.type) {
    case 'direct':
      return 'logout'
    case 'block':
      return 'block'
    case 'hysteria':
    case 'hysteria2':
    case 'tuic':
      return 'bolt'
    case 'selector':
    case 'urltest':
      return 'alt_route'
    default:
      return 'public'
  }
}

const encryptionText = (item: Outbound): string => {
  if (item.type === 'direct' || item.type === 'block' || item.type === 'selector' || item.type === 'urltest') return '-'
  const quicTypes = ['hysteria', 'hysteria2', 'tuic']
  const tls = item.tls as { enabled?: boolean, reality?: { enabled?: boolean } } | undefined
  if (tls) {
    if (tls.reality?.enabled) return 'Reality'
    if (tls.enabled === false) return '-'
    if (tls.enabled) return quicTypes.includes(item.type) ? 'TLS 1.3' : 'TLS'
  }
  if (quicTypes.includes(item.type)) return 'TLS 1.3'
  return '-'
}

const footerDetail = (item: Outbound): string => {
  if (item.type === 'direct') return 'Sing-box · Direct Route'
  if (item.type === 'block') return 'Sing-box · Reject Rule'
  if (item.type === 'selector' || item.type === 'urltest') return 'Sing-box · ' + item.type
  if (item.type === 'vless' && item.flow) return 'tcp · ' + item.flow
  if (item.type === 'hysteria2' || item.type === 'hysteria') {
    const obfs = item.type === 'hysteria2'
      ? (item.obfs?.type || (item.obfs ? 'salamander' : ''))
      : (item.obfs || '')
    return 'udp' + (obfs ? ' · ' + obfs + ' obfs' : '')
  }
  if (item.type === 'tuic') return 'udp · quic'
  if (item.transport?.type) return (item.network === 'udp' ? 'udp' : 'tcp') + ' · ' + item.transport.type
  return (item.network === 'udp' ? 'udp' : 'tcp') + ' · ' + item.type
}

const checkResults = ref<Record<string, CheckResult>>({})
const { link: testLink } = useUrlTestTarget()

const checkOutbound = async (tag: string) => {
  checkResults.value = { ...checkResults.value, [tag]: { loading: true, success: false } }
  const msg = await HttpUtils.get<CheckReply>('api/checkOutbound', { tag, link: testLink.value })
  const success = msg.success && msg.obj?.OK
  const errorMessage = success ? undefined : (msg.obj?.Error ?? msg.msg ?? '')
  checkResults.value = {
    ...checkResults.value,
    [tag]: { loading: false, success, data: msg.obj ?? null, errorMessage }
  }
}

const testingAll = ref(false)

const checkAllOutbounds = async () => {
  const list = outbounds.value.filter(o => o.type !== 'block')
  if (list.length === 0) return
  testingAll.value = true
  try {
    await Promise.all(list.map((o) => checkOutbound(o.tag)))
  } finally {
    testingAll.value = false
  }
}

const testText = (tag: string): string => {
  const result = checkResults.value[tag]
  if (!result) return i18n.global.t('actions.test')
  if (result.success) return `${result.data?.Delay ?? 0} ms`
  return i18n.global.t('failed')
}

const testTitle = (tag: string): string | undefined => {
  const result = checkResults.value[tag]
  if (result && !result.loading && !result.success) return result.errorMessage || i18n.global.t('failed')
  return undefined
}

const testTextClass = (tag: string): string => {
  const result = checkResults.value[tag]
  if (result?.success) return 'text-light-on-success-container dark:text-dark-success'
  if (result && !result.loading) return 'text-light-error dark:text-dark-error'
  return 'text-light-primary dark:text-dark-primary'
}

const avgDelayText = computed((): string => {
  const values = Object.values(checkResults.value)
    .filter(r => r.success && typeof r.data?.Delay === 'number')
    .map(r => r.data?.Delay ?? 0)
  if (values.length === 0) return '-'
  return Math.round(values.reduce((sum, v) => sum + v, 0) / values.length) + ' ms'
})

// The recent traffic of every outbound, read from api/stats the same way the
// inbounds and clients pages read their 24-hour window.
const BYTE_UNITS = [1024 ** 0, 1024, 1024 ** 2, 1024 ** 3, 1024 ** 4, 1024 ** 5]
const UNIT_NAMES = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

const unitIndex = (bytes: number): number => {
  let u = 0
  while (u < BYTE_UNITS.length - 1 && bytes >= BYTE_UNITS[u + 1]) u++
  return u
}

const formatTraffic = (bytes: number): string => {
  const value = Math.max(0, bytes || 0)
  const u = unitIndex(value)
  return (value / BYTE_UNITS[u]).toFixed(1) + ' ' + UNIT_NAMES[u]
}

const sampleBuckets = (buckets: number[], samples: number): number[] => {
  const out = new Array<number>(samples).fill(0)
  if (buckets.length === 0) return out
  for (let i = 0; i < buckets.length; i++) {
    const index = Math.min(samples - 1, Math.floor(i * samples / buckets.length))
    out[index] += buckets[i]
  }
  return out
}

const sparkPoints = (values: number[]): string => {
  const max = values.length > 0 ? Math.max(...values) : 0
  if (max <= 0) return '2,22 178,22'
  const width = 180
  const height = 24
  const pad = 2
  const step = values.length > 1 ? (width - pad * 2) / (values.length - 1) : 0
  return values.map((value, index) => {
    const x = pad + index * step
    const y = height - pad - (value / max) * (height - pad * 2)
    return x.toFixed(1) + ',' + y.toFixed(1)
  }).join(' ')
}

const statsOpen = ref<Record<string, boolean>>({})
const usage = ref<Record<string, OutboundUsage>>({})
const usagePending = new Set<string>()

const loadUsage = async (tag: string): Promise<void> => {
  if (!Data().enableTraffic) return
  if (usagePending.has(tag)) return
  usagePending.add(tag)
  const msg = await HttpUtils.get<StatsResponse>('api/stats', { resource: 'outbound', tag, limit: 24 })
  usagePending.delete(tag)
  if (!msg.success || !msg.obj?.stats) return
  const { stats } = msg.obj
  const count = msg.obj.numBuckets ?? 360
  const buckets: number[] = []
  let total = 0
  for (let i = 0; i < count; i++) {
    const pair = stats[String(i)]
    const up = typeof pair?.[0] == 'number' ? pair[0] : 0
    const down = typeof pair?.[1] == 'number' ? pair[1] : 0
    buckets.push(up + down)
    total += up + down
  }
  usage.value = { ...usage.value, [tag]: { total, points: sampleBuckets(buckets, 24) } }
}

const usageTotal = (tag: string): number => usage.value[tag]?.total ?? 0
const usageText = (tag: string): string => {
  const value = usage.value[tag]
  return value ? formatTraffic(value.total) : '-'
}
const sparkline = (tag: string): string => sparkPoints(usage.value[tag]?.points ?? [])

const toggleStats = (item: Outbound): void => {
  const tag = item.tag
  const next = !statsOpen.value[tag]
  statsOpen.value = { ...statsOpen.value, [tag]: next }
  if (next && !usage.value[tag]) loadUsage(tag)
}

const totalTrafficText = computed((): string => {
  if (!Data().enableTraffic) return '-'
  let total = 0
  let loaded = false
  for (const item of outbounds.value) {
    const value = usage.value[item.tag]
    if (value) {
      loaded = true
      total += value.total
    }
  }
  return loaded ? formatTraffic(total) : '-'
})

watch(
  [() => Data().enableTraffic, () => outbounds.value.map(o => o.tag).join('|')],
  () => {
    if (!Data().enableTraffic) return
    for (const item of outbounds.value) {
      if (!usage.value[item.tag]) loadUsage(item.tag)
    }
  },
  { immediate: true },
)

const modal = ref({
  visible: false,
  id: 0,
  data: "",
})

const delOverlay = ref<Record<string, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.data = id == 0 ? '' : JSON.stringify(outbounds.value.findLast(o => o.id == id))
  modal.value.visible = true
}

const closeModal = () => {
  modal.value.visible = false
}

const bulkModal = ref({ visible: false })

const showBulkModal = () => {
  bulkModal.value.visible = true
}

const closeBulkModal = () => {
  bulkModal.value.visible = false
}

const stats = ref({
  visible: false,
  resource: "outbound",
  tag: "",
})

const delOutbound = async (tag: string) => {
  const success = await Data().save("outbounds", "del", tag)
  if (success) delOverlay.value[tag] = false
}

const showStats = (tag: string) => {
  stats.value.tag = tag
  stats.value.visible = true
}
const closeStats = () => {
  stats.value.visible = false
}

const sessions = ref({
  visible: false,
  tag: "",
})

const showSessions = (tag: string) => {
  sessions.value.tag = tag
  sessions.value.visible = true
}
const closeSessions = () => {
  sessions.value.visible = false
}
</script>
