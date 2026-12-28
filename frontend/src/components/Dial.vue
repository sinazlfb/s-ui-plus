<template>
  <article class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
    <header class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">swap_horiz</span>
        <h2 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.dial') }}</h2>
      </div>
      <button
        type="button"
        :aria-expanded="menu"
        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
        @click="menu = !menu"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
        <span>{{ $t('dial.options') }}</span>
      </button>
    </header>

    <!-- Fields of the dial options the switches below turn on -->
    <div
      v-if="optionDetour || optionBind || optionIPV4 || optionIPV6 || optionRM || optionCT || optionDR"
      class="grid grid-cols-1 sm:grid-cols-2 gap-2"
    >
      <label v-if="optionDetour" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.detourText') }}</span>
        <select v-model="dial.detour" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
          <option v-for="t in outTags" :key="t" :value="t">{{ t }}</option>
        </select>
      </label>
      <label v-if="optionBind" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.bindIf') }}</span>
        <input v-model="dial.bind_interface" type="text" dir="ltr" placeholder="eth0" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
      <label v-if="optionIPV4" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.bindIp4') }}</span>
        <input v-model="dial.inet4_bind_address" type="text" dir="ltr" placeholder="0.0.0.0" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
      <label v-if="optionIPV6" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.bindIp6') }}</span>
        <input v-model="dial.inet6_bind_address" type="text" dir="ltr" placeholder="::" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
      <label v-if="optionRM" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Linux Routing Mark</span>
        <input v-model.number="routingMark" type="number" dir="ltr" min="0" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary tabular-nums">
      </label>
      <label v-if="optionCT" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.connTimeout') }} ({{ $t('date.s') }})</span>
        <input v-model.number="connectTimeout" type="number" dir="ltr" min="1" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary tabular-nums">
      </label>
      <label v-if="optionDR" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.domainResolver') }}</span>
        <select v-model="dial.domain_resolver" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
          <option v-for="t in dnsTags" :key="t" :value="t">{{ t }}</option>
        </select>
      </label>
    </div>

    <div
      v-if="optionBindNoPort || optionRA || optionTCP || optionUDP || optionTcpKeepAlive"
      class="grid grid-cols-1 sm:grid-cols-2 gap-2"
    >
      <div
        v-if="optionBindNoPort"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.bind_address_no_port"
        :aria-label="$t('dial.bindNoPort')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.bind_address_no_port = !dial.bind_address_no_port"
        @keydown.enter.prevent="dial.bind_address_no_port = !dial.bind_address_no_port"
        @keydown.space.prevent="dial.bind_address_no_port = !dial.bind_address_no_port"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.bindNoPort') }}</span>
        <ToggleSwitch :model-value="!!dial.bind_address_no_port" :label="$t('dial.bindNoPort')" @update:model-value="dial.bind_address_no_port = $event" />
      </div>
      <div
        v-if="optionRA"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.reuse_addr"
        :aria-label="$t('dial.reuseAddr')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.reuse_addr = !dial.reuse_addr"
        @keydown.enter.prevent="dial.reuse_addr = !dial.reuse_addr"
        @keydown.space.prevent="dial.reuse_addr = !dial.reuse_addr"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.reuseAddr') }}</span>
        <ToggleSwitch :model-value="!!dial.reuse_addr" :label="$t('dial.reuseAddr')" @update:model-value="dial.reuse_addr = $event" />
      </div>
      <div
        v-if="optionTCP"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.tcp_fast_open"
        :aria-label="'TCP Fast Open'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.tcp_fast_open = !dial.tcp_fast_open"
        @keydown.enter.prevent="dial.tcp_fast_open = !dial.tcp_fast_open"
        @keydown.space.prevent="dial.tcp_fast_open = !dial.tcp_fast_open"
      >
        <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface">{{ 'TCP Fast Open' }}</span>
        <ToggleSwitch :model-value="!!dial.tcp_fast_open" :label="'TCP Fast Open'" @update:model-value="dial.tcp_fast_open = $event" />
      </div>
      <div
        v-if="optionTCP"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.tcp_multi_path"
        :aria-label="'TCP Multi Path'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.tcp_multi_path = !dial.tcp_multi_path"
        @keydown.enter.prevent="dial.tcp_multi_path = !dial.tcp_multi_path"
        @keydown.space.prevent="dial.tcp_multi_path = !dial.tcp_multi_path"
      >
        <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface">{{ 'TCP Multi Path' }}</span>
        <ToggleSwitch :model-value="!!dial.tcp_multi_path" :label="'TCP Multi Path'" @update:model-value="dial.tcp_multi_path = $event" />
      </div>
      <div
        v-if="optionUDP"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.udp_fragment"
        :aria-label="'UDP Fragment'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.udp_fragment = !dial.udp_fragment"
        @keydown.enter.prevent="dial.udp_fragment = !dial.udp_fragment"
        @keydown.space.prevent="dial.udp_fragment = !dial.udp_fragment"
      >
        <span class="font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface">{{ 'UDP Fragment' }}</span>
        <ToggleSwitch :model-value="!!dial.udp_fragment" :label="'UDP Fragment'" @update:model-value="dial.udp_fragment = $event" />
      </div>
      <div
        v-if="optionTcpKeepAlive"
        role="switch"
        tabindex="0"
        :aria-checked="!!dial.disable_tcp_keep_alive"
        :aria-label="$t('dial.disableTcpKeepAlive')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="dial.disable_tcp_keep_alive = !dial.disable_tcp_keep_alive"
        @keydown.enter.prevent="dial.disable_tcp_keep_alive = !dial.disable_tcp_keep_alive"
        @keydown.space.prevent="dial.disable_tcp_keep_alive = !dial.disable_tcp_keep_alive"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.disableTcpKeepAlive') }}</span>
        <ToggleSwitch :model-value="!!dial.disable_tcp_keep_alive" :label="$t('dial.disableTcpKeepAlive')" @update:model-value="dial.disable_tcp_keep_alive = $event" />
      </div>
    </div>

    <div v-if="optionTcpKeepAlive" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.tcpKeepAlive') }}</span>
        <input v-model="dial.tcp_keep_alive" type="text" dir="ltr" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dial.tcpKeepAliveInterval') }}</span>
        <input v-model="dial.tcp_keep_alive_interval" type="text" dir="ltr" class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
      </label>
    </div>

    <div
      v-if="menu"
      class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant grid grid-cols-1 sm:grid-cols-2 gap-2"
    >
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionDetour"
        :aria-label="$t('listen.detour')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionDetour = !optionDetour"
        @keydown.enter.prevent="optionDetour = !optionDetour"
        @keydown.space.prevent="optionDetour = !optionDetour"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.detour') }}</span>
        <ToggleSwitch :model-value="optionDetour" :label="$t('listen.detour')" @update:model-value="optionDetour = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionBind"
        :aria-label="$t('dial.bindIf')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionBind = !optionBind"
        @keydown.enter.prevent="optionBind = !optionBind"
        @keydown.space.prevent="optionBind = !optionBind"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.bindIf') }}</span>
        <ToggleSwitch :model-value="optionBind" :label="$t('dial.bindIf')" @update:model-value="optionBind = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionIPV4"
        :aria-label="$t('dial.bindIp4')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionIPV4 = !optionIPV4"
        @keydown.enter.prevent="optionIPV4 = !optionIPV4"
        @keydown.space.prevent="optionIPV4 = !optionIPV4"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.bindIp4') }}</span>
        <ToggleSwitch :model-value="optionIPV4" :label="$t('dial.bindIp4')" @update:model-value="optionIPV4 = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionIPV6"
        :aria-label="$t('dial.bindIp6')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionIPV6 = !optionIPV6"
        @keydown.enter.prevent="optionIPV6 = !optionIPV6"
        @keydown.space.prevent="optionIPV6 = !optionIPV6"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.bindIp6') }}</span>
        <ToggleSwitch :model-value="optionIPV6" :label="$t('dial.bindIp6')" @update:model-value="optionIPV6 = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionBindNoPort"
        :aria-label="$t('dial.bindNoPort')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionBindNoPort = !optionBindNoPort"
        @keydown.enter.prevent="optionBindNoPort = !optionBindNoPort"
        @keydown.space.prevent="optionBindNoPort = !optionBindNoPort"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.bindNoPort') }}</span>
        <ToggleSwitch :model-value="optionBindNoPort" :label="$t('dial.bindNoPort')" @update:model-value="optionBindNoPort = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionRM"
        :aria-label="'Routing Mark'"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionRM = !optionRM"
        @keydown.enter.prevent="optionRM = !optionRM"
        @keydown.space.prevent="optionRM = !optionRM"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ 'Routing Mark' }}</span>
        <ToggleSwitch :model-value="optionRM" :label="'Routing Mark'" @update:model-value="optionRM = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionRA"
        :aria-label="$t('dial.reuseAddr')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionRA = !optionRA"
        @keydown.enter.prevent="optionRA = !optionRA"
        @keydown.space.prevent="optionRA = !optionRA"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.reuseAddr') }}</span>
        <ToggleSwitch :model-value="optionRA" :label="$t('dial.reuseAddr')" @update:model-value="optionRA = $event" />
      </div>
      <div
        v-if="true"
        role="switch"
        tabindex="0"
        :aria-checked="optionTCP"
        :aria-label="$t('listen.tcpOptions')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTCP = !optionTCP"
        @keydown.enter.prevent="optionTCP = !optionTCP"
        @keydown.space.prevent="optionTCP = !optionTCP"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.tcpOptions') }}</span>
        <ToggleSwitch :model-value="optionTCP" :label="$t('listen.tcpOptions')" @update:model-value="optionTCP = $event" />
      </div>
      <div
        v-if="true"
        role="switch"
        tabindex="0"
        :aria-checked="optionUDP"
        :aria-label="$t('listen.udpOptions')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionUDP = !optionUDP"
        @keydown.enter.prevent="optionUDP = !optionUDP"
        @keydown.space.prevent="optionUDP = !optionUDP"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('listen.udpOptions') }}</span>
        <ToggleSwitch :model-value="optionUDP" :label="$t('listen.udpOptions')" @update:model-value="optionUDP = $event" />
      </div>
      <div
        v-if="true"
        role="switch"
        tabindex="0"
        :aria-checked="optionCT"
        :aria-label="$t('dial.connTimeout')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionCT = !optionCT"
        @keydown.enter.prevent="optionCT = !optionCT"
        @keydown.space.prevent="optionCT = !optionCT"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.connTimeout') }}</span>
        <ToggleSwitch :model-value="optionCT" :label="$t('dial.connTimeout')" @update:model-value="optionCT = $event" />
      </div>
      <div
        v-if="true"
        role="switch"
        tabindex="0"
        :aria-checked="optionTcpKeepAlive"
        :aria-label="$t('dial.tcpKeepAlive')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionTcpKeepAlive = !optionTcpKeepAlive"
        @keydown.enter.prevent="optionTcpKeepAlive = !optionTcpKeepAlive"
        @keydown.space.prevent="optionTcpKeepAlive = !optionTcpKeepAlive"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.tcpKeepAlive') }}</span>
        <ToggleSwitch :model-value="optionTcpKeepAlive" :label="$t('dial.tcpKeepAlive')" @update:model-value="optionTcpKeepAlive = $event" />
      </div>
      <div
        v-if="mode != 'client'"
        role="switch"
        tabindex="0"
        :aria-checked="optionDR"
        :aria-label="$t('dial.domainResolver')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionDR = !optionDR"
        @keydown.enter.prevent="optionDR = !optionDR"
        @keydown.space.prevent="optionDR = !optionDR"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dial.domainResolver') }}</span>
        <ToggleSwitch :model-value="optionDR" :label="$t('dial.domainResolver')" @update:model-value="optionDR = $event" />
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, ref } from 'vue'
import Data from '@/store/modules/data'

// The dial options a sing-box object can carry. Only the fields this form
// reads or writes are listed; the object the parent owns holds plenty more.
interface DialOptions {
  detour?: string
  bind_interface?: string
  inet4_bind_address?: string
  inet6_bind_address?: string
  bind_address_no_port?: boolean
  routing_mark?: number
  reuse_addr?: boolean
  connect_timeout?: string
  tcp_fast_open?: boolean
  tcp_multi_path?: boolean
  disable_tcp_keep_alive?: boolean
  tcp_keep_alive?: string
  tcp_keep_alive_interval?: string
  udp_fragment?: boolean
  domain_resolver?: string
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop. Inbounds, outbounds, endpoints, DNS servers,
// NTP and the HTTP clients each bind their own shape here, so the model asks
// only for an object and the narrowing happens below.
const model = defineModel<object>('dial', { required: true })

// Narrow once, since no caller hands over a type the template checker could
// follow. The computed returns the same object, so edits still reach the parent.
const dial = computed(() => model.value as DialOptions)

defineProps<{
  mode?: string
}>()

const menu = ref(false)

const outTags = computed((): string[] => [...(Data().outbounds?.map((o) => o.tag) ?? []), ...(Data().endpoints?.map((e) => e.tag) ?? [])])

const connectTimeout = computed({
  get: (): number => dial.value.connect_timeout ? parseInt(dial.value.connect_timeout.replace('s','')) : 5,
  set: (newValue:number) => { dial.value.connect_timeout = newValue > 0 ? newValue + 's' : '5s' },
})

const routingMark = computed({
  get: (): number => dial.value.routing_mark?? 0,
  set: (newValue:number) => { dial.value.routing_mark = newValue > 0 ? newValue : 0 },
})

const optionDetour = computed({
  get: (): boolean => dial.value.detour != undefined,
  set: (v:boolean) => {
    if (v) dial.value.detour = outTags.value[0]?? ''
    else delete dial.value.detour
  },
})

const optionBind = computed({
  get: (): boolean => dial.value.bind_interface != undefined,
  set: (v:boolean) => {
    if (v) dial.value.bind_interface = ''
    else delete dial.value.bind_interface
  },
})

const optionIPV4 = computed({
  get: (): boolean => dial.value.inet4_bind_address != undefined,
  set: (v:boolean) => {
    if (v) dial.value.inet4_bind_address = ''
    else delete dial.value.inet4_bind_address
  },
})

const optionIPV6 = computed({
  get: (): boolean => dial.value.inet6_bind_address != undefined,
  set: (v:boolean) => {
    if (v) dial.value.inet6_bind_address = ''
    else delete dial.value.inet6_bind_address
  },
})

const optionBindNoPort = computed({
  get: (): boolean => dial.value.bind_address_no_port != undefined,
  set: (v:boolean) => {
    if (v) dial.value.bind_address_no_port = true
    else delete dial.value.bind_address_no_port
  },
})

const optionTcpKeepAlive = computed({
  get: (): boolean => {
    return dial.value.disable_tcp_keep_alive != undefined ||
           dial.value.tcp_keep_alive != undefined ||
           dial.value.tcp_keep_alive_interval != undefined
  },
  set: (v:boolean) => {
    if (v) {
      dial.value.tcp_keep_alive = '5m'
      dial.value.tcp_keep_alive_interval = '75s'
    } else {
      delete dial.value.disable_tcp_keep_alive
      delete dial.value.tcp_keep_alive
      delete dial.value.tcp_keep_alive_interval
    }
  },
})

const optionRM = computed({
  get: (): boolean => dial.value.routing_mark != undefined,
  set: (v:boolean) => {
    if (v) dial.value.routing_mark = 0
    else delete dial.value.routing_mark
  },
})

const optionRA = computed({
  get: (): boolean => dial.value.reuse_addr != undefined,
  set: (v:boolean) => {
    if (v) dial.value.reuse_addr = true
    else delete dial.value.reuse_addr
  },
})

const optionTCP = computed({
  get: (): boolean => {
    return dial.value.tcp_fast_open != undefined &&
           dial.value.tcp_multi_path != undefined
  },
  set: (v:boolean) => {
    if (v) {
      dial.value.tcp_fast_open = false
      dial.value.tcp_multi_path = false
    } else {
      delete dial.value.tcp_fast_open
      delete dial.value.tcp_multi_path
    }
  },
})

const optionUDP = computed({
  get: (): boolean => dial.value.udp_fragment != undefined,
  set: (v:boolean) => {
    if (v) dial.value.udp_fragment = true
    else delete dial.value.udp_fragment
  },
})

const optionCT = computed({
  get: (): boolean => dial.value.connect_timeout != undefined,
  set: (v:boolean) => {
    if (v) dial.value.connect_timeout = '5s'
    else delete dial.value.connect_timeout
  },
})

const optionDR = computed({
  get: (): boolean => dial.value.domain_resolver != undefined,
  set: (v:boolean) => { dial.value.domain_resolver = v ? dnsTags.value[0]?? '' : undefined },
})

const dnsTags = computed((): string[] => Data().dnsServers.map((d) => d.tag))
</script>
