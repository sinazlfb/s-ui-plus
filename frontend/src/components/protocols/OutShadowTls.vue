<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('version') }}</span>
    <select
      v-model="version"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option v-for="v in versions" :key="v" :value="v">{{ v }}</option>
    </select>
  </label>
  <label v-if="data.version != undefined && data.version > 1" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
    <input
      v-model="data.password"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Outbound } from '@/types/outbounds'

// Outbound ShadowTLS: v1 carries no password, v2 and v3 do.
interface ShadowTlsData {
  version?: number
  password?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Outbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as ShadowTlsData)

const versions = [1, 2, 3]

const version = computed({
  get: (): number => data.value.version ?? 3,
  set: (v: number) => {
    const next = Number(v)
    data.value.version = next as ShadowTlsData['version']
    if (next == 1) {
      delete data.value.password
    } else if (data.value.password === undefined) {
      data.value.password = ""
    }
  },
})
</script>
