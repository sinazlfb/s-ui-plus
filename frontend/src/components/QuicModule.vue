<template>
  <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-2 flex items-center justify-between gap-2">
    <div class="flex items-center gap-1.5 min-w-0">
      <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary shrink-0" aria-hidden="true">call_split</span>
      <div class="flex flex-col min-w-0">
        <span id="quic-module-title" class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">QUIC</span>
        <span id="quic-module-sub" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ show ? $t('enable') : $t('disable') }}</span>
      </div>
    </div>
    <ToggleSwitch :model-value="show" :label="$t('quic.enable')" @update:model-value="show = $event" />
  </div>
  <div
    v-if="show"
    id="quic-extra-opts"
    class="col-span-full pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant grid grid-cols-2 sm:grid-cols-4 gap-1.5 items-end"
  >
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.idleTimeout') }}</span>
      <input
        v-model="idleTimeout"
        type="text"
        dir="ltr"
        placeholder="30s"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.keepAlive') }}</span>
      <input
        v-model="keepAlivePeriod"
        type="text"
        dir="ltr"
        placeholder="10s"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.maxStreams') }}</span>
      <input
        v-model.number="maxConcurrentStreams"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.initialPacketSize') }}</span>
      <input
        v-model.number="initialPacketSize"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.streamWindow') }}</span>
      <input
        v-model="streamReceiveWindow"
        type="text"
        dir="ltr"
        placeholder="6M"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.connectionWindow') }}</span>
      <input
        v-model="connectionReceiveWindow"
        type="text"
        dir="ltr"
        placeholder="15M"
        class="w-full px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="!!data.disable_path_mtu_discovery"
      :aria-label="$t('quic.disableMtuDiscovery')"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
      @keydown.enter.prevent="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
      @keydown.space.prevent="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('quic.disableMtuDiscovery') }}</span>
      <ToggleSwitch :model-value="!!data.disable_path_mtu_discovery" :label="$t('quic.disableMtuDiscovery')" @update:model-value="data.disable_path_mtu_discovery = $event" />
    </div>
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { ref, computed, watch } from 'vue'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// The QUIC tuning Hysteria carries on the inbound itself. Every field is
// optional, and an empty one is removed rather than written out: sing-box
// rejects "" for a duration or a byte size, so a revealed but unfilled group
// has to leave no trace.
const quicKeys = [
  'idle_timeout',
  'keep_alive_period',
  'max_concurrent_streams',
  'initial_packet_size',
  'stream_receive_window',
  'connection_receive_window',
  'disable_path_mtu_discovery',
] as const

// The keys whose value is typed in as text; the rest are numbers or switches.
type TextKey = 'idle_timeout' | 'keep_alive_period' | 'stream_receive_window' | 'connection_receive_window'

// The tuning fields this form edits, as they sit on the inbound. Byte sizes
// take a number or a string with a unit ("8mb").
interface QuicData {
  idle_timeout?: string
  keep_alive_period?: string
  stream_receive_window?: number | string
  connection_receive_window?: number | string
  max_concurrent_streams?: number
  initial_packet_size?: number
  disable_path_mtu_discovery?: boolean
}

// The parent owns the inbound and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as QuicData)

// The strip's switch is the one toggle for the whole group, and it stands in
// for the mux switch Hysteria does not have: turning it on only reveals the
// fields, turning it off clears what the group owns.
const show = ref(false)

const idleTimeout = computed({
  get: (): string => data.value.idle_timeout ?? '',
  set: (v: string) => { setText('idle_timeout', v) },
})

const keepAlivePeriod = computed({
  get: (): string => data.value.keep_alive_period ?? '',
  set: (v: string) => { setText('keep_alive_period', v) },
})

const streamReceiveWindow = computed({
  get: (): string => String(data.value.stream_receive_window ?? ''),
  set: (v: string) => { setText('stream_receive_window', v) },
})

const connectionReceiveWindow = computed({
  get: (): string => String(data.value.connection_receive_window ?? ''),
  set: (v: string) => { setText('connection_receive_window', v) },
})

const maxConcurrentStreams = computed({
  get: (): number => data.value.max_concurrent_streams ?? 0,
  set: (v: number) => {
    if (v > 0) data.value.max_concurrent_streams = v
    else delete data.value.max_concurrent_streams
  },
})

const initialPacketSize = computed({
  get: (): number => data.value.initial_packet_size ?? 0,
  set: (v: number) => {
    if (v > 0) data.value.initial_packet_size = v
    else delete data.value.initial_packet_size
  },
})

watch(show, (v: boolean) => {
  if (!v) quicKeys.forEach(key => delete data.value[key])
})

watch(model, () => { syncShow() }, { immediate: true })

function syncShow() {
  show.value = quicKeys.some(key => data.value?.[key] != undefined)
}

function setText(key: TextKey, value: string) {
  const trimmed = (value ?? '').trim()
  if (trimmed) data.value[key] = trimmed
  else delete data.value[key]
}
</script>
