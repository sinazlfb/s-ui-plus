<template>
  <label class="flex flex-col gap-1 sm:col-span-2">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.grpcServiceName') }}</span>
    <input
      v-model="transport.service_name"
      type="text"
      dir="ltr"
      class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      :class="hasSlash
        ? 'border-light-warning dark:border-dark-warning'
        : 'border-light-outline-variant dark:border-dark-outline-variant'"
    >
    <span v-if="hasSlash" class="font-body text-label-sm text-light-warning dark:text-dark-warning">{{ $t('transport.grpcServiceNameSlash') }}</span>
  </label>
  <div
    role="switch"
    tabindex="0"
    :aria-checked="!!transport.permit_without_stream"
    :aria-label="$t('transport.grpcPws')"
    class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
    @click="transport.permit_without_stream = !transport.permit_without_stream"
    @keydown.enter.prevent="transport.permit_without_stream = !transport.permit_without_stream"
    @keydown.space.prevent="transport.permit_without_stream = !transport.permit_without_stream"
  >
    <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('transport.grpcPws') }}</span>
    <ToggleSwitch :model-value="!!transport.permit_without_stream" :label="$t('transport.grpcPws')" @update:model-value="transport.permit_without_stream = $event" />
  </div>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.idleTimeout') }} (s)</span>
    <input
      v-model.number="idle_timeout"
      type="number"
      dir="ltr"
      min="1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('transport.pingTimeout') }} (s)</span>
    <input
      v-model.number="ping_timeout"
      type="number"
      dir="ltr"
      min="1"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import { Transport } from '../../types/transport'

// Only the gRPC fields this form reads or writes.
interface GrpcData {
  service_name?: string
  permit_without_stream?: boolean
  idle_timeout?: string
  ping_timeout?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Transport>('transport', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const transport = computed(() => model.value as unknown as GrpcData)

// Clients build the gRPC path from a name with "/" in different ways: the
// lite sing-box client escapes it, Xray reads a leading "/" as a custom path.
// Only another full-gRPC sing-box, such as another panel, matches this server.
const hasSlash = computed(() => (transport.value.service_name ?? '').includes('/'))

const idle_timeout = computed({
  get: (): number | '' => transport.value.idle_timeout ? parseInt(transport.value.idle_timeout.replace('s', '')) : '',
  set: (newValue: number) => { transport.value.idle_timeout = newValue ? newValue + 's' : '' },
})

const ping_timeout = computed({
  get: (): number | '' => transport.value.ping_timeout ? parseInt(transport.value.ping_timeout.replace('s', '')) : '',
  set: (newValue: number) => { transport.value.ping_timeout = newValue ? newValue + 's' : '' },
})
</script>
