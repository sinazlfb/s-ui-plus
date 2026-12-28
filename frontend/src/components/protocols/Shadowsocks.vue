<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.ssMethod') }}</span>
    <select
      v-model="data.method"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      dir="ltr"
      data-digits="latin"
      @change="direction == 'in' ? changeMethod(($event.target as HTMLSelectElement).value) : undefined"
    >
      <option v-for="m in ssMethods" :key="m" :value="m">{{ m }}</option>
    </select>
  </label>
  <Network :data="data" />
  <label v-if="data.method != 'none' || direction == 'out'" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
    <div class="flex items-center gap-1">
      <input
        v-model="data.password"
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
        @click="changeMethod(data.method)"
      >
        <span class="material-symbols-outlined text-[15px]" aria-hidden="true">refresh</span>
      </button>
    </div>
  </label>
  <div
    v-if="direction == 'in'"
    role="switch"
    tabindex="0"
    :aria-checked="!!data.managed"
    :aria-label="$t('in.ssManageable')"
    class="order-last min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.managed = !data.managed"
    @keydown.enter.prevent="data.managed = !data.managed"
    @keydown.space.prevent="data.managed = !data.managed"
  >
    <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('in.ssManageable') }}</span>
    <ToggleSwitch :model-value="!!data.managed" :label="$t('in.ssManageable')" @update:model-value="data.managed = $event" />
  </div>
  <template v-if="direction == 'out'">
    <label class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Plugin</span>
      <input
        v-model="data.plugin"
        type="text"
        dir="ltr"
        class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <label v-if="data.plugin" class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Plugin Options</span>
      <input
        v-model="data.plugin_opts"
        type="text"
        dir="ltr"
        class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
  </template>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import Network from '@/components/Network.vue'
import RandomUtil from '@/plugins/randomUtil'
import { Inbound } from '@/types/inbounds'
import { Outbound } from '@/types/outbounds'

// One form serves both directions, so it takes the widest shape either side
// can hold: only the inbound side is manageable, and only the outbound side
// carries the SIP003 plugin fields.
interface ShadowsocksData {
  method: string
  password?: string
  managed?: boolean
  plugin?: string
  plugin_opts?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as ShadowsocksData)

defineProps<{
  direction: 'in' | 'out'
}>()

const ssMethods = [
  "none",
  "aes-128-gcm",
  "aes-192-gcm",
  "aes-256-gcm",
  "chacha20-ietf-poly1305",
  "xchacha20-ietf-poly1305",
  "2022-blake3-aes-128-gcm",
  "2022-blake3-aes-256-gcm",
  "2022-blake3-chacha20-poly1305"
]

function changeMethod(ssMethod :string) {
  if (ssMethod.startsWith('2022')) {
    data.value.password = ssMethod == "2022-blake3-aes-128-gcm" ? RandomUtil.randomShadowsocksPassword(16) : RandomUtil.randomShadowsocksPassword(32)
  } else if (ssMethod == 'none') {
    delete data.value.password
  } else {
    data.value.password = RandomUtil.randomSeq(10)
  }
}
</script>
