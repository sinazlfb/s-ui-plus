<template>
  <FormSection icon="tune" title="Warp" ltr>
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

    <template v-if="data.id>0">
      <dl class="flex flex-col divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
        <div class="flex items-center justify-between gap-2 py-2">
          <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Device ID</dt>
          <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.ext.device_id }}</dd>
        </div>
        <div class="flex items-center justify-between gap-2 py-2">
          <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Access Token</dt>
          <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.ext.access_token }}</dd>
        </div>
        <div class="flex items-center justify-between gap-2 py-2">
          <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.privKey') }}</dt>
          <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.private_key }}</dd>
        </div>
        <div class="flex items-center justify-between gap-2 py-2">
          <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.localIp') }}</dt>
          <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.address.join(',') }}</dd>
        </div>
      </dl>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">License Key</span>
        <input
          v-model="data.ext.license_key"
          type="text"
          dir="ltr"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <section class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface p-gutter-md flex flex-col gap-2">
        <div class="flex items-center gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant">
          <span class="material-symbols-outlined text-[18px] text-light-primary dark:text-dark-primary" aria-hidden="true">group</span>
          <h3 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.peer') }}</h3>
        </div>
        <div class="grid grid-cols-12 gap-2">
          <label class="col-span-12 sm:col-span-6 flex flex-col gap-1.5">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.addr') }}</span>
            <input v-model="data.peers[0].address" type="text" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
          </label>
          <label class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</span>
            <input v-model.number="data.peers[0].port" type="number" min="1" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary tabular-nums">
          </label>
        </div>
        <dl class="flex flex-col divide-y divide-light-outline-variant dark:divide-dark-outline-variant">
          <div class="flex items-center justify-between gap-2 py-2">
            <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.pubKey') }}</dt>
            <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.peers[0].public_key }}</dd>
          </div>
          <div class="flex items-center justify-between gap-2 py-2">
            <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.allowedIp') }}</dt>
            <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">{{ data.peers[0].allowed_ips.join(',') }}</dd>
          </div>
          <div class="flex items-center justify-between gap-2 py-2">
            <dt class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">Reserved</dt>
            <dd class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface break-all" dir="ltr">[{{ data.peers[0].reserved.join(',') }}]</dd>
          </div>
        </dl>
      </section>
    </template>

    <div class="grid grid-cols-12 gap-2">
      <label v-if="data.udp_timeout != undefined" class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">UDP Timeout</span>
        <div class="flex items-center min-h-[34px] rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface overflow-hidden focus-within:border-light-primary dark:focus-within:border-dark-primary focus-within:ring-2 focus-within:ring-light-primary dark:focus-within:ring-dark-primary">
          <input v-model.number="udp_timeout" type="number" min="0" dir="ltr" class="flex-1 min-w-0 bg-transparent border-0 text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none">
          <span class="flex items-center px-2.5 py-1.5 border-s border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.m') }}</span>
        </div>
      </label>
      <label v-if="data.workers != undefined" class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.worker') }}</span>
        <input v-model.number="data.workers" type="number" min="1" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary tabular-nums">
      </label>
      <label v-if="data.mtu != undefined" class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">MTU</span>
        <input v-model.number="data.mtu" type="number" min="0" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary tabular-nums">
      </label>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.system"
        :aria-label="$t('types.wg.sysIf')"
        class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.system = !data.system"
        @keydown.enter.prevent="data.system = !data.system"
        @keydown.space.prevent="data.system = !data.system"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.sysIf') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!data.system" :label="$t('types.wg.sysIf')" @update:model-value="data.system = $event" />
      </div>
      <label v-if="data.system" class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.ifName') }}</span>
        <input v-model="ifName" type="text" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
    </div>
  </FormSection>
  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('types.wg.options')"
    width="sm"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 gap-2">
      <div role="switch" tabindex="0" :aria-checked="optionUdp" :aria-label="$t('types.wg.options')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer" @click="optionUdp = !optionUdp" @keydown.enter.prevent="optionUdp = !optionUdp" @keydown.space.prevent="optionUdp = !optionUdp">
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">UDP Timeout</span>
        <ToggleSwitch variant="toggle" :model-value="optionUdp" label="UDP Timeout" @update:model-value="optionUdp = $event" />
      </div>
      <div role="switch" tabindex="0" :aria-checked="optionWorker" :aria-label="$t('types.wg.worker')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer" @click="optionWorker = !optionWorker" @keydown.enter.prevent="optionWorker = !optionWorker" @keydown.space.prevent="optionWorker = !optionWorker">
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.wg.worker') }}</span>
        <ToggleSwitch variant="toggle" :model-value="optionWorker" :label="$t('types.wg.worker')" @update:model-value="optionWorker = $event" />
      </div>
      <div role="switch" tabindex="0" :aria-checked="optionMtu" :aria-label="'MTU'" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer" @click="optionMtu = !optionMtu" @keydown.enter.prevent="optionMtu = !optionMtu" @keydown.space.prevent="optionMtu = !optionMtu">
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">MTU</span>
        <ToggleSwitch variant="toggle" :model-value="optionMtu" label="MTU" @update:model-value="optionMtu = $event" />
      </div>
    </div>
    <template #footer>
      <button type="button" class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn" @click="menu = false">
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, ref } from 'vue'
import { Endpoint } from '@/types/endpoints'

// The Warp-specific bookkeeping the panel keeps alongside the endpoint.
interface WarpExt {
  device_id?: string
  access_token?: string
  license_key?: string
}

// Only the Warp endpoint fields this form reads or writes. The peer block and
// `ext` are filled in by the registration step, so they are read as present.
interface WarpPeer {
  address: string
  port: number
  public_key: string
  allowed_ips: string[]
  reserved: number[]
}

interface WarpData {
  id: number
  ext: WarpExt
  address: string[]
  private_key: string
  peers: WarpPeer[]
  udp_timeout?: string
  workers?: number
  mtu?: number
  system?: boolean
  name?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Endpoint>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as WarpData)

const menu = ref(false)

const optionUdp = computed({
  get: (): boolean => data.value.udp_timeout != undefined,
  set: (v:boolean) => { data.value.udp_timeout = v ? "5m" : undefined },
})

const optionWorker = computed({
  get: (): boolean => data.value.workers != undefined,
  set: (v:boolean) => { data.value.workers = v ? 2 : undefined },
})

const optionMtu = computed({
  get: (): boolean => data.value.mtu != undefined,
  set: (v:boolean) => { data.value.mtu = v ? 1408 : undefined },
})

const ifName = computed({
  get: (): string => data.value.name ?? '',
  set: (v:string) => { data.value.name = v.length > 0 ? v : undefined },
})

const udp_timeout = computed({
  get: (): number => data.value.udp_timeout ? parseInt(data.value.udp_timeout.replace('m','')) : 5,
  set: (v:number) => { data.value.udp_timeout = v > 0 ? v + 'm' : '5m' },
})
</script>
