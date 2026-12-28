<template>
  <CompactModal
    :visible="visible"
    icon="enhanced_encryption"
    :title="$t('actions.' + title) + ' ' + $t('tls.profileTitle')"
    :doc-url="docUrl"
    :summary="summary"
    width="3xl"
    @close="closeModal"
  >
    <section :aria-label="$t('tls.profileTitle')" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <label for="tls-kind" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.kind') }}</span>
        <select
          id="tls-kind"
          v-model.number="tlsType"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="changeTlsType"
        >
          <option :value="0">TLS</option>
          <option :value="1">Reality</option>
        </select>
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.profileName') }}</span>
        <input
          v-model="tls.name"
          type="text"
          dir="ltr"
          placeholder="tls-edge-2"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label for="tls-sni" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.sni') }}</span>
        <input
          id="tls-sni"
          v-model="serverName"
          type="text"
          dir="ltr"
          placeholder="api.example.com"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label v-if="tlsType == 0" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.provider.title') }}</span>
        <select
          v-model="selectedProvider"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option value="">—</option>
          <option v-for="tag in providerTags" :key="tag" :value="tag">{{ tag }}</option>
        </select>
      </label>
    </section>

    <details class="group shrink-0 rounded-xl border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low p-2.5">
      <summary class="flex items-center justify-between gap-2 cursor-pointer list-none">
        <span class="flex items-center gap-1.5">
          <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">tune</span>
          <span class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.options') }}</span>
        </span>
        <span class="material-symbols-outlined text-[18px] text-light-on-surface-variant dark:text-dark-on-surface-variant transition-transform group-open:rotate-180" aria-hidden="true">expand_more</span>
      </summary>

      <div class="flex flex-col gap-2 pt-2">

        <!-- TLS server certificate source -->
        <template v-if="tlsType == 0">
          <div v-if="inTls.certificate_provider == undefined" class="flex flex-col gap-2">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="inline-flex p-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface">
                <button
                  type="button"
                  class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                  :class="usePath == 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  @click="usePath = 0; inTls.key = undefined; inTls.certificate = undefined"
                >{{ $t('tls.usePath') }}</button>
                <button
                  type="button"
                  class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                  :class="usePath == 1 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                  @click="usePath = 1; inTls.certificate_path = undefined; inTls.key_path = undefined"
                >{{ $t('tls.useText') }}</button>
              </div>
              <button
                type="button"
                :aria-label="$t('actions.generate')"
                :title="$t('actions.generate')"
                :disabled="loading"
                class="sui-icon-btn sui-icon-btn-soft-primary"
                @click="genSelfSigned"
              >
                <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
                <span v-else class="material-symbols-outlined" aria-hidden="true">key</span>
              </button>
            </div>

            <div v-if="usePath == 0" class="grid grid-cols-1 gap-2">
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.certPath') }}</span>
                <input
                  v-model="inTls.certificate_path"
                  type="text"
                  dir="ltr"
                  class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </label>
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.keyPath') }}</span>
                <input
                  v-model="inTls.key_path"
                  type="text"
                  dir="ltr"
                  class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </label>
            </div>
            <div v-else class="grid grid-cols-1 gap-2">
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.cert') }}</span>
                <textarea
                  v-model="certText"
                  rows="3"
                  dir="ltr"
                  class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                ></textarea>
              </label>
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.key') }}</span>
                <textarea
                  v-model="keyText"
                  rows="3"
                  dir="ltr"
                  class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                ></textarea>
              </label>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <div
              role="switch"
              tabindex="0"
              :aria-checked="disableSni"
              :aria-label="$t('tls.disableSni')"
              class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer"
              @click="disableSni = !disableSni"
              @keydown.enter.prevent="disableSni = !disableSni"
              @keydown.space.prevent="disableSni = !disableSni"
            >
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.disableSni') }}</span>
              <ToggleSwitch :model-value="disableSni" :label="$t('tls.disableSni')" @update:model-value="disableSni = $event" />
            </div>
            <div
              role="switch"
              tabindex="0"
              :aria-checked="insecure"
              :aria-label="$t('tls.insecure')"
              class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer"
              @click="insecure = !insecure"
              @keydown.enter.prevent="insecure = !insecure"
              @keydown.space.prevent="insecure = !insecure"
            >
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.insecure') }}</span>
              <ToggleSwitch :model-value="insecure" :label="$t('tls.insecure')" @update:model-value="insecure = $event" />
            </div>
          </div>
        </template>

        <!-- Reality server options -->
        <template v-if="outTls.reality && inTls.reality">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
            <label class="sm:col-span-2 flex flex-col gap-1.5">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.shdwTls.hs') }}</span>
              <input
                v-model="inTls.reality.handshake.server"
                type="text"
                dir="ltr"
                class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </label>
            <label class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</span>
              <input
                v-model="server_port"
                type="number"
                dir="ltr"
                min="0"
                class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </label>
          </div>

          <div class="flex flex-wrap items-center justify-end gap-2">
            <button
              type="button"
              :aria-label="$t('actions.generate')"
              :title="$t('actions.generate')"
              :disabled="loading"
              class="sui-icon-btn sui-icon-btn-soft-primary"
              @click="genRealityKey"
            >
              <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
              <span v-else class="material-symbols-outlined" aria-hidden="true">key</span>
            </button>
          </div>

          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.privKey') }}</span>
            <input
              v-model="inTls.reality.private_key"
              type="text"
              dir="ltr"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.pubKey') }}</span>
            <input
              v-model="outTls.reality.public_key"
              type="text"
              dir="ltr"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            >
          </label>
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Short IDs</span>
            <div class="flex items-center gap-1.5">
              <input
                v-model="short_id"
                type="text"
                dir="ltr"
                class="flex-1 min-w-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
              <button
                type="button"
                :aria-label="$t('actions.generate')"
                :title="$t('actions.generate')"
                class="sui-icon-btn sui-icon-btn-soft"
                @click="randomSID"
              >
                <span class="material-symbols-outlined" aria-hidden="true">refresh</span>
              </button>
            </div>
          </label>
          <label v-if="optionTime" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Max Time Difference</span>
            <div class="flex items-center gap-1.5">
              <input
                v-model.number="max_time"
                type="number"
                dir="ltr"
                min="1"
                class="flex-1 min-w-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.m') }}</span>
            </div>
          </label>
        </template>

        <!-- Compact optional feature switches -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <template v-if="tlsType == 0">
            <div role="switch" tabindex="0" :aria-checked="optionALPN" aria-label="ALPN" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionALPN = !optionALPN" @keydown.enter.prevent="optionALPN = !optionALPN" @keydown.space.prevent="optionALPN = !optionALPN">
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">ALPN</span>
              <ToggleSwitch :model-value="optionALPN" label="ALPN" @update:model-value="optionALPN = $event" />
            </div>
            <div role="switch" tabindex="0" :aria-checked="optionMinV" :aria-label="$t('tls.minVer')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionMinV = !optionMinV" @keydown.enter.prevent="optionMinV = !optionMinV" @keydown.space.prevent="optionMinV = !optionMinV">
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.minVer') }}</span>
              <ToggleSwitch :model-value="optionMinV" :label="$t('tls.minVer')" @update:model-value="optionMinV = $event" />
            </div>
            <div role="switch" tabindex="0" :aria-checked="optionMaxV" :aria-label="$t('tls.maxVer')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionMaxV = !optionMaxV" @keydown.enter.prevent="optionMaxV = !optionMaxV" @keydown.space.prevent="optionMaxV = !optionMaxV">
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.maxVer') }}</span>
              <ToggleSwitch :model-value="optionMaxV" :label="$t('tls.maxVer')" @update:model-value="optionMaxV = $event" />
            </div>
            <div role="switch" tabindex="0" :aria-checked="optionCS" :aria-label="$t('tls.cs')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionCS = !optionCS" @keydown.enter.prevent="optionCS = !optionCS" @keydown.space.prevent="optionCS = !optionCS">
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.cs') }}</span>
              <ToggleSwitch :model-value="optionCS" :label="$t('tls.cs')" @update:model-value="optionCS = $event" />
            </div>
            <div role="switch" tabindex="0" :aria-checked="optionSpoof" :aria-label="$t('tls.spoof')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionSpoof = !optionSpoof" @keydown.enter.prevent="optionSpoof = !optionSpoof" @keydown.space.prevent="optionSpoof = !optionSpoof">
              <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.spoof') }}</span>
              <ToggleSwitch :model-value="optionSpoof" :label="$t('tls.spoof')" @update:model-value="optionSpoof = $event" />
            </div>
          </template>
          <div v-else role="switch" tabindex="0" :aria-checked="optionTime" aria-label="Max Time Difference" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionTime = !optionTime" @keydown.enter.prevent="optionTime = !optionTime" @keydown.space.prevent="optionTime = !optionTime">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">Max Time Difference</span>
            <ToggleSwitch :model-value="optionTime" label="Max Time Difference" @update:model-value="optionTime = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="optionHandshake" :aria-label="$t('tls.handshakeTimeout')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionHandshake = !optionHandshake" @keydown.enter.prevent="optionHandshake = !optionHandshake" @keydown.space.prevent="optionHandshake = !optionHandshake">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.handshakeTimeout') }}</span>
            <ToggleSwitch :model-value="optionHandshake" :label="$t('tls.handshakeTimeout')" @update:model-value="optionHandshake = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="optionStore" :aria-label="$t('tls.store')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionStore = !optionStore" @keydown.enter.prevent="optionStore = !optionStore" @keydown.space.prevent="optionStore = !optionStore">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.store') }}</span>
            <ToggleSwitch :model-value="optionStore" :label="$t('tls.store')" @update:model-value="optionStore = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="optionKtls" :aria-label="$t('tls.ktls')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionKtls = !optionKtls" @keydown.enter.prevent="optionKtls = !optionKtls" @keydown.space.prevent="optionKtls = !optionKtls">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.ktls') }}</span>
            <ToggleSwitch :model-value="optionKtls" :label="$t('tls.ktls')" @update:model-value="optionKtls = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="optionFP" aria-label="UTLS" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionFP = !optionFP" @keydown.enter.prevent="optionFP = !optionFP" @keydown.space.prevent="optionFP = !optionFP">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">UTLS</span>
            <ToggleSwitch :model-value="optionFP" label="UTLS" @update:model-value="optionFP = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="optionClientAuth" :aria-label="$t('tls.mutual')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="optionClientAuth = !optionClientAuth" @keydown.enter.prevent="optionClientAuth = !optionClientAuth" @keydown.space.prevent="optionClientAuth = !optionClientAuth">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.mutual') }}</span>
            <ToggleSwitch :model-value="optionClientAuth" :label="$t('tls.mutual')" @update:model-value="optionClientAuth = $event" />
          </div>
        </div>

        <!-- Optional TLS fields -->
        <template v-if="tlsType == 0">
          <MultiSelect v-if="optionALPN" v-model="alpnValues" :items="alpn" label="ALPN" placeholder="ALPN" />
          <div v-if="optionMinV" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <label class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.minVer') }}</span>
              <select v-model="inTls.min_version" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
                <option v-for="v in tlsVersions" :key="v" :value="v">{{ v }}</option>
              </select>
            </label>
            <label v-if="optionMaxV" class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.maxVer') }}</span>
              <select v-model="inTls.max_version" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
                <option v-for="v in tlsVersions" :key="v" :value="v">{{ v }}</option>
              </select>
            </label>
          </div>
          <label v-else-if="optionMaxV" class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.maxVer') }}</span>
            <select v-model="inTls.max_version" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
              <option v-for="v in tlsVersions" :key="v" :value="v">{{ v }}</option>
            </select>
          </label>
          <MultiSelect v-if="optionCS" v-model="cipherSuiteValues" :items="cipher_suites" :label="$t('tls.cs')" :placeholder="$t('tls.cs')" />
          <div v-if="optionSpoof" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <label class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.spoof') }}</span>
              <input v-model="spoof" type="text" dir="ltr" placeholder="allowed.example.com" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
            </label>
            <label v-if="outTls.spoof" class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.spoofMethod') }}</span>
              <select v-model="outTls.spoof_method" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
                <option v-for="m in spoofMethods" :key="m.value" :value="m.value">{{ m.title }}</option>
              </select>
            </label>
          </div>
        </template>

        <div v-if="optionHandshake" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.handshakeTimeout') }}</span>
            <div class="flex items-center gap-1.5">
              <input v-model.number="handshakeTimeout" type="number" dir="ltr" min="1" class="flex-1 min-w-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
              <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.s') }}</span>
            </div>
          </label>
        </div>

        <label v-if="optionStore" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.store') }}</span>
          <select v-model="inTls.store" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
            <option v-for="s in storeItems" :key="s.value" :value="s.value">{{ s.title }}</option>
          </select>
        </label>

        <div v-if="optionKtls" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div role="switch" tabindex="0" :aria-checked="!!inTls.kernel_tx" :aria-label="$t('tls.kernelTx')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="inTls.kernel_tx = !inTls.kernel_tx" @keydown.enter.prevent="inTls.kernel_tx = !inTls.kernel_tx" @keydown.space.prevent="inTls.kernel_tx = !inTls.kernel_tx">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.kernelTx') }}</span>
            <ToggleSwitch :model-value="!!inTls.kernel_tx" :label="$t('tls.kernelTx')" @update:model-value="inTls.kernel_tx = $event" />
          </div>
          <div role="switch" tabindex="0" :aria-checked="!!inTls.kernel_rx" :aria-label="$t('tls.kernelRx')" class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface dark:bg-dark-surface cursor-pointer" @click="inTls.kernel_rx = !inTls.kernel_rx" @keydown.enter.prevent="inTls.kernel_rx = !inTls.kernel_rx" @keydown.space.prevent="inTls.kernel_rx = !inTls.kernel_rx">
            <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.kernelRx') }}</span>
            <ToggleSwitch :model-value="!!inTls.kernel_rx" :label="$t('tls.kernelRx')" @update:model-value="inTls.kernel_rx = $event" />
          </div>
        </div>

        <label v-if="optionFP && outTls.utls" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Fingerprint</span>
          <select v-model="outTls.utls.fingerprint" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
            <option v-for="f in fingerprints" :key="f.value" :value="f.value">{{ f.title }}</option>
          </select>
        </label>

        <!-- Mutual TLS -->
        <template v-if="optionClientAuth">
          <div class="flex flex-col gap-2">
            <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.mutual') }}</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientAuth') }}</span>
                <select v-model="clientAuth" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
                  <option value="">—</option>
                  <option v-for="c in clientAuthTypes" :key="c.value" :value="c.value">{{ c.title }}</option>
                </select>
              </label>
              <div class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCa') }}</span>
                <div class="inline-flex p-0.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface self-start">
                  <button
                    type="button"
                    class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                    :class="useClientPath == 0 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                    @click="useClientPath = 0; switchClientTls(true)"
                  >{{ $t('tls.usePath') }}</button>
                  <button
                    type="button"
                    class="px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
                    :class="useClientPath == 1 ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary' : 'text-light-on-surface-variant dark:text-dark-on-surface-variant'"
                    @click="useClientPath = 1; switchClientTls(false)"
                  >{{ $t('tls.useText') }}</button>
                </div>
              </div>
            </div>

            <ChipsInput v-if="useClientPath == 0" :model-value="inTls.client_certificate_path ?? []" :label="$t('tls.clientCaPath')" @update:model-value="inTls.client_certificate_path = $event" />
            <label v-else class="flex flex-col gap-1">
              <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCa') }}</span>
              <textarea v-model="clientCaText" rows="3" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"></textarea>
            </label>

            <div v-if="useClientPath == 0" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCertPath') }}</span>
                <input v-model="outTls.client_certificate_path" type="text" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
              </label>
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientKeyPath') }}</span>
                <input v-model="outTls.client_key_path" type="text" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
              </label>
            </div>
            <div v-else class="grid grid-cols-1 gap-2">
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientCert') }}</span>
                <textarea v-model="clientCertText" rows="3" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"></textarea>
              </label>
              <label class="flex flex-col gap-1">
                <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.clientKey') }}</span>
                <textarea v-model="clientKeyText" rows="3" dir="ltr" class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"></textarea>
              </label>
            </div>

            <ChipsInput :model-value="inTls.client_certificate_public_key_sha256 ?? []" :label="$t('tls.clientPin')" @update:model-value="inTls.client_certificate_public_key_sha256 = $event" />
          </div>
        </template>

        <label v-if="tlsType == 1 && optionTime" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">Max Time Difference</span>
          <div class="flex items-center gap-1.5">
            <input v-model.number="max_time" type="number" dir="ltr" min="1" class="flex-1 min-w-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm tabular-nums px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary">
            <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.m') }}</span>
          </div>
        </label>

        <EchVue :i-tls="inTls" :o-tls="outTls" />
      </div>
    </details>

    <template #footer>
      <button
        type="button"
        :disabled="loading"
        class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
        @click="saveChanges"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span class="font-label text-label-lg">{{ $t('actions.save') + ' ' + $t('tls.profileUnit') }}</span>
      </button>
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </CompactModal>
</template>


<script lang="ts">
import { tls, iTls, defaultInTls, oTls, defaultOutTls, spoofMethods } from '@/types/tls'
import CompactModal from '@/components/CompactModal.vue'
import { TLS_DOC } from '@/plugins/docs'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import EchVue from '@/components/tls/Ech.vue'
import HttpUtils from '@/plugins/httputil'
import { push } from 'notivue'
import { i18n } from '@/locales'
import RandomUtil from '@/plugins/randomUtil'
import type { PropType } from 'vue'
export default {
  components: { CompactModal, ToggleSwitch, MultiSelect, ChipsInput, EchVue },
  props: {
    visible: { type: Boolean, required: true },
    data: { type: String, required: true },
    id: { type: Number, required: true },
    providers: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close', 'save'],
  data() {
    return {
      tls: <tls>{ id: 0, name: '', server: <iTls>{ enabled: true }, client: <oTls>{} },
      title: "add",
      loading: false,
      menu: false,
      tlsType: 0,
      usePath: 0,
      alpn: [
        { title: "H3", value: 'h3' },
        { title: "H2", value: 'h2' },
        { title: "Http/1.1", value: 'http/1.1' },
      ],
      tlsVersions: [ '1.0', '1.1', '1.2', '1.3' ],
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
      storeItems: [
        { title: "Mozilla", value: "mozilla" },
        { title: "Chrome", value: "chrome" },
      ],
      useClientPath: 0,
      clientAuthTypes: [
        { title: "No", value: "no" },
        { title: "Request", value: "request" },
        { title: "Require Any", value: "require-any" },
        { title: "Verify If Given", value: "verify-if-given" },
        { title: "Require And Verify", value: "require-and-verify" },
      ],
      spoofMethods,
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
      ]
    }
  },
  computed: {
    docUrl(): string {
      return TLS_DOC
    },
    summary(): string {
      const kind = this.tlsType == 1 ? 'Reality' : 'TLS'
      return `${kind} · ${this.tls.name || '-'}`
    },
    providerTags(): string[] {
      return <string[]>(this.$props.providers ?? [])
    },
    inTls(): iTls {
      return this.tls.server
    },
    outTls(): oTls {
      return this.tls.client
    },
    serverName: {
      get(): string { return this.inTls.server_name ?? '' },
      set(v: string) { this.inTls.server_name = v.length > 0 ? v : undefined }
    },
    selectedProvider: {
      get(): string { return this.inTls.certificate_provider ?? '' },
      set(v: string) { this.inTls.certificate_provider = v.length > 0 ? v : undefined }
    },
    clientAuth: {
      get(): string { return this.inTls.client_authentication ?? '' },
      set(v: string) { this.inTls.client_authentication = v.length > 0 ? v : undefined }
    },
    alpnValues: {
      get(): (string | number)[] { return this.inTls.alpn ?? [] },
      set(v: (string | number)[]) { this.inTls.alpn = v as string[] }
    },
    cipherSuiteValues: {
      get(): (string | number)[] { return this.inTls.cipher_suites ?? [] },
      set(v: (string | number)[]) { this.inTls.cipher_suites = v as string[] }
    },
    clientCaText: {
      get(): string { return this.inTls.client_certificate ? this.inTls.client_certificate.join('\n') : '' },
      set(v: string) { this.inTls.client_certificate = v ? v.split('\n') : undefined }
    },
    clientCertText: {
      get(): string { return this.outTls.client_certificate ? this.outTls.client_certificate.join('\n') : '' },
      set(v: string) { this.outTls.client_certificate = v ? v.split('\n') : undefined }
    },
    clientKeyText: {
      get(): string { return this.outTls.client_key ? this.outTls.client_key.join('\n') : '' },
      set(v: string) { this.outTls.client_key = v ? v.split('\n') : undefined }
    },
    certText: {
      get(): string { return this.inTls.certificate ? this.inTls.certificate.join('\n') : '' },
      set(v:string) { this.inTls.certificate = v.split('\n') }
    },
    keyText: {
      get(): string { return this.inTls.key ? this.inTls.key.join('\n') : '' },
      set(v:string) { this.inTls.key = v.split('\n') }
    },
    disableSni: {
      get() { return this.outTls.disable_sni ?? false },
      set(v: boolean) { this.tls.client.disable_sni = v ? true : undefined }
    },
    insecure: {
      get() { return this.outTls.insecure ?? false },
      set(v: boolean) { this.tls.client.insecure = v ? true : undefined }
    },
    server_port: {
      get() { return this.inTls.reality?.handshake?.server_port ? this.inTls.reality.handshake.server_port : 443 },
      // The field is a plain v-model on a number input, so it arrives as a
      // string; a programmatic set may still hand over a number.
      set(v: string | number) {
        if (this.inTls.reality){
          const s = String(v)
          this.inTls.reality.handshake.server_port = s.length == 0 || Number(s) == 0 ? 443 : parseInt(s)
        }
      }
    },
    short_id: {
      get() { return this.inTls.reality?.short_id ? this.inTls.reality.short_id.join(',') : undefined },
      set(v: string) {
        if (this.inTls.reality){
          this.inTls.reality.short_id = v.length > 0 ? v.split(',') : []
        }
      }
    },
    max_time: {
      get() { return this.inTls?.reality?.max_time_difference ? this.inTls.reality.max_time_difference.replace('m','') : 1 },
      set(v: number) {
        if (this.inTls.reality){
          this.inTls.reality.max_time_difference = v > 0 ? v + 'm' : '1m'
        }
      }
    },
    optionClientAuth: {
      get(): boolean {
        return this.inTls.client_certificate_path != undefined
          || this.inTls.client_certificate != undefined
      },
      set(v: boolean) {
        if (v) {
          this.switchClientTls(true)
        } else {
          this.inTls.client_authentication = undefined
          this.inTls.client_certificate_path = undefined
          this.inTls.client_certificate = undefined
          this.outTls.client_certificate_path = undefined
          this.outTls.client_key_path = undefined
          this.outTls.client_certificate = undefined
          this.outTls.client_key = undefined
          this.inTls.client_certificate_public_key_sha256 = undefined
        }
      }
    },
    optionSNI: {
      get(): boolean { return this.inTls.server_name != undefined },
      set(v:boolean) { this.inTls.server_name = v ? '' : undefined }
    },
    optionALPN: {
      get(): boolean { return this.inTls.alpn != undefined },
      set(v:boolean) { this.inTls.alpn = v ? defaultInTls.alpn : undefined }
    },
    optionMinV: {
      get(): boolean { return this.inTls.min_version != undefined },
      set(v:boolean) { this.inTls.min_version = v ? defaultInTls.min_version : undefined }
    },
    optionMaxV: {
      get(): boolean { return this.inTls.max_version != undefined },
      set(v:boolean) { this.inTls.max_version = v ? defaultInTls.max_version : undefined }
    },
    optionCS: {
      get(): boolean { return this.inTls.cipher_suites != undefined },
      set(v:boolean) { this.inTls.cipher_suites = v ? defaultInTls.cipher_suites : undefined }
    },
    optionFP: {
      get(): boolean { return this.outTls.utls != undefined },
      set(v:boolean) { this.outTls.utls = v ? defaultOutTls.utls : undefined }
    },
    // Written on the server side alone; out_json hands the same value to the
    // client, as it does for the versions and cipher suites.
    handshakeTimeout: {
      get(): number { return parseInt(this.inTls.handshake_timeout?.replace('s', '') ?? '15') || 15 },
      set(v: number) { this.inTls.handshake_timeout = v > 0 ? `${v}s` : '15s' }
    },
    optionHandshake: {
      get(): boolean { return this.inTls.handshake_timeout != undefined },
      set(v: boolean) { this.inTls.handshake_timeout = v ? '15s' : undefined }
    },
    // sing-box refuses spoof_method on its own, so the method only exists
    // while a forged hostname is given.
    spoof: {
      get(): string { return this.outTls.spoof ?? '' },
      set(v: string) {
        this.outTls.spoof = v
        this.outTls.spoof_method = v.length > 0 ? (this.outTls.spoof_method ?? 'wrong-sequence') : undefined
      }
    },
    optionSpoof: {
      get(): boolean { return this.outTls.spoof != undefined },
      set(v: boolean) {
        if (v) {
          this.outTls.spoof = ''
        } else {
          this.outTls.spoof = undefined
          this.outTls.spoof_method = undefined
        }
      }
    },
    optionStore: {
      get(): boolean { return this.inTls.store != undefined },
      set(v:boolean) { this.inTls.store = v ? 'mozilla' : undefined }
    },
    optionKtls: {
      get(): boolean { return this.inTls.kernel_tx != undefined || this.inTls.kernel_rx != undefined },
      set(v:boolean) {
        if (v) {
          this.inTls.kernel_tx = false
          this.inTls.kernel_rx = false
        } else {
          delete this.inTls.kernel_tx
          delete this.inTls.kernel_rx
        }
      }
    },
    optionEch: {
      get(): boolean { return this.outTls.ech != undefined },
      set(v:boolean) { this.outTls.ech = v ? defaultOutTls.ech : undefined }
    },
    optionTime: {
      get(): boolean { return this.inTls?.reality?.max_time_difference != undefined },
      set(v:boolean) { if (this.inTls.reality) this.inTls.reality.max_time_difference = v ? "1m" : undefined }
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData(this.$props.id)
      }
    },
  },
  methods: {
    switchClientTls(isPath: boolean) {
      if (isPath) {
        this.inTls.client_certificate = undefined
        this.outTls.client_certificate = undefined
        this.outTls.client_key = undefined
        this.inTls.client_certificate_path = []
        this.outTls.client_certificate_path = ''
        this.outTls.client_key_path = ''
      } else {
        this.inTls.client_certificate_path = undefined
        this.outTls.client_certificate_path = undefined
        this.outTls.client_key_path = undefined
        this.inTls.client_certificate = []
        this.outTls.client_certificate = []
        this.outTls.client_key = []
      }
    },
    updateData(id: number) {
      if (id > 0) {
        const newData = <tls>JSON.parse(this.$props.data)
        this.tls = newData
        if (this.tls.server == null) this.tls.server = { enabled: true }
        if (this.tls.client == null) this.tls.client = {}
        this.tlsType = newData.server?.reality == undefined ? 0 : 1
        this.usePath = newData.server?.key == undefined ? 0 : 1
        // A stored config that carries the certificates inline should open on
        // the text side of the toggle.
        this.useClientPath = (newData.server?.client_certificate == undefined
          && newData.client?.client_certificate == undefined
          && newData.client?.client_key == undefined) ? 0 : 1
        this.title = "edit"
      }
      else {
        this.tls = <tls>{ id: 0, name: '', server: {enabled: true}, client: {} }
        this.tlsType = 0
        this.usePath = 0
        this.useClientPath = 0
        this.title = "add"
      }
    },
    changeTlsType(){
      if (this.tlsType) {
        this.tls.server = <iTls>{
          enabled: true,
          reality: { enabled: true, handshake: { server_port: 443 }, short_id: RandomUtil.randomShortId() },
          server_name: ""
        }
        this.tls.client = <oTls>{ reality: { public_key: "" }, utls: defaultOutTls.utls }
      } else {
        this.tls.server = <iTls>{ enabled: true }
        this.tls.client = <oTls>{}
      }
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    saveChanges() {
      this.loading = true
      this.$emit('save', this.tls)
      this.loading = false
    },
    async genSelfSigned(){
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: "tls", o: this.inTls.server_name?? "''" })
      this.loading = false
      if (msg.success) {
        this.inTls.key_path=undefined
        this.inTls.certificate_path=undefined
        this.usePath = 1
        if (msg.obj.length>0){
          let privateKey = <string[]>[]
          let publicKey = <string[]>[]
          let isPrivateKey = false
          let isPublicKey = false

          msg.obj.forEach((line:string) => {
              if (line === "-----BEGIN PRIVATE KEY-----") {
                  isPrivateKey = true
                  isPublicKey = false
                  privateKey.push(line)
              } else if (line === "-----END PRIVATE KEY-----") {
                  isPrivateKey = false
                  privateKey.push(line)
              } else if (line === "-----BEGIN CERTIFICATE-----") {
                  isPublicKey = true
                  isPrivateKey = false
                  publicKey.push(line)
              } else if (line === "-----END CERTIFICATE-----") {
                  isPublicKey = false
                  publicKey.push(line)
              } else if (isPrivateKey) {
                  privateKey.push(line)
              } else if (isPublicKey) {
                  publicKey.push(line)
              }
          })
          this.inTls.key = privateKey?? undefined
          this.inTls.certificate = publicKey?? undefined

        } else {
          push.error({
            message: i18n.global.t('error') + ": " + msg.obj
          })
        }
      }
    },
    async genRealityKey(){
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: "reality" })
      this.loading = false
      if (msg.success) {
        msg.obj.forEach((line:string) => {
          if (this.inTls.reality && this.outTls.reality){
            if (line.startsWith("PrivateKey")){
              this.inTls.reality.private_key = line.substring(12)
            }
            if (line.startsWith("PublicKey")){
              this.outTls.reality.public_key = line.substring(11)
            }
          }
        })
      } else {
        push.error({
          message: i18n.global.t('error') + ": " + msg.obj
        })
      }
    },
    randomSID(){
      this.short_id = RandomUtil.randomShortId().join(',')
    }
  }
}
</script>