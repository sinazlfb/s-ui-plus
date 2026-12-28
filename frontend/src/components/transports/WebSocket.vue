<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.path') }}</span>
    <input
      v-model="transport.path"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.host') }}</span>
    <input
      v-model="host"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Max Early Data</span>
    <input
      v-model.number="max_early_data"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Early Data Header Name</span>
    <input
      v-model="transport.early_data_header_name"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <Headers :data="transport" />
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { Transport } from '../../types/transport'
import Headers from '../Headers.vue'

// Only the WebSocket fields this form reads or writes; headers is handed to
// Headers.vue, which edits it.
interface WebSocketData {
  path?: string
  headers?: { Host: string }
  max_early_data?: number
  early_data_header_name?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Transport>('transport', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const transport = computed(() => model.value as unknown as WebSocketData)

const max_early_data = computed({
  get: (): number | '' => transport.value.max_early_data ? transport.value.max_early_data : '',
  set: (newValue: number) => { transport.value.max_early_data = newValue != 0 ? newValue : undefined },
})

const host = computed({
  get: (): string => transport.value.headers?.Host ? transport.value.headers.Host : '',
  set: (newValue: string) => {
    transport.value.headers = newValue != "" ? { Host: newValue } : undefined
  },
})

onMounted(() => {
  transport.value.early_data_header_name ??= 'Sec-WebSocket-Protocol'
  transport.value.path ??= '/'
})
</script>
