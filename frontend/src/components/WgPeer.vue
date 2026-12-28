<template>
  <div class="grid grid-cols-12 gap-gutter-md">
    <div class="col-span-12 sm:col-span-8">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.privKey') }}</span>
        <div class="relative">
          <input
            v-model="privateKey"
            class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
          >
          <button
            type="button"
            :aria-label="$t('types.wg.privKey')"
            :title="$t('types.wg.privKey')"
            class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
            @click="refreshKey"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">vpn_key</span>
          </button>
        </div>
      </label>
    </div>
    <div class="col-span-12 sm:col-span-8">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.pubKey') }}</span>
        <input
          v-model="publicKey"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
    <div class="col-span-12 sm:col-span-8">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.psk') }}</span>
        <input
          v-model="data.pre_shared_key"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
  </div>
  <div class="grid grid-cols-12 gap-gutter-md">
    <div class="col-span-12 sm:col-span-6 md:col-span-4">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.addr') }}</span>
        <input
          v-model="address"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
    <div class="col-span-12 sm:col-span-6 md:col-span-4">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</span>
        <input
          v-model.number="port"
          type="number"
          min="0"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
    <div class="col-span-12 sm:col-span-6 md:col-span-4">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">KeepAlive</span>
        <div class="flex items-center h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low overflow-hidden focus-within:border-light-primary dark:focus-within:border-dark-primary focus-within:ring-2 focus-within:ring-light-primary dark:focus-within:ring-dark-primary">
          <input
            v-model.number="keepAlive"
            type="number"
            min="0"
            class="h-full flex-1 min-w-0 bg-transparent border-0 text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-3 py-0 focus:outline-none"
          >
          <span class="h-full flex items-center px-3 border-s border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.s') }}</span>
        </div>
      </label>
    </div>
  </div>
  <div class="grid grid-cols-12 gap-gutter-md">
    <div class="col-span-12 sm:col-span-6">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.allowedIp') + ' ' + $t('commaSeparated') }}</span>
        <input
          v-model="allowed_ips"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
    <div class="col-span-12 sm:col-span-6">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ 'Reserved ' + $t('commaSeparated') }}</span>
        <input
          v-model="reserved"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { WgPeer } from '@/types/endpoints'

// One entry of the panel's own key store, which keeps the private key beside
// the public key sing-box is configured with.
interface WgKey {
  public_key: string
  private_key: string
}

// The panel-only extras carried beside the endpoint's sing-box options.
interface WgExt {
  keys: WgKey[]
}

// The peer fields this form edits. Emptying one removes it rather than writing
// an empty value, so each is optional here.
interface PeerData {
  address?: string
  port?: number
  public_key: string
  pre_shared_key?: string
  allowed_ips?: string[]
  persistent_keepalive_interval?: number
  reserved?: number[]
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<WgPeer>('data', { required: true })

// An emptied field is removed, which the declared peer shape does not allow,
// so narrow once here. The computed returns the same object, so edits still
// reach the parent.
const data = computed(() => model.value as unknown as PeerData)

const props = defineProps<{
  ext?: WgExt
}>()

const emit = defineEmits<{
  refreshPeerKey: []
}>()

const allowed_ips = computed({
  get: () => data.value.allowed_ips?.join(','),
  set: (v: string) => { data.value.allowed_ips = v.length > 0 ? v.split(',') : undefined },
})

const reserved = computed({
  get: () => data.value.reserved?.join(','),
  set: (v: string) => {
    if (!v.endsWith(',')) {
      data.value.reserved = v.length > 0 ? v.split(',').map(str => parseInt(str, 10)) : undefined
    }
  },
})

const address = computed({
  get: () => data.value.address,
  set: (v: string) => { data.value.address = v.length > 0 ? v : undefined },
})

const port = computed({
  get: () => data.value.port,
  set: (v: number) => { data.value.port = v > 0 ? v : undefined },
})

const keepAlive = computed({
  get: () => data.value.persistent_keepalive_interval ?? 0,
  set: (v: number) => { data.value.persistent_keepalive_interval = v > 0 ? v : undefined },
})

// The private key lives in the endpoint's key store, found by the public key
// the peer is configured with.
const privateKey = computed({
  get: (): string => {
    const keys = props.ext?.keys ?? []
    const indexKeys = keys.findIndex(key => key.public_key == data.value.public_key)
    return indexKeys > -1 ? keys[indexKeys].private_key : ''
  },
  set: (v: string) => {
    const keys = props.ext?.keys ?? []
    const indexKeys = keys.findIndex(key => key.public_key == data.value.public_key)
    // The getter above already allows for a peer the key store does not know,
    // such as one added outside the panel. There is nowhere to put a private
    // key for it, so do not write one rather than throwing on keys[-1].
    if (indexKeys > -1) keys[indexKeys].private_key = v
  },
})

const publicKey = computed({
  get: () => data.value.public_key,
  set: (v: string) => {
    const keys = props.ext?.keys ?? []
    const indexKeys = keys.findIndex(key => key.public_key == data.value.public_key)
    // Same as above: a peer the key store does not know still gets its own
    // public key updated, there is just no stored pair to keep in step.
    if (indexKeys > -1) keys[indexKeys].public_key = v
    data.value.public_key = v
  },
})

function refreshKey() {
  emit('refreshPeerKey')
}
</script>
