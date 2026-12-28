<template>
  <TlsVue
    :id="modal.id"
    v-model="modal.visible"
    :visible="modal.visible"
    :data="modal.data"
    :providers="providerTags"
    @close="closeModal"
    @save="saveModal"
  />
  <CertProviderVue
    v-model="providerModal.visible"
    :visible="providerModal.visible"
    :index="providerModal.index"
    :data="providerModal.data"
    :tags="providerTags"
    @close="closeProviderModal"
    @save="saveProviderModal"
  />

  <div class="-mx-gutter-md lg:-mx-gutter-xl -mt-gutter-md lg:-mt-gutter-xl -mb-28 lg:-mb-gutter-xl px-3 lg:px-4 pt-3 lg:pt-4 pb-20 lg:pb-4 flex flex-col">
    <div class="flex flex-col gap-2">
      <!-- Row 1: compact toolbar with search and filters -->
      <section :aria-label="$t('tls.filterBar')" class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 flex-1 min-w-0 w-full lg:w-auto">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 sui-btn"
            @click="showModal(0)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add_circle</span>
            <span class="font-label text-label-lg">{{ $t('actions.add') + ' ' + $t('objects.tls') }}</span>
          </button>
          <button
            type="button"
            :disabled="providerLoading"
            class="inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary transition-opacity cursor-pointer shrink-0 disabled:opacity-55 disabled:cursor-not-allowed sui-btn"
            @click="showProviderModal(-1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">workspace_premium</span>
            <span class="font-label text-label-lg">{{ $t('tls.acmeCert') }}</span>
          </button>
          <div class="relative flex-1 min-w-[150px] lg:max-w-xs">
            <span class="pointer-events-none absolute start-2.5 top-1/2 -translate-y-1/2 inline-flex items-center" aria-hidden="true">
            <span class="material-symbols-outlined text-[16px] text-light-on-surface-variant dark:text-dark-on-surface-variant">search</span>
          </span>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="$t('tls.search')"
              :aria-label="$t('tls.searchLabel')"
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
          >{{ $t('all') }} ({{ tlsConfigs.length }})</button>
          <button
            v-for="t in profileTypes"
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
      <section :aria-label="$t('tls.summary')" class="grid grid-cols-2 lg:grid-cols-4 gap-2">
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.totalProfiles') }}</span>
          <span class="font-mono text-label-lg text-light-primary dark:text-dark-primary tabular-nums shrink-0" dir="ltr" data-digits="latin">{{ tlsConfigs.length }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.connectedInbounds') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ connectedInboundsCount }} {{ $t('tls.inboundUnit') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.acmeCerts') }}</span>
          <span class="font-label text-label-lg text-light-on-success-container dark:text-dark-success tabular-nums shrink-0">{{ acmeCount }} {{ $t('main.info.active') }}</span>
        </div>
        <div class="sui-stat">
          <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.echSupport') }}</span>
          <span class="font-label text-label-lg text-light-on-surface dark:text-dark-on-surface tabular-nums shrink-0">{{ echCount }} {{ $t('tls.profileUnit') }}</span>
        </div>
      </section>

      <!-- Row 3: dense TLS / Reality bento tiles -->
      <section :aria-label="$t('tls.list')" class="flex flex-col gap-2">
        <EmptyState
          v-if="filteredProfiles.length === 0"
          icon="enhanced_encryption"
          :title="$t('tls.noMatch')"
          :hint="$t('tls.noMatchHint')"
        />

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-2 items-stretch">
          <article
            v-for="item in filteredProfiles"
            :key="item.id"
            :data-tls-card="item.name"
            :data-type="profileType(item)"
            :data-search="searchText(item)"
            class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col justify-between gap-2"
          >
            <header class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <div
                  class="w-8 h-8 shrink-0 rounded-lg flex items-center justify-center"
                  :class="isReality(item)
                    ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-success'
                    : 'bg-light-primary-container dark:bg-dark-primary-container text-light-primary dark:text-dark-primary'"
                >
                  <span class="material-symbols-outlined text-[18px]" aria-hidden="true">{{ isReality(item) ? 'verified_user' : 'lock' }}</span>
                </div>
                <div class="flex items-center gap-1.5 min-w-0">
                  <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ item.name }}</h2>
                  <span
                    class="shrink-0 px-1.5 py-0.5 rounded-md font-mono text-label-sm"
                    :class="isReality(item)
                      ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                      : 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'"
                    dir="ltr"
                  >{{ isReality(item) ? 'Reality' : 'TLS' }}</span>
                </div>
              </div>

              <span
                class="shrink-0 inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-label text-label-sm tabular-nums"
                :class="inboundCount(item) > 0
                  ? 'bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
                  : 'bg-light-surface-container dark:bg-dark-surface-container text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                :title="tlsInbounds(item.id).join('\n') || undefined"
              >
                <span v-if="inboundCount(item) > 0" class="w-1.5 h-1.5 rounded-full bg-light-success dark:bg-dark-success" aria-hidden="true"></span>
                <span>{{ inboundCount(item) }} {{ $t('tls.inboundUnit') }}</span>
              </span>
            </header>

            <dl class="grid grid-cols-2 sm:grid-cols-4 gap-1.5">
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('tls.inboundCount') }}</dt>
                <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums truncate" dir="ltr" data-digits="latin">{{ inboundCount(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">{{ $t('tls.certificate') }}</dt>
                <dd
                  class="font-mono text-mono-sm truncate"
                  :class="certificateProvider(item) !== '-'
                    ? 'text-light-primary dark:text-dark-primary'
                    : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  dir="ltr"
                  data-digits="latin"
                >{{ certificateProvider(item) }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">ECH</dt>
                <dd
                  class="truncate"
                  :class="isEch(item)
                    ? 'font-label text-label-sm text-light-on-success-container dark:text-dark-success'
                    : 'font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                >{{ isEch(item) ? $t('main.info.active') : $t('no') }}</dd>
              </div>
              <div class="flex items-center justify-between gap-1.5 px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                <dt class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant shrink-0">Reality</dt>
                <dd
                  class="truncate"
                  :class="isReality(item)
                    ? 'font-label text-label-sm text-light-on-success-container dark:text-dark-success'
                    : 'font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                >{{ isReality(item) ? $t('main.info.active') : $t('no') }}</dd>
              </div>
            </dl>

            <footer class="flex items-center justify-between gap-2 pt-1.5 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
              <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin" :title="footerDetail(item)">{{ footerDetail(item) }}</span>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :aria-label="$t('tls.copy') + ' ' + item.name"
                  :title="$t('tls.copy')"
                  class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
                  @click="clone(item)"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">content_copy</span>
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
                  @click="delOverlay[item.id] = true"
                >
                  <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                </button>
              </div>
            </footer>
          </article>
        </div>
      </section>

      <!-- Row 4: ultra-compact certificate provider strips -->
      <section v-if="providers.length > 0" :aria-label="$t('tls.provider.title')" class="flex flex-col gap-2">
        <article
          v-for="(item, index) in providers"
          :key="item.tag"
          :data-provider-strip="item.tag"
          class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-wrap items-center justify-between gap-2"
        >
          <div class="flex items-center gap-2 min-w-0">
            <div class="w-8 h-8 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">workspace_premium</span>
            </div>
            <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 min-w-0">
              <span class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr" data-digits="latin">{{ item.tag }}</span>
              <span class="px-1.5 py-0.5 rounded-md bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container font-label text-label-sm">{{ $t('tls.autoRenew') }}</span>
              <span class="font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate" dir="ltr" data-digits="latin" :title="providerMeta(item)">{{ providerMeta(item) }}</span>
            </div>
          </div>

          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              :aria-label="$t('tls.renewCertificate') + ' ' + item.tag"
              :title="$t('tls.renew')"
              :disabled="renewing[item.tag]"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft-primary"
              @click="renewProvider(item)"
            >
              <span class="material-symbols-outlined" :class="{ 'animate-spin': renewing[item.tag] }" aria-hidden="true">sync</span>
            </button>
            <button
              type="button"
              :aria-label="$t('actions.edit') + ' ' + $t('tls.provider.title')"
              :title="$t('actions.edit')"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
              @click="showProviderModal(index)"
            >
              <span class="material-symbols-outlined" aria-hidden="true">edit</span>
            </button>
            <button
              type="button"
              :aria-label="$t('tls.copy') + ' ' + item.tag"
              :title="$t('tls.copy')"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft"
              @click="cloneProvider(index)"
            >
              <span class="material-symbols-outlined" aria-hidden="true">content_copy</span>
            </button>
            <button
              v-if="providerUsers(item.tag).length == 0"
              type="button"
              :aria-label="$t('actions.del') + ' ' + item.tag"
              :title="$t('actions.del')"
              class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
              @click="delProviderOverlay[item.tag] = true"
            >
              <span class="material-symbols-outlined" aria-hidden="true">delete</span>
            </button>
          </div>
        </article>
      </section>
    </div>
  </div>

  <!-- Delete TLS profile confirmation -->
  <template v-for="item in tlsConfigs" :key="'del-' + item.id">
    <div
      v-if="delOverlay[item.id]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delOverlay[item.id] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.name }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="delTls(item.id)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delOverlay[item.id] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>

  <!-- Delete certificate provider confirmation -->
  <template v-for="item in providers" :key="'delp-' + item.tag">
    <div
      v-if="delProviderOverlay[item.tag]"
      role="dialog"
      aria-modal="true"
      :aria-label="$t('actions.del')"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-gutter-md bg-light-on-background/40 dark:bg-dark-background/70 backdrop-blur-xs"
      @click.self="delProviderOverlay[item.tag] = false"
    >
      <div class="w-full sm:max-w-sm rounded-t-2xl sm:rounded-2xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-gutter-lg flex flex-col gap-gutter-md shadow-xl">
        <h3 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface" data-digits="latin">{{ $t('actions.del') }} — {{ item.tag }}</h3>
        <p class="font-body text-body-md text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('confirm') }}</p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-error-container dark:border-dark-error-container text-light-error dark:text-dark-error font-label text-label-lg sui-btn" @click="delProvider(item)">{{ $t('yes') }}</button>
          <button type="button" class="inline-flex items-center justify-center px-4 py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface dark:text-dark-on-surface font-label text-label-lg sui-btn" @click="delProviderOverlay[item.tag] = false">{{ $t('no') }}</button>
        </div>
      </div>
    </div>
  </template>
</template>
<script lang="ts" setup>
import EmptyState from '@/components/EmptyState.vue'
import TlsVue from '@/layouts/modals/Tls.vue'
import CertProviderVue from '@/layouts/modals/CertProvider.vue'
import Data from '@/store/modules/data'
import { computed, ref, watch } from 'vue'
import { Inbound } from '@/types/inbounds'
import { tls, certProvider, acme, originCaProvider, tailscaleProvider } from '@/types/tls'
import { Config } from '@/types/config'

// Certificate providers are not part of the generated Config type yet, so the
// config is read through a view of it that adds them.
type ConfigWithProviders = Config & { certificate_providers?: certProvider[] }

const tlsConfigs = computed((): tls[] => {
  return Data().tlsConfigs
})

const inbounds = computed((): Inbound[] => {
  return Data().inbounds
})

const tlsInbounds = (id: number): string[] => {
  return inbounds.value.filter(i => i.tls_id == id).map(i => i.tag)
}

const inboundCount = (item: tls): number => tlsInbounds(item.id).length

const isReality = (item: tls): boolean => item.server?.reality != undefined
const isEch = (item: tls): boolean => item.server?.ech != undefined
const profileType = (item: tls): string => isReality(item) ? 'reality' : 'tls'

const profileTypes = computed((): string[] => {
  return Array.from(new Set(tlsConfigs.value.map(profileType)))
})

const typeCount = (type: string): number => {
  return tlsConfigs.value.filter(t => profileType(t) === type).length
}

const typeLabel = (type: string): string => type === 'reality' ? 'Reality' : 'TLS'

const connectedInboundsCount = computed((): number => {
  return tlsConfigs.value.reduce((sum, item) => sum + inboundCount(item), 0)
})

const echCount = computed((): number => {
  return tlsConfigs.value.filter(isEch).length
})

const certificateProvider = (item: tls): string => {
  const tag = item.server?.certificate_provider
  return typeof tag === 'string' && tag.length > 0 ? tag : '-'
}

const footerDetail = (item: tls): string => {
  const server = item.server ?? {}
  if (isReality(item)) {
    const reality = server.reality
    const host = reality?.handshake?.server || server.server_name || ''
    const port = reality?.handshake?.server_port ?? 443
    return `${host || '-'} · :${port}`
  }
  const host = server.server_name || ''
  if (server.alpn && server.alpn.length > 0) return `${host || '-'} · ${server.alpn[0]}`
  const version = server.max_version || server.min_version
  if (version) return `${host || '-'} · TLS ${version}`
  return host || '-'
}

const modal = ref({
  visible: false,
  id: 0,
  data: "",
})

const delOverlay = ref<Record<number, boolean>>({})

const showModal = (id: number) => {
  modal.value.id = id
  modal.value.data = id == 0 ? '{}' : JSON.stringify(tlsConfigs.value.findLast(t => t.id == id))
  modal.value.visible = true
}

const clone = (obj: tls) => {
  const data = <tls>JSON.parse(JSON.stringify(obj))
  data.id = 0
  while (tlsConfigs.value.findIndex(t => t.name == data.name) != -1) {
    data.name += "-copy"
  }
  saveModal(data)
}

const closeModal = () => {
  modal.value.visible = false
}

const saveModal = async (data: tls) => {
  const success = await Data().save("tls", data.id > 0 ? "edit" : "new", data)
  if (success) modal.value.visible = false
}

const delTls = async (id: number) => {
  const success = await Data().save("tls", "del", id)
  if (success) delOverlay.value[id] = false
}

// Certificate providers live in the base config, so each change is written
// back through the config object as a whole, the same way the rules page does.
const appConfig = computed((): ConfigWithProviders => Data().config)

const providers = computed((): certProvider[] => {
  const config = appConfig.value
  if (!Array.isArray(config.certificate_providers)) config.certificate_providers = []
  return config.certificate_providers
})

const providerTags = computed((): string[] => providers.value.map(p => p.tag))

const providerUsers = (tag: string): string[] =>
  tlsConfigs.value.filter(t => t.server?.certificate_provider == tag).map(t => t.name)

const acmeCount = computed((): number => {
  return providers.value.filter(p => p.type === 'acme').length
})

const providerDomains = (tag?: string): string[] => {
  if (!tag) return []
  const provider = providers.value.find(p => p.tag === tag)
  if (!provider || provider.type === 'tailscale') return []
  const domains = (provider as acme | originCaProvider).domain
  return Array.isArray(domains) ? domains : []
}

const searchText = (item: tls): string => {
  const parts = [
    item.name,
    profileType(item),
    typeLabel(profileType(item)),
    item.server?.server_name ?? '',
    item.server?.reality?.handshake?.server ?? '',
    certificateProvider(item),
    ...providerDomains(item.server?.certificate_provider),
  ]
  if (isEch(item)) parts.push('ECH')
  return parts.join(' ').toLowerCase()
}

const searchQuery = ref('')
const activeFilter = ref('all')

const filteredProfiles = computed((): tls[] => {
  const query = searchQuery.value.trim().toLowerCase()
  return tlsConfigs.value.filter(item => {
    if (activeFilter.value !== 'all' && profileType(item) !== activeFilter.value) return false
    if (!query) return true
    return searchText(item).includes(query)
  })
})

watch([profileTypes, () => tlsConfigs.value.length], () => {
  if (activeFilter.value !== 'all' && !profileTypes.value.includes(activeFilter.value)) {
    activeFilter.value = 'all'
  }
})

const acmeCaLabel = (provider: acme): string => {
  if (!provider.provider || provider.provider === 'letsencrypt') return "Let's Encrypt"
  if (provider.provider === 'zerossl') return 'ZeroSSL'
  return provider.provider
}

const acmeChallengeLabel = (provider: acme): string => {
  const dns01 = provider.dns01_challenge?.provider
  if (dns01) {
    const names: Record<string, string> = {
      cloudflare: 'Cloudflare',
      alidns: 'AliDNS',
      acmedns: 'ACME DNS',
    }
    return (names[dns01] ?? dns01) + ' DNS-01'
  }
  if (!provider.disable_http_challenge) return 'HTTP-01'
  if (!provider.disable_tls_alpn_challenge) return 'TLS-ALPN-01'
  return 'ACME'
}

const domainsLabel = (domains: string[] | undefined): string => {
  const count = domains?.length ?? 0
  if (count === 0) return '-'
  return count === 1 ? domains![0] : `${count} domains`
}

const providerMeta = (item: certProvider): string => {
  if (item.type === 'acme') {
    return `${acmeCaLabel(item)} · ${acmeChallengeLabel(item)} · ${domainsLabel(item.domain)}`
  }
  if (item.type === 'cloudflare-origin-ca') {
    const validity = item.requested_validity ? `${item.requested_validity}d` : '-'
    return `Cloudflare Origin CA · ${validity} · ${domainsLabel(item.domain)}`
  }
  const tailscale = item as tailscaleProvider
  return tailscale.endpoint ? `Tailscale · ${tailscale.endpoint}` : 'Tailscale'
}

const providerLoading = ref(false)
const delProviderOverlay = ref<Record<string, boolean>>({})
const providerModal = ref({ visible: false, index: -1, data: "" })
const renewing = ref<Record<string, boolean>>({})

const showProviderModal = (index: number) => {
  providerModal.value.index = index
  providerModal.value.data = index == -1 ? '' : JSON.stringify(providers.value[index])
  providerModal.value.visible = true
}
const closeProviderModal = () => { providerModal.value.visible = false }

const saveProviderModal = async (data: certProvider) => {
  const index = providerModal.value.index
  if (index == -1) providers.value.push(data)
  else providers.value[index] = data
  const success = await saveProviders()
  if (success) providerModal.value.visible = false
}

const cloneProvider = async (index: number) => {
  const copy = <certProvider>JSON.parse(JSON.stringify(providers.value[index]))
  while (providerTags.value.includes(copy.tag)) copy.tag += "-copy"
  providers.value.push(copy)
  await saveProviders()
}

const delProvider = async (item: certProvider) => {
  const index = providers.value.findIndex(p => p.tag === item.tag)
  if (index === -1) return
  providers.value.splice(index, 1)
  const success = await saveProviders()
  if (success) delProviderOverlay.value[item.tag] = false
}

const renewProvider = async (item: certProvider) => {
  if (renewing.value[item.tag]) return
  renewing.value = { ...renewing.value, [item.tag]: true }
  await saveProviders()
  renewing.value = { ...renewing.value, [item.tag]: false }
}

const saveProviders = async (): Promise<boolean> => {
  providerLoading.value = true
  const success = await Data().save("config", "set", appConfig.value)
  providerLoading.value = false
  return success
}
</script>
