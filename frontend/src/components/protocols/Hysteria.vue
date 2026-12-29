<template>
  <template v-if="direction == 'in'">
    <label class="order-1 flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="up_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="order-2 flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="down_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <!-- Option strip: the toggles sit on a rule under the bandwidth row -->
    <div class="col-span-full order-4 flex flex-wrap items-center gap-1.5 pt-1 border-t border-light-outline-variant dark:border-dark-outline-variant">
      <div class="flex flex-wrap items-center gap-1" role="group" :aria-label="$t('types.hy.hyOptions')">
        <button
          type="button"
          :aria-pressed="optionObfs"
          class="hy-opt-btn inline-flex items-center gap-1 px-2 py-1 rounded-lg border font-label text-label-sm transition-colors cursor-pointer"
          :class="optionObfs
            ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container border-light-primary dark:border-dark-primary'
            : 'bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant border-light-outline-variant dark:border-dark-outline-variant hover:text-light-primary dark:hover:text-dark-primary'"
          @click="optionObfs = !optionObfs"
        >
          <span>{{ $t('types.hy.obfs') }}</span>
        </button>
      </div>
    </div>
    <!-- Conditional inline input for the active option -->
    <div v-if="data.obfs != undefined" class="col-span-full order-5 flex items-center gap-2">
      <label for="hy-obfs" class="shrink-0 font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.obfs') }}</label>
      <input
        id="hy-obfs"
        v-model="obfs"
        type="text"
        dir="ltr"
        placeholder="salamander-secret"
        class="w-full px-2.5 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </div>
  </template>
  <template v-else>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.upload') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="up_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('stats.download') }} ({{ $t('stats.Mbps') }})</span>
      <input
        v-model.number="down_mbps"
        type="number"
        dir="ltr"
        min="0"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.obfs') }}</span>
      <input
        v-model="data.obfs"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.auth') }}</span>
      <input
        v-model="data.auth_str"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <Network :data="model" />
    <div
      role="switch"
      tabindex="0"
      :aria-checked="optionMPort"
      :aria-label="$t('rule.portRange')"
      class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="optionMPort = !optionMPort"
      @keydown.enter.prevent="optionMPort = !optionMPort"
      @keydown.space.prevent="optionMPort = !optionMPort"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.portRange') }}</span>
      <ToggleSwitch :model-value="optionMPort" :label="$t('rule.portRange')" @update:model-value="optionMPort = $event" />
    </div>
    <template v-if="optionMPort">
      <label class="flex flex-col gap-1 sm:col-span-2">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.portRange') }} {{ $t('commaSeparated') }}</span>
        <input
          v-model="server_ports"
          type="text"
          dir="ltr"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.hopInterval') }} ({{ $t('date.s') }})</span>
        <input
          v-model.number="hop_interval"
          type="number"
          dir="ltr"
          min="0"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </template>
    <QuicFields
      :data="model"
      quic
    />
  </template>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import QuicFields from '@/components/QuicFields.vue'
import Network from '@/components/Network.vue'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// One form serves both directions, so it takes the widest shape either side
// can hold: only the outbound side carries the auth string, the port hopping
// and the network field.
interface HysteriaData {
  up_mbps?: number
  // v-model.number hands back the raw string when the field does not parse.
  down_mbps?: number | string
  down?: string
  obfs?: string
  auth_str?: string
  server_ports?: string[]
  hop_interval?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as HysteriaData)

defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

// The obfs option is a pill on the strip: it writes the string in when turned
// on and removes it when turned off.
const optionObfs = computed({
  get: (): boolean => data.value.obfs != undefined,
  set: (v: boolean) => { data.value.obfs = v ? '' : undefined },
})

const obfs = computed({
  get: (): string => data.value.obfs ?? '',
  set: (v: string) => { data.value.obfs = v },
})

const optionMPort = computed({
  get: (): boolean => data.value.server_ports != undefined,
  set: (v: boolean) => { data.value.server_ports = v ? [] : undefined },
})

const server_ports = computed({
  get: (): string => data.value.server_ports?.join(',') ?? '',
  set: (v: string) => { data.value.server_ports = v.length > 0 ? v.split(',').map((s: string) => s.trim()) : undefined },
})

const hop_interval = computed({
  get: (): number => {
    const v = data.value.hop_interval
    return v ? parseInt(v.replace('s', '')) : 0
  },
  set: (v: number) => { data.value.hop_interval = v > 0 ? v + 's' : undefined },
})

const down_mbps = computed({
  get: (): number | string => data.value.down_mbps ? data.value.down_mbps : 0,
  set: (newValue: number | string) => {
    if (typeof newValue != 'string' || newValue.length != 0) {
      data.value.down_mbps = newValue
      data.value.down = "" + newValue + " Mbps"
    } else {
      data.value.down_mbps = 0
      data.value.down = "0 Mbps"
    }
  },
})

const up_mbps = computed({
  get: (): number => data.value.up_mbps ? data.value.up_mbps : 0,
  set: (newValue: number) => { data.value.up_mbps = newValue > 0 ? newValue : 0 },
})
</script>
