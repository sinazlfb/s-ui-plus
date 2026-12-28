<template>
  <ServiceVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :data="modal.data"
    :in-tags="inTags"
    :ts-tags="tsTags"
    :ss-tags="ssTags"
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

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with search and filters -->
      <section :aria-label="$t('service.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') + ' ' + $t('objects.service') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="reloadServices"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">sync</span>
            <span class="font-label text-label-lg">{{ $t('service.reload') }}</span>
          </button>
          <div class="relative flex-1 min-w-[150px] lg:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="$t('service.search')"
              :aria-label="$t('service.searchLabel')"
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
          >{{ $t('all') }} ({{ services.length }})</button>
          <button
            v-for="t in serviceTypes"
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
      <section :aria-label="$t('service.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('service.totalServices') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr">{{ services.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('service.activeServices') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ activeCount }} {{ $t('main.info.active') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('service.activeModels') }}</span>
          <span class="font-mono text-label-lg text-light-on-surface dark:text-dark-on-surface shrink-0" dir="ltr">{{ activeModelsText }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('service.connectedClients') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ totalClients }} {{ $t('service.clients') }}</span>
        </div>
      </section>

      <!-- Row 3: dense service bento tiles -->
      <section :aria-label="$t('service.list')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredServices.length === 0"
          icon="dns"
          :title="$t('service.noMatch')"
          :hint="$t('service.noMatchHint')"
        />

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredServices"
            :key="item.tag"
            data-service-card
            :data-type="item.type"
            :data-search="searchText(item)"
            :data-active="String(isEnabled(item))"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div
                  class="w-8 h-8 shrink-0 rounded-lg flex items-center justify-center"
                  :class="[
                    isEnabled(item) && item.type === 'derp'
                      ? 'bg-light-primary-container dark:bg-dark-primary-container'
                      : 'bg-light-surface-container dark:bg-dark-surface-container',
                    isEnabled(item)
                      ? 'text-light-primary dark:text-dark-primary'
                      : 'text-light-on-surface-variant dark:text-dark-on-surface-variant',
                  ]"
                >
                  <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{{ typeIcon(item) }}</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ item.tag }}</h2>
                  <span
                    class="shrink-0 px-1.5 py-0.5 rounded-md font-mono text-label-sm"
                    :class="isEnabled(item) && item.type === 'derp'
                      ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                      : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                    dir="ltr"
                    data-digits="latin"
                  >{{ typeLabel(item.type) }}</span>
                </div>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-label text-label-sm"
                  :class="isEnabled(item)
                    ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                    : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                >
                  <span v-if="isEnabled(item)" class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success" aria-hidden="true"></span>
                  <span>{{ isEnabled(item) ? $t('main.info.active') : $t('disable') }}</span>
                </span>
                <button
                  type="button"
                  role="switch"
                  :aria-checked="isEnabled(item)"
                  :aria-label="$t('service.toggleStatus') + ' ' + item.tag"
                  :disabled="toggling[item.id]"
                  class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full p-0.5 transition-colors disabled:opacity-60 disabled:cursor-not-allowed"
                  :class="isEnabled(item) ? 'bg-light-primary dark:bg-dark-primary' : 'bg-light-outline dark:bg-dark-outline'"
                  @click="toggleEnable(item, !isEnabled(item))"
                >
                  <span
                    class="pointer-events-none inline-block h-4 w-4 rounded-full transition-transform"
                    :class="isEnabled(item)
                      ? 'bg-light-on-primary dark:bg-dark-on-primary ltr:translate-x-4 rtl:-translate-x-4'
                      : 'bg-light-surface dark:bg-dark-surface translate-x-0'"
                  />
                </button>
              </div>
            </header>

            <dl class="grid grid-cols-1 sm:grid-cols-3 gap-1.5">
              <div class="flex items-center justify-between gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.addr') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin" :title="listenAddress(item)">{{ listenAddress(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('in.port') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr" data-digits="latin">{{ listenPort(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">TLS</dt>
                <dd
                  class="truncate"
                  :class="tlsName(item)
                    ? 'font-mono text-mono-sm text-light-primary dark:text-dark-primary'
                    : 'font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                  :title="tlsTitle(item)"
                >{{ tlsTitle(item) }}</dd>
              </div>
            </dl>

            <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin" :title="footerDetail(item)">{{ footerDetail(item) }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('service.status') + ' ' + item.tag"
                  :title="$t('service.status')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showStats(item.tag)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">monitoring</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('service.editService') + ' ' + item.tag"
                  :title="$t('actions.edit')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="showModal(item.id)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">edit</span>
                </button>
                <button
                  type="button"
                  :aria-label="$t('service.deleteService') + ' ' + item.tag"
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
  <template v-for="item in services" :key="'del-' + item.tag">
    <div
      v-if="delOverlay[item.tag]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay[item.tag] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.tag }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="delSrv(item.tag)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delOverlay[item.tag] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>
</template>

<script lang="ts" setup>
import EmptyState from '@/components/EmptyState.vue'
import Data from '@/store/modules/data'
import { DERP, HysteriaRealm, SSMAPI, Srv } from '@/types/services'
import { tls } from '@/types/tls'
import { computed, ref, watch } from 'vue'
import ServiceVue from '@/layouts/modals/Service.vue'
import Stats from '@/layouts/modals/Stats.vue'
import { i18n } from '@/locales'

const services = computed((): Srv[] => {
  return <Srv[]> Data().services
})

const tsTags = computed((): string[] => {
  return Data().endpoints?.filter(o => o.type == "tailscale")?.map(o => o.tag)
})

// Only the inbound types that declare users are in the union, but any inbound
// can carry one, so the field is read through a shape that only says that.
const ssTags = computed((): string[] => {
  return Data().inbounds?.filter(o => o.type == "shadowsocks" && !(o as { users?: unknown }).users)?.map(o => o.tag)
})

const inTags = computed((): string[] => {
  return [...(Data().inbounds?.map(o => o.tag).filter(t => t != null) ?? []), ...(Data().endpoints?.filter(e => e.listen_port > 0).map(e => e.tag) ?? [])]
})

const tlsConfigs = computed((): tls[] => {
  return Data().tlsConfigs
})

const isEnabled = (item: Srv): boolean => item.enable !== false
const activeCount = computed((): number => services.value.filter(isEnabled).length)

const SRV_TYPE_LABELS: Record<string, string> = {
  derp: 'DERP',
  'ssm-api': 'SSM API',
  resolved: 'Resolved',
  api: 'API',
  'oom-killer': 'OOM Killer',
  'hysteria-realm': 'Hysteria Realm',
}

const typeLabel = (type: string): string => SRV_TYPE_LABELS[type] ?? type

const typeIcon = (item: Srv): string => {
  switch (item.type) {
    case 'derp':
      return 'hub'
    case 'ssm-api':
      return 'api'
    case 'resolved':
      return 'dns'
    case 'api':
      return 'api'
    case 'oom-killer':
      return 'memory'
    case 'hysteria-realm':
      return 'public'
    default:
      return 'dns'
  }
}

const serviceTypes = computed((): string[] => {
  return Array.from(new Set(services.value.map(s => s.type)))
})

const typeCount = (type: string): number => {
  return services.value.filter(s => s.type === type).length
}

const activeModelsText = computed((): string => {
  const activeTypes = Array.from(new Set(services.value.filter(isEnabled).map(s => s.type)))
  return activeTypes.length > 0 ? activeTypes.map(typeLabel).join(' · ') : '-'
})

const asDERP = (item: Srv): DERP => item as DERP
const asSSMAPI = (item: Srv): SSMAPI => item as SSMAPI
const asRealm = (item: Srv): HysteriaRealm => item as HysteriaRealm

const connectedCount = (item: Srv): number => {
  if (item.type === 'derp') {
    const mesh = asDERP(item).mesh_with
    return Array.isArray(mesh) ? mesh.length : 0
  }
  if (item.type === 'ssm-api') {
    const servers = asSSMAPI(item).servers ?? {}
    return Object.values(servers).reduce<number>((sum, value) => sum + (Array.isArray(value) ? value.length : 1), 0)
  }
  if (item.type === 'hysteria-realm') {
    const users = asRealm(item).users
    return Array.isArray(users) ? users.length : 0
  }
  return 0
}

const totalClients = computed((): number => {
  return services.value.filter(isEnabled).reduce((sum, item) => sum + connectedCount(item), 0)
})

const listenAddress = (item: Srv): string => {
  return typeof item.listen === 'string' && item.listen.length > 0 ? item.listen : '-'
}

const listenPort = (item: Srv): string | number => {
  const port = item.listen_port
  return typeof port === 'number' && port > 0 ? port : '-'
}

const HAS_TLS = ['derp', 'ssm-api', 'api', 'hysteria-realm']

const tlsName = (item: Srv): string => {
  if (!item.tls_id || item.tls_id <= 0) return ''
  return tlsConfigs.value.find(t => t.id === item.tls_id)?.name ?? ''
}

const tlsTitle = (item: Srv): string => {
  const name = tlsName(item)
  if (name) return name
  if (!HAS_TLS.includes(item.type)) return '-'
  return i18n.global.t('service.none')
}

const footerDetail = (item: Srv): string => {
  if (item.type === 'derp') {
    const derp = asDERP(item)
    const peers = connectedCount(item)
    if (!isEnabled(item)) return `Standby · ${peers} Peers`
    if (derp.stun?.enabled) {
      const port = derp.stun.listen_port || 3478
      return `STUN :${port} · ${peers} Peers`
    }
    if (Array.isArray(derp.mesh_with) && derp.mesh_with.length > 0) return `Mesh · ${peers} Peers`
    return `Ready · ${peers} Peers`
  }
  if (item.type === 'ssm-api') {
    const servers = asSSMAPI(item).servers ?? {}
    const paths = Object.keys(servers)
    return `${paths.length > 0 ? paths.join(', ') : '/'} · ${connectedCount(item)} Clients`
  }
  return typeLabel(item.type)
}

const searchQuery = ref('')
const activeFilter = ref('all')

const searchText = (item: Srv): string => {
  return [
    item.tag,
    item.type,
    typeLabel(item.type),
    listenAddress(item),
    String(listenPort(item)),
    tlsName(item),
    footerDetail(item),
  ].join(' ').toLowerCase()
}

const filteredServices = computed((): Srv[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return services.value.filter(item => {
    if (activeFilter.value !== 'all' && item.type !== activeFilter.value) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

watch([serviceTypes, () => services.value.length], () => {
  if (activeFilter.value !== 'all' && !serviceTypes.value.includes(activeFilter.value)) {
    activeFilter.value = 'all'
  }
})

const reloadServices = async (): Promise<void> => {
  await Data().loadData()
}

const toggling = ref<Record<number, boolean>>({})

const toggleEnable = async (item: Srv, val: boolean): Promise<void> => {
  if (isEnabled(item) === val) return
  const id = item.id
  toggling.value = { ...toggling.value, [id]: true }
  const copy = JSON.parse(JSON.stringify(item))
  copy.enable = val
  await Data().save("services", "edit", copy)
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
  modal.value.data = id == 0 ? '' : JSON.stringify(services.value.findLast(o => o.id == id))
  modal.value.visible = true
}

const closeModal = () => {
  modal.value.visible = false
}

const delSrv = async (tag: string) => {
  const success = await Data().save("services", "del", tag)
  if (success) delOverlay.value[tag] = false
}

const stats = ref({
  visible: false,
  resource: "service",
  tag: "",
})

const showStats = (tag: string) => {
  stats.value.tag = tag
  stats.value.visible = true
}

const closeStats = () => {
  stats.value.visible = false
}
</script>
