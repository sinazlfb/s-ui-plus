<template>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.token') }}</span>
    <input
      v-model="data.token"
      type="password"
      dir="ltr"
      placeholder="eyJhIjoi..."
      class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.protocol') }}</span>
    <select
      v-model="protocol"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="p in protocols" :key="p.value" :value="p.value">{{ p.title }}</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.haConnections') }}</span>
    <input
      v-model.number="haConnections"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.edgeIpVersion') }}</span>
    <select
      v-model="edgeIpVersion"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="v in edgeIpVersions" :key="v.value" :value="v.value">{{ v.title }}</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.datagramVersion') }}</span>
    <select
      v-model="datagramVersion"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="v in datagramVersions" :key="v.value" :value="v.value">{{ v.title }}</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.region') }}</span>
    <input
      v-model="region"
      type="text"
      dir="ltr"
      placeholder="us"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.cloudflared.gracePeriod') }}</span>
    <input
      v-model="gracePeriod"
      type="text"
      dir="ltr"
      placeholder="30s"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.post_quantum"
    :aria-label="$t('types.cloudflared.postQuantum')"
    class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.post_quantum = !data.post_quantum"
    @keydown.enter.prevent="data.post_quantum = !data.post_quantum"
    @keydown.space.prevent="data.post_quantum = !data.post_quantum"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.cloudflared.postQuantum') }}</span>
    <ToggleSwitch :model-value="!!data.post_quantum" :label="$t('types.cloudflared.postQuantum')" @update:model-value="data.post_quantum = $event" />
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import { Inbound } from '@/types/inbounds'

// Cloudflared is inbound only; every option besides the token is optional and
// is removed rather than written out when cleared.
interface CloudflaredData {
  token?: string
  protocol?: string
  ha_connections?: number
  edge_ip_version?: number
  datagram_version?: string
  region?: string
  grace_period?: string
  post_quantum?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as CloudflaredData)

const protocols = [
  { title: 'Auto', value: 'auto' },
  { title: 'QUIC', value: 'quic' },
  { title: 'HTTP/2', value: 'http2' },
  { title: 'h2mux', value: 'h2mux' },
]

const edgeIpVersions = [
  { title: 'Auto', value: 0 },
  { title: 'IPv4', value: 4 },
  { title: 'IPv6', value: 6 },
]

const datagramVersions = [
  { title: 'v2', value: 'v2' },
  { title: 'v3', value: 'v3' },
]

const haConnections = computed({
  get: (): number => data.value.ha_connections ?? 0,
  set: (v: number) => { data.value.ha_connections = v > 0 ? v : undefined },
})

const protocol = computed({
  get: (): string => data.value.protocol ?? '',
  set: (v: string) => { data.value.protocol = v.length > 0 ? v : undefined },
})

const edgeIpVersion = computed({
  get: (): number | '' => data.value.edge_ip_version ?? '',
  set: (v: number | '') => { data.value.edge_ip_version = v !== '' ? Number(v) : undefined },
})

const datagramVersion = computed({
  get: (): string => data.value.datagram_version ?? '',
  set: (v: string) => { data.value.datagram_version = v.length > 0 ? v : undefined },
})

const region = computed({
  get: (): string => data.value.region ?? '',
  set: (v: string) => { data.value.region = v.length > 0 ? v : undefined },
})

const gracePeriod = computed({
  get: (): string => data.value.grace_period ?? '',
  set: (v: string) => { data.value.grace_period = v.length > 0 ? v : undefined },
})
</script>
