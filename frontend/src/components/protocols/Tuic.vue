<template>
  <template v-if="direction == 'out'">
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UUID</span>
      <input
        v-model="data.uuid"
        type="text"
        dir="ltr"
        class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
      <input
        v-model="data.password"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <Network :data="model" />
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP Relay Mode</span>
      <select
        v-model="udpRelayMode"
        dir="ltr"
        data-digits="latin"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
        <option value="">-</option>
        <option value="native">native</option>
        <option value="quic">quic</option>
      </select>
    </label>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="!!data.udp_over_stream"
      aria-label="UDP Over Stream"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="data.udp_over_stream = !data.udp_over_stream"
      @keydown.enter.prevent="data.udp_over_stream = !data.udp_over_stream"
      @keydown.space.prevent="data.udp_over_stream = !data.udp_over_stream"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">UDP Over Stream</span>
      <ToggleSwitch :model-value="!!data.udp_over_stream" label="UDP Over Stream" @update:model-value="data.udp_over_stream = $event" />
    </div>
    <div
      v-if="data.udp_over_stream && data.udp_relay_mode"
      role="alert"
      class="col-span-full rounded-lg bg-light-warning-container dark:bg-dark-warning-container text-light-on-warning-container dark:text-dark-on-warning-container border border-light-warning dark:border-dark-warning px-2.5 py-1.5 font-body text-label-sm"
    >
      {{ $t('types.tuic.udpConflict') }}
    </div>
  </template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tuic.congControl') }}</span>
    <select
      v-model="congestionControl"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="c in congestion_controls" :key="c" :value="c">{{ c }}</option>
    </select>
  </label>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.zero_rtt_handshake"
    aria-label="Zero-RTT Handshake"
    class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.zero_rtt_handshake = !data.zero_rtt_handshake"
    @keydown.enter.prevent="data.zero_rtt_handshake = !data.zero_rtt_handshake"
    @keydown.space.prevent="data.zero_rtt_handshake = !data.zero_rtt_handshake"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Zero-RTT Handshake</span>
    <ToggleSwitch :model-value="!!data.zero_rtt_handshake" label="Zero-RTT Handshake" @update:model-value="data.zero_rtt_handshake = $event" />
  </div>
  <label v-if="direction == 'in'" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tuic.authTimeout') }} ({{ $t('date.s') }})</span>
    <input
      v-model.number="auth_timeout"
      type="number"
      dir="ltr"
      min="1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tuic.hb') }} ({{ $t('date.s') }})</span>
    <input
      v-model.number="heartbeat"
      type="number"
      dir="ltr"
      min="1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <QuicFields
    :data="model"
    quic
  />
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import QuicFields from '@/components/QuicFields.vue'
import Network from '@/components/Network.vue'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// One form serves both directions, so it takes the widest shape either side
// can hold: only the outbound side carries the client credentials and the UDP
// relay options, only the inbound side carries the auth timeout.
interface TuicData {
  uuid?: string
  password?: string
  udp_relay_mode?: "native" | "quic"
  udp_over_stream?: boolean
  congestion_control?: ""|"cubic"|"new_reno"|"bbr"
  zero_rtt_handshake?: boolean
  auth_timeout?: string
  heartbeat?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as TuicData)

defineProps<{
  direction: 'in' | 'out'
}>()

const congestion_controls = [
  "cubic","new_reno", "bbr"
]

const udpRelayMode = computed({
  get: (): string => data.value.udp_relay_mode ?? '',
  set: (v: string) => { data.value.udp_relay_mode = v.length > 0 ? <TuicData['udp_relay_mode']>v : undefined },
})

const congestionControl = computed({
  get: (): string => data.value.congestion_control ?? '',
  set: (v: string) => { data.value.congestion_control = <TuicData['congestion_control']>v },
})

const auth_timeout = computed({
  get: (): number | '' => data.value.auth_timeout ? parseInt(data.value.auth_timeout.replace('s','')) : '',
  set: (newValue:number) => { data.value.auth_timeout = newValue ? newValue + 's' : undefined },
})

const heartbeat = computed({
  get: (): number | '' => data.value.heartbeat ? parseInt(data.value.heartbeat.replace('s','')) : '',
  set: (newValue:number) => { data.value.heartbeat = newValue ? newValue + 's' : undefined },
})
</script>
