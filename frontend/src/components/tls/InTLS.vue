<template>
  <div class="self-start rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant px-2.5 py-2 flex items-center justify-between gap-2">
    <div class="flex items-center gap-1.5 shrink-0">
      <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">lock</span>
      <label for="tls-template-select" class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.tls') }}</label>
    </div>
    <select
      id="tls-template-select"
      v-model.number="inbound.tls_id"
      :aria-label="$t('template')"
      class="w-28 px-2 py-1 rounded-md bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option v-for="item in tlsItems" :key="item.value" :value="item.value">{{ item.title }}</option>
    </select>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { i18n } from '@/locales'
import { Inbound } from '@/types/inbounds'
import { Srv } from '@/types/services'

// Inbounds and services both reference a TLS template by id, and that is the
// only field this form touches.
interface TlsTarget {
  tls_id: number
}

// A saved TLS template, as listed in the select.
interface TlsConfig {
  id: number
  name: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Srv>('inbound', { required: true })

// The parent holds a union the template checker cannot follow, so narrow once
// here. The computed returns the same object, so edits still reach the parent.
const inbound = computed(() => model.value as unknown as TlsTarget)

const props = defineProps<{
  tlsConfigs?: TlsConfig[]
}>()

const tlsItems = computed((): { title: string, value: number }[] => {
  return [ { title: i18n.global.t('none'), value: 0 }, ...(props.tlsConfigs?.map((t) => { return { title: t.name, value: t.id } }) ?? [])]
})
</script>
