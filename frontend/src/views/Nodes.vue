<template>
  <NodeVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :data="modal.data"
    @close="closeModal"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with search and filters -->
      <section :aria-label="$t('node.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.addNode') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="mtlsOpen = true"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">verified_user</span>
            <span class="font-mono text-label-lg" dir="ltr">mTLS</span>
          </button>
          <div class="relative flex-1 min-w-[150px] lg:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="$t('node.search')"
              :aria-label="$t('node.searchLabel')"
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
          >{{ $t('all') }} ({{ nodes.length }})</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'online' }"
            :aria-pressed="activeFilter === 'online'"
            @click="activeFilter = 'online'"
          >{{ $t('node.online') }} ({{ onlineCount }})</button>
          <button
            type="button"
            class="sui-pill"
            :class="{ 'sui-pill-active': activeFilter === 'offline' }"
            :aria-pressed="activeFilter === 'offline'"
            @click="activeFilter = 'offline'"
          >{{ $t('node.offline') }} ({{ offlineCount }})</button>
        </div>
      </section>

      <!-- Row 2: summary strip -->
      <section :aria-label="$t('node.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.total') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ nodes.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.onlineNodes') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ onlineCount }} {{ $t('node.online') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.totalUsers') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ totalUsers }} {{ $t('node.users') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.avgLatency') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ avgLatency }}</span>
        </div>
      </section>

      <!-- Row 3: dense node bento tiles -->
      <section :aria-label="$t('node.list')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredNodes.length === 0"
          icon="hub"
          :title="$t('node.noMatch')"
          :hint="$t('node.noMatchHint')"
        />

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredNodes"
            :key="item.id"
            :data-node-card="item.name"
            :data-status="isOnline(item) ? 'online' : 'offline'"
            :data-search="searchText(item)"
            :data-active="String(isOnline(item))"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div
                  class="w-8 h-8 shrink-0 rounded-lg flex items-center justify-center"
                  :class="isOnline(item)
                    ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-primary dark:text-dark-primary'
                    : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                >
                  <span class="material-symbols-outlined text-[18px]" aria-hidden="true">dns</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ item.name }}</h2>
                  <span
                    v-if="regionCode(item)"
                    class="shrink-0 px-1.5 py-0.5 rounded-md font-mono text-label-sm"
                    :class="isOnline(item)
                      ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                      : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                    dir="ltr"
                    data-digits="latin"
                  >{{ regionCode(item) }}</span>
                </div>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <span
                  v-if="isOnline(item)"
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success" aria-hidden="true"></span>
                  <span>{{ $t('node.online') }}</span>
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant font-label text-label-sm"
                  :title="statusError(item)"
                >{{ $t('node.offline') }}</span>
                <button
                  type="button"
                  role="switch"
                  :aria-checked="item.enable"
                  :aria-label="$t('node.toggleStatus') + ' ' + item.name"
                  :disabled="toggling[item.id]"
                  class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full p-0.5 transition-colors disabled:opacity-60 disabled:cursor-not-allowed"
                  :class="item.enable ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                  @click="toggleEnable(item, !item.enable)"
                >
                  <span
                    class="pointer-events-none inline-block h-4 w-4 rounded-full transition-transform"
                    :class="item.enable
                      ? 'bg-light-on-primary dark:bg-dark-on-primary ltr:translate-x-4 rtl:-translate-x-4'
                      : 'bg-light-surface dark:bg-dark-surface translate-x-0'"
                  />
                </button>
              </div>
            </header>

            <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('node.cpu') }}</dt>
                <dd
                  class="font-mono text-mono-sm tabular-nums truncate"
                  :class="isOnline(item)
                    ? 'text-light-on-surface dark:text-dark-on-surface'
                    : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                >{{ cpuText(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('node.memory') }}</dt>
                <dd
                  class="font-mono text-mono-sm tabular-nums truncate"
                  :class="isOnline(item)
                    ? 'text-light-on-surface dark:text-dark-on-surface'
                    : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                >{{ memoryText(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('node.latency') }}</dt>
                <dd
                  class="font-mono text-mono-sm tabular-nums truncate"
                  :class="isOnline(item)
                    ? 'text-light-on-success-container dark:text-dark-success'
                    : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                >{{ latencyText(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('node.users') }}</dt>
                <dd
                  class="font-mono text-mono-sm tabular-nums truncate"
                  :class="isOnline(item) && usersOnNode(item.id) !== '-'
                    ? 'text-light-primary dark:text-dark-primary'
                    : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                >{{ usersOnNode(item.id) }}</dd>
              </div>
            </dl>

            <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <div class="flex items-center gap-1.5 min-w-0">
                <button
                  type="button"
                  :aria-label="(revealed[item.id] ? $t('node.hideAddress') : $t('node.showAddress')) + ' ' + item.name"
                  :title="revealed[item.id] ? $t('node.hideAddress') : $t('node.showAddress')"
                  class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-mono text-label-sm tabular-nums cursor-pointer"
                  dir="ltr"
                  @click="revealed[item.id] = !revealed[item.id]"
                >
                  <span class="addr-text" data-digits="latin">{{ revealed[item.id] ? addressText(item) : maskedAddress(item) }}</span>
                  <span class="material-symbols-outlined text-[13px]" aria-hidden="true">visibility</span>
                </button>
                <span
                  class="hidden sm:inline font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate"
                  dir="ltr"
                  data-digits="latin"
                  :title="footerTitle(item)"
                >{{ footerDetail(item) }}</span>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('node.testConnection') + ' ' + item.name"
                  :title="$t('node.testConnection')"
                  :disabled="testing[item.id]"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-warning"
                  @click="testNode(item.id)"
                >
                  <svg v-if="testing[item.id]" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
                  <span v-else class="material-symbols-outlined" aria-hidden="true">bolt</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('node.sync') + ' ' + item.name"
                  :title="$t('node.sync')"
                  :disabled="syncing[item.id]"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft-primary"
                  @click="syncNode(item)"
                >
                  <span class="material-symbols-outlined" :class="{ 'animate-spin': syncing[item.id] }" aria-hidden="true">cloud_sync</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.edit') + ' ' + item.name"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('actions.del') + ' ' + item.name"
                  :title="$t('actions.del')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                  @click="delOverlay[item.name] = true"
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
  <template v-for="item in nodes" :key="'del-' + item.id">
    <div
      v-if="delOverlay[item.name]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay[item.name] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.name }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="delNode(item)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delOverlay[item.name] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>

  <!-- Node mTLS help -->
  <div
    v-if="mtlsOpen"
    role="dialog"
    aria-modal="true"
    :aria-label="$t('node.tlsMtls')"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
    @click.self="mtlsOpen = false"
  >
    <div class="w-full sm:max-w-lg max-h-[85vh] overflow-y-auto rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
      <div class="flex items-center justify-between gap-3">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('node.tlsMtls') }}</h3>
        <button type="button" class="w-8 h-8 rounded-full flex items-center justify-center text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high" :aria-label="$t('actions.close')" @click="mtlsOpen = false">
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">close</span>
        </button>
      </div>
      <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.allowPrivateHint') }}</p>
      <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsCert') }} / {{ $t('node.tlsKey') }}</span>
        <code class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface whitespace-pre overflow-x-auto" dir="ltr">openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout client.key -out client.crt -days 3650 -subj "/CN=s-ui-node"</code>
      </div>
      <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsFingerprint') }}</span>
        <code class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface whitespace-pre overflow-x-auto" dir="ltr">openssl x509 -in client.crt -noout -fingerprint -sha256</code>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import Data from '@/store/modules/data'
import HttpUtils from '@/plugins/httputil'
import EmptyState from '@/components/EmptyState.vue'
import NodeVue from '@/layouts/modals/Node.vue'
import { Node, NodeInbound, NodeStatus } from '@/types/nodes'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { push } from 'notivue'
import { i18n } from '@/locales'

const nodes = computed((): Node[] => {
  return <Node[]> Data().nodes ?? []
})

const statuses = ref<Record<string, NodeStatus>>({})
const speeds = ref<Record<number, { down: number, up: number }>>({})
const testing = ref<Record<number, boolean>>({})
const syncing = ref<Record<number, boolean>>({})
const toggling = ref<Record<number, boolean>>({})
const revealed = ref<Record<number, boolean>>({})
const mtlsOpen = ref(false)
const searchQuery = ref('')
const activeFilter = ref('all')

// The node's traffic counters are totals; the speed is what changed between
// two polls of the status, kept per node.
const lastNet = new Map<number, { sent: number, recv: number, at: number }>()

const pollStatuses = async () => {
  if (nodes.value.length === 0) {
    statuses.value = {}
    speeds.value = {}
    return
  }
  const msg = await HttpUtils.get<Record<string, NodeStatus>>('api/nodeStatus')
  if (!msg.success || !msg.obj) return
  const now = Date.now()
  const nextSpeeds: Record<number, { down: number, up: number }> = {}
  for (const node of nodes.value) {
    const status = msg.obj[String(node.id)]
    if (!status?.ok) {
      lastNet.delete(node.id)
      continue
    }
    const last = lastNet.get(node.id)
    if (last && now > last.at) {
      const seconds = (now - last.at) / 1000
      nextSpeeds[node.id] = {
        down: Math.max(0, (status.netRecv - last.recv) / seconds),
        up: Math.max(0, (status.netSent - last.sent) / seconds),
      }
    }
    lastNet.set(node.id, { sent: status.netSent, recv: status.netRecv, at: now })
  }
  statuses.value = msg.obj
  speeds.value = nextSpeeds
}

let timer: ReturnType<typeof setInterval> | undefined

onMounted(() => {
  pollStatuses()
  Data().loadNodeInbounds()
  timer = setInterval(pollStatuses, 5000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

const statusOk = (id: number): boolean => {
  return statuses.value[String(id)]?.ok === true
}

const isOnline = (item: Node): boolean => statusOk(item.id)

const onlineCount = computed((): number => {
  return nodes.value.filter(isOnline).length
})

const offlineCount = computed((): number => {
  return nodes.value.filter(n => !isOnline(n)).length
})

const avgLatency = computed((): string => {
  const latencies = nodes.value
    .filter(n => statusOk(n.id))
    .map(n => statuses.value[String(n.id)].latency)
  if (latencies.length === 0) return '-'
  const avg = Math.round(latencies.reduce((sum, l) => sum + l, 0) / latencies.length)
  return `${avg} ms`
})

const formatSpeed = (bytes: number): string => {
  if (bytes < 1024) return `${bytes.toFixed(0)} B/s`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB/s`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB/s`
}

const formatUptime = (seconds: number): string => {
  const value = Math.max(0, seconds || 0)
  if (value >= 86400) return `${Math.floor(value / 86400)}d`
  if (value >= 3600) return `${Math.floor(value / 3600)}h`
  return `${Math.floor(value / 60)}m`
}

const nodeInboundsOf = (id: number): NodeInbound[] => {
  return (Data().nodeInbounds ?? []).filter(i => i.node_id == id)
}

const nodeUsers = (id: number): number => {
  const users = new Set<string>()
  for (const inb of nodeInboundsOf(id)) {
    for (const u of inb.users ?? []) users.add(u)
  }
  return users.size
}

const usersOnNode = (id: number): string => {
  return nodeInboundsOf(id).length > 0 ? String(nodeUsers(id)) : '-'
}

const totalUsers = computed((): number => {
  return nodes.value.reduce((sum, item) => sum + nodeUsers(item.id), 0)
})

const cpuText = (item: Node): string => {
  return statusOk(item.id) ? statuses.value[String(item.id)].cpu.toFixed(1) + '%' : '-'
}

const memoryText = (item: Node): string => {
  const status = statuses.value[String(item.id)]
  if (!statusOk(item.id) || !status || status.memTotal <= 0) return '-'
  return Math.round(status.memCurrent / status.memTotal * 100) + '%'
}

const latencyText = (item: Node): string => {
  const status = statuses.value[String(item.id)]
  if (!statusOk(item.id) || !status) return '--'
  return `${status.latency} ms`
}

const statusError = (item: Node): string | undefined => {
  const status = statuses.value[String(item.id)]
  return status && !status.ok ? status.error || undefined : undefined
}

const footerDetail = (item: Node): string => {
  const status = statuses.value[String(item.id)]
  if (!statusOk(item.id) || !status || !status.singboxRunning) {
    const version = status?.singboxVersion || status?.panelVersion || ''
    return version ? `v${version} · Standby` : 'Standby'
  }
  const down = speeds.value[item.id]?.down ?? 0
  return `↓${formatSpeed(down)} · ${formatUptime(status.singboxUptime)}`
}

const footerTitle = (item: Node): string => {
  const status = statuses.value[String(item.id)]
  if (!statusOk(item.id) || !status) {
    return status?.error || i18n.global.t('node.offline')
  }
  const parts: string[] = []
  if (status.singboxVersion) parts.push(`Sing-box ${status.singboxVersion}`)
  if (status.panelVersion) parts.push(`Panel ${status.panelVersion}`)
  if (status.hostName) parts.push(status.hostName)
  return parts.join(' · ') || i18n.global.t('node.online')
}

const regionCode = (item: Node): string => {
  const region = (item.region ?? '').trim()
  if (region) return region.toUpperCase()
  const first = (item.name ?? '').trim().split(/[-_\s]/)[0]
  if (/^[A-Za-z]{2,3}$/.test(first)) return first.toUpperCase()
  return ''
}

const formatHost = (address: string): string => {
  const trimmed = address.trim()
  return trimmed.includes(':') && !trimmed.startsWith('[') ? `[${trimmed}]` : trimmed
}

const addressText = (item: Node): string => {
  return `${formatHost(item.address)}:${item.port}`
}

const maskAddress = (address: string): string => {
  const trimmed = address.trim()
  if (trimmed.includes(':')) {
    return trimmed.split(':').map(part => part ? '•••' : '').join(':')
  }
  return trimmed.split('.').map(part => part ? '•••' : '').join('.')
}

const maskedAddress = (item: Node): string => {
  return `${maskAddress(item.address)}:${item.port}`
}

const searchText = (item: Node): string => {
  return [
    item.name,
    item.remark,
    item.region,
    regionCode(item),
    item.scheme,
    item.address,
    String(item.port),
    item.basePath,
    item.desc,
  ].join(' ').toLowerCase()
}

const filteredNodes = computed((): Node[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return nodes.value.filter(item => {
    if (activeFilter.value === 'online' && !isOnline(item)) return false
    if (activeFilter.value === 'offline' && isOnline(item)) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

const modal = ref({
  visible: false,
  id: 0,
  data: '',
})

const delOverlay = ref<Record<string, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.data = id == 0 ? '' : JSON.stringify(nodes.value.findLast(n => n.id == id))
  modal.value.visible = true
}

const closeModal = () => {
  modal.value.visible = false
  pollStatuses()
}

const testNode = async (id: number) => {
  testing.value = { ...testing.value, [id]: true }
  const msg = await HttpUtils.post<NodeStatus>('api/nodeTest', { id })
  testing.value = { ...testing.value, [id]: false }
  if (!msg.success || !msg.obj) return
  if (msg.obj.ok) {
    push.success({
      title: i18n.global.t('node.testOk'),
      message: `${msg.obj.latency} ms${msg.obj.panelVersion ? ' · ' + msg.obj.panelVersion : ''}`,
    })
    statuses.value = { ...statuses.value, [String(id)]: msg.obj }
  } else {
    push.error({
      title: i18n.global.t('node.testFail'),
      message: msg.obj.error ?? '',
    })
    statuses.value = { ...statuses.value, [String(id)]: msg.obj }
  }
}

const syncNode = async (item: Node) => {
  if (syncing.value[item.id]) return
  syncing.value = { ...syncing.value, [item.id]: true }
  await Promise.all([pollStatuses(), Data().loadNodeInbounds()])
  syncing.value = { ...syncing.value, [item.id]: false }
}

const delNode = async (item: Node) => {
  const success = await Data().save("nodes", "del", item.id)
  if (success) delOverlay.value[item.name] = false
}

const toggleEnable = async (item: Node, val: boolean) => {
  if (item.enable === val) return
  toggling.value = { ...toggling.value, [item.id]: true }
  await Data().save("nodes", "edit", { ...item, enable: val })
  toggling.value = { ...toggling.value, [item.id]: false }
  pollStatuses()
}
</script>
