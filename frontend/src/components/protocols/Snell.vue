<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.version') }}</span>
    <select
      :value="version"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      @change="version = Number(($event.target as HTMLSelectElement).value)"
    >
      <option v-for="v in versions" :key="v.value" :value="v.value">{{ v.title }}</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.psk') }}</span>
    <div class="flex items-center gap-1">
      <input
        v-model="data.psk"
        type="text"
        dir="ltr"
        class="w-full min-w-0 px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
      <button
        v-if="direction == 'in'"
        type="button"
        :aria-label="$t('actions.regenerate')"
        :title="$t('actions.regenerate')"
        class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
        @click="generatePsk"
      >
        <span class="material-symbols-outlined text-[15px]" aria-hidden="true">refresh</span>
      </button>
    </div>
  </label>
  <label v-if="direction === 'out'" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.userKey') }}</span>
    <div class="flex items-center gap-1">
      <input
        v-model="userkey"
        type="text"
        dir="ltr"
        class="w-full min-w-0 px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
      <button
        v-if="data.userkey"
        type="button"
        :aria-label="$t('actions.del')"
        :title="$t('actions.del')"
        class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
        @click="delete data.userkey"
      >
        <span class="material-symbols-outlined text-[15px]" aria-hidden="true">close</span>
      </button>
    </div>
  </label>
  <!-- v5 (inbound) and v4 (outbound) carry obfs; v6 carries a mode -->
  <template v-if="obfsVersion">
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.obfsMode') }}</span>
      <select
        v-model="obfsMode"
        dir="ltr"
        data-digits="latin"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
        <option value="">-</option>
        <option v-for="m in obfsModes" :key="m.value" :value="m.value">{{ m.title }}</option>
      </select>
    </label>
    <label v-if="direction === 'out'" class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.obfsHost') }}</span>
      <input
        v-model="obfsHost"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
  <label v-if="data.version == 6" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.snell.mode') }}</span>
    <select
      v-model="mode"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option v-for="m in modes" :key="m.value" :value="m.value">{{ m.title }}</option>
    </select>
  </label>
  <div
    v-if="direction === 'out'"
    role="switch"
    tabindex="0"
    :aria-checked="!!data.reuse"
    :aria-label="$t('types.snell.reuse')"
    class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.reuse = !data.reuse"
    @keydown.enter.prevent="data.reuse = !data.reuse"
    @keydown.space.prevent="data.reuse = !data.reuse"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.snell.reuse') }}</span>
    <ToggleSwitch :model-value="!!data.reuse" :label="$t('types.snell.reuse')" @update:model-value="data.reuse = $event" />
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import RandomUtil from '@/plugins/randomUtil'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// One form serves both directions, so it takes the widest shape either side
// can hold: the version numbers differ (v5 in, v4 out) and only the outbound
// side carries the client fields.
interface SnellData {
  version: number
  psk: string
  userkey?: string
  obfs_mode?: 'none' | 'http' | 'tls'
  obfs_host?: string
  mode?: 'default' | 'unshaped' | 'unsafe-raw'
  reuse?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as SnellData)

const props = defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

const obfsModes = [
  { title: 'None', value: 'none' },
  { title: 'HTTP', value: 'http' },
  { title: 'TLS', value: 'tls' },
]

const modes = [
  { title: 'Default', value: 'default' },
  { title: 'Unshaped', value: 'unshaped' },
  { title: 'Unsafe Raw', value: 'unsafe-raw' },
]

// Inbounds support v5 and v6, outbounds v4 and v6.
const legacyVersion = computed((): number => props.direction === 'in' ? 5 : 4)

const versions = computed((): { title: string, value: number }[] => [
  { title: 'v' + legacyVersion.value, value: legacyVersion.value },
  { title: 'v6', value: 6 },
])

const obfsVersion = computed((): boolean => data.value.version === legacyVersion.value)

const version = computed({
  get: (): number => data.value.version,
  // The version selects which extra options apply, so drop the ones
  // belonging to the version being left behind.
  set: (v: number) => {
    data.value.version = v
    if (v === 6) {
      delete data.value.obfs_mode
      delete data.value.obfs_host
    } else {
      delete data.value.mode
    }
  },
})

const userkey = computed({
  get: (): string => data.value.userkey ?? '',
  set: (v: string) => { data.value.userkey = v.length > 0 ? v : undefined },
})

const obfsMode = computed({
  get: (): string => data.value.obfs_mode ?? '',
  set: (v: string) => { data.value.obfs_mode = v.length > 0 ? <SnellData['obfs_mode']>v : undefined },
})

const obfsHost = computed({
  get: (): string => data.value.obfs_host ?? '',
  set: (v: string) => { data.value.obfs_host = v.length > 0 ? v : undefined },
})

const mode = computed({
  get: (): string => data.value.mode ?? '',
  set: (v: string) => { data.value.mode = v.length > 0 ? <SnellData['mode']>v : undefined },
})

function generatePsk() {
  // sing-box requires 12-255 bytes.
  data.value.psk = RandomUtil.randomSeq(32)
}
</script>
