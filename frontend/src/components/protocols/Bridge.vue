<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.bridge.interface') }}</span>
    <input
      v-model="interfaceName"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.bridge.bridgeName') }}</span>
    <input
      v-model="bridgeName"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.bridge.tableIndex') }}</span>
    <input
      v-model.number="tableIndex"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.bridge.ruleIndex') }}</span>
    <input
      v-model.number="ruleIndex"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Outbound } from '@/types/outbounds'

// Only the outbound side carries a bridge, so this is the outbound shape.
interface BridgeData {
  interface?: string
  bridge_name?: string
  iproute2_table_index?: number
  iproute2_rule_index?: number
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as BridgeData)

defineProps<{
  direction: 'in' | 'out' | 'out_json'
}>()

const interfaceName = computed({
  get: (): string => data.value.interface ?? '',
  set: (v: string) => { data.value.interface = v.length > 0 ? v : undefined },
})

const bridgeName = computed({
  get: (): string => data.value.bridge_name ?? '',
  set: (v: string) => { data.value.bridge_name = v.length > 0 ? v : undefined },
})

const tableIndex = computed({
  get: (): number => data.value.iproute2_table_index ?? 0,
  set: (v: number) => { data.value.iproute2_table_index = v > 0 ? v : undefined },
})

const ruleIndex = computed({
  get: (): number => data.value.iproute2_rule_index ?? 0,
  set: (v: number) => { data.value.iproute2_rule_index = v > 0 ? v : undefined },
})
</script>
