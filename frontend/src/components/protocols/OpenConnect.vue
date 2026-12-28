<template>
  <FormSection icon="tune" title="OpenConnect" ltr>

    <template #actions>
      <button
        type="button"
        :aria-label="$t('types.openconnect.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="menu = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('types.openconnect.options') }}</span>
      </button>
    </template>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.server') }}</span>
          <input
            v-model="data.server"
            placeholder="vpn.example.com"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.flavor') }}</span>
          <select
            v-model="data.flavor"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in flavors" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>
      </div>
    </div>
    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.un') }}</span>
          <div class="relative">
            <input
              v-model="data.username"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('types.un')"
              :title="$t('types.un')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="delete data.username"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">settings</span>
            </button>
          </div>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
          <div class="relative">
            <input
              v-model="data.password"
              :type="showPassword ? 'text' : 'password'"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('types.pw')"
              :title="$t('types.pw')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="genPassword"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
            </button>
            <button
              type="button"
              :aria-label="$t('types.pw')"
              :title="$t('types.pw')"
              class="absolute end-19 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="delete data.password"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">settings</span>
            </button>
          </div>
        </label>
      </div>
    </div>
    <div v-if="optionCookie" class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.cookie') }}</span>
          <input
            v-model="data.cookie"
            type="password"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-if="optionAuthGroup || optionName || optionMtu || optionUdpTimeout" class="grid grid-cols-12 gap-2">
      <div v-if="optionAuthGroup" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.authGroup') }}</span>
          <input
            v-model="data.auth_group"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="optionName" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.interfaceName') }}</span>
          <input
            v-model="data.name"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="optionMtu" class="col-span-12 sm:col-span-6 md:col-span-4">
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
      <div v-if="optionUdpTimeout" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.udpTimeout') }}</span>
          <input
            v-model="data.udp_timeout"
            placeholder="5m"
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
          :aria-label="$t('types.openconnect.system')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.system = !data.system"
          @keydown.enter.prevent="data.system = !data.system"
          @keydown.space.prevent="data.system = !data.system"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.system') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.system" :label="$t('types.openconnect.system')" @update:model-value="data.system = $event" />
        </div>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.no_udp"
          :aria-label="$t('types.openconnect.noUdp')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.no_udp = !data.no_udp"
          @keydown.enter.prevent="data.no_udp = !data.no_udp"
          @keydown.space.prevent="data.no_udp = !data.no_udp"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.noUdp') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.no_udp" :label="$t('types.openconnect.noUdp')" @update:model-value="data.no_udp = $event" />
        </div>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.ipv6_disabled"
          :aria-label="$t('types.openconnect.ipv6Disabled')"
          class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.ipv6_disabled = !data.ipv6_disabled"
          @keydown.enter.prevent="data.ipv6_disabled = !data.ipv6_disabled"
          @keydown.space.prevent="data.ipv6_disabled = !data.ipv6_disabled"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.ipv6Disabled') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.ipv6_disabled" :label="$t('types.openconnect.ipv6Disabled')" @update:model-value="data.ipv6_disabled = $event" />
        </div>
      </div>
    </div>  </FormSection>
  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('types.openconnect.options')"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAuthGroup"
        :aria-label="$t('types.openconnect.authGroup')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAuthGroup = !optionAuthGroup"
        @keydown.enter.prevent="optionAuthGroup = !optionAuthGroup"
        @keydown.space.prevent="optionAuthGroup = !optionAuthGroup"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.authGroup') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAuthGroup" :label="$t('types.openconnect.authGroup')" @update:model-value="optionAuthGroup = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionCookie"
        :aria-label="$t('types.openconnect.cookie')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionCookie = !optionCookie"
        @keydown.enter.prevent="optionCookie = !optionCookie"
        @keydown.space.prevent="optionCookie = !optionCookie"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.cookie') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionCookie" :label="$t('types.openconnect.cookie')" @update:model-value="optionCookie = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionName"
        :aria-label="$t('types.openconnect.interfaceName')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionName = !optionName"
        @keydown.enter.prevent="optionName = !optionName"
        @keydown.space.prevent="optionName = !optionName"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.interfaceName') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionName" :label="$t('types.openconnect.interfaceName')" @update:model-value="optionName = $event" />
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
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionUdpTimeout"
        :aria-label="$t('types.openconnect.udpTimeout')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUdpTimeout = !optionUdpTimeout"
        @keydown.enter.prevent="optionUdpTimeout = !optionUdpTimeout"
        @keydown.space.prevent="optionUdpTimeout = !optionUdpTimeout"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.udpTimeout') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionUdpTimeout" :label="$t('types.openconnect.udpTimeout')" @update:model-value="optionUdpTimeout = $event" />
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
import { computed, ref } from 'vue'
import { Endpoint } from '@/types/endpoints'
import RandomUtil from '@/plugins/randomUtil'

// Only the OpenConnect endpoint fields this form edits.
interface OpenConnectData {
  server: string
  flavor?: 'anyconnect' | 'gp' | 'fortinet' | 'f5' | 'pulse' | 'nc'
  name?: string
  username?: string
  password?: string
  auth_group?: string
  cookie?: string
  mtu?: number
  udp_timeout?: string
  system?: boolean
  no_udp?: boolean
  ipv6_disabled?: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Endpoint>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as OpenConnectData)

const flavors = [
  { title: 'Cisco AnyConnect', value: 'anyconnect' },
  { title: 'Palo Alto GlobalProtect', value: 'gp' },
  { title: 'Fortinet', value: 'fortinet' },
  { title: 'F5 BIG-IP', value: 'f5' },
  { title: 'Juniper Pulse', value: 'pulse' },
  { title: 'Junos Network Connect', value: 'nc' },
]

const menu = ref(false)

// A typed-in password stays masked, but a generated one is shown, since it
// still has to be copied to the account on the server.
const showPassword = ref(false)

const genPassword = () => {
  data.value.password = RandomUtil.randomSeq(16)
  showPassword.value = true
}

// Optional fields stay out of the form, and out of the saved config, until
// switched on from the options menu.
const optionAuthGroup = computed({
  get: (): boolean => data.value.auth_group !== undefined,
  set: (v: boolean) => {
    if (v) data.value.auth_group = ''
    else delete data.value.auth_group
  },
})

const optionCookie = computed({
  get: (): boolean => data.value.cookie !== undefined,
  set: (v: boolean) => {
    if (v) data.value.cookie = ''
    else delete data.value.cookie
  },
})

const optionName = computed({
  get: (): boolean => data.value.name !== undefined,
  set: (v: boolean) => {
    if (v) data.value.name = ''
    else delete data.value.name
  },
})

const optionMtu = computed({
  get: (): boolean => data.value.mtu !== undefined,
  set: (v: boolean) => {
    if (v) data.value.mtu = 1500
    else delete data.value.mtu
  },
})

const optionUdpTimeout = computed({
  get: (): boolean => data.value.udp_timeout !== undefined,
  set: (v: boolean) => {
    if (v) data.value.udp_timeout = '5m'
    else delete data.value.udp_timeout
  },
})
</script>
