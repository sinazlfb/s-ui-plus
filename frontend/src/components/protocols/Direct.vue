<template>
  <Network :data="model" />
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.direct.overrideAddr') }}</span>
    <input
      v-model="data.override_address"
      type="text"
      dir="ltr"
      placeholder="1.1.1.1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.direct.overridePort') }}</span>
    <input
      v-model.number="override_port"
      type="number"
      dir="ltr"
      min="0"
      placeholder="443"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Network from '@/components/Network.vue'
import { Inbound } from '@/types/inbounds'

// Direct is inbound only; the network field is owned by the Network child.
interface DirectData {
  override_address?: string
  override_port?: number
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as DirectData)

// v-model.number hands back a number when the field parses and the raw string
// when it does not, so both have to be accepted here.
const override_port = computed({
  get: (): number | string => data.value.override_port ? data.value.override_port : '',
  set: (newValue: number | string) => {
    const text = String(newValue)
    data.value.override_port = text.length == 0 || Number(text) == 0 ? undefined : parseInt(text)
  },
})
</script>
