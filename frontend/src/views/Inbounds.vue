<template>
  <InboundVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :node-id="modal.nodeId"
    :in-tags="inTags"
    :tls-configs="tlsConfigs"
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
    resource="inbound"
    :tag="sessions.tag"
    @close="closeSessions"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: toolbar with search and protocol filters -->
      <section :aria-label="$t('pages.inbounds')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') }}</span>
          </button>
          <div class="relative w-full sm:w-auto sm:flex-1 sm:min-w-[160px] sm:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :aria-label="$t('in.searchLabel')"
              :placeholder="$t('in.search')"
              class="sui-search"
            >
          </div>
        </div>
        <div class="flex items-center gap-1 overflow-x-auto max-w-full w-full lg:w-auto lg:shrink-0">
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': filterType === 'all' }"
            dir="ltr"
            :aria-pressed="filterType === 'all'"
            @click="filterType = 'all'"
          >
            {{ $t('in.all', { count: allInbounds.length }) }}
          </button>
          <button
            v-for="t in inboundTypes"
            :key="t"
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': filterType === t }"
            dir="ltr"
            :aria-pressed="filterType === t"
            @click="filterType = t"
          >
            {{ protocolLabel(t) }}
          </button>
        </div>
      </section>

      <!-- Row 2: summary strip -->
      <section :aria-label="$t('pages.inbounds')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.activePorts') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ enabledCount }} / {{ allInbounds.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.connectedUsers') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ connectedUsers }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.totalTraffic') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr">{{ totalTrafficText }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.tlsEncryption') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ $t('in.tlsActive', { active: tlsCount, total: allInbounds.length }) }}</span>
        </div>
      </section>

      <!-- Nodes that could not be reached -->
      <section v-if="nodeErrors.length > 0" class="rounded-xl bg-light-warning-container dark:bg-dark-warning-container border border-light-outline-variant dark:border-dark-outline-variant px-3 py-2 flex flex-col gap-1">
        <div class="flex items-center gap-1.5 text-light-on-warning-container dark:text-dark-on-warning-container">
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">warning</span>
          <span class="font-label text-label-sm">{{ $t('node.unreachable') }}</span>
        </div>
        <div
          v-for="e in nodeErrors"
          :key="e.nodeId"
          class="font-body text-label-sm text-light-on-warning-container dark:text-dark-on-warning-container"
        >
          {{ e.name || $t('node.target') }} — {{ e.error }}
        </div>
      </section>

      <!-- Row 3: inbound bento tiles -->
      <section :aria-label="$t('pages.inbounds')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredInbounds.length === 0"
          icon="login"
          :title="allInbounds.length === 0 ? $t('in.empty') : $t('in.noMatch')"
          :hint="allInbounds.length === 0 ? $t('in.emptyHint') : ''"
        >
          <button
            v-if="allInbounds.length === 0"
            type="button"
            class="inline-flex items-center justify-center sui-btn bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') }}</span>
          </button>
        </EmptyState>

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredInbounds"
            :key="itemKey(item)"
            data-inbound-card
            :data-node-id="item.node_id"
            :data-protocol="item.type"
            :data-search="searchText(item)"
            draggable="true"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col justify-between gap-2 cursor-grab active:cursor-grabbing"
            :class="{
              'opacity-60': item.enable === false,
              'opacity-40': isDragged(item),
              'ring-2 ring-light-primary dark:ring-dark-primary border-transparent': isDropTarget(item),
            }"
            @dragstart="onDragStart(item, $event)"
            @dragover.prevent="onDragOver(item)"
            @drop.prevent="onDrop(item)"
            @dragend="onDragEnd"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0" aria-hidden="true">drag_indicator</span>
                <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
                  <span class="material-symbols-outlined text-[16px]" aria-hidden="true">login</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">{{ item.tag }}</h2>
                  <span class="px-1.5 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm shrink-0" dir="ltr">{{ item.type }}</span>
                  <span
                    v-if="item.node_id > 0"
                    class="inline-flex items-center px-1.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container-high text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0 truncate max-w-[8rem]"
                    :title="item.node_name"
                  >{{ item.node_name }}</span>
                </div>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <button
                  v-if="item.node_id == 0 && onlines.includes(item.tag)"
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
                  v-else-if="item.node_id == 0"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm shrink-0"
                >{{ $t('node.offline') }}</span>
                <span v-else class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">-</span>
                <button
                  type="button"
                  role="switch"
                  :aria-checked="item.enable !== false"
                  :aria-label="$t('enable') + ' ' + item.tag"
                  :disabled="toggling[itemKey(item)]"
                  class="relative inline-flex h-4 w-8 shrink-0 items-center rounded-full p-0.5 transition-colors cursor-pointer disabled:opacity-60"
                  :class="item.enable !== false ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                  @click="toggleEnable(item, item.enable === false)"
                >
                  <span
                    class="inline-block h-3 w-3 rounded-full bg-light-surface dark:bg-dark-on-surface transform transition-transform"
                    :class="item.enable !== false ? 'ltr:translate-x-4 rtl:-translate-x-4' : 'translate-x-0'"
                  />
                </button>
              </div>
            </header>

            <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5 min-w-0">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.addr') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" :title="item.listen">{{ item.listen || '-' }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.port') }}</dt>
                <dd class="font-mono text-mono-sm text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ item.listen_port ?? '-' }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('objects.tls') }}</dt>
                <dd v-if="(item.tls_id ?? 0) > 0" class="font-label text-label-lg text-light-on-success-container dark:text-dark-success shrink-0">{{ $t('enable') }}</dd>
                <dd v-else class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('disable') }}</dd>
              </div>
              <div class="rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-1.5 flex items-center justify-between gap-1.5">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('pages.clients') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr" :title="item.users?.join('\n')">{{ item.users ? item.users.length : '-' }}</dd>
              </div>
            </dl>

            <!-- Per-card 24h traffic panel -->
            <button
              v-if="statsOpen[itemKey(item)]"
              type="button"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low px-2.5 py-1.5 flex items-center justify-between gap-3 text-start transition-colors cursor-pointer hover:border-light-primary dark:hover:border-dark-primary"
              :title="$t('stats.graphTitle')"
              :aria-label="$t('stats.graphTitle')"
              @click="showStats(item.tag)"
            >
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.traffic24') }}:</span>
              <span class="flex-1 min-w-0 font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums" dir="ltr">{{ usageText(item) }}</span>
              <svg v-if="sparkline(item)" class="w-24 h-5 text-light-primary dark:text-dark-primary shrink-0" dir="ltr" viewBox="0 0 120 24" fill="none" aria-hidden="true">
                <polyline :points="sparkline(item)" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </button>

            <footer class="pt-1.5 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.usage') }}:</span>
                <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr">{{ usageText(item) }}</span>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('actions.moveUp') + ' ' + item.tag"
                  :title="$t('actions.moveUp')"
                  :disabled="groupIndexOf(item) <= 0"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="moveInbound(item, -1)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">arrow_upward</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.moveDown') + ' ' + item.tag"
                  :title="$t('actions.moveDown')"
                  :disabled="groupIndexOf(item) >= groupSize(item) - 1"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="moveInbound(item, 1)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">arrow_downward</span>
                </button>
                <button
                  v-if="Data().enableTraffic && item.node_id == 0"
                  type="button"
                  :aria-label="$t('in.traffic24')"
                  :title="$t('in.traffic24')"
                  :aria-expanded="!!statsOpen[itemKey(item)]"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  :class="{ 'sui-icon-btn-soft-active': !!statsOpen[itemKey(item)] }"
                  @click="toggleStats(item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">show_chart</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.clone')"
                  :title="$t('actions.clone')"
                  :disabled="cloneLoading == itemKey(item)"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="clone(item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">content_copy</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.edit')"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id, item.node_id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.del')"
                  :title="$t('actions.del')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                  @click="delOverlay[itemKey(item)] = true"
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
  <template v-for="item in allInbounds" :key="'del-' + itemKey(item)">
    <div
      v-if="delOverlay[itemKey(item)]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay[itemKey(item)] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.del') }} — {{ item.tag }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn"
            @click="delInbound(item)"
          >
            {{ $t('yes') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center px-4 py-2 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn"
            @click="delOverlay[itemKey(item)] = false"
          >
            {{ $t('no') }}
          </button>
        </div>
      </div>
    </div>
  </template>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import InboundVue from '@/layouts/modals/Inbound.vue'
import Stats from '@/layouts/modals/Stats.vue'
import Sessions from '@/layouts/modals/Sessions.vue'
import EmptyState from '@/components/EmptyState.vue'
import HttpUtils from '@/plugins/httputil'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { cloneInbound, Inbound } from '@/types/inbounds'
import { NodeInbound } from '@/types/nodes'
import { tls } from '@/types/tls'
import RandomUtil from '@/plugins/randomUtil'
import { useSaving } from '@/plugins/saving'

interface StatsResponse {
  stats: Record<string, [number, number]>
  startTime: number
  bucketSpan: number
  numBuckets?: number
}

interface InboundUsage {
  total: number
  points: number[]
}

const route = useRoute()

const inbounds = computed((): Inbound[] => {
  return <Inbound[]> Data().inbounds
})

const nodeErrors = computed(() => {
  return Data().nodeInboundErrors ?? []
})

// This server's own inbounds and those of the nodes, in the one list the
// page shows: a node's inbound carries the node it belongs to.
const allInbounds = computed((): NodeInbound[] => {
  return [
    ...inbounds.value.map(i => ({ ...i, node_id: 0, node_name: '' })),
    ...(Data().nodeInbounds ?? []),
  ]
})

const itemKey = (item: NodeInbound): string => {
  return item.node_id + ':' + item.id
}

// The inbounds of one server as that server stores them, unfiltered: a move
// needs the whole list, even when the page shows only a search result.
const groupInbounds = (nodeId: number): NodeInbound[] => {
  if (nodeId == 0) {
    return inbounds.value.map(i => ({ ...i, node_id: 0, node_name: '' } as NodeInbound))
  }
  return (Data().nodeInbounds ?? []).filter(i => i.node_id == nodeId)
}

const groupIndexOf = (item: NodeInbound): number => {
  return groupInbounds(item.node_id).findIndex(i => i.id == item.id)
}

const groupSize = (item: NodeInbound): number => {
  return groupInbounds(item.node_id).length
}

const tlsConfigs = computed((): tls[] => {
  return Data().tlsConfigs
})

const inTags = computed((): string[] => {
  return [...(inbounds.value?.map(i => i.tag) ?? []), ...(Data().endpoints?.filter(e => e.listen_port > 0).map(e => e.tag) ?? [])]
})

const onlines = computed(() => {
  return Data().onlines.inbound?? []
})

const searchQuery = ref('')
const filterType = ref('all')

const searchText = (item: NodeInbound): string => {
  return [
    item.tag,
    item.type,
    item.node_id > 0 ? item.node_name : '',
    String(item.listen ?? ''),
    String(item.listen_port ?? ''),
  ].join(' ').toLowerCase()
}

// The filter pills name the protocols the way clients do, not the way the
// config spells them; a type not listed here shows as it is.
const protocolLabel = (type: string): string => {
  const labels: Record<string, string> = {
    vless: 'VLESS',
    anytls: 'AnyTLS',
    hysteria2: 'Hysteria2',
    snell: 'Snell',
  }
  return labels[type] ?? type
}

const inboundTypes = computed((): string[] => {
  const types = new Set<string>()
  for (const item of allInbounds.value) types.add(item.type)
  return [...types].sort()
})

const filteredInbounds = computed((): NodeInbound[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return allInbounds.value.filter(item => {
    if (filterType.value !== 'all' && item.type !== filterType.value) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

const enabledCount = computed((): number => {
  return allInbounds.value.filter(i => i.enable !== false).length
})

const tlsCount = computed((): number => {
  return allInbounds.value.filter(i => (i.tls_id ?? 0) > 0).length
})

// Every name the inbounds hold, once: the same client can be in several.
const connectedUsers = computed((): number => {
  const users = new Set<string>()
  for (const item of allInbounds.value) {
    for (const user of item.users ?? []) users.add(user)
  }
  return users.size
})

// The footer figure and the chart are Latin like the prototype, one decimal.
const BYTE_UNITS = [1024 ** 0, 1024, 1024 ** 2, 1024 ** 3, 1024 ** 4, 1024 ** 5]
const UNIT_NAMES = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']

const formatTraffic = (bytes: number): string => {
  if (!bytes || bytes <= 0) return '-'
  let u = 0
  while (u < BYTE_UNITS.length - 1 && bytes >= BYTE_UNITS[u + 1]) u++
  return (bytes / BYTE_UNITS[u]).toFixed(1) + ' ' + UNIT_NAMES[u]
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
  if (values.length === 0) return ''
  const max = Math.max(...values)
  if (max <= 0) return ''
  const width = 120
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
const usage = ref<Record<string, InboundUsage>>({})
const usagePending = new Set<string>()

// Traffic is sampled by the core only for the inbounds of this server, so a
// node's tile keeps the dashes. Each chart is the last 24 hours, as api/stats
// returns it: a sparse map of bucket index to [upload, download].
const loadUsage = async (item: NodeInbound): Promise<void> => {
  if (!Data().enableTraffic || item.node_id != 0) return
  const key = itemKey(item)
  if (usagePending.has(key)) return
  usagePending.add(key)
  const msg = await HttpUtils.get<StatsResponse>('api/stats', { resource: 'inbound', tag: item.tag, limit: 24 })
  usagePending.delete(key)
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
  usage.value = { ...usage.value, [key]: { total, points: sampleBuckets(buckets, 24) } }
}

const usageText = (item: NodeInbound): string => {
  const value = usage.value[itemKey(item)]
  return value ? formatTraffic(value.total) : '-'
}

const sparkline = (item: NodeInbound): string => {
  return sparkPoints(usage.value[itemKey(item)]?.points ?? [])
}

const toggleStats = (item: NodeInbound): void => {
  const key = itemKey(item)
  const next = !statsOpen.value[key]
  statsOpen.value = { ...statsOpen.value, [key]: next }
  if (next && !usage.value[key]) loadUsage(item)
}

const totalTrafficText = computed((): string => {
  if (!Data().enableTraffic) return '-'
  let total = 0
  let loaded = false
  for (const item of inbounds.value) {
    const value = usage.value['0:' + item.id]
    if (value) {
      loaded = true
      total += value.total
    }
  }
  return loaded ? formatTraffic(total) : '-'
})

watch(
  [() => Data().enableTraffic, () => inbounds.value.map(i => i.id + ':' + i.tag).join('|')],
  () => {
    if (!Data().enableTraffic) return
    for (const item of allInbounds.value) {
      if (item.node_id == 0 && !usage.value[itemKey(item)]) loadUsage(item)
    }
  },
  { immediate: true },
)

const modal = ref({
  visible: false,
  id: 0,
  nodeId: 0,
})

const delOverlay = ref<Record<string, boolean>>({})

const showModal = (id: number, nodeId: number = 0) => {
  modal.value.id = id
  modal.value.nodeId = nodeId
  modal.value.visible = true
}
const closeModal = () => {
  modal.value.visible = false
}

const delInbound = async (item: NodeInbound) => {
  const key = itemKey(item)
  const success = await Data().save("inbounds", "del", item.tag, undefined, item.node_id || undefined)
  if (success) delOverlay.value[key] = false
}

const toggling = ref<Record<string, boolean>>({})

const toggleEnable = async (item: NodeInbound, val: boolean) => {
  if ((item.enable !== false) === val) return
  const key = itemKey(item)
  toggling.value = { ...toggling.value, [key]: true }
  const full = (await Data().loadInbounds([item.id], item.node_id || undefined))[0]
  if (full?.id) {
    full.enable = val
    await Data().save("inbounds", "edit", full, undefined, item.node_id || undefined)
  }
  toggling.value = { ...toggling.value, [key]: false }
}

const cloneLoading = ref("")

const clone = async (item: NodeInbound) => {
  cloneLoading.value = itemKey(item)
  const inboundArray = await Data().loadInbounds([item.id], item.node_id || undefined)
  const inbound = inboundArray[0]
  let newTag = inbound.type + "-" + RandomUtil.randomSeq(3)
  const newInbound = cloneInbound(inbound, newTag, RandomUtil.randomIntRange(10000, 60000))
  await Data().save("inbounds", "new", newInbound, undefined, item.node_id || undefined)
  cloneLoading.value = ""
}

// A new order is saved at once, with the one it was made from: the server
// refuses it when that is not the order it holds any more. The next move waits
// for the answer, since it has to start from the new order. Each server's
// inbounds are ordered among themselves: the order links and subscriptions
// serve follows it.
const { once } = useSaving()

const placeInbound = async (item: NodeInbound, to: number) => {
  const from = groupInbounds(item.node_id).map(i => i.id)
  const place = from.indexOf(item.id)
  if (place == -1 || place == to || to < 0 || to >= from.length) return
  const ids = from.filter(i => i != item.id)
  ids.splice(to, 0, item.id)
  await once(() => Data().save('inbounds', 'sort', { ids: ids, from: from }, undefined, item.node_id || undefined))
}

// Dragging is mouse-only: HTML5 drag and drop never starts from a touch in
// most mobile browsers, so the buttons are the way to reorder there.
const moveInbound = async (item: NodeInbound, delta: number) => {
  const index = groupIndexOf(item)
  if (index == -1) return
  await placeInbound(item, index + delta)
}

const draggedInbound = ref<NodeInbound | null>(null)
const dragOverKey = ref('')

const isDragged = (item: NodeInbound): boolean => {
  const source = draggedInbound.value
  return !!source && source.node_id == item.node_id && source.id == item.id
}

const isDropTarget = (item: NodeInbound): boolean => {
  const source = draggedInbound.value
  return !!source && source.node_id == item.node_id && source.id != item.id && dragOverKey.value == itemKey(item)
}

const onDragStart = (item: NodeInbound, event?: Event) => {
  draggedInbound.value = item
  dragOverKey.value = ''
  const dataTransfer = (event as DragEvent | undefined)?.dataTransfer
  if (dataTransfer) {
    dataTransfer.effectAllowed = 'move'
    dataTransfer.setData('text/plain', itemKey(item))
  }
}

const onDragOver = (item: NodeInbound) => {
  const source = draggedInbound.value
  if (source && source.node_id == item.node_id && source.id != item.id) {
    dragOverKey.value = itemKey(item)
  }
}

const onDrop = async (item: NodeInbound) => {
  const source = draggedInbound.value
  draggedInbound.value = null
  dragOverKey.value = ''
  if (!source || source.node_id != item.node_id || source.id == item.id) return
  const to = groupInbounds(item.node_id).findIndex(i => i.id == item.id)
  if (to != -1) await placeInbound(source, to)
}

const onDragEnd = () => {
  draggedInbound.value = null
  dragOverKey.value = ''
}

const stats = ref({
  visible: false,
  resource: "inbound",
  tag: "",
})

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

onMounted(() => {
  Data().loadNodeInbounds()
  const node = Number(route.query.node)
  if (node > 0) showModal(0, node)
})

// The Nodes page sends the operator here to create an inbound on a node; a
// second click on another node while this page is already open has to open
// the form for that one.
watch(() => route.query.node, (value) => {
  const node = Number(value)
  if (node > 0) showModal(0, node)
})
</script>
