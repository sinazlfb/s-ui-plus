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
    <!-- OpenConnect defines its own TLS options too, and names the trust anchor
         after its role rather than reusing the bare `certificate` sing-box's own
         TLS config uses. Left unset it trusts the system store, so nothing here
         is required. -->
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
    </div>

    <div v-if="usePath == 0" class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.caPath') }}</span>
          <input
            v-model="tls.certificate_authority_path"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.caHint') }}</span>
        </label>
      </div>
    </div>
    <div v-else class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.ca') }}</span>
          <textarea
            v-model="caText"
            rows="4"
            dir="ltr"
            spellcheck="false"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm p-3 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
          <span class="font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.caHint') }}</span>
        </label>
      </div>
    </div>

    <!-- Mutual TLS: some deployments issue a client certificate instead of, or
         alongside, a password. -->
    <template v-if="optionMutual">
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
      <div class="grid grid-cols-12 gap-2 items-end">
        <label class="col-span-12 sm:col-span-6 flex flex-col gap-1.5">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.clientKeyPassword') }}</span>
          <input
            v-model="tls.client_key_password"
            type="password"
            dir="ltr"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
        <div class="col-span-12 sm:col-span-6 flex sm:justify-end">
      <button
        type="button"
        :aria-label="$t('actions.generate')"
        :title="$t('actions.generate')"
        :disabled="loading"
        class="inline-flex items-center justify-center w-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer disabled:opacity-55"
        @click="genClientCert"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[18px]" aria-hidden="true">vpn_key</span>
      </button>
        </div>
      </div>
    </template>

    <div v-if="optionFingerprint" class="grid grid-cols-12 gap-2">
      <div class="col-span-12">
        <ChipsInput
          v-model="peerFingerprint"
          :label="$t('types.openvpn.tls.peerFingerprint')"
  :hint="$t('types.openconnect.tls.peerFingerprintHint')"
        />
      </div>
    </div>

    <div v-if="optionServerName" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('types.openconnect.tls.serverName') }}</span>
          <input
            v-model="tls.server_name"
            class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>
    </div>

    <div v-if="optionVerify" class="grid grid-cols-12 gap-2">
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!tls.insecure"
          :aria-label="$t('tls.insecure')"
          class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="tls.insecure = !tls.insecure"
          @keydown.enter.prevent="tls.insecure = !tls.insecure"
          @keydown.space.prevent="tls.insecure = !tls.insecure"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.insecure') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!tls.insecure" :label="$t('tls.insecure')" @update:model-value="tls.insecure = $event" />
        </div>
      </div>
      <div class="col-span-12 sm:col-span-6">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!tls.system_trust_disabled"
          :aria-label="$t('types.openconnect.tls.systemTrustDisabled')"
          class="col-span-12 sm:col-span-6 self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="tls.system_trust_disabled = !tls.system_trust_disabled"
          @keydown.enter.prevent="tls.system_trust_disabled = !tls.system_trust_disabled"
          @keydown.space.prevent="tls.system_trust_disabled = !tls.system_trust_disabled"
        >
          <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.tls.systemTrustDisabled') }}</span>
          <ToggleSwitch variant="toggle" :model-value="!!tls.system_trust_disabled" :label="$t('types.openconnect.tls.systemTrustDisabled')" @update:model-value="tls.system_trust_disabled = $event" />
        </div>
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
        role="switch"
        tabindex="0"
        :aria-checked="!!optionServerName"
        :aria-label="$t('types.openconnect.tls.serverName')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionServerName = !optionServerName"
        @keydown.enter.prevent="optionServerName = !optionServerName"
        @keydown.space.prevent="optionServerName = !optionServerName"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.openconnect.tls.serverName') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionServerName" :label="$t('types.openconnect.tls.serverName')" @update:model-value="optionServerName = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!optionVerify"
        :aria-label="$t('tls.insecure')"
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="optionVerify = !optionVerify"
        @keydown.enter.prevent="optionVerify = !optionVerify"
        @keydown.space.prevent="optionVerify = !optionVerify"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.insecure') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!optionVerify" :label="$t('tls.insecure')" @update:model-value="optionVerify = $event" />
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
import { OpenConnectTls } from '@/types/endpoints'

// Material that sing-box takes either as a file path or as the PEM itself.
const pathFields = ['certificate_authority_path', 'client_certificate_path', 'client_key_path'] as const
const textFields = ['certificate_authority', 'client_certificate', 'client_key'] as const

type TextField = typeof textFields[number]

// Everything a mutual-authentication setup carries, so the option reads as on
// when the config already holds any of it.
const mutualFields = ['client_certificate', 'client_certificate_path', 'client_key', 'client_key_path', 'client_key_password'] as const

// The endpoint that owns the TLS block. OpenConnect defines its own TLS
// options, so they sit on the endpoint rather than in a panel TLS config.
interface TlsHolder {
  tag?: string
  username?: string
  tls?: OpenConnectTls
}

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
    }
  },
  computed: {
    // Narrow once. The computed returns the same object, so edits reach the
    // parent.
    holder(): TlsHolder { return <TlsHolder>this.$props.data },
    tls(): OpenConnectTls {
      return <OpenConnectTls>this.holder.tls
    },
    caText: {
      get(): string { return this.joined('certificate_authority') },
      set(v: string) { this.split('certificate_authority', v) }
    },
    clientCertText: {
      get(): string { return this.joined('client_certificate') },
      set(v: string) { this.split('client_certificate', v) }
    },
    clientKeyText: {
      get(): string { return this.joined('client_key') },
      set(v: string) { this.split('client_key', v) }
    },
    peerFingerprint: {
      get(): string[] {
        // sing-box takes a single string or a list here, so a config written
        // by hand can carry either.
        const value: string | string[] | undefined = this.tls.peer_fingerprint
        if (value == undefined) return []
        return Array.isArray(value) ? value : [value]
      },
      set(v: string[]) { this.tls.peer_fingerprint = v ?? [] }
    },
    // An option is on when the config already carries it, so opening an
    // existing endpoint shows what it actually has.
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
          return
        }
        for (const field of mutualFields) {
          delete this.tls[field]
        }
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
    optionVerify: {
      get(): boolean { return this.tls.insecure != undefined || this.tls.system_trust_disabled != undefined },
      set(v: boolean) {
        if (v) {
          this.tls.insecure = false
        } else {
          delete this.tls.insecure
          delete this.tls.system_trust_disabled
        }
      }
    },
  },
  created() {
    // Every field below writes into data.tls, so it has to exist first. An
    // empty one is dropped again when the endpoint is saved.
    if (!this.holder.tls) this.holder.tls = {}
    const tls = <OpenConnectTls>this.holder.tls
    this.usePath = textFields.some(f => tls[f] != undefined) ? 1 : 0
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
    },
    clearPaths() {
      for (const field of pathFields) delete this.tls[field]
    },
    // Named after the username where there is one, since servers that map a
    // certificate to an account usually read it from the common name.
    async genClientCert() {
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: 'tls-client', o: this.holder.username || this.holder.tag || '' })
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
      // text; there is no file on disk to point at. The key it comes with is
      // not encrypted, so a leftover key password would no longer match.
      this.clearPaths()
      this.usePath = 1
      this.tls.client_certificate = certificate
      this.tls.client_key = key
      delete this.tls.client_key_password
    },
  },
}
</script>
