<template>
  <CompactModal
    :visible="visible"
    icon="hub"
    :title="id > 0 ? $t('actions.edit') + ' ' + $t('objects.node') : $t('actions.addNode')"
    :summary="summary"
    @close="closeModal"
  >
    <!-- Identity strip: name, region, scheme and base path -->
    <section :aria-label="$t('objects.node')" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2">
      <label for="node-name" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.name') }}</span>
        <input
          id="node-name"
          v-model="node.name"
          type="text"
          dir="ltr"
          placeholder="uk-london-1"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label for="node-region" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.region') }}</span>
        <input
          id="node-region"
          v-model.trim="node.region"
          type="text"
          dir="ltr"
          maxlength="12"
          placeholder="UK"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label for="node-scheme" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.scheme') }}</span>
        <select
          id="node-scheme"
          v-model="node.scheme"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
          <option value="https">https</option>
          <option value="http">http</option>
        </select>
      </label>
      <label for="node-basepath" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.basePath') }}</span>
        <input
          id="node-basepath"
          v-model.trim="node.basePath"
          type="text"
          dir="ltr"
          placeholder="/app/"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </section>

    <!-- Address and port -->
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-3 gap-2">
      <label for="node-address" class="sm:col-span-2 flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.address') }}</span>
        <input
          id="node-address"
          v-model.trim="node.address"
          type="text"
          dir="ltr"
          placeholder="panel.example.com"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label for="node-port" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.port') }}</span>
        <input
          id="node-port"
          v-model.number="node.port"
          type="number"
          dir="ltr"
          min="1"
          max="65535"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </section>

    <!-- Token and switches -->
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
      <label for="node-token" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.token') }}</span>
        <div class="flex items-center gap-1">
          <input
            id="node-token"
            v-model.trim="node.token"
            :type="showToken ? 'text' : 'password'"
            dir="ltr"
            autocomplete="off"
            class="w-full min-w-0 px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
          <button
            type="button"
            :aria-label="$t('node.token')"
            :title="$t('node.token')"
            class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-soft shrink-0"
            @click="showToken = !showToken"
          >
            <span class="material-symbols-outlined" aria-hidden="true">{{ showToken ? 'visibility_off' : 'visibility' }}</span>
          </button>
        </div>
        <span class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tokenHint') }}</span>
      </label>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="node.enable"
          :aria-label="$t('enable')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="node.enable = !node.enable"
          @keydown.enter.prevent="node.enable = !node.enable"
          @keydown.space.prevent="node.enable = !node.enable"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('enable') }}</span>
          <ToggleSwitch :model-value="node.enable" :label="$t('enable')" @update:model-value="node.enable = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="node.allowPrivate"
          :aria-label="$t('node.allowPrivate')"
          class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
          @click="node.allowPrivate = !node.allowPrivate"
          @keydown.enter.prevent="node.allowPrivate = !node.allowPrivate"
          @keydown.space.prevent="node.allowPrivate = !node.allowPrivate"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('node.allowPrivate') }}</span>
          <ToggleSwitch :model-value="node.allowPrivate" :label="$t('node.allowPrivate')" @update:model-value="node.allowPrivate = $event" />
        </div>
      </div>
      <p class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.allowPrivateHint') }}</p>
    </section>

    <!-- TLS verification -->
    <FormSection
      v-if="node.scheme == 'https'"
      icon="enhanced_encryption"
      :title="$t('node.tlsVerification')"
    >
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 items-end">
        <label for="node-tls-verify" class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsVerification') }}</span>
          <select
            id="node-tls-verify"
            v-model="node.tlsVerification"
            dir="ltr"
            data-digits="latin"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
            <option v-for="item in tlsItems" :key="item.value" :value="item.value">{{ item.title }}</option>
          </select>
        </label>

        <label v-if="node.tlsVerification == 'pin'" for="node-tls-pin" class="sm:col-span-2 flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsFingerprint') }}</span>
          <input
            id="node-tls-pin"
            v-model.trim="node.tlsPin"
            type="text"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          >
        </label>
      </div>

      <div v-if="node.tlsVerification == 'mtls'" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsCert') }}</span>
          <textarea
            v-model="node.tlsCert"
            rows="3"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
        </label>
        <label class="flex flex-col gap-1">
          <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.tlsKey') }}</span>
          <textarea
            v-model="node.tlsKey"
            rows="3"
            dir="ltr"
            class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          ></textarea>
        </label>
      </div>
    </FormSection>

    <!-- Remark and description -->
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2">
      <label for="node-remark" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.remark') }}</span>
        <input
          id="node-remark"
          v-model="node.remark"
          type="text"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label for="node-desc" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.desc') }}</span>
        <input
          id="node-desc"
          v-model="node.desc"
          type="text"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
    </section>

    <!-- Test result -->
    <div
      v-if="testResult"
      class="rounded-xl border p-2.5 flex items-start gap-2 font-body text-label-sm"
      :class="testResult.ok
        ? 'border-light-success-container dark:border-dark-success-container bg-light-success-container dark:bg-dark-success-container text-light-on-success-container dark:text-dark-on-success-container'
        : 'border-light-error-container dark:border-dark-error-container bg-light-error-container dark:bg-dark-error-container text-light-on-error-container dark:text-dark-on-error-container'"
    >
      <span class="material-symbols-outlined text-[16px] shrink-0" aria-hidden="true">{{ testResult.ok ? 'check_circle' : 'error' }}</span>
      <span class="min-w-0 break-words">
        <template v-if="testResult.ok">
          {{ $t('node.testOk') }} — <span data-digits="latin">{{ testResult.latency }}{{ $t('date.ms') }}</span>
          <span v-if="testResult.panelVersion"> · {{ $t('node.versionPanel') }}: <span data-digits="latin">{{ testResult.panelVersion }}</span></span>
          <span v-if="testResult.singboxVersion"> · {{ $t('node.versionSingbox') }}: <span data-digits="latin">{{ testResult.singboxVersion }}</span></span>
        </template>
        <template v-else>
          {{ $t('node.testFail') }}: <span data-digits="latin">{{ testResult.error }}</span>
        </template>
      </span>
    </div>

    <template #footer>
      <button
        type="button"
        :disabled="testing || node.address == '' || node.token == ''"
        class="inline-flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
        @click="testConnection"
      >
        <svg v-if="testing" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">bolt</span>
        <span class="font-label text-label-lg">{{ $t('node.testConnection') }}</span>
      </button>
      <button
        type="button"
        :disabled="loading"
        class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
        @click="saveChanges"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span class="font-label text-label-lg">{{ $t('actions.save') }}</span>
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
import Data from '@/store/modules/data'
import CompactModal from '@/components/CompactModal.vue'
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import HttpUtils from '@/plugins/httputil'
import { createNode, Node, NodeStatus } from '@/types/nodes'

export default {
  components: { CompactModal, FormSection, ToggleSwitch },
  props: {
    visible: { type: Boolean, required: true },
    id: { type: Number, required: true },
    // The node being edited, as a JSON string; empty when adding.
    data: { type: String, default: '' },
  },
  emits: ['close'],
  data() {
    return {
      node: <Node>createNode(),
      loading: false,
      testing: false,
      showToken: false,
      testResult: <NodeStatus | null>null,
    }
  },
  computed: {
    tlsItems(): { title: string, value: string }[] {
      return [
        { title: this.$t('node.tlsVerify'), value: 'verify' },
        { title: this.$t('node.tlsPin'), value: 'pin' },
        { title: this.$t('node.tlsSkip'), value: 'skip' },
        { title: this.$t('node.tlsMtls'), value: 'mtls' },
      ]
    },
    summary(): string {
      const name = this.node.name || '-'
      const addr = this.node.address ? ` · ${this.node.address}:${this.node.port}` : ''
      return name + addr
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) this.resetData()
    },
  },
  methods: {
    resetData() {
      this.loading = false
      this.testing = false
      this.showToken = false
      this.testResult = null
      if (this.$props.id > 0) {
        this.node = createNode(JSON.parse(this.$props.data))
      } else {
        this.node = createNode()
      }
    },
    closeModal() {
      this.$emit('close')
    },
    async testConnection() {
      this.testing = true
      this.testResult = null
      const msg = await HttpUtils.post<NodeStatus>('api/nodeTest', { data: JSON.stringify(this.node) })
      this.testing = false
      this.testResult = msg.obj ?? { ok: false, error: msg.msg }
    },
    async saveChanges() {
      if (!this.$props.visible) return
      this.loading = true
      const success = await Data().save('nodes', this.$props.id == 0 ? 'new' : 'edit', this.node)
      this.loading = false
      if (success) this.closeModal()
    },
  },
}
</script>
