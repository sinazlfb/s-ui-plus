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
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.vless.flow') }}</span>
    <select
      v-model="flow"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">none</option>
      <option value="xtls-rprx-vision">xtls-rprx-vision</option>
      <option v-if="flow != '' && flow != 'xtls-rprx-vision'" :value="flow">{{ flow }}</option>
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
  <Network :data="model" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Network from '@/components/Network.vue'
import { Outbound } from '@/types/outbounds'

// Outbound VLESS; the network field is owned by the Network child.
interface VlessData {
  uuid?: string
  flow?: string
  packet_encoding?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as VlessData)

const packetEncodings = ['none', 'packetaddr', 'xudp']

const flow = computed({
  get: (): string => data.value.flow ?? '',
  set: (v: string) => { data.value.flow = v },
})

const packet_encoding = computed({
  get: (): string => data.value.packet_encoding != undefined ? data.value.packet_encoding : 'none',
  set: (newValue: string) => { data.value.packet_encoding = newValue != "none" ? newValue : undefined },
})
</script>
