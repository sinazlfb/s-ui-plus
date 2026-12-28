<template>
  <article id="tile-tls" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
    <header class="flex flex-wrap items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
      <div class="flex items-center gap-1.5">
        <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">enhanced_encryption</span>
        <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.tls') }}</h3>
      </div>
      <div class="flex flex-wrap items-center gap-1.5">
        <div v-if="tlsOptional" class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant">
          <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.enable') }}</span>
          <ToggleSwitch :model-value="!!tlsEnable" :label="$t('tls.enable')" @update:model-value="tlsEnable = $event" />
        </div>
        <button
          v-if="tls.enabled"
          type="button"
          :aria-expanded="menu"
          :aria-label="$t('tls.options')"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
          @click="menu = !menu"
        >
          <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
          <span>{{ $t('tls.options') }}</span>
        </button>
      </div>
    </header>

    <template v-if="tls.enabled">
      <div v-if="menu" class="grid grid-cols-2 gap-1.5 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionCert"
          :aria-label="$t('tls.cert')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionCert = !optionCert"
          @keydown.enter.prevent="optionCert = !optionCert"
          @keydown.space.prevent="optionCert = !optionCert"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.cert') }}</span>
          <ToggleSwitch :model-value="optionCert" :label="$t('tls.cert')" @update:model-value="optionCert = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionSNI"
          aria-label="SNI"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionSNI = !optionSNI"
          @keydown.enter.prevent="optionSNI = !optionSNI"
          @keydown.space.prevent="optionSNI = !optionSNI"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">SNI</span>
          <ToggleSwitch :model-value="optionSNI" label="SNI" @update:model-value="optionSNI = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionALPN"
          aria-label="ALPN"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionALPN = !optionALPN"
          @keydown.enter.prevent="optionALPN = !optionALPN"
          @keydown.space.prevent="optionALPN = !optionALPN"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">ALPN</span>
          <ToggleSwitch :model-value="optionALPN" label="ALPN" @update:model-value="optionALPN = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionMinV"
          :aria-label="$t('tls.minVer')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionMinV = !optionMinV"
          @keydown.enter.prevent="optionMinV = !optionMinV"
          @keydown.space.prevent="optionMinV = !optionMinV"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.minVer') }}</span>
          <ToggleSwitch :model-value="optionMinV" :label="$t('tls.minVer')" @update:model-value="optionMinV = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionMaxV"
          :aria-label="$t('tls.maxVer')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionMaxV = !optionMaxV"
          @keydown.enter.prevent="optionMaxV = !optionMaxV"
          @keydown.space.prevent="optionMaxV = !optionMaxV"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.maxVer') }}</span>
          <ToggleSwitch :model-value="optionMaxV" :label="$t('tls.maxVer')" @update:model-value="optionMaxV = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionCS"
          :aria-label="$t('tls.cs')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionCS = !optionCS"
          @keydown.enter.prevent="optionCS = !optionCS"
          @keydown.space.prevent="optionCS = !optionCS"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.cs') }}</span>
          <ToggleSwitch :model-value="optionCS" :label="$t('tls.cs')" @update:model-value="optionCS = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionFP"
          aria-label="UTLS"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionFP = !optionFP"
          @keydown.enter.prevent="optionFP = !optionFP"
          @keydown.space.prevent="optionFP = !optionFP"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">UTLS</span>
          <ToggleSwitch :model-value="optionFP" label="UTLS" @update:model-value="optionFP = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionReality"
          aria-label="Reality"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionReality = !optionReality"
          @keydown.enter.prevent="optionReality = !optionReality"
          @keydown.space.prevent="optionReality = !optionReality"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Reality</span>
          <ToggleSwitch :model-value="optionReality" label="Reality" @update:model-value="optionReality = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionEch"
          aria-label="ECH"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionEch = !optionEch"
          @keydown.enter.prevent="optionEch = !optionEch"
          @keydown.space.prevent="optionEch = !optionEch"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">ECH</span>
          <ToggleSwitch :model-value="optionEch" label="ECH" @update:model-value="optionEch = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionFragment"
          :aria-label="$t('tls.fragment')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionFragment = !optionFragment"
          @keydown.enter.prevent="optionFragment = !optionFragment"
          @keydown.space.prevent="optionFragment = !optionFragment"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.fragment') }}</span>
          <ToggleSwitch :model-value="optionFragment" :label="$t('tls.fragment')" @update:model-value="optionFragment = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="optionHandshake"
          :aria-label="$t('tls.handshakeTimeout')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionHandshake = !optionHandshake"
          @keydown.enter.prevent="optionHandshake = !optionHandshake"
          @keydown.space.prevent="optionHandshake = !optionHandshake"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.handshakeTimeout') }}</span>
          <ToggleSwitch :model-value="optionHandshake" :label="$t('tls.handshakeTimeout')" @update:model-value="optionHandshake = $event" />
        </div>
        <div
          v-if="tls.reality == undefined"
          role="switch"
          tabindex="0"
          :aria-checked="optionSpoof"
          :aria-label="$t('tls.spoof')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="optionSpoof = !optionSpoof"
          @keydown.enter.prevent="optionSpoof = !optionSpoof"
          @keydown.space.prevent="optionSpoof = !optionSpoof"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.spoof') }}</span>
          <ToggleSwitch :model-value="optionSpoof" :label="$t('tls.spoof')" @update:model-value="optionSpoof = $event" />
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-1.5 items-end">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="disable_sni"
          :aria-label="$t('tls.disableSni')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="disable_sni = !disable_sni"
          @keydown.enter.prevent="disable_sni = !disable_sni"
          @keydown.space.prevent="disable_sni = !disable_sni"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.disableSni') }}</span>
          <ToggleSwitch :model-value="disable_sni" :label="$t('tls.disableSni')" @update:model-value="disable_sni = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="insecure"
          :aria-label="$t('tls.insecure')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="insecure = !insecure"
          @keydown.enter.prevent="insecure = !insecure"
          @keydown.space.prevent="insecure = !insecure"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.insecure') }}</span>
          <ToggleSwitch :model-value="insecure" :label="$t('tls.insecure')" @update:model-value="insecure = $event" />
        </div>
        <label v-if="insecure" class="col-span-2 sm:col-span-4 flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Base64 Pin SHA256 Fingerprint</span>
          <div class="flex items-center gap-1">
            <input
              v-model="pin_sha256"
              type="text"
              dir="ltr"
              class="w-full min-w-0 px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
            <button
              type="button"
              :aria-label="$t('actions.update')"
              :title="$t('actions.update')"
              :disabled="loading"
              class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container disabled:opacity-50 flex items-center justify-center transition-colors cursor-pointer"
              @click="pingCert()"
            >
              <span class="material-symbols-outlined text-[15px]" aria-hidden="true">refresh</span>
            </button>
          </div>
        </label>

        <template v-if="optionCert">
          <div class="col-span-full inline-flex self-start items-center p-0.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant">
            <button
              type="button"
              :aria-pressed="usePath == 0"
              class="tls-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="usePath == 0
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="usePath = 0; tls.certificate = undefined; tls.certificate_path = ''"
            >
              {{ $t('tls.usePath') }}
            </button>
            <button
              type="button"
              :aria-pressed="usePath == 1"
              class="tls-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="usePath == 1
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="usePath = 1; tls.certificate_path = undefined; tls.certificate = ''"
            >
              {{ $t('tls.useText') }}
            </button>
          </div>
          <label v-if="usePath == 0" class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.certPath') }}</span>
            <input
              v-model="tls.certificate_path"
              type="text"
              dir="ltr"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label v-else class="col-span-full flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.cert') }}</span>
            <textarea
              v-model="tls.certificate"
              rows="3"
              dir="ltr"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            ></textarea>
          </label>
        </template>

        <label v-if="tls.server_name != undefined" class="col-span-2 flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">SNI</span>
          <input
            v-model="tls.server_name"
            type="text"
            dir="ltr"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>

        <div v-if="tls.alpn" class="col-span-full flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">ALPN</span>
          <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-wrap items-center gap-1.5">
            <button
              v-for="item in alpn"
              :key="item.value"
              type="button"
              :aria-pressed="tls.alpn.includes(item.value)"
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full font-mono text-label-sm cursor-pointer transition-colors"
              :class="tls.alpn.includes(item.value)
                ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                : 'bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant'"
              dir="ltr"
              data-digits="latin"
              @click="toggleAlpn(item.value)"
            >
              <span>{{ item.value }}</span>
              <span v-if="tls.alpn.includes(item.value)" class="material-symbols-outlined text-[13px]" aria-hidden="true">check</span>
            </button>
          </div>
        </div>

        <label v-if="tls.min_version" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.minVer') }}</span>
          <select
            v-model="tls.min_version"
            dir="ltr"
            data-digits="latin"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="v in tlsVersions" :key="v" :value="v">{{ v }}</option>
          </select>
        </label>
        <label v-if="tls.max_version" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.maxVer') }}</span>
          <select
            v-model="tls.max_version"
            dir="ltr"
            data-digits="latin"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="v in tlsVersions" :key="v" :value="v">{{ v }}</option>
          </select>
        </label>

        <div v-if="tls.cipher_suites != undefined" class="col-span-full flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.cs') }}</span>
          <div class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-wrap items-center gap-1.5">
            <button
              v-for="item in cipher_suites"
              :key="item.value"
              type="button"
              :aria-pressed="tls.cipher_suites.includes(item.value)"
              class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full font-mono text-label-sm cursor-pointer transition-colors"
              :class="tls.cipher_suites.includes(item.value)
                ? 'bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container'
                : 'bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant'"
              dir="ltr"
              data-digits="latin"
              @click="toggleCipherSuite(item.value)"
            >
              <span>{{ item.title }}</span>
              <span v-if="tls.cipher_suites.includes(item.value)" class="material-symbols-outlined text-[13px]" aria-hidden="true">check</span>
            </button>
          </div>
        </div>

        <label v-if="tls.utls != undefined" class="col-span-2 flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Fingerprint</span>
          <select
            v-model="tls.utls.fingerprint"
            dir="ltr"
            data-digits="latin"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in fingerprints" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>

        <template v-if="tls.reality != undefined">
          <label class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.pubKey') }}</span>
            <input
              v-model="tls.reality.public_key"
              type="text"
              dir="ltr"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Short ID</span>
            <input
              v-model="tls.reality.short_id"
              type="text"
              dir="ltr"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </template>

        <template v-if="tls.ech != undefined">
          <div class="col-span-full flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant" dir="ltr">ECH</span>
            <div class="inline-flex self-start items-center p-0.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant">
              <button
                type="button"
                :aria-pressed="useEchPath == 0"
                class="tls-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                :class="useEchPath == 0
                  ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                  : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
                @click="useEchPath = 0; delete tls.ech?.config"
              >
                {{ $t('tls.usePath') }}
              </button>
              <button
                type="button"
                :aria-pressed="useEchPath == 1"
                class="tls-mode-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                :class="useEchPath == 1
                  ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                  : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
                @click="useEchPath = 1; delete tls.ech?.config_path"
              >
                {{ $t('tls.useText') }}
              </button>
            </div>
          </div>
          <template v-if="useEchPath == 0">
            <label class="col-span-2 flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.certPath') }}</span>
              <input
                v-model="tls.ech.config_path"
                type="text"
                dir="ltr"
                class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </label>
          </template>
          <template v-else>
            <label class="col-span-2 flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.cert') }}</span>
              <textarea
                v-model="echConfigText"
                rows="3"
                dir="ltr"
                class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              ></textarea>
            </label>
          </template>
          <label class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.queryServerName') }}</span>
            <input
              v-model="tls.ech.query_server_name"
              type="text"
              dir="ltr"
              placeholder="ech.example.com"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </template>

        <label v-if="tls.handshake_timeout != undefined" class="col-span-2 flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.handshakeTimeout') }} ({{ $t('date.s') }})</span>
          <input
            v-model.number="handshakeTimeout"
            type="number"
            dir="ltr"
            min="1"
            class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>

        <!-- Refused by reality, so it is offered only for plain TLS. The forged
             hostname has to differ from the SNI, which must be set. -->
        <template v-if="tls.reality == undefined && tls.spoof != undefined">
          <label class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.spoof') }}</span>
            <input
              v-model="spoof"
              type="text"
              dir="ltr"
              placeholder="allowed.example.com"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label v-if="tls.spoof" class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.spoofMethod') }}</span>
            <select
              v-model="tls.spoof_method"
              dir="ltr"
              data-digits="latin"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
              <option v-for="m in spoofMethods" :key="m.value" :value="m.value">{{ m.title }}</option>
            </select>
          </label>
        </template>

        <template v-if="tls.fragment != undefined">
          <div
            role="switch"
            tabindex="0"
            :aria-checked="tls.fragment"
            :aria-label="$t('tls.fragment')"
            class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
            @click="tls.fragment = !tls.fragment"
            @keydown.enter.prevent="tls.fragment = !tls.fragment"
            @keydown.space.prevent="tls.fragment = !tls.fragment"
          >
            <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.fragment') }}</span>
            <ToggleSwitch :model-value="!!tls.fragment" :label="$t('tls.fragment')" @update:model-value="tls.fragment = $event" />
          </div>
          <div
            v-if="tls.fragment"
            role="switch"
            tabindex="0"
            :aria-checked="!!tls.record_fragment"
            :aria-label="$t('tls.recordFragment')"
            class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
            @click="tls.record_fragment = !tls.record_fragment"
            @keydown.enter.prevent="tls.record_fragment = !tls.record_fragment"
            @keydown.space.prevent="tls.record_fragment = !tls.record_fragment"
          >
            <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.recordFragment') }}</span>
            <ToggleSwitch :model-value="!!tls.record_fragment" :label="$t('tls.recordFragment')" @update:model-value="tls.record_fragment = $event" />
          </div>
          <label v-if="tls.fragment" class="col-span-2 flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.fragmentDelay') }} ({{ $t('date.ms') }})</span>
            <input
              v-model.number="fragmentFallbackDelay"
              type="number"
              dir="ltr"
              min="0"
              class="w-full px-2 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
        </template>
      </div>
    </template>
  </article>
</template>

<script lang="ts">
import { PropType } from 'vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import HttpUtils from '@/plugins/httputil';
import { oTls, defaultOutTls, spoofMethods } from '@/types/tls'

// The object that owns the client TLS block: an outbound, one of an inbound's
// extra addresses, or a DERP mesh node. Only what this form reads is listed.
interface TlsHolder {
  type?: string
  server?: string
  server_port?: number
  tls: oTls
}

// What api/getCertPing answers with.
interface CertPing {
  leafHash: string
}

export default {
  components: { ToggleSwitch },
  props: {
    // Outbounds, address rows and mesh nodes all bind here, so the prop asks
    // only for an object and the narrowing happens below.
    outbound: { type: Object as PropType<object>, required: true }
  },
  data() {
    const outbound = <TlsHolder>this.$props.outbound
    return {
      menu: false,
      usePath: outbound?.tls?.certificate? 1:0,
      useEchPath: outbound?.tls?.ech?.config? 1:0,
      defaults: defaultOutTls,
      alpn: [
        { title: "H3", value: 'h3' },
        { title: "H2", value: 'h2' },
        { title: "Http/1.1", value: 'http/1.1' },
      ],
      tlsVersions: [ '1.0', '1.1', '1.2', '1.3' ],
      spoofMethods,
      cipher_suites: [
        { title: "RSA-AES128-CBC-SHA", value: "TLS_RSA_WITH_AES_128_CBC_SHA" },
        { title: "RSA-AES256-CBC-SHA", value: "TLS_RSA_WITH_AES_256_CBC_SHA" },
        { title: "RSA-AES128-GCM-SHA256", value: "TLS_RSA_WITH_AES_128_GCM_SHA256" },
        { title: "RSA-AES256-GCM-SHA384", value: "TLS_RSA_WITH_AES_256_GCM_SHA384" },
        { title: "AES128-GCM-SHA256", value: "TLS_AES_128_GCM_SHA256" },
        { title: "AES256-GCM-SHA384", value: "TLS_AES_256_GCM_SHA384" },
        { title: "CHACHA20-POLY1305-SHA256", value: "TLS_CHACHA20_POLY1305_SHA256" },
        { title: "ECDHE-ECDSA-AES128-CBC-SHA", value: "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA" },
        { title: "ECDHE-ECDSA-AES256-CBC-SHA", value: "TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA" },
        { title: "ECDHE-RSA-AES128-CBC-SHA", value: "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA" },
        { title: "ECDHE-RSA-AES256-CBC-SHA", value: "TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA" },
        { title: "ECDHE-ECDSA-AES128-GCM-SHA256", value: "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256" },
        { title: "ECDHE-ECDSA-AES256-GCM-SHA384", value: "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384" },
        { title: "ECDHE-RSA-AES128-GCM-SHA256", value: "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256" },
        { title: "ECDHE-RSA-AES256-GCM-SHA384", value: "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384" },
        { title: "ECDHE-ECDSA-CHACHA20-POLY1305-SHA256", value: "TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256" },
        { title: "ECDHE-RSA-CHACHA20-POLY1305-SHA256", value: "TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256" }
      ],
      fingerprints: [
        { title: "Chrome", value: "chrome" },
        { title: "Firefox", value: "firefox" },
        { title: "Microsoft Edge", value: "edge" },
        { title: "Apple Safari", value: "safari" },
        { title: "360", value: "360" },
        { title: "QQ", value: "qq" },
        { title: "Apple IOS", value: "ios" },
        { title: "Android", value: "android" },
        { title: "Random", value: "random" },
        { title: "Randomized", value: "randomized" },
      ],
      loading: false
    }
  },
  computed: {
    // Narrow once, since no caller hands over a type the template checker could
    // follow. The computed returns the same object, so edits reach the parent.
    holder(): TlsHolder { return <TlsHolder>this.$props.outbound },
    tls(): oTls {
      return <oTls> (this.holder.tls ?? {})
    },
    tlsEnable: {
      get() { return Object.hasOwn(this.tls, 'enabled') ? this.tls.enabled : false },
      set(newValue: boolean) { this.holder.tls = newValue ? { enabled: true } : { enabled: false } }
    },
    disable_sni: {
      get() { return this.tls.disable_sni ?? false },
      set(newValue: boolean) { this.holder.tls.disable_sni = newValue ? true : undefined }
    },
    insecure: {
      get() { return this.tls.insecure ?? false },
      set(newValue: boolean) { this.holder.tls.insecure = newValue ? true : undefined }
    },
    tlsOptional(): boolean {
      // Address rows and mesh nodes carry no type, and so match nothing here.
      return !['hysteria','hysteria2','tuic','shadowtls', 'anytls', 'naive'].includes(<string>this.holder.type)
    },
    echConfigText: {
      get(): string { return this.tls.ech?.config ? this.tls.ech.config.join('\n') : '' },
      set(newValue:string) { if (this.tls.ech) this.tls.ech.config = newValue.split('\n') }
    },
    optionCert: {
      get(): boolean { return this.tls.certificate != undefined || this.tls.certificate_path != undefined },
      set(v:boolean) {
        this.usePath = 0
        if (v) {
          this.holder.tls.certificate_path = ""
        } else {
          delete this.holder.tls.certificate_path
          delete this.holder.tls.certificate
        }
      }
    },
    optionSNI: {
      get(): boolean { return this.tls.server_name != undefined },
      set(v:boolean) { this.holder.tls.server_name = v ? '' : undefined }
    },
    optionALPN: {
      get(): boolean { return this.tls.alpn != undefined },
      set(v:boolean) { this.holder.tls.alpn = v ? defaultOutTls.alpn : undefined }
    },
    optionMinV: {
      get(): boolean { return this.tls.min_version != undefined },
      set(v:boolean) { this.holder.tls.min_version = v ? defaultOutTls.min_version : undefined }
    },
    optionMaxV: {
      get(): boolean { return this.tls.max_version != undefined },
      set(v:boolean) { this.holder.tls.max_version = v ? defaultOutTls.max_version : undefined }
    },
    optionCS: {
      get(): boolean { return this.tls.cipher_suites != undefined },
      set(v:boolean) { this.holder.tls.cipher_suites = v ? defaultOutTls.cipher_suites : undefined }
    },
    optionFP: {
      get(): boolean { return this.tls.utls != undefined },
      set(v:boolean) { this.holder.tls.utls = v ? defaultOutTls.utls : undefined }
    },
    optionReality: {
      get(): boolean { return this.tls.reality != undefined },
      set(v:boolean) {
        this.holder.tls.reality = v ? defaultOutTls.reality : undefined
        // reality rejects a spoofed ClientHello, so the two cannot coexist.
        if (v) this.optionSpoof = false
      }
    },
    handshakeTimeout: {
      get(): number { return parseInt(this.tls.handshake_timeout?.replace('s', '') ?? '15') || 15 },
      set(v:number) { this.holder.tls.handshake_timeout = v > 0 ? `${v}s` : '15s' }
    },
    optionHandshake: {
      get(): boolean { return this.tls.handshake_timeout != undefined },
      set(v:boolean) {
        if (v) {
          this.holder.tls.handshake_timeout = '15s'
        } else {
          delete this.holder.tls.handshake_timeout
        }
      }
    },
    // sing-box refuses spoof_method on its own, so the method only exists
    // while a forged hostname is given.
    spoof: {
      get(): string { return this.tls.spoof ?? '' },
      set(v:string) {
        this.holder.tls.spoof = v
        if (v.length > 0) {
          this.holder.tls.spoof_method = this.tls.spoof_method ?? 'wrong-sequence'
        } else {
          delete this.holder.tls.spoof_method
        }
      }
    },
    optionSpoof: {
      get(): boolean { return this.tls.spoof != undefined },
      set(v:boolean) {
        if (v) {
          this.holder.tls.spoof = ''
        } else {
          delete this.holder.tls.spoof
          delete this.holder.tls.spoof_method
        }
      }
    },
    optionEch: {
      get(): boolean { return this.tls.ech != undefined },
      set(v:boolean) { this.holder.tls.ech = v ? defaultOutTls.ech : undefined }
    },
    optionFragment: {
      get(): boolean { return this.tls.fragment != undefined },
      set(v:boolean) {
        if (v) {
          this.holder.tls.fragment = false
        } else {
          delete this.holder.tls.fragment
          delete this.holder.tls.fragment_fallback_delay
          delete this.holder.tls.record_fragment
        }
      }
    },
    fragmentFallbackDelay: {
      get(): number { return parseInt(this.tls.fragment_fallback_delay?.replace('ms','')?? '500')?? 500 },
      set(v:number) { this.holder.tls.fragment_fallback_delay = v>0 ? `${v}ms` : undefined }
    },
    pin_sha256: {
      get(): string { return this.tls.certificate_public_key_sha256?.join(',') ?? '' },
      set(v: string) { this.holder.tls.certificate_public_key_sha256 = v.length > 0 ? v.split(',') : undefined }
    }
  },
  methods: {
    toggleAlpn(value: string) {
      const current = this.tls.alpn ?? []
      this.holder.tls.alpn = current.includes(value) ? current.filter(v => v !== value) : [...current, value]
    },
    toggleCipherSuite(value: string) {
      const current = this.tls.cipher_suites ?? []
      this.holder.tls.cipher_suites = current.includes(value) ? current.filter(v => v !== value) : [...current, value]
    },
    async pingCert() {
      this.loading = true
      const msg = await HttpUtils.post<CertPing>('api/getCertPing', {
        domain: this.holder.server,
        port: this.holder.server_port,
      })
      this.loading = false
      if (msg.success) {
        this.pin_sha256 = msg.obj.leafHash
      }
    }
  }
}
</script>
