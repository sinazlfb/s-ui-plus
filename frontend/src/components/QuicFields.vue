<template>
  <div class="col-span-full rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">{{ quic ? 'QUIC' : 'HTTP/2' }}</span>
      </div>
      <ToggleSwitch :model-value="show" :label="$t('enable')" @update:model-value="show = $event" />
    </div>
    <div v-if="show" class="grid grid-cols-2 sm:grid-cols-4 gap-2 items-end">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.idleTimeout') }}</span>
        <input
          v-model="idleTimeout"
          type="text"
          dir="ltr"
          placeholder="30s"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.keepAlive') }}</span>
        <input
          v-model="keepAlivePeriod"
          type="text"
          dir="ltr"
          placeholder="0s"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.maxStreams') }}</span>
        <input
          v-model.number="maxConcurrentStreams"
          type="number"
          dir="ltr"
          min="0"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <!-- Byte sizes take a plain number or a string with a unit, e.g. 8mb. -->
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.streamWindow') }}</span>
        <input
          v-model="streamReceiveWindow"
          type="text"
          dir="ltr"
          placeholder="8mb"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.connectionWindow') }}</span>
        <input
          v-model="connectionReceiveWindow"
          type="text"
          dir="ltr"
          placeholder="16mb"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <template v-if="quic">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('quic.initialPacketSize') }}</span>
          <input
            v-model.number="initialPacketSize"
            type="number"
            dir="ltr"
            min="0"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.disable_path_mtu_discovery"
          :aria-label="$t('quic.disableMtuDiscovery')"
          class="self-end col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
          @keydown.enter.prevent="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
          @keydown.space.prevent="data.disable_path_mtu_discovery = !data.disable_path_mtu_discovery"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('quic.disableMtuDiscovery') }}</span>
          <ToggleSwitch :model-value="!!data.disable_path_mtu_discovery" :label="$t('quic.disableMtuDiscovery')" @update:model-value="data.disable_path_mtu_discovery = $event" />
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { ref, computed, watch } from 'vue'
import { HttpClient } from '@/types/httpClient'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// The transport tuning sing-box flattens into whatever carries it. Every field
// is optional, and an empty one is removed rather than written out: sing-box
// rejects "" for a duration or a byte size, so a revealed but unfilled group
// has to leave no trace.
const http2Keys = [
  'idle_timeout',
  'keep_alive_period',
  'stream_receive_window',
  'connection_receive_window',
  'max_concurrent_streams',
] as const
const quicKeys = ['initial_packet_size', 'disable_path_mtu_discovery'] as const

type FieldKey = typeof http2Keys[number] | typeof quicKeys[number]
// The keys whose value is typed in as text; the rest are numbers or switches.
type TextKey = 'idle_timeout' | 'keep_alive_period' | 'stream_receive_window' | 'connection_receive_window'

// The tuning fields this form edits, as they sit on their carrier. Byte sizes
// take a number or a string with a unit ("8mb").
interface TuningData {
  idle_timeout?: string
  keep_alive_period?: string
  stream_receive_window?: number | string
  connection_receive_window?: number | string
  max_concurrent_streams?: number
  initial_packet_size?: number
  disable_path_mtu_discovery?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<HttpClient | Inbound | Outbound>('data', { required: true })

// The carriers are unions the template checker cannot narrow, so narrow once
// here. The computed returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as TuningData)

const props = defineProps<{
  quic?: boolean
}>()

// Revealing the group writes nothing, so clearing the last field does
// not make it collapse under the operator.
const show = ref(false)

const fields = computed((): FieldKey[] => props.quic ? [...http2Keys, ...quicKeys] : [...http2Keys])

const idleTimeout = computed({
  get: (): string => text('idle_timeout'),
  set: (v: string) => { setText('idle_timeout', v) },
})

const keepAlivePeriod = computed({
  get: (): string => text('keep_alive_period'),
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

// Turning the group off clears what it owns; the fields themselves are
// already removed as they are emptied.
watch(show, (v: boolean) => {
  if (!v) fields.value.forEach(key => delete data.value[key])
})

watch(model, () => { syncShow() }, { immediate: true })

function syncShow() {
  show.value = fields.value.some(key => data.value?.[key] != undefined)
}

function text(key: 'idle_timeout' | 'keep_alive_period'): string {
  return data.value?.[key] ?? ''
}

function setText(key: TextKey, value: string) {
  const trimmed = (value ?? '').trim()
  if (trimmed) data.value[key] = trimmed
  else delete data.value[key]
}
</script>
