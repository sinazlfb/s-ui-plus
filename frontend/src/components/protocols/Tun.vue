<template>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tun.addr') }} ({{ $t('commaSeparated') }})</span>
    <input
      v-model="addrs"
      type="text"
      dir="ltr"
      placeholder="172.18.0.1/30"
      class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tun.ifName') }}</span>
    <input
      v-model="interface_name"
      type="text"
      dir="ltr"
      placeholder="tun0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">MTU</span>
    <input
      v-model.number="data.mtu"
      type="number"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP timeout ({{ $t('date.m') }})</span>
    <input
      v-model.number="udpTimeout"
      type="number"
      dir="ltr"
      min="1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Stack</span>
    <select
      :value="stack"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      @change="stack = ($event.target as HTMLSelectElement).value"
    >
      <option value="system">system</option>
      <option value="gvisor">gvisor</option>
      <option value="mixed">mixed</option>
    </select>
  </label>
  <div
    v-if="data.stack == 'gvisor'"
    role="switch"
    tabindex="0"
    :aria-checked="!!data.endpoint_independent_nat"
    :aria-label="$t('types.tun.endpointIndependentNat')"
    class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.endpoint_independent_nat = !data.endpoint_independent_nat"
    @keydown.enter.prevent="data.endpoint_independent_nat = !data.endpoint_independent_nat"
    @keydown.space.prevent="data.endpoint_independent_nat = !data.endpoint_independent_nat"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.tun.endpointIndependentNat') }}</span>
    <ToggleSwitch :model-value="!!data.endpoint_independent_nat" :label="$t('types.tun.endpointIndependentNat')" @update:model-value="data.endpoint_independent_nat = $event" />
  </div>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="autoRoute"
    aria-label="Auto Route"
    class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="autoRoute = !autoRoute"
    @keydown.enter.prevent="autoRoute = !autoRoute"
    @keydown.space.prevent="autoRoute = !autoRoute"
  >
    <span class="min-w-0 font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">Auto Route</span>
    <ToggleSwitch :model-value="autoRoute" label="Auto Route" @update:model-value="autoRoute = $event" />
  </div>
  <template v-if="autoRoute">
    <div
      role="switch"
      tabindex="0"
      :aria-checked="!!data.auto_redirect"
      aria-label="Auto Redirect"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="data.auto_redirect = !data.auto_redirect"
      @keydown.enter.prevent="data.auto_redirect = !data.auto_redirect"
      @keydown.space.prevent="data.auto_redirect = !data.auto_redirect"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Auto Redirect</span>
      <ToggleSwitch :model-value="!!data.auto_redirect" label="Auto Redirect" @update:model-value="data.auto_redirect = $event" />
    </div>
    <div
      role="switch"
      tabindex="0"
      :aria-checked="!!data.strict_route"
      aria-label="Strict Route"
      class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
      @click="data.strict_route = !data.strict_route"
      @keydown.enter.prevent="data.strict_route = !data.strict_route"
      @keydown.space.prevent="data.strict_route = !data.strict_route"
    >
      <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Strict Route</span>
      <ToggleSwitch :model-value="!!data.strict_route" label="Strict Route" @update:model-value="data.strict_route = $event" />
    </div>
    <template v-if="data.auto_redirect">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.exclude_mptcp"
        :aria-label="$t('types.tun.excludeMptcp')"
        class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.exclude_mptcp = !data.exclude_mptcp"
        @keydown.enter.prevent="data.exclude_mptcp = !data.exclude_mptcp"
        @keydown.space.prevent="data.exclude_mptcp = !data.exclude_mptcp"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.tun.excludeMptcp') }}</span>
        <ToggleSwitch :model-value="!!data.exclude_mptcp" :label="$t('types.tun.excludeMptcp')" @update:model-value="data.exclude_mptcp = $event" />
      </div>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tun.fallbackRuleIndex') }}</span>
        <input
          v-model.number="fallbackRuleIndex"
          type="number"
          dir="ltr"
          min="0"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </template>
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tun.routeAddr') }} ({{ $t('commaSeparated') }})</span>
      <input
        v-model="routeAddrs"
        type="text"
        dir="ltr"
        placeholder="0.0.0.0/1,128.0.0.0/1"
        class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.tun.routeExcludeAddr') }} ({{ $t('commaSeparated') }})</span>
      <input
        v-model="routeExcludeAddrs"
        type="text"
        dir="ltr"
        placeholder="192.168.0.0/16"
        class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import { Inbound } from '@/types/inbounds'

// Only the Tun inbound fields this form reads or writes.
interface TunData {
  address?: string[]
  interface_name?: string
  mtu?: number
  udp_timeout?: string
  stack?: string
  endpoint_independent_nat?: boolean
  auto_route?: boolean
  strict_route?: boolean
  auto_redirect?: boolean
  exclude_mptcp?: boolean
  auto_redirect_iproute2_fallback_rule_index?: number
  route_address?: string[]
  route_exclude_address?: string[]
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as TunData)

const addrs = computed({
  get: (): string | undefined => data.value.address?.join(','),
  set: (v:string) => { data.value.address = v.length > 0 ? v.split(',') : undefined },
})

const interface_name = computed({
  get: (): string => data.value.interface_name ?? '',
  set: (v: string) => { data.value.interface_name = v.length > 0 ? v : undefined },
})

const routeAddrs = computed({
  get: (): string | undefined => data.value.route_address?.join(','),
  set: (v: string) => { data.value.route_address = v?.length > 0 ? v.split(',') : undefined },
})

const routeExcludeAddrs = computed({
  get: (): string | undefined => data.value.route_exclude_address?.join(','),
  set: (v: string) => { data.value.route_exclude_address = v?.length > 0 ? v.split(',') : undefined },
})

// endpoint_independent_nat only applies to the gvisor stack; the other stacks
// are endpoint-independent already, so drop it when leaving gvisor.
const stack = computed({
  get: (): string | undefined => data.value.stack,
  set: (v: string) => {
    data.value.stack = v
    if (v != 'gvisor') delete data.value.endpoint_independent_nat
  },
})

const udpTimeout = computed({
  get: (): number => data.value.udp_timeout ? parseInt(data.value.udp_timeout.replace('m','')) : 5,
  set: (v:number) => { data.value.udp_timeout = v > 0 ? v + 'm' : '5m' },
})

const autoRoute = computed({
  get: (): boolean => data.value.auto_route ?? false,
  set: (v:boolean) => {
    data.value.auto_route = v
    data.value.auto_redirect = v ? false : undefined
    data.value.strict_route = v ? false : undefined
    if (!v) {
      delete data.value.route_address
      delete data.value.route_exclude_address
    }
  },
})

const fallbackRuleIndex = computed({
  get: (): number => data.value.auto_redirect_iproute2_fallback_rule_index ?? 32768,
  set: (v: number) => {
    const val = typeof v === 'number' && !isNaN(v) && v >= 0 ? v : undefined
    data.value.auto_redirect_iproute2_fallback_rule_index = val
  },
})
</script>
