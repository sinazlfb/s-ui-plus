<template>
  <Network v-if="direction === 'in'" :data="data" />
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.naive.quicCongestion') }}</span>
    <select
      v-model="quicCongestion"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="c in congestionItems" :key="c.value" :value="c.value">{{ c.title }}</option>
    </select>
  </label>
  <!-- Outbound -->
  <template v-if="['out', 'out_json'].includes(direction)">
    <template v-if="direction === 'out'">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.un') }}</span>
        <input
          v-model="data.username"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
        <input
          v-model="data.password"
          type="password"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </template>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.naive.insecureConcurrency') }}</span>
      <input
        v-model.number="insecure_concurrency"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="udpOverTcp"
      :aria-label="$t('types.naive.udpOverTcp')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="udpOverTcp = !udpOverTcp"
      @keydown.enter.prevent="udpOverTcp = !udpOverTcp"
      @keydown.space.prevent="udpOverTcp = !udpOverTcp"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.naive.udpOverTcp') }}</span>
      <ToggleSwitch :model-value="udpOverTcp" :label="$t('types.naive.udpOverTcp')" @update:model-value="udpOverTcp = $event" />
    </div>
    <template v-if="direction === 'out'">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.quic"
        :aria-label="$t('types.naive.quic')"
        class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.quic = !data.quic"
        @keydown.enter.prevent="data.quic = !data.quic"
        @keydown.space.prevent="data.quic = !data.quic"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.naive.quic') }}</span>
        <ToggleSwitch :model-value="!!data.quic" :label="$t('types.naive.quic')" @update:model-value="data.quic = $event" />
      </div>
    </template>
    <Headers :data="extra_headers" />
  </template>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import Network from '@/components/Network.vue'
import Headers from '@/components/Headers.vue'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// One form serves both directions, so it takes the widest shape either side
// can hold: the inbound side only picks a congestion control, while the
// client fields, the extra headers and the QUIC toggle belong to the
// outbound side.
interface NaiveData {
  network?: string
  quic_congestion_control?: 'bbr' | 'bbr_standard' | 'bbr2' | 'bbr2_variant' | 'cubic' | 'reno'
  username?: string
  password?: string
  insecure_concurrency?: number
  // sing-box accepts either a bare boolean or the versioned object form.
  udp_over_tcp?: boolean | { enabled?: boolean, version?: number }
  quic?: boolean
  extra_headers?: Record<string, string | string[]>
}

// Headers.vue edits a `headers` field, which this protocol calls
// `extra_headers`, so it is handed a view carrying that one name.
interface HeadersView {
  headers?: Record<string, string | string[]>
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as NaiveData)

const props = defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

const inbCngs = [
  { title: 'BBR', value: 'bbr'},
  { title: 'BBR Standard', value: 'bbr_standard'},
  { title: 'BBRv2', value: 'bbr2'},
  { title: 'BBRv2 variant', value: 'bbr2_variant'},
  { title: 'Cubic', value: 'cubic'},
  { title: 'New Reno', value: 'reno'},
]

const outCngs = [
  { title: 'BBR', value: 'bbr'},
  { title: 'BBR2', value: 'bbr2'},
  { title: 'Cubic', value: 'cubic'},
  { title: 'Reno', value: 'reno'},
]

const congestionItems = computed(() => props.direction === 'in' ? inbCngs : outCngs)

const quicCongestion = computed({
  get: (): string => data.value.quic_congestion_control ?? '',
  set: (v: string) => { data.value.quic_congestion_control = v.length > 0 ? <NaiveData['quic_congestion_control']>v : undefined },
})

const udpOverTcp = computed({
  get: (): boolean => {
    const u = data.value.udp_over_tcp
    return u === true || (typeof u === 'object' && u != null && u.enabled === true)
  },
  set: (v: boolean) => {
    if (v) {
      data.value.udp_over_tcp = { enabled: true }
    } else {
      data.value.udp_over_tcp = false
    }
  },
})

const insecure_concurrency = computed({
  get: (): number => data.value.insecure_concurrency ?? 0,
  set: (v: number) => {
    data.value.insecure_concurrency = v > 0 ? v : undefined
  },
})

const extra_headers = computed((): HeadersView => {
  const d = data.value
  return new Proxy({} as HeadersView, {
    get(_, prop) {
      if (prop === 'headers') return d?.extra_headers ?? {}
      return undefined
    },
    set(_, prop, value) {
      if (prop === 'headers') {
        d.extra_headers = value
        return true
      }
      return false
    }
  })
})
</script>
