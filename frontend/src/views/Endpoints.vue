<template>
  <EndpointVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :data="modal.data"
    :tags="endpointTags"
    @close="closeModal"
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
    resource="endpoint"
    :tag="sessions.tag"
    @close="closeSessions"
  />
  <QrCode
    v-model="qrcode.visible"
    :visible="qrcode.visible"
    :data="qrcode.data"
    @close="closeQrCode"
  />
  <EndpointImport
    v-model="importModal"
    :visible="importModal"
    @close="importModal = false"
  />
  <OvpnQrCode
    v-model="ovpnQrcode.visible"
    :visible="ovpnQrcode.visible"
    :data="ovpnQrcode.data"
    @close="ovpnQrcode.visible = false"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with search and filters -->
      <section :aria-label="$t('endpoint.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') + ' ' + $t('objects.endpoint') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="importModal = true"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">sync</span>
            <span class="font-label text-label-lg">{{ $t('endpoint.sync') }}</span>
          </button>
          <div class="relative flex-1 min-w-[150px] lg:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="$t('endpoint.search')"
              :aria-label="$t('endpoint.searchLabel')"
              class="sui-search"
            >
          </div>
        </div>

        <div class="flex items-center gap-1 overflow-x-auto w-full lg:w-auto shrink-0">
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'all' }"
            :aria-pressed="activeFilter === 'all'"
            @click="activeFilter = 'all'"
          >{{ $t('all') }} ({{ endpoints.length }})</button>
          <button
            v-for="t in endpointTypes"
            :key="t"
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === t }"
            :aria-pressed="activeFilter === t"
            dir="ltr"
            @click="activeFilter = t"
          >{{ typeLabel(t) }} ({{ typeCount(t) }})</button>
        </div>
      </section>

      <!-- Row 2: summary strip -->
      <section :aria-label="$t('endpoint.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('endpoint.totalEndpoints') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ endpoints.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('endpoint.activeEndpoints') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ activeCount }} {{ $t('main.info.active') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('endpoint.connectedPeers') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ totalPeers }} {{ $t('types.wg.peer') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('endpoint.tunnelTraffic') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ totalTrafficText }}</span>
        </div>
      </section>

      <!-- Row 3: dense endpoint bento tiles -->
      <section :aria-label="$t('endpoint.list')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredEndpoints.length === 0"
          icon="router"
          :title="endpoints.length === 0 ? $t('endpoint.empty') : $t('endpoint.noMatch')"
          :hint="endpoints.length === 0 ? $t('endpoint.emptyHint') : ''"
        />

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredEndpoints"
            :key="item.tag"
            data-endpoint-card
            :data-type="item.type"
            :data-search="searchText(item)"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div
                  class="w-7 h-7 shrink-0 rounded-lg flex items-center justify-center"
                  :class="isEnabled(item)
                    ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-primary dark:text-dark-primary'
                    : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                >
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ typeIcon(item) }}</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">{{ item.tag }}</h2>
                  <span
                    class="px-1.5 py-0.5 rounded-full font-mono text-label-sm shrink-0"
                    :class="isEnabled(item)
                      ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                      : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                    dir="ltr"
                  >{{ typeLabel(item.type) }}</span>
                </div>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <button
                  v-if="isEnabled(item) && onlines.includes(item.tag)"
                  type="button"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm shrink-0 cursor-pointer"
                  :title="$t('sessions.title')"
                  :aria-label="$t('sessions.title')"
                  @click="showSessions(item.tag)"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success"></span>
                  <span>{{ $t('main.info.active') }}</span>
                </button>
                <span
                  v-else-if="isEnabled(item)"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm shrink-0"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success"></span>
                  <span>{{ $t('main.info.active') }}</span>
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0"
                >{{ $t('disable') }}</span>
                <button
                  type="button"
                  role="switch"
                  :aria-checked="isEnabled(item)"
                  :aria-label="$t('enable') + ' ' + item.tag"
                  :disabled="toggling[item.id]"
                  class="relative inline-flex h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors cursor-pointer disabled:opacity-60"
                  :class="isEnabled(item) ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                  @click="toggleEnable(item, !isEnabled(item))"
                >
                  <span
                    class="inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform"
                    :class="isEnabled(item) ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
                  />
                </button>
              </div>
            </header>

            <dl class="grid grid-cols-2 sm:grid-cols-3 gap-1.5">
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5 min-w-0">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.addr') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" :title="endpointAddress(item)">{{ endpointAddress(item) }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.port') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ endpointPort(item) }}</dd>
              </div>
              <div class="col-span-2 sm:col-span-1 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">MTU</dt>
                <dd class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ endpointMtu(item) }}</dd>
              </div>
            </dl>

            <!-- Collapsible tunnel traffic panel -->
            <button
              v-if="statsOpen[item.tag]"
              type="button"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low px-2.5 py-1.5 flex items-center justify-between gap-3 text-start transition-colors cursor-pointer hover:border-light-primary dark:hover:border-dark-primary"
              :title="$t('endpoint.statsChart') + ' ' + item.tag"
              :aria-label="$t('endpoint.statsChart') + ' ' + item.tag"
              @click="showStats(item.tag)"
            >
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('endpoint.tunnelTraffic') }}:</span>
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
              <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr">{{ endpointFooter(item) }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  v-if="Data().enableTraffic"
                  type="button"
                  :aria-label="$t('endpoint.statsChart') + ' ' + item.tag"
                  :title="$t('out.stats')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  :class="{ 'sui-icon-btn-soft-active': statsOpen[item.tag] }"
                  @click="toggleStats(item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">show_chart</span>
                </button>
                <button
                  v-if="item.type == 'wireguard' && item.peers?.length > 0"
                  type="button"
                  :aria-label="$t('a11y.qrCode') + ' ' + item.tag"
                  :title="$t('a11y.qrCode')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showQrCode(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">qr_code_2</span>
                </button>
                <button
                  v-if="item.type == 'openvpn-server' && item.mode != 'static_key' && item.users?.length > 0"
                  type="button"
                  :aria-label="$t('a11y.qrCode') + ' ' + item.tag"
                  :title="$t('a11y.qrCode')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showOvpnQrCode(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">qr_code_2</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('endpoint.editEndpoint') + ' ' + item.tag"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('endpoint.deleteEndpoint') + ' ' + item.tag"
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
  <template v-for="item in endpoints" :key="'del-' + item.tag">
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
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="delEndpoint(item.tag)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delOverlay[item.tag] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>
</template>

<script lang="ts" setup>
import EmptyState from '@/components/EmptyState.vue'
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import EndpointVue from '@/layouts/modals/Endpoint.vue'
import Stats from '@/layouts/modals/Stats.vue'
import Sessions from '@/layouts/modals/Sessions.vue'
import QrCode from '@/layouts/modals/WgQrCode.vue'
import OvpnQrCode from '@/layouts/modals/OvpnQrCode.vue'
import EndpointImport from '@/layouts/modals/EndpointImport.vue'
import { Endpoint } from '@/types/endpoints'
import { computed, ref, watch } from 'vue'
import { i18n } from '@/locales'

interface StatsResponse {
  stats: Record<string, [number, number]>
  startTime: number
  bucketSpan: number
  numBuckets?: number
}

interface EndpointUsage {
  total: number
  points: number[]
}

const endpoints = computed((): Endpoint[] => {
  return <Endpoint[]> Data().endpoints
})

const endpointTags = computed((): string[] => {
  return endpoints.value?.map((o:Endpoint) => o.tag)
})

const onlines = computed(() => {
  return [...Data().onlines.inbound?? [], ...Data().onlines.outbound??[] ]
})

const isEnabled = (item: Endpoint): boolean => item.enable !== false
const activeCount = computed((): number => endpoints.value.filter(isEnabled).length)

const typeLabel = (type: string): string => {
  const labels: Record<string, string> = {
    wireguard: 'WireGuard',
    warp: 'Warp',
    tailscale: 'Tailscale',
    tun: 'Tun',
    openconnect: 'OpenConnect',
    'openvpn-client': 'OpenVPN',
    'openvpn-server': 'OpenVPN Server',
  }
  return labels[type] ?? type
}

const typeIcon = (item: Endpoint): string => {
  switch (item.type) {
    case 'tailscale':
      return 'hub'
    case 'tun':
      return 'lan'
    default:
      return 'router'
  }
}

const endpointTypes = computed((): string[] => {
  return Array.from(new Set(endpoints.value.map(e => e.type)))
})

const typeCount = (type: string): number => {
  return endpoints.value.filter(e => e.type === type).length
}

const searchQuery = ref('')
const activeFilter = ref('all')

const searchText = (item: Endpoint): string => {
  const address = Array.isArray(item.address) ? item.address.join(' ') : (item.address ?? '')
  return [item.tag, item.type, address, item.listen ?? '', item.listen_port ?? '', item.server ?? '', item.server_port ?? '']
    .join(' ').toLowerCase()
}

const filteredEndpoints = computed((): Endpoint[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return endpoints.value.filter(item => {
    if (activeFilter.value !== 'all' && item.type !== activeFilter.value) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

watch([endpointTypes, () => endpoints.value.length], () => {
  if (activeFilter.value !== 'all' && !endpointTypes.value.includes(activeFilter.value)) {
    activeFilter.value = 'all'
  }
})

const peerCount = (item: Endpoint): number => {
  if (item.type === 'wireguard' || item.type === 'warp') {
    return Array.isArray(item.peers) ? item.peers.length : 0
  }
  if (item.type === 'openvpn-server') {
    return Array.isArray(item.users) ? item.users.length : 0
  }
  if (item.type === 'tailscale') {
    return item.exit_node ? 1 : 0
  }
  return 0
}

const totalPeers = computed((): number => {
  return endpoints.value.reduce((sum, item) => sum + peerCount(item), 0)
})

const endpointAddress = (item: Endpoint): string => {
  const raw = item.address as unknown
  const first = Array.isArray(raw) ? raw[0] : raw
  if (typeof first === 'string' && first.length > 0) return first
  if (typeof item.listen === 'string' && item.listen.length > 0) return item.listen
  if (typeof item.server === 'string' && item.server.length > 0) return item.server
  return '-'
}

const endpointPort = (item: Endpoint): string | number => {
  const port = item.listen_port || item.server_port || item.relay_server_port
  return port && Number(port) > 0 ? port : '-'
}

const endpointMtu = (item: Endpoint): string | number => {
  const mtu = item.mtu || item.system_interface_mtu
  return mtu ? mtu : '-'
}

// The recent traffic of every endpoint, read from api/stats the same way the
// inbounds, clients and outbounds pages read their 24-hour window.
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
const usage = ref<Record<string, EndpointUsage>>({})
const usagePending = new Set<string>()

const loadUsage = async (tag: string): Promise<void> => {
  if (!Data().enableTraffic) return
  if (usagePending.has(tag)) return
  usagePending.add(tag)
  const msg = await HttpUtils.get<StatsResponse>('api/stats', { resource: 'endpoint', tag, limit: 24 })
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

const toggleStats = (item: Endpoint): void => {
  const tag = item.tag
  const next = !statsOpen.value[tag]
  statsOpen.value = { ...statsOpen.value, [tag]: next }
  if (next && !usage.value[tag]) loadUsage(tag)
}

const totalTrafficText = computed((): string => {
  if (!Data().enableTraffic) return '-'
  let total = 0
  let loaded = false
  for (const item of endpoints.value) {
    const value = usage.value[item.tag]
    if (value) {
      loaded = true
      total += value.total
    }
  }
  return loaded ? formatTraffic(total) : '-'
})

watch(
  [() => Data().enableTraffic, () => endpoints.value.map(e => e.tag).join('|')],
  () => {
    if (!Data().enableTraffic) return
    for (const item of endpoints.value) {
      if (!usage.value[item.tag]) loadUsage(item.tag)
    }
  },
  { immediate: true },
)

const endpointFooter = (item: Endpoint): string => {
  const usage = usageText(item.tag)
  const peerUnit = i18n.global.t('types.wg.peer')
  if (item.type === 'wireguard' || item.type === 'warp') {
    return `${peerCount(item)} ${peerUnit} · ${usage}`
  }
  if (item.type === 'openvpn-server') {
    return `${peerCount(item)} ${i18n.global.t('types.openvpn.users')} · ${usage}`
  }
  if (item.type === 'tailscale') {
    return `${peerCount(item)} ${peerUnit}` + (item.exit_node ? ' · Exit Node' : '')
  }
  if (item.type === 'tun') {
    return `${item.stack || 'gvisor'} · ${item.auto_route === false ? 'no-auto-route' : 'auto-route'}`
  }
  if (item.type === 'openconnect' || item.type === 'openvpn-client') {
    return `${item.type} · ${item.server ?? '-'}`
  }
  return item.type
}

const toggling = ref<Record<number, boolean>>({})

const toggleEnable = async (item: Endpoint, val: boolean) => {
  if (isEnabled(item) === val) return
  const id = item.id
  toggling.value = { ...toggling.value, [id]: true }
  const copy = JSON.parse(JSON.stringify(item))
  copy.enable = val
  await Data().save("endpoints", "edit", copy)
  toggling.value = { ...toggling.value, [id]: false }
}

const modal = ref({
  visible: false,
  id: 0,
  data: "",
})

const delOverlay = ref<Record<string, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.data = id == 0 ? '' : JSON.stringify(endpoints.value.findLast(o => o.id == id))
  modal.value.visible = true
}

const closeModal = () => {
  modal.value.visible = false
}

const stats = ref({
  visible: false,
  resource: "endpoint",
  tag: "",
})

const delEndpoint = async (tag: string) => {
  const success = await Data().save("endpoints", "del", tag)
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

const qrcode = ref({
  visible: false,
  data: <Endpoint>{},
})

const showQrCode = (id: number) => {
  qrcode.value.data = <Endpoint>endpoints.value.findLast(o => o.id == id)
  qrcode.value.visible = true
}
const closeQrCode = () => {
  qrcode.value.visible = false
}

const importModal = ref(false)

const ovpnQrcode = ref({
  visible: false,
  data: <Endpoint>{},
})

const showOvpnQrCode = (id: number) => {
  ovpnQrcode.value.data = <Endpoint>endpoints.value.findLast(o => o.id == id)
  ovpnQrcode.value.visible = true
}
</script>
