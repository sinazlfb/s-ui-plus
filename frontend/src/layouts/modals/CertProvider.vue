<template>
  <ModalShell
    :visible="visible"
    icon="workspace_premium"
    width="lg"
    @close="closeModal"
  >
    <template #title>
      {{ $t('actions.' + title) + " " + $t('tls.provider.title') }}
    </template>
    <template #actions>
      <DocLink section="tls" />
    </template>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
      <label class="flex flex-col gap-1.5">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</span>
        <select
          :value="provider.type"
          class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="changeType(($event.target as HTMLSelectElement).value as CertProviderType)"
        >
          <option v-for="item in types" :key="item.value" :value="item.value">{{ item.title }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-1.5">
        <!-- The tag is how a TLS config points at this provider, so it has
             to be set and unique. -->
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</span>
        <input
          v-model="provider.tag"
          type="text"
          dir="ltr"
          :class="tagError.length > 0
            ? 'border-light-error dark:border-dark-error'
            : 'border-light-outline-variant dark:border-dark-outline-variant'"
          class="w-full h-10 rounded-lg border bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </div>

    <p v-if="tagError.length > 0" class="font-body text-label-sm text-light-error dark:text-dark-error">{{ tagError }}</p>

    <AcmeVue
      v-if="provider.type == 'acme'"
      :data="provider"
    />
    <OriginCaVue
      v-else-if="provider.type == 'cloudflare-origin-ca'"
      :data="provider"
    />
    <label v-else-if="provider.type == 'tailscale'" class="flex flex-col gap-1.5">
      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.provider.endpoint') }}</span>
      <input
        :value="provider.endpoint ?? ''"
        type="text"
        dir="ltr"
        placeholder="controlplane.tailscale.com"
        class="w-full h-10 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        @input="setEndpoint(($event.target as HTMLInputElement).value)"
      >
      <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('tls.provider.endpointHint') }}</span>
    </label>

    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer sui-btn"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.cancel') }}</span>
      </button>
      <button
        type="button"
        :disabled="loading || tagError.length > 0"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed sui-btn"
        @click="saveChanges"
      >
        <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import AcmeVue from '@/components/tls/Acme.vue'
import ModalShell from '@/components/ModalShell.vue'
import OriginCaVue from '@/components/tls/OriginCa.vue'
import DocLink from '@/components/DocLink.vue'
import Data from '@/store/modules/data'
import RandomUtil from '@/plugins/randomUtil'
import { i18n } from '@/locales'
import { certProvider, CertProviderType, createCertProvider } from '@/types/tls'
import type { PropType } from 'vue'

export default {
  components: { ModalShell, AcmeVue, OriginCaVue, DocLink },
  props: {
    visible: { type: Boolean, required: true },
    data: { type: String, required: true },
    index: { type: Number, required: true },
    tags: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close', 'save'],
  data() {
    return {
      title: "add",
      loading: false,
      provider: <certProvider>createCertProvider('acme'),
    }
  },
  computed: {
    // ACME is hidden on Windows, where it does not work (#1189), but an
    // existing one stays editable rather than silently changing type.
    types(): { title: string; value: CertProviderType }[] {
      const all: { title: string; value: CertProviderType }[] = [
        { title: 'ACME', value: 'acme' },
        { title: 'Tailscale', value: 'tailscale' },
        { title: 'Cloudflare Origin CA', value: 'cloudflare-origin-ca' },
      ]
      if (Data().os === 'windows' && this.provider.type !== 'acme') {
        return all.filter(t => t.value !== 'acme')
      }
      return all
    },
    tagError(): string {
      const tag = this.provider.tag?.trim() ?? ''
      if (tag.length == 0) return i18n.global.t('error.invalidData') + ": " + i18n.global.t('objects.tag')
      const others = <string[]>(this.$props.tags ?? [])
      const taken = this.$props.index == -1
        ? others
        : others.filter((_, i) => i != this.$props.index)
      if (taken.includes(tag)) return i18n.global.t('error.dplData') + ": " + i18n.global.t('objects.tag')
      return ''
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) this.updateData()
    },
  },
  methods: {
    updateData() {
      if (this.$props.index != -1) {
        this.title = "edit"
        this.provider = <certProvider>JSON.parse(this.$props.data)
      } else {
        this.title = "add"
        this.provider = createCertProvider('acme', "cert-" + RandomUtil.randomSeq(3))
      }
    },
    // Each type has its own option set, so the fields of the one being left
    // behind are dropped rather than carried over as unknown keys.
    changeType(type: CertProviderType) {
      this.provider = createCertProvider(type, this.provider.tag)
    },
    // Tailscale's endpoint is optional and left out rather than stored empty.
    setEndpoint(value: string) {
      if (this.provider.type !== 'tailscale') return
      const endpoint = value.trim()
      if (endpoint) this.provider.endpoint = endpoint
      else delete this.provider.endpoint
    },
    closeModal() {
      this.$emit('close')
    },
    saveChanges() {
      this.loading = true
      this.$emit('save', this.provider)
      this.loading = false
    },
  },
}
</script>
