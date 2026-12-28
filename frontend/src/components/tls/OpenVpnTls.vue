<template>
  <FormSection icon="enhanced_encryption" :title="$t('objects.tls')" ltr>

    <template #actions>
      <button
        type="button"
        :aria-label="$t('tls.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="menu = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('tls.options') }}</span>
      </button>
    </template>
    <!-- OpenVPN does not use sing-box's TLS options; it defines its own set
         with its own names, and the same name means the opposite thing on the
         two sides: on a server `certificate` is its own and `client_certificate`
         is the CA that signs clients, while on a client `certificate` is the CA
         and `client_certificate` is its own. -->
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="inline-flex p-1 gap-1 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant">
        <button
          type="button"
          class="px-gutter-md py-1.5 rounded-lg font-label text-label-sm transition-colors cursor-pointer"
          :class="usePath == 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
          @click="usePath = 0; clearText()"
        >
          {{ $t('tls.usePath') }}
        </button>
        <button
          type="button"
          class="px-gutter-md py-1.5 rounded-lg font-label text-label-sm transition-colors cursor-pointer"
          :class="usePath != 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
          @click="usePath = 1; clearPaths()"
        >
          {{ $t('tls.useText') }}
        </button>
      </div>
      <button
        v-if="isServer"
        type="button"
        :aria-label="$t('actions.generate')"
        :title="$t('actions.generate')"
        :disabled="loading"
        class="inline-flex items-center justify-center w-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer disabled:opacity-55"
        @click="genSelfSigned"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[18px]" aria-hidden="true">vpn_key</span>
      </button>
    </div>

    <!-- A server has to present a certificate and key; a client has to be able
         to check the one it is shown, which is the CA below or, failing that,
         the peer fingerprint under the options menu. -->
    <div v-if="usePath == 0" class="grid grid-cols-12 gap-2">
      <div class="col-span-12" :class="isServer ? 'sm:col-span-6' : 'sm:col-span-12'">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ isServer ? $t('tls.certPath') : $t('types.openvpn.tls.caPath') }}</span>
          <input
            v-model="tls.certificate_path"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ isServer ? undefined : $t('types.openvpn.tls.caHint') }}</span>
        </label>
      </div>
      <div v-if="isServer" class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.keyPath') }}</span>
          <input
            v-model="tls.key_path"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>
    <div v-else class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ isServer ? $t('tls.cert') : $t('types.openvpn.tls.ca') }}</span>
          <textarea
            v-model="certText"
            rows="4"
            dir="ltr"
            spellcheck="false"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
        </label>
      </div>
      <div v-if="isServer" class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.key') }}</span>
          <textarea
            v-model="keyText"
            rows="4"
            dir="ltr"
            spellcheck="false"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
        </label>
      </div>
    </div>

    <!-- A server asks every client for a certificate unless it is told not to,
         and then needs the CA that signs them; leaving this unset is what made
         an otherwise complete server refuse to start. -->
    <div v-if="isServer" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.verifyClient') }}</span>
          <select
            v-model="verifyClientCertificate"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in verifyModes" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.verifyClientHint') }}</span>
        </label>
      </div>
      <div v-if="wantsClientCerts && usePath == 0" class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.clientCaPath') }}</span>
          <input
            v-model="tls.client_certificate_path"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.clientCaHint') }}</span>
        </label>
      </div>
      <div v-if="wantsClientCerts && usePath != 0" class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.clientCa') }}</span>
          <textarea
            v-model="clientCertText"
            rows="4"
            dir="ltr"
            spellcheck="false"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.clientCaHint') }}</span>
        </label>
      </div>
    </div>

    <!-- A client presents a certificate of its own when the server asks. -->
    <template v-if="!isServer && optionMutual">
      <div v-if="usePath == 0" class="grid grid-cols-12 gap-2">
        <div class="col-span-12 sm:col-span-6">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCertPath') }}</span>
            <input
              v-model="tls.client_certificate_path"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </div>
        <div class="col-span-12 sm:col-span-6">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientKeyPath') }}</span>
            <input
              v-model="tls.client_key_path"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </div>
      </div>
      <div v-else class="grid grid-cols-12 gap-2">
        <div class="col-span-12">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCert') }}</span>
            <textarea
              v-model="clientCertText"
              rows="4"
              dir="ltr"
              spellcheck="false"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            ></textarea>
          </label>
        </div>
        <div class="col-span-12">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientKey') }}</span>
            <textarea
              v-model="clientKeyText"
              rows="4"
              dir="ltr"
              spellcheck="false"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            ></textarea>
          </label>
        </div>
      </div>
    </template>

    <!-- tls-auth / tls-crypt wrap the control channel in a pre-shared key.
         Most real deployments use one, and both ends have to agree on it. -->
    <template v-if="optionControlWrap && tls.control_wrap">
      <div class="grid grid-cols-12 gap-2">
        <div class="col-span-12 sm:col-span-6 md:col-span-4">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.controlWrap') }}</span>
            <select
              v-model="tls.control_wrap.type"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
              <option v-for="item in controlWrapTypes" :key="item.value" :value="item.value">{{ item.title }}</option>
            </select>
          </label>
        </div>
        <div v-if="usePath == 0" class="col-span-12 sm:col-span-6 md:col-span-4">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.controlWrapKeyPath') }}</span>
            <input
              v-model="tls.control_wrap.key_path"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </div>
        <div v-if="tls.control_wrap.type == 'tls_auth'" class="col-span-12 sm:col-span-6 md:col-span-4">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.keyDirection') }}</span>
            <select
              v-model="tls.control_wrap.direction"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
              <option v-for="item in keyDirections" :key="item.value" :value="item.value">{{ item.title }}</option>
            </select>
          </label>
        </div>
      </div>
      <div v-if="usePath != 0" class="grid grid-cols-12 gap-2">
        <div class="col-span-12">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.controlWrapKey') }}</span>
            <textarea
              v-model="controlWrapKeyText"
              rows="4"
              dir="ltr"
              spellcheck="false"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            ></textarea>
            <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.controlWrapKeyHint') }}</span>
          </label>
        </div>
      </div>
      <div class="flex justify-end">
        <button
          type="button"
          :aria-label="$t('actions.generate')"
          :title="$t('actions.generate')"
          :disabled="loading"
          class="inline-flex items-center justify-center w-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer disabled:opacity-55"
          @click="genStaticKey"
        >
          <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
          <span v-else class="material-symbols-outlined text-[18px]" aria-hidden="true">vpn_key</span>
        </button>
      </div>
    </template>

    <div v-if="optionFingerprint" class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <ChipsInput
          v-model="peerFingerprint"
          :label="$t('types.openvpn.tls.peerFingerprint')"
  :hint="$t('types.openvpn.tls.peerFingerprintHint')"
        />
      </div>
    </div>

    <div v-if="(optionServerName && !isServer) || optionCrl" class="grid grid-cols-12 gap-2">
      <div v-if="optionServerName && !isServer" class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.serverName') }}</span>
          <input
            v-model="tls.server_name"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
      <div v-if="optionCrl" class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.crlPath') }}</span>
          <input
            v-model="tls.crl_path"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>

    <div v-if="optionVersions" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.minVer') }}</span>
          <select
            v-model="tls.version_min"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in versions" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.maxVer') }}</span>
          <select
            v-model="tls.version_max"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in versions" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
    </div>

    <div v-if="optionProfile" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.remoteCertificateTls') }}</span>
          <select
            v-model="tls.remote_certificate_tls"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in remoteCertificateTls" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openvpn.tls.certificateProfile') }}</span>
          <select
            v-model="tls.certificate_profile"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in certificateProfiles" :key="item" :value="item">{{ item }}</option>
          </select>
        </label>
      </div>
    </div>
  </FormSection>
  <ModalShell
    :visible="menu"
    icon="tune"
    :title="$t('tls.options')"
    width="xl"
    @close="menu = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        v-if="!isServer"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionMutual"
        :aria-label="$t('tls.mutual')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionMutual = !optionMutual"
        @keydown.enter.prevent="optionMutual = !optionMutual"
        @keydown.space.prevent="optionMutual = !optionMutual"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.mutual') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionMutual" :label="$t('tls.mutual')" @update:model-value="optionMutual = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionControlWrap"
        :aria-label="$t('types.openvpn.tls.controlWrap')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionControlWrap = !optionControlWrap"
        @keydown.enter.prevent="optionControlWrap = !optionControlWrap"
        @keydown.space.prevent="optionControlWrap = !optionControlWrap"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.tls.controlWrap') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionControlWrap" :label="$t('types.openvpn.tls.controlWrap')" @update:model-value="optionControlWrap = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionFingerprint"
        :aria-label="$t('types.openvpn.tls.peerFingerprint')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionFingerprint = !optionFingerprint"
        @keydown.enter.prevent="optionFingerprint = !optionFingerprint"
        @keydown.space.prevent="optionFingerprint = !optionFingerprint"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.tls.peerFingerprint') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionFingerprint" :label="$t('types.openvpn.tls.peerFingerprint')" @update:model-value="optionFingerprint = $event" />
      </div>
      <div
        v-if="!isServer"
        role="switch"
        tabindex="0"
        :aria-checked="!!optionServerName"
        :aria-label="$t('types.openvpn.tls.serverName')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionServerName = !optionServerName"
        @keydown.enter.prevent="optionServerName = !optionServerName"
        @keydown.space.prevent="optionServerName = !optionServerName"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.tls.serverName') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionServerName" :label="$t('types.openvpn.tls.serverName')" @update:model-value="optionServerName = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionCrl"
        :aria-label="$t('types.openvpn.tls.crlPath')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionCrl = !optionCrl"
        @keydown.enter.prevent="optionCrl = !optionCrl"
        @keydown.space.prevent="optionCrl = !optionCrl"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.tls.crlPath') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionCrl" :label="$t('types.openvpn.tls.crlPath')" @update:model-value="optionCrl = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionVersions"
        :aria-label="$t('tls.minVer')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionVersions = !optionVersions"
        @keydown.enter.prevent="optionVersions = !optionVersions"
        @keydown.space.prevent="optionVersions = !optionVersions"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.minVer') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionVersions" :label="$t('tls.minVer')" @update:model-value="optionVersions = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionProfile"
        :aria-label="$t('types.openvpn.tls.certificateProfile')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionProfile = !optionProfile"
        @keydown.enter.prevent="optionProfile = !optionProfile"
        @keydown.space.prevent="optionProfile = !optionProfile"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openvpn.tls.certificateProfile') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionProfile" :label="$t('types.openvpn.tls.certificateProfile')" @update:model-value="optionProfile = $event" />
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

<script lang="ts">
import ModalShell from '@/components/ModalShell.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import { PropType } from 'vue'
import FormSection from '@/components/FormSection.vue'
import HttpUtils from '@/plugins/httputil'
import { push } from 'notivue'
import { i18n } from '@/locales'
import { OpenVpnTls } from '@/types/endpoints'

// Material that sing-box takes either as a file path or as the PEM itself.
// Switching between the two clears the other, so only one ever reaches the
// config.
const pathFields = ['certificate_path', 'key_path', 'client_certificate_path', 'client_key_path'] as const
const textFields = ['certificate', 'key', 'client_certificate', 'client_key'] as const

type TextField = typeof textFields[number]

// Everything a mutual-authentication setup carries, so the option reads as on
// when the config already holds any of it.
const mutualFields = ['client_certificate', 'client_certificate_path', 'client_key', 'client_key_path'] as const

// The material a server can hold a client's certificate up to. A server that
// has any of it is authenticating its clients, stated policy or not.
const clientTrustFields = ['client_certificate', 'client_certificate_path', 'peer_fingerprint'] as const

// The endpoint that owns the TLS block. OpenVPN defines its own TLS options,
// so they sit on the endpoint rather than in a panel TLS config.
interface TlsHolder {
  type: string
  tag: string
  tls?: OpenVpnTls
}

const staticKeyBegin = '-----BEGIN OpenVPN Static key V1-----'

// The keypair endpoint returns the private key and the certificate as one run
// of lines, so each block is taken from its own BEGIN/END markers.
function pemBlock(lines: string[], type: string): string[] {
  const start = lines.indexOf('-----BEGIN ' + type + '-----')
  const end = lines.indexOf('-----END ' + type + '-----')
  if (start == -1 || end < start) return []
  return lines.slice(start, end + 1)
}

export default {
  components: { FormSection, ModalShell, ToggleSwitch, ChipsInput },
  props: {
    // The modal holds the endpoint union and picks this form with a v-if on
    // the type, which the template checker cannot follow, so it is narrowed by
    // the computed below.
    data: { type: Object as PropType<object>, required: true }
  },
  data() {
    return {
      menu: false,
      loading: false,
      usePath: 0,
      versions: ['1.0', '1.1', '1.2', '1.3'],
      verifyModes: [
        { title: 'Require', value: 'require' },
        { title: 'Optional', value: 'optional' },
        { title: 'None', value: 'none' },
      ],
      remoteCertificateTls: [
        { title: 'Server', value: 'server' },
        { title: 'Client', value: 'client' },
        { title: 'None', value: 'none' },
      ],
      certificateProfiles: ['legacy', 'preferred', 'insecure', 'suiteb'],
      controlWrapTypes: [
        { title: 'tls-auth', value: 'tls_auth' },
        { title: 'tls-crypt', value: 'tls_crypt' },
        { title: 'tls-crypt-v2', value: 'tls_crypt_v2' },
      ],
      keyDirections: [
        { title: 'Server', value: 'server' },
        { title: 'Client', value: 'client' },
      ],
    }
  },
  computed: {
    // Narrow once. The computed returns the same object, so edits reach the
    // parent.
    holder(): TlsHolder { return <TlsHolder>this.$props.data },
    tls(): OpenVpnTls {
      return <OpenVpnTls>this.holder.tls
    },
    isServer(): boolean {
      return this.holder.type === 'openvpn-server'
    },
    certText: {
      get(): string { return this.joined('certificate') },
      set(v: string) { this.split('certificate', v) }
    },
    keyText: {
      get(): string { return this.joined('key') },
      set(v: string) { this.split('key', v) }
    },
    clientCertText: {
      get(): string { return this.joined('client_certificate') },
      set(v: string) { this.split('client_certificate', v) }
    },
    clientKeyText: {
      get(): string { return this.joined('client_key') },
      set(v: string) { this.split('client_key', v) }
    },
    controlWrapKeyText: {
      get(): string { return this.tls.control_wrap?.key?.join('\n') ?? '' },
      set(v: string) {
        if (!this.tls.control_wrap) return
        if (v) this.tls.control_wrap.key = v.split('\n')
        else delete this.tls.control_wrap.key
      }
    },
    // sing-box takes a single string or a list; the panel always writes a list
    // so the field round-trips through one shape.
    peerFingerprint: {
      get(): string[] {
        const value: string | string[] | undefined = this.tls.peer_fingerprint
        if (value == undefined) return []
        return Array.isArray(value) ? value : [value]
      },
      set(v: string[]) { this.tls.peer_fingerprint = v ?? [] }
    },
    // An option is on when the config already carries it, so opening an
    // existing endpoint shows what it actually has.
    wantsClientCerts(): boolean {
      return this.tls.verify_client_certificate != 'none'
    },
    verifyClientCertificate: {
      // An unset policy is shown the way sing-box reads it.
      get(): string { return this.tls.verify_client_certificate ?? 'require' },
      set(v: string) {
        this.tls.verify_client_certificate = <OpenVpnTls['verify_client_certificate']>v
        if (v == 'none') {
          delete this.tls.client_certificate
          delete this.tls.client_certificate_path
        }
      }
    },
    optionMutual: {
      get(): boolean {
        return mutualFields
          .some(f => this.tls[f] != undefined)
      },
      set(v: boolean) {
        if (v) {
          // Switching an option on has to leave something behind, or the
          // section it reveals would be hidden again by its own getter. The
          // empty placeholder is dropped when the endpoint is saved.
          if (this.usePath == 0) this.tls.client_certificate_path = ''
          else this.tls.client_certificate = []
        } else {
          for (const field of mutualFields) {
            delete this.tls[field]
          }
        }
      }
    },
    optionControlWrap: {
      get(): boolean { return this.tls.control_wrap != undefined },
      set(v: boolean) {
        if (v) this.tls.control_wrap = { type: 'tls_crypt' }
        else delete this.tls.control_wrap
      }
    },
    optionFingerprint: {
      get(): boolean { return this.tls.peer_fingerprint != undefined },
      set(v: boolean) {
        if (v) this.tls.peer_fingerprint = []
        else delete this.tls.peer_fingerprint
      }
    },
    optionServerName: {
      get(): boolean { return this.tls.server_name != undefined },
      set(v: boolean) {
        if (v) this.tls.server_name = ''
        else delete this.tls.server_name
      }
    },
    optionCrl: {
      get(): boolean { return this.tls.crl_path != undefined },
      set(v: boolean) {
        if (v) this.tls.crl_path = ''
        else delete this.tls.crl_path
      }
    },
    optionVersions: {
      get(): boolean { return this.tls.version_min != undefined || this.tls.version_max != undefined },
      set(v: boolean) {
        if (v) {
          this.tls.version_min = '1.2'
        } else {
          delete this.tls.version_min
          delete this.tls.version_max
        }
      }
    },
    optionProfile: {
      get(): boolean { return this.tls.remote_certificate_tls != undefined || this.tls.certificate_profile != undefined },
      set(v: boolean) {
        if (v) {
          // Each side checks that the other's certificate was issued for the
          // opposite role.
          this.tls.remote_certificate_tls = this.isServer ? 'client' : 'server'
        } else {
          delete this.tls.remote_certificate_tls
          delete this.tls.certificate_profile
        }
      }
    },
  },
  created() {
    // Every field below writes into data.tls, so it has to exist first. An
    // empty one is dropped again when the endpoint is saved.
    if (!this.holder.tls) this.holder.tls = {}
    const tls = <OpenVpnTls>this.holder.tls
    this.usePath = textFields.some(f => tls[f] != undefined) || tls.control_wrap?.key != undefined ? 1 : 0
    // sing-box reads an unset verify_client_certificate as "require", so a
    // server left alone would demand client certificates and then fail for
    // want of a CA to check them against. The panel makes the choice explicit,
    // though for that kind of server alone: with a client CA or a pinned
    // fingerprint the server already runs as "require", and merely opening
    // it must not switch that off. Migration 1.6.1 makes the same cut.
    if (this.isServer && tls.verify_client_certificate == undefined &&
        !clientTrustFields.some(f => tls[f]?.length)) {
      tls.verify_client_certificate = 'none'
    }
  },
  methods: {
    joined(field: TextField): string {
      return this.tls[field]?.join('\n') ?? ''
    },
    split(field: TextField, value: string) {
      if (value) this.tls[field] = value.split('\n')
      else delete this.tls[field]
    },
    clearText() {
      for (const field of textFields) delete this.tls[field]
      if (this.tls.control_wrap) delete this.tls.control_wrap.key
    },
    clearPaths() {
      for (const field of pathFields) delete this.tls[field]
      if (this.tls.control_wrap) delete this.tls.control_wrap.key_path
    },
    // A self-signed certificate is its own authority, so the same PEM is what a
    // client puts in its Certificate Authority field. The endpoint tag becomes
    // the common name, which is what a client's Expected Server Name matches.
    async genSelfSigned() {
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: 'tls', o: this.holder.tag ?? '' })
      this.loading = false
      if (!msg.success || msg.obj.length == 0) {
        push.error({ message: i18n.global.t('error') + ': ' + msg.obj })
        return
      }
      const key = pemBlock(msg.obj, 'PRIVATE KEY')
      const certificate = pemBlock(msg.obj, 'CERTIFICATE')
      if (key.length == 0 || certificate.length == 0) {
        push.error({ message: i18n.global.t('error') + ': ' + msg.obj })
        return
      }
      // The generated pair only exists here, so the form has to hold it as
      // text; there is no file on disk to point at.
      this.clearPaths()
      this.usePath = 1
      this.tls.key = key
      this.tls.certificate = certificate
    },
    // tls-auth and tls-crypt take an OpenVPN static key, not a PEM. Both ends
    // of the tunnel have to carry the same one, so the other side gets a copy
    // of what this produces.
    async genStaticKey() {
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: 'openvpn' })
      this.loading = false
      if (!msg.success || msg.obj.length == 0 || msg.obj.indexOf(staticKeyBegin) == -1) {
        push.error({ message: i18n.global.t('error') + ': ' + msg.obj })
        return
      }
      // The generated key only exists here, so the form has to hold it as
      // text; there is no file on disk to point at.
      this.clearPaths()
      this.usePath = 1
      // Only reachable while the control-wrap section is showing, which is
      // what puts control_wrap there.
      this.tls.control_wrap!.key = msg.obj
    },
  },
}
</script>
