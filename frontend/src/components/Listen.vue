<template>
  <article class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
    <header class="flex items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">sensors</span>
        <h2 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.listen') }}</h2>
      </div>
      <button
        id="toggle-listen-opts"
        type="button"
        :aria-expanded="menu"
        class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
        @click="menu = !menu"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
        <span>{{ $t('listen.options') }}</span>
      </button>
    </header>

    <div class="grid grid-cols-2 gap-2">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.addr') }}</span>
        <input
          v-model="data.listen"
          type="text"
          dir="ltr"
          placeholder="::"
          required
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.port') }}</span>
        <input
          v-model.number="data.listen_port"
          type="number"
          dir="ltr"
          min="1"
          max="65535"
          required
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>

    <div v-if="menu" class="pt-1.5 border-t border-light-outline-variant dark:border-dark-outline-variant grid grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionDetour"
        :aria-label="$t('listen.detour')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionDetour = !optionDetour"
        @keydown.enter.prevent="optionDetour = !optionDetour"
        @keydown.space.prevent="optionDetour = !optionDetour"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.detour') }}</span>
        <ToggleSwitch :model-value="optionDetour" :label="$t('listen.detour')" @update:model-value="optionDetour = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionTCP"
        :aria-label="$t('listen.tcpOptions')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTCP = !optionTCP"
        @keydown.enter.prevent="optionTCP = !optionTCP"
        @keydown.space.prevent="optionTCP = !optionTCP"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.tcpOptions') }}</span>
        <ToggleSwitch :model-value="optionTCP" :label="$t('listen.tcpOptions')" @update:model-value="optionTCP = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionUDP"
        :aria-label="$t('listen.udpOptions')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUDP = !optionUDP"
        @keydown.enter.prevent="optionUDP = !optionUDP"
        @keydown.space.prevent="optionUDP = !optionUDP"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.udpOptions') }}</span>
        <ToggleSwitch :model-value="optionUDP" :label="$t('listen.udpOptions')" @update:model-value="optionUDP = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="optionTcpKeepAlive"
        :aria-label="$t('listen.tcpKeepAlive')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTcpKeepAlive = !optionTcpKeepAlive"
        @keydown.enter.prevent="optionTcpKeepAlive = !optionTcpKeepAlive"
        @keydown.space.prevent="optionTcpKeepAlive = !optionTcpKeepAlive"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.tcpKeepAlive') }}</span>
        <ToggleSwitch :model-value="optionTcpKeepAlive" :label="$t('listen.tcpKeepAlive')" @update:model-value="optionTcpKeepAlive = $event" />
      </div>
    </div>

    <label v-if="optionDetour" class="flex flex-col gap-1">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('listen.detourText') }}</span>
      <select
        v-model="data.detour"
        class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
        <option v-for="t in inTags" :key="t" :value="t">{{ t }}</option>
      </select>
    </label>

    <div v-if="optionTCP" class="grid grid-cols-2 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.tcp_fast_open"
        aria-label="TCP Fast Open"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.tcp_fast_open = !data.tcp_fast_open"
        @keydown.enter.prevent="data.tcp_fast_open = !data.tcp_fast_open"
        @keydown.space.prevent="data.tcp_fast_open = !data.tcp_fast_open"
      >
        <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">TCP Fast Open</span>
        <ToggleSwitch :model-value="!!data.tcp_fast_open" label="TCP Fast Open" @update:model-value="data.tcp_fast_open = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.tcp_multi_path"
        aria-label="TCP Multi Path"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.tcp_multi_path = !data.tcp_multi_path"
        @keydown.enter.prevent="data.tcp_multi_path = !data.tcp_multi_path"
        @keydown.space.prevent="data.tcp_multi_path = !data.tcp_multi_path"
      >
        <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">TCP Multi Path</span>
        <ToggleSwitch :model-value="!!data.tcp_multi_path" label="TCP Multi Path" @update:model-value="data.tcp_multi_path = $event" />
      </div>
    </div>

    <div v-if="optionUDP" class="grid grid-cols-2 gap-2 items-end">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.udp_fragment"
        aria-label="UDP Fragment"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.udp_fragment = !data.udp_fragment"
        @keydown.enter.prevent="data.udp_fragment = !data.udp_fragment"
        @keydown.space.prevent="data.udp_fragment = !data.udp_fragment"
      >
        <span class="font-mono text-label-sm text-light-on-surface dark:text-dark-on-surface" dir="ltr">UDP Fragment</span>
        <ToggleSwitch :model-value="!!data.udp_fragment" label="UDP Fragment" @update:model-value="data.udp_fragment = $event" />
      </div>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">UDP NAT expiration ({{ $t('date.m') }})</span>
        <input
          v-model.number="udpTimeout"
          type="number"
          dir="ltr"
          min="1"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>

    <div v-if="optionTcpKeepAlive" class="flex flex-col gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!data.disable_tcp_keep_alive"
        :aria-label="$t('listen.disableTcpKeepAlive')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="data.disable_tcp_keep_alive = !data.disable_tcp_keep_alive"
        @keydown.enter.prevent="data.disable_tcp_keep_alive = !data.disable_tcp_keep_alive"
        @keydown.space.prevent="data.disable_tcp_keep_alive = !data.disable_tcp_keep_alive"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.disableTcpKeepAlive') }}</span>
        <ToggleSwitch :model-value="!!data.disable_tcp_keep_alive" :label="$t('listen.disableTcpKeepAlive')" @update:model-value="data.disable_tcp_keep_alive = $event" />
      </div>
      <div class="grid grid-cols-2 gap-2">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('listen.tcpKeepAlive') }}</span>
          <input
            v-model="data.tcp_keep_alive"
            type="text"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('listen.tcpKeepAliveInterval') }}</span>
          <input
            v-model="data.tcp_keep_alive_interval"
            type="text"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import ToggleSwitch from './ToggleSwitch.vue'
import { Inbound } from '@/types/inbounds'
import { Srv } from '@/types/services'

// The listen options this form edits. sing-box flattens them into whatever
// carries them, and an option that is switched off leaves no trace.
interface ListenData {
  listen: string
  listen_port: number
  detour?: string
  tcp_fast_open?: boolean
  tcp_multi_path?: boolean
  udp_fragment?: boolean
  udp_timeout?: string
  disable_tcp_keep_alive?: boolean
  tcp_keep_alive?: string
  tcp_keep_alive_interval?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Inbound | Srv>('data', { required: true })

// The parent holds a union and picks this component with a v-if, which the
// template checker cannot follow, so narrow once here. The computed returns the
// same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as ListenData)

// Destructured so the name does not collide with the v-menu activator slot.
const { inTags } = defineProps<{
  inTags: string[]
}>()

const menu = ref(false)

const udpTimeout = computed({
  get: (): number => data.value.udp_timeout ? parseInt(data.value.udp_timeout.replace('m', '')) : 5,
  set: (newValue: number) => { data.value.udp_timeout = newValue > 0 ? newValue + 'm' : '5m' },
})

const optionTCP = computed({
  get: (): boolean => {
    return data.value.tcp_fast_open != undefined &&
           data.value.tcp_multi_path != undefined
  },
  set: (v: boolean) => {
    data.value.tcp_fast_open = v ? false : undefined
    data.value.tcp_multi_path = v ? false : undefined
  },
})

const optionUDP = computed({
  get: (): boolean => {
    return data.value.udp_fragment != undefined &&
           data.value.udp_timeout != undefined
  },
  set: (v: boolean) => {
    data.value.udp_fragment = v ? false : undefined
    data.value.udp_timeout = v ? '5m' : undefined
  },
})

const optionDetour = computed({
  get: (): boolean => data.value.detour != undefined,
  set: (v: boolean) => { data.value.detour = v ? inTags[0] ?? '' : undefined },
})

const optionTcpKeepAlive = computed({
  get: (): boolean => {
    return data.value.disable_tcp_keep_alive != undefined ||
           data.value.tcp_keep_alive != undefined ||
           data.value.tcp_keep_alive_interval != undefined
  },
  set: (v: boolean) => {
    if (v) {
      data.value.tcp_keep_alive = '5m'
      data.value.tcp_keep_alive_interval = '75s'
    } else {
      delete data.value.disable_tcp_keep_alive
      delete data.value.tcp_keep_alive
      delete data.value.tcp_keep_alive_interval
    }
  },
})
</script>
