<template>
  <div
    :class="embedded
      ? 'col-span-full order-5 grid grid-cols-2 sm:grid-cols-4 gap-1.5 items-end'
      : 'col-span-full rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2'"
  >
    <div v-if="!embedded" class="flex items-center gap-1.5">
      <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">hub</span>
      <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.realm') }}</span>
    </div>
    <div :class="embedded ? 'contents' : 'grid grid-cols-2 sm:grid-cols-4 gap-2 items-end'">
      <label class="flex flex-col gap-1 sm:col-span-2">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.realmUrl') }}</span>
        <input
          v-model="data.server_url"
          type="text"
          dir="ltr"
          placeholder="https://realm.example.com"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label v-if="!embedded" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.realmId') }}</span>
        <input
          v-model="data.realm_id"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.token') }}</span>
        <input
          v-model="token"
          type="text"
          dir="ltr"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1 sm:col-span-2">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.stunServers') }} {{ $t('commaSeparated') }}</span>
        <input
          v-model="stun_servers"
          type="text"
          dir="ltr"
          placeholder="stun.l.google.com:19302"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('rule.ipVer') }}</span>
        <select
          :value="ip_version"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="ip_version = Number(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="v in ipVersions" :key="v.value" :value="v.value">{{ v.title }}</option>
        </select>
      </label>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="portMapping"
        :aria-label="$t('types.hy.portMapping')"
        class="col-span-2 min-h-[36px] flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        :class="{ 'opacity-50 cursor-not-allowed': data.ip_version == 6 }"
        @click="data.ip_version != 6 && (portMapping = !portMapping)"
        @keydown.enter.prevent="data.ip_version != 6 && (portMapping = !portMapping)"
        @keydown.space.prevent="data.ip_version != 6 && (portMapping = !portMapping)"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.hy.portMapping') }}</span>
        <ToggleSwitch :model-value="portMapping" :label="$t('types.hy.portMapping')" :disabled="data.ip_version == 6" @update:model-value="portMapping = $event" />
      </div>
      <template v-if="data.port_mapping">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.timeout') }}</span>
          <input
            v-model="portMappingTimeout"
            type="text"
            dir="ltr"
            placeholder="10s"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.hy.lifetime') }}</span>
          <input
            v-model="portMappingLifetime"
            type="text"
            dir="ltr"
            placeholder="10m"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed } from 'vue'
import { i18n } from '@/locales'
import { Hysteria2Realm } from '@/types/outbounds'

// The parent owns the realm object and this component edits it in place.
const data = defineModel<Hysteria2Realm>('data', { required: true })

// Inside the Hysteria2 option rows the realm id sits on the inline row above,
// so the box only adds the rest of the settings beneath it.
withDefaults(defineProps<{
  embedded?: boolean
}>(), {
  embedded: false,
})

const ipVersions = [
  { title: i18n.global.t('all'), value: 0 },
  { title: 'IPv4', value: 4 },
  { title: 'IPv6', value: 6 },
]

const token = computed({
  get: (): string => data.value.token ?? '',
  set: (v: string) => { data.value.token = v.length > 0 ? v : undefined },
})

// sing-box requires the list, so an empty field keeps an empty one.
const stun_servers = computed({
  get: (): string => data.value.stun_servers?.join(',') ?? '',
  set: (v: string) => { data.value.stun_servers = v.split(',').map(s => s.trim()).filter(s => s.length > 0) },
})

// Port mapping needs IPv4, so restricting the realm to IPv6 turns it off.
const ip_version = computed({
  get: (): number => data.value.ip_version ?? 0,
  set: (v: number) => {
    data.value.ip_version = v > 0 ? v as 4 | 6 : undefined
    if (v == 6) delete data.value.port_mapping
  },
})

const portMapping = computed({
  get: (): boolean => data.value.port_mapping?.enabled ?? false,
  set: (v: boolean) => { data.value.port_mapping = v ? { enabled: true } : undefined },
})

const portMappingTimeout = computed({
  get: (): string => data.value.port_mapping?.timeout ?? '',
  set: (v: string) => { if (data.value.port_mapping) data.value.port_mapping.timeout = v.length > 0 ? v : undefined },
})

const portMappingLifetime = computed({
  get: (): string => data.value.port_mapping?.lifetime ?? '',
  set: (v: string) => { if (data.value.port_mapping) data.value.port_mapping.lifetime = v.length > 0 ? v : undefined },
})
</script>
