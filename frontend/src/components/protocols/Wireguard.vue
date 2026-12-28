<template>
  <FormSection icon="tune" title="Wireguard" ltr>

    <template #actions>
      <button
        type="button"
        :aria-label="$t('types.wg.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="menu = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('types.wg.options') }}</span>
      </button>
    </template>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.privKey') }}</span>
          <div class="relative">
            <input
              v-model="data.private_key"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('types.wg.privKey')"
              :title="$t('types.wg.privKey')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="newKey()"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">vpn_key</span>
            </button>
          </div>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.pubKey') }}</span>
          <div class="relative">
            <input
              v-model="public_key"
              readonly
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('tls.pubKey')"
              :title="$t('tls.pubKey')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="getWgPubKey()"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
            </button>
          </div>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.localIp') + ' ' + $t('commaSeparated') }}</span>
          <input
            v-model="address"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.port') }}</span>
          <input
            v-model="listenPort"
            type="number"
            min="0"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="data.udp_timeout != undefined" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP Timeout</span>
          <div class="flex items-center min-h-[34px] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface overflow-hidden focus-within:border-light-primary dark:focus-within:border-dark-primary focus-within:ring-2 focus-within:ring-light-primary dark:focus-within:ring-dark-primary">
            <input
              v-model.number="udp_timeout"
              type="number"
              min="0"
              class="flex-1 min-w-0 bg-transparent border-0 text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none"
            >
            <span class="flex items-center px-2.5 py-1.5 border-s border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.m') }}</span>
          </div>
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div v-if="data.workers != undefined" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.worker') }}</span>
          <input
            v-model.number="data.workers"
            type="number"
            min="1"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="data.mtu != undefined" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">MTU</span>
          <input
            v-model.number="data.mtu"
            type="number"
            min="0"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.server') }}</span>
          <input
            v-model="data.ext.server"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-8">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.title') + ' ' + $t('commaSeparated') }}</span>
          <input
            v-model="data.ext.dns"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.system"
          :aria-label="$t('types.wg.sysIf')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.system = !data.system"
          @keydown.enter.prevent="data.system = !data.system"
          @keydown.space.prevent="data.system = !data.system"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.sysIf') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.system" :label="$t('types.wg.sysIf')" @update:model-value="data.system = $event" />
        </div>
      </div>
      <div v-if="data.system" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.ifName') }}</span>
          <input
            v-model="ifName"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>  </FormSection>
  <section v-if="data.peers != undefined" class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-gutter-md flex flex-col gap-2">
    <div class="flex items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant">
      <div class="flex items-center gap-2 min-w-0">
        <span class="material-symbols-outlined text-[18px] text-light-primary dark:text-dark-primary" aria-hidden="true">group</span>
        <h3 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.peers') }}</h3>
      </div>
      <button
        type="button"
        :aria-label="$t('actions.add')"
        :title="$t('actions.add')"
        class="inline-flex items-center justify-center w-8 h-8 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:border-light-primary dark:hover:border-dark-primary transition-colors cursor-pointer"
        @click="addPeer"
      >
        <span class="material-symbols-outlined text-[18px]" aria-hidden="true">add</span>
      </button>
    </div>
    <div
      v-for="(p, index) in data.peers"
      :key="index"
      class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface p-gutter-md flex flex-col gap-2"
    >
      <div class="flex items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant">
        <h4 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.peer') + ' ' + (Number(index)+1) }}</h4>
        <button
          type="button"
          :aria-label="$t('actions.del') + ' ' + $t('types.wg.peer') + ' ' + (Number(index)+1)"
          :title="$t('actions.del')"
          class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container transition-colors cursor-pointer"
          @click="delPeer(Number(index))"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">delete</span>
        </button>
      </div>
      <Peer
        :data="p"
        :ext="data.ext"
        @refresh-peer-key="refreshPeerKey(index)"
      />
    </div>
  </section>

  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('types.wg.options')"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionUdp"
        :aria-label="'UDP Timeout'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUdp = !optionUdp"
        @keydown.enter.prevent="optionUdp = !optionUdp"
        @keydown.space.prevent="optionUdp = !optionUdp"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">UDP Timeout</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionUdp" :label="'UDP Timeout'" @update:model-value="optionUdp = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionWorker"
        :aria-label="$t('types.wg.worker')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionWorker = !optionWorker"
        @keydown.enter.prevent="optionWorker = !optionWorker"
        @keydown.space.prevent="optionWorker = !optionWorker"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.worker') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionWorker" :label="$t('types.wg.worker')" @update:model-value="optionWorker = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionMtu"
        :aria-label="'MTU'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionMtu = !optionMtu"
        @keydown.enter.prevent="optionMtu = !optionMtu"
        @keydown.space.prevent="optionMtu = !optionMtu"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">MTU</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionMtu" :label="'MTU'" @update:model-value="optionMtu = $event" />
      </div>
    </div>
    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="menu = false"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </ModalShell>

</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { ref, computed } from 'vue'
import Peer from '@/components/WgPeer.vue'
import { Endpoint, WgPeer } from '@/types/endpoints'

// The panel-only extras carried beside the endpoint's sing-box options: the
// public key derived from the private one, the key store the peers read their
// private keys from, and the hints handed to the generated client config.
interface WgExt {
  public_key?: string
  server?: string
  dns?: string
  keys: { public_key: string, private_key: string }[]
}

// The WireGuard endpoint this form edits. An option that is switched off is
// removed rather than written out, so those fields are optional here.
interface WireguardData {
  private_key: string
  listen_port: number
  address?: string[]
  name?: string
  system?: boolean
  mtu?: number
  workers?: number
  udp_timeout?: string
  peers?: WgPeer[]
  ext: WgExt
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Endpoint>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as WireguardData)

const emit = defineEmits<{
  newWgKey: []
  getWgPubKey: [privKey: string]
  addPeer: []
  delPeer: [id: number]
  refreshPeerKey: [id: number]
}>()

const menu = ref(false)

const optionUdp = computed({
  get: (): boolean => data.value.udp_timeout != undefined,
  set: (v: boolean) => { data.value.udp_timeout = v ? "5m" : undefined },
})

const optionWorker = computed({
  get: (): boolean => data.value.workers != undefined,
  set: (v: boolean) => { data.value.workers = v ? 2 : undefined },
})

const optionMtu = computed({
  get: (): boolean => data.value.mtu != undefined,
  set: (v: boolean) => { data.value.mtu = v ? 1408 : undefined },
})

const ifName = computed({
  get: () => data.value.name ?? '',
  set: (v: string) => { data.value.name = v.length > 0 ? v : undefined },
})

const listenPort = computed({
  get: () => data.value.listen_port > 0 ? data.value.listen_port : '',
  set: (v: number | string) => {
    const port = Number(v)
    data.value.listen_port = Number.isInteger(port) && port > 0 ? port : 0
  },
})

const address = computed({
  get: () => data.value.address?.join(','),
  set: (v: string) => { data.value.address = v.length > 0 ? v.split(',') : undefined },
})

const udp_timeout = computed({
  get: () => data.value.udp_timeout ? parseInt(data.value.udp_timeout.replace('m', '')) : 5,
  set: (v: number) => { data.value.udp_timeout = v > 0 ? v + 'm' : '5m' },
})

const public_key = computed({
  get: () => data.value.ext?.public_key ?? '',
  set: (v: string) => { data.value.ext.public_key = v },
})

function addPeer() {
  emit('addPeer')
}

function delPeer(id: number) {
  emit('delPeer', id)
}

function refreshPeerKey(id: number) {
  emit('refreshPeerKey', id)
}

function newKey() {
  emit('newWgKey')
}

function getWgPubKey() {
  const privKey = data.value.private_key
  if (privKey.length == 0) return
  emit('getWgPubKey', privKey)
}
</script>
