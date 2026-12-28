<template>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('version') }}</span>
    <select
      :value="version"
      dir="ltr"
      data-digits="latin"
      :disabled="data.id > 0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface disabled:opacity-55 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      @change="version = Number(($event.target as HTMLSelectElement).value) as 1 | 2 | 3"
    >
      <option v-for="v in [1,2,3]" :key="v" :value="v">{{ v }}</option>
    </select>
  </label>
  <label v-if="data.password != undefined" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
    <input
      v-model="data.password"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label v-if="data.wildcard_sni != undefined" class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Wildcard SNI</span>
    <select
      v-model="wildcardSni"
      dir="ltr"
      data-digits="latin"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
      <option value="">-</option>
      <option value="off">off</option>
      <option value="authed">authed</option>
      <option value="all">all</option>
    </select>
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.shdwTls.hs') }}</span>
    <input
      v-model="data.handshake.server"
      type="text"
      dir="ltr"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <label class="flex flex-col gap-1">
    <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</span>
    <input
      v-model.number="server_port"
      type="number"
      dir="ltr"
      min="0"
      class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
    >
  </label>
  <div class="col-span-full">
    <Dial :dial="data.handshake" />
  </div>
  <template v-if="data.handshake_for_server_name != undefined">
    <label class="flex flex-col gap-1 sm:col-span-2">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.shdwTls.addHS') }}</span>
      <div class="flex items-center gap-1">
        <input
          v-model="handshake_server"
          type="text"
          dir="ltr"
          class="w-full min-w-0 px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
        <button
          type="button"
          :aria-label="$t('actions.add')"
          :title="$t('actions.add')"
          :disabled="handshake_server == ''"
          class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center transition-colors cursor-pointer"
          @click="addHandshakeServer()"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        </button>
      </div>
    </label>
    <div
      v-for="(value, key) in data.handshake_for_server_name"
      :key="key"
      class="col-span-full rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex flex-col gap-2"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface truncate" dir="ltr">{{ key }}</span>
        <button
          type="button"
          :aria-label="$t('actions.del')"
          :title="$t('actions.del')"
          class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
          @click="data.handshake_for_server_name ? delete data.handshake_for_server_name[key] : null"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
        </button>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 items-end">
        <label class="flex flex-col gap-1 sm:col-span-2">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.shdwTls.hs') }}</span>
          <input
            v-model="value.server"
            type="text"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</span>
          <input
            v-model.number="value.server_port"
            type="number"
            dir="ltr"
            min="0"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <Dial :dial="value" />
    </div>
  </template>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Inbound } from '@/types/inbounds'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '../Dial.vue'

// The default handshake target and the per-SNI overrides share this shape;
// both are filled in by hand, so they start out empty.
interface ShadowTlsHandshake {
  server?: string
  server_port?: number
}

// Only the ShadowTLS inbound fields this form reads or writes. Which of the
// optional ones apply depends on the version, and the setter below adds and
// removes them as the version changes.
interface ShadowTlsData {
  id: number
  version: 1 | 2 | 3
  password?: string
  handshake: ShadowTlsHandshake
  handshake_for_server_name?: Record<string, ShadowTlsHandshake>
  wildcard_sni?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as ShadowTlsData)

const handshake_server = ref('')

const wildcardSni = computed({
  get: (): string => data.value.wildcard_sni ?? '',
  set: (v: string) => { data.value.wildcard_sni = v.length > 0 ? v : undefined },
})

const version = computed({
  get: (): 1 | 2 | 3 => data.value.version,
  set: (newValue: 1 | 2 | 3) => {
    switch (newValue) {
    case 1:
      delete data.value.password
      delete data.value.handshake_for_server_name
      delete data.value.wildcard_sni
      break
    case 2:
      if (!data.value.password) {
        data.value.password = RandomUtil.randomSeq(16)
      }
      if (!data.value.handshake_for_server_name) {
        data.value.handshake_for_server_name = {}
      }
      delete data.value.wildcard_sni
      break
    case 3:
      delete data.value.password
      if (!data.value.handshake_for_server_name) {
        data.value.handshake_for_server_name = {}
      }
      if (!data.value.wildcard_sni) {
        data.value.wildcard_sni = ""
      }
      break
    }
    data.value.version = newValue
  },
})

const server_port = computed({
  get: (): number => data.value.handshake.server_port ? data.value.handshake.server_port : 443,
  // v-model.number hands back the raw string whenever it cannot be parsed.
  set: (newValue: string | number) => {
    data.value.handshake.server_port = (typeof newValue === 'string' && newValue.length == 0) || newValue == 0 ? 443 : parseInt(String(newValue))
  },
})

// normalise fields for the current version once, instead of inside the getter
version.value = data.value.version

onMounted(() => {
  version.value = data.value.version
})

function addHandshakeServer() {
  const servers = data.value.handshake_for_server_name ??= {}
  servers[handshake_server.value] = {}
  // Clear the input field after adding the server
  handshake_server.value = ''
}
</script>
