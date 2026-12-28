<template>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UUID</span>
    <input
      v-model="data.uuid"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Alter ID</span>
    <input
      v-model.number="data.alter_id"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.vmess.security') }}</span>
    <select
      v-model="data.security"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option v-for="s in securities" :key="s" :value="s">{{ s }}</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.vless.udpEnc') }}</span>
    <select
      v-model="packet_encoding"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option v-for="enc in packetEncodings" :key="enc" :value="enc">{{ enc }}</option>
    </select>
  </label>
  <Network :data="data" />
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.global_padding"
    :aria-label="$t('types.vmess.globalPadding')"
    class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.global_padding = !data.global_padding"
    @keydown.enter.prevent="data.global_padding = !data.global_padding"
    @keydown.space.prevent="data.global_padding = !data.global_padding"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.vmess.globalPadding') }}</span>
    <ToggleSwitch :model-value="!!data.global_padding" :label="$t('types.vmess.globalPadding')" @update:model-value="data.global_padding = $event" />
  </div>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!data.authenticated_length"
    :aria-label="$t('types.vmess.authLen')"
    class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="data.authenticated_length = !data.authenticated_length"
    @keydown.enter.prevent="data.authenticated_length = !data.authenticated_length"
    @keydown.space.prevent="data.authenticated_length = !data.authenticated_length"
  >
    <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.vmess.authLen') }}</span>
    <ToggleSwitch :model-value="!!data.authenticated_length" :label="$t('types.vmess.authLen')" @update:model-value="data.authenticated_length = $event" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import Network from '@/components/Network.vue'
import { Outbound } from '@/types/outbounds'

// Only the VMess outbound fields this form edits.
interface VmessData {
  uuid: string
  alter_id: number
  security?: string
  global_padding?: boolean
  authenticated_length?: boolean
  packet_encoding?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as VmessData)

const securities = [
  "auto",
  "none",
  "zero",
  "aes-128-gcm",
  "aes-128-ctr",
  "chacha20-poly1305",
]

const packetEncodings = ['none', 'packetaddr', 'xudp']

const packet_encoding = computed({
  get: (): string => data.value.packet_encoding != undefined ? data.value.packet_encoding : 'none',
  set: (newValue: string) => { data.value.packet_encoding = newValue != "none" ? newValue : undefined },
})
</script>
