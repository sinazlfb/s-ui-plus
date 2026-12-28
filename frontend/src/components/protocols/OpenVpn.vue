<template>
  <FormSection icon="tune" :title="isServer ? 'OpenVPN Server' : 'OpenVPN Client'" ltr>

    <template #actions>
      <button
        type="button"
        :aria-label="$t('types.openvpn.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="menu = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('types.openvpn.options') }}</span>
      </button>
    </template>
    <!-- Client dials a remote server; server listens locally. -->
    <div v-if="!isServer" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.server') }}</span>
          <input
            v-model="data.server"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.serverPort') }}</span>
          <input
            v-model.number="data.server_port"
            type="number"
            min="1"
            max="65535"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-else class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.addr') }}</span>
          <input
            v-model="data.listen"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.port') }}</span>
          <input
            v-model.number="data.listen_port"
            type="number"
            min="1"
            max="65535"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>

    <div class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.mode') }}</span>
          <select
            v-model="mode"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in modes" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('network') }}</span>
          <select
            v-model="data.network"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in networks" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>
      </div>
      <!-- static_key has no TLS session to negotiate a cipher, so its single
           fixed one is always set (the mode switch fills in a default). -->
      <div v-if="data.mode == 'static_key'" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.cipher') }}</span>
          <select
            v-model="data.cipher"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in staticCiphers" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
    </div>

    <!-- The server always assigns addresses; a static_key client must set its
         own, since there is no TLS session to push one over. -->
    <div v-if="isServer || data.mode == 'static_key'" class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <ChipsInput
          :model-value="data.address ?? []"
          :label="$t('types.openvpn.address')"
          @update:model-value="data.address = $event"
        />
      </div>
    </div>

    <!-- static_key mode has no TLS session, so the peer address cannot be
         negotiated and has to be configured on both ends. -->
    <div v-if="!isServer && data.mode == 'static_key'" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.peerAddress') }}</span>
          <input
            v-model="data.peer_address"
            placeholder="10.8.0.1"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="optionPeerIpv6" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.peerAddressIpv6') }}</span>
          <input
            v-model="data.peer_address_ipv6"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>

    <!-- static_key mode uses a shared key instead of TLS -->
    <div v-if="data.mode == 'static_key'" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.staticKeyPath') }}</span>
          <div class="relative">
            <input
              v-model="data.static_key_path"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('types.openvpn.staticKeyPath')"
              :title="$t('types.openvpn.staticKeyPath')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="delete data.static_key_path"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">settings</span>
            </button>
          </div>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.keyDirection') }}</span>
          <select
            :value="data.key_direction ?? ''"
            :class="'w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'"
            @change="setText('key_direction', ($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="item in keyDirections" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>
      </div>
    </div>

    <div v-if="!isServer && data.mode == 'tls' && optionCredentials" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.un') }}</span>
          <input
            v-model="data.username"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
          <input
            v-model="data.password"
            type="password"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>

    <!-- A TLS session negotiates one cipher out of `data_ciphers`, in the
         order listed, so the full width keeps several chips readable. -->
    <template v-if="data.mode != 'static_key' && optionDataCiphers">
      <div class="grid grid-cols-12 gap-2">
        <div class="col-span-12">
          <MultiSelect
            :model-value="data.data_ciphers ?? []"
            :items="tlsCiphers.map(c => ({ title: c, value: c }))"
            :label="$t('types.openvpn.dataCiphers')"
            @update:model-value="data.data_ciphers = $event as string[]"
          />
        </div>
      </div>
      <div class="grid grid-cols-12 gap-2">
        <div class="col-span-12 sm:col-span-6 md:col-span-4">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.dataCiphersFallback') }}</span>
            <select
              :value="data.data_ciphers_fallback ?? ''"
              :class="'w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'"
              @change="setText('data_ciphers_fallback', ($event.target as HTMLSelectElement).value)"
            >
              <option value="">-</option>
              <option v-for="item in tlsCiphers" :key="item" :value="item">{{ item }}</option>
            </select>
          </label>
        </div>
      </div>
    </template>

    <div v-if="optionAuth || optionName || optionMtu || (isServer && optionMaxClients)" class="grid grid-cols-12 gap-2">
      <div v-if="optionAuth" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.auth') }}</span>
          <select
            v-model="data.auth"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in digests" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
      <div v-if="optionName" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.interfaceName') }}</span>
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
      <div v-if="isServer && optionMaxClients" class="col-span-12 sm:col-span-6 md:col-span-4">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.maxClients') }}</span>
          <input
            v-model.number="data.max_clients"
            type="number"
            min="0"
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
          :aria-label="$t('types.openvpn.system')"
          class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.system = !data.system"
          @keydown.enter.prevent="data.system = !data.system"
          @keydown.space.prevent="data.system = !data.system"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.system') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.system" :label="$t('types.openvpn.system')" @update:model-value="data.system = $event" />
        </div>
      </div>
      <div v-if="isServer" class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!data.duplicate_cn"
          :aria-label="$t('types.openvpn.duplicateCn')"
          class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="data.duplicate_cn = !data.duplicate_cn"
          @keydown.enter.prevent="data.duplicate_cn = !data.duplicate_cn"
          @keydown.space.prevent="data.duplicate_cn = !data.duplicate_cn"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.duplicateCn') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!data.duplicate_cn" :label="$t('types.openvpn.duplicateCn')" @update:model-value="data.duplicate_cn = $event" />
        </div>
      </div>
    </div>
  </FormSection>

  <!-- Users and the client-config hints belong to a TLS server only: sing-box
       refuses users on a static_key server, and the panel writes .ovpn files
       only for users. -->
  <!-- Users and the client-config hints belong to a TLS server only: sing-box
       refuses users on a static_key server, and the panel writes .ovpn files
       only for users. -->
  <template v-if="isServer && data.mode == 'tls'">
    <FormSection icon="push_pin" :title="$t('types.openvpn.push')">
      <div class="grid grid-cols-12 gap-2">
        <label class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.wg.server') }}</span>
          <input
            v-model="ext.server"
            type="text"
            dir="ltr"
            :placeholder="hostname"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="col-span-12 sm:col-span-6 md:col-span-4 flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.title') + ' ' + $t('commaSeparated') }}</span>
          <input
            v-model="ext.dns"
            type="text"
            dir="ltr"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!ext.redirect_gateway"
          :aria-label="$t('types.openvpn.redirectGateway')"
          class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="ext.redirect_gateway = !ext.redirect_gateway"
          @keydown.enter.prevent="ext.redirect_gateway = !ext.redirect_gateway"
          @keydown.space.prevent="ext.redirect_gateway = !ext.redirect_gateway"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.redirectGateway') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!ext.redirect_gateway" :label="$t('types.openvpn.redirectGateway')" @update:model-value="ext.redirect_gateway = $event" />
        </div>
      </div>
      <p class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.pushHint') }}</p>
    </FormSection>
    <section class="rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-gutter-md flex flex-col gap-2">
      <div class="flex items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant">
        <div class="flex items-center gap-2 min-w-0">
          <span class="material-symbols-outlined text-[18px] text-light-primary dark:text-dark-primary" aria-hidden="true">group</span>
          <h3 class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.users') }}</h3>
        </div>
        <button
          type="button"
          :aria-label="$t('actions.add')"
          :title="$t('actions.add')"
          class="inline-flex items-center justify-center w-8 h-8 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:border-light-primary dark:hover:border-dark-primary transition-colors cursor-pointer"
          @click="addUser"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">add</span>
        </button>
      </div>
      <div
        v-for="(u, index) in data.users"
        :key="index"
        class="grid grid-cols-12 gap-2 items-end"
      >
        <label class="col-span-12 sm:col-span-5 flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.un') }}</span>
          <input
            v-model="u.username"
            type="text"
            dir="ltr"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <label class="col-span-10 sm:col-span-5 flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.pw') }}</span>
          <div class="relative">
            <input
              v-model="u.password"
              type="text"
              dir="ltr"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary pe-10"
            >
            <button
              type="button"
              :aria-label="$t('types.pw')"
              :title="$t('types.pw')"
              class="absolute end-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-8 h-8 rounded-lg text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer"
              @click="u.password = RandomUtil.randomSeq(16)"
            >
              <span class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
            </button>
          </div>
        </label>
        <div class="col-span-2 sm:col-span-2 flex justify-end">
          <button
            type="button"
            :aria-label="$t('actions.del') + ' ' + (u.username ?? '')"
            :title="$t('actions.del')"
            class="inline-flex items-center justify-center w-10 rounded-lg text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container transition-colors cursor-pointer"
            @click="delUser(index)"
          >
            <span class="material-symbols-outlined text-[18px]" aria-hidden="true">delete</span>
          </button>
        </div>
      </div>
    </section>
  </template>

  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('types.openvpn.options')"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        v-if="!isServer && data.mode == 'tls'"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionCredentials"
        :aria-label="$t('types.openvpn.credentials')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionCredentials = !optionCredentials"
        @keydown.enter.prevent="optionCredentials = !optionCredentials"
        @keydown.space.prevent="optionCredentials = !optionCredentials"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.credentials') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionCredentials" :label="$t('types.openvpn.credentials')" @update:model-value="optionCredentials = $event" />
      </div>
      <div
        v-if="!isServer && data.mode == 'static_key'"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionPeerIpv6"
        :aria-label="$t('types.openvpn.peerAddressIpv6')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionPeerIpv6 = !optionPeerIpv6"
        @keydown.enter.prevent="optionPeerIpv6 = !optionPeerIpv6"
        @keydown.space.prevent="optionPeerIpv6 = !optionPeerIpv6"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.peerAddressIpv6') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionPeerIpv6" :label="$t('types.openvpn.peerAddressIpv6')" @update:model-value="optionPeerIpv6 = $event" />
      </div>
      <div
        v-if="data.mode != 'static_key'"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionDataCiphers"
        :aria-label="$t('types.openvpn.dataCiphers')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionDataCiphers = !optionDataCiphers"
        @keydown.enter.prevent="optionDataCiphers = !optionDataCiphers"
        @keydown.space.prevent="optionDataCiphers = !optionDataCiphers"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.dataCiphers') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionDataCiphers" :label="$t('types.openvpn.dataCiphers')" @update:model-value="optionDataCiphers = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionAuth"
        :aria-label="$t('types.openvpn.auth')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionAuth = !optionAuth"
        @keydown.enter.prevent="optionAuth = !optionAuth"
        @keydown.space.prevent="optionAuth = !optionAuth"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.auth') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionAuth" :label="$t('types.openvpn.auth')" @update:model-value="optionAuth = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionName"
        :aria-label="$t('types.openvpn.interfaceName')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionName = !optionName"
        @keydown.enter.prevent="optionName = !optionName"
        @keydown.space.prevent="optionName = !optionName"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.interfaceName') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionName" :label="$t('types.openvpn.interfaceName')" @update:model-value="optionName = $event" />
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
        v-if="isServer"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionMaxClients"
        :aria-label="$t('types.openvpn.maxClients')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionMaxClients = !optionMaxClients"
        @keydown.enter.prevent="optionMaxClients = !optionMaxClients"
        @keydown.space.prevent="optionMaxClients = !optionMaxClients"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.maxClients') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionMaxClients" :label="$t('types.openvpn.maxClients')" @update:model-value="optionMaxClients = $event" />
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
import MultiSelect from '@/components/MultiSelect.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import { computed, ref } from 'vue'
import { Endpoint, OvpnExt, OvpnUser } from '@/types/endpoints'
import RandomUtil from '@/plugins/randomUtil'

// One form serves both openvpn-client and openvpn-server, so it takes the
// widest shape either side can hold: the client dials `server`/`server_port`
// while the server listens on `listen`/`listen_port`, and only the server
// carries `max_clients`/`duplicate_cn`.
interface OpenVpnData {
  type: string
  server?: string
  server_port?: number
  listen?: string
  listen_port?: number
  max_clients?: number
  duplicate_cn?: boolean
  mode?: 'tls' | 'static_key'
  network?: 'udp' | 'udp4' | 'udp6' | 'tcp' | 'tcp4' | 'tcp6'
  name?: string
  address?: string[]
  peer_address?: string
  peer_address_ipv6?: string
  static_key_path?: string
  key_direction?: 'server' | 'client'
  username?: string
  password?: string
  mtu?: number
  cipher?: string
  data_ciphers?: string[]
  data_ciphers_fallback?: string
  auth?: string
  system?: boolean
  users?: OvpnUser[]
  ext?: OvpnExt | null
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<Endpoint>('data', { required: true })

// The parent holds a union and picks this component with a v-if on the type,
// which the template checker cannot follow, so narrow once here. The computed
// returns the same object, so edits still reach the parent.
const data = computed(() => model.value as unknown as OpenVpnData)

const menu = ref(false)

// A cleared select deletes its key from the saved object.
function setText(key: string, value: string) {
  const obj = data.value as unknown as Record<string, unknown>
  if (value.length > 0) obj[key] = value
  else delete obj[key]
}

const modes = [
  { title: 'TLS', value: 'tls' },
  { title: 'Static Key', value: 'static_key' },
]

const keyDirections = [
  { title: 'Server', value: 'server' },
  { title: 'Client', value: 'client' },
]

// The names sing-openvpn accepts (options_validation.go). A static_key tunnel
// can only use the CBC ones; a TLS session also takes the AEAD ciphers, which
// lead the list as the ones to prefer, and the CFB/OFB stream forms.
const cbcCiphers = [
  'AES-256-CBC', 'AES-192-CBC', 'AES-128-CBC',
  'CAMELLIA-256-CBC', 'CAMELLIA-192-CBC', 'CAMELLIA-128-CBC',
  'ARIA-256-CBC', 'ARIA-192-CBC', 'ARIA-128-CBC',
  'SEED-CBC', 'SM4-CBC', 'CAST5-CBC', 'BF-CBC',
  'DES-EDE3-CBC', 'DES-EDE-CBC', 'DES-CBC',
]
const staticCiphers = [...cbcCiphers, 'NONE']
const tlsCiphers = [
  'AES-256-GCM', 'AES-192-GCM', 'AES-128-GCM', 'CHACHA20-POLY1305',
  ...cbcCiphers,
  'AES-256-CFB', 'AES-192-CFB', 'AES-128-CFB',
  'AES-256-OFB', 'AES-192-OFB', 'AES-128-OFB',
]
const digests = ['SHA256', 'SHA384', 'SHA512', 'SHA224', 'SHA1', 'RIPEMD160', 'MD5', 'NONE']

// Each mode rejects the other's cipher options outright, so switching has
// to clear the ones that no longer apply. static_key additionally requires
// a CBC cipher: GCM relies on the TLS key exchange for IV uniqueness, so
// sing-box will not use it without a TLS session.
const mode = computed({
  get: (): string | undefined => data.value.mode,
  set: (v: 'tls' | 'static_key') => {
    data.value.mode = v
    if (v === 'static_key') {
      delete data.value.users
      delete data.value.data_ciphers
      delete data.value.data_ciphers_fallback
      if (!data.value.cipher || !staticCiphers.includes(data.value.cipher)) {
        data.value.cipher = 'AES-256-CBC'
      }
    } else {
      delete data.value.cipher
    }
  },
})

const isServer = computed((): boolean => data.value.type === 'openvpn-server')

// Where a client connects when ext.server is left empty, the same fallback the
// config generator uses.
const hostname = location.hostname

// The modal gives every server an ext object (a server stored before the panel
// kept extras beside it arrives with null), so edits here land in it.
const ext = computed((): OvpnExt => data.value.ext ?? {})

function addUser() {
  if (!data.value.users) data.value.users = []
  const taken = new Set(data.value.users.map(u => u.username))
  let n = data.value.users.length + 1
  while (taken.has('user' + n)) n++
  data.value.users.push({ username: 'user' + n, password: RandomUtil.randomSeq(16) })
}

function delUser(index: number) {
  data.value.users?.splice(index, 1)
}

// The server accepts tcp/udp only; the client also takes the v4/v6 forms.
const networks = computed((): { title: string; value: string }[] => {
  const base = [
    { title: 'UDP', value: 'udp' },
    { title: 'TCP', value: 'tcp' },
  ]
  if (isServer.value) return base
  return base.concat([
    { title: 'UDPv4', value: 'udp4' },
    { title: 'UDPv6', value: 'udp6' },
    { title: 'TCPv4', value: 'tcp4' },
    { title: 'TCPv6', value: 'tcp6' },
  ])
})

// Optional fields stay out of the form, and out of the saved config, until
// switched on from the options menu.
const optionCredentials = computed({
  get: (): boolean => data.value.username !== undefined || data.value.password !== undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.username = ''
      data.value.password = ''
    } else {
      delete data.value.username
      delete data.value.password
    }
  },
})

const optionPeerIpv6 = computed({
  get: (): boolean => data.value.peer_address_ipv6 !== undefined,
  set: (v: boolean) => {
    if (v) data.value.peer_address_ipv6 = ''
    else delete data.value.peer_address_ipv6
  },
})

// Starts from OpenVPN's own default list, so turning it on changes nothing
// until the list is edited.
const optionDataCiphers = computed({
  get: (): boolean => data.value.data_ciphers !== undefined || data.value.data_ciphers_fallback !== undefined,
  set: (v: boolean) => {
    if (v) {
      data.value.data_ciphers = ['AES-256-GCM', 'AES-128-GCM', 'CHACHA20-POLY1305']
    } else {
      delete data.value.data_ciphers
      delete data.value.data_ciphers_fallback
    }
  },
})

const optionAuth = computed({
  get: (): boolean => data.value.auth !== undefined,
  set: (v: boolean) => {
    if (v) data.value.auth = 'SHA256'
    else delete data.value.auth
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

const optionMaxClients = computed({
  get: (): boolean => data.value.max_clients !== undefined,
  set: (v: boolean) => {
    if (v) data.value.max_clients = 100
    else delete data.value.max_clients
  },
})
</script>
