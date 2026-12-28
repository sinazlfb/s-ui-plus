<template>
  <ModalShell
    :visible="visible"
    icon="http"
    width="md"
    @close="closeModal"
  >
    <template #title>
      {{ $t('actions.' + title) + " " + $t('basic.httpClient.title') }}
    </template>
    <template #actions>
      <DocLink section="httpClient" />
    </template>

    <label class="flex flex-col gap-1.5">
      <!-- The tag is how everything else points at this client. -->
      <span class="sui-field-label">{{ $t('objects.tag') }}</span>
      <input
        v-model="client.tag"
        type="text"
        dir="ltr"
        placeholder="hc-..."
        :aria-invalid="tagError.length > 0"
        :class="tagError.length > 0 ? 'border-light-error dark:border-dark-error' : 'border-light-outline-variant dark:border-dark-outline-variant'"
        class="w-full h-10 rounded-lg border bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline font-mono text-mono-sm px-3 py-2 focus:outline-none focus:border-light-primary dark:focus:border-dark-primary focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
      >
    </label>
    <p v-if="tagError.length > 0" class="font-body text-label-sm text-light-error dark:text-dark-error">
      {{ tagError }}
    </p>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('basic.httpClient.version') }}</span>
        <select
          :value="client.version ?? 0"
          class="w-full h-10 sui-field"
          dir="ltr"
          data-digits="latin"
          @change="changeVersion(Number(($event.target as HTMLSelectElement).value) as HttpVersion)"
        >
          <option v-for="v in versions" :key="v.value" :value="v.value">{{ v.title }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('basic.httpClient.engine') }}</span>
        <div class="flex items-center gap-1.5">
          <select
            :value="client.engine ?? ''"
            class="h-10 sui-field flex-1 min-w-0"
            dir="ltr"
            @change="setEngine(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="e in engines" :key="e.value" :value="e.value">{{ e.title }}</option>
          </select>
          <button
            v-if="client.engine != undefined"
            type="button"
            :aria-label="$t('basic.clear') + ' ' + $t('basic.httpClient.engine')"
            :title="$t('basic.clear')"
            class="sui-icon-btn shrink-0"
            @click="delete client.engine"
          >
            <span class="material-symbols-outlined" aria-hidden="true">close</span>
          </button>
        </div>
      </label>
    </div>

    <div
      v-if="client.version != undefined && client.version > 0"
      role="switch"
      tabindex="0"
      :aria-checked="!!client.disable_version_fallback"
      :aria-label="$t('basic.httpClient.noFallback')"
      class="sui-field-row cursor-pointer"
      @click="client.disable_version_fallback = !client.disable_version_fallback"
      @keydown.enter.prevent="client.disable_version_fallback = !client.disable_version_fallback"
      @keydown.space.prevent="client.disable_version_fallback = !client.disable_version_fallback"
    >
      <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('basic.httpClient.noFallback') }}</span>
      <ToggleSwitch
        :model-value="!!client.disable_version_fallback"
        :label="$t('basic.httpClient.noFallback')"
        @update:model-value="client.disable_version_fallback = $event"
      />
    </div>

    <label class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('listen.detour') }}</span>
      <input
        v-model="detour"
        type="text"
        dir="ltr"
        placeholder="direct"
        class="w-full h-10 sui-field"
      >
    </label>

    <QuicFields
      v-if="fieldGroup != 'none'"
      :data="client"
      :quic="fieldGroup == 'quic'"
    />
    <Headers :data="client" />
    <Dial :dial="client" />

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
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ title == 'add' ? 'add' : 'save' }}</span>
        <span class="font-label text-label-lg">{{ title == 'add' ? $t('actions.add') : $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import Dial from '@/components/Dial.vue'
import ModalShell from '@/components/ModalShell.vue'
import DocLink from '@/components/DocLink.vue'
import Headers from '@/components/Headers.vue'
import QuicFields from '@/components/QuicFields.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import RandomUtil from '@/plugins/randomUtil'
import { i18n } from '@/locales'
import type { PropType } from 'vue'
import { HttpClient, HttpVersion, QuicFields as QuicFieldNames, createHttpClient, httpFieldGroup } from '@/types/httpClient'

// The tuning fields belong to one transport or the other, so switching version
// drops the ones that no longer apply.
const versionKeys: (keyof QuicFieldNames)[] = [
  'idle_timeout',
  'keep_alive_period',
  'stream_receive_window',
  'connection_receive_window',
  'max_concurrent_streams',
  'initial_packet_size',
  'disable_path_mtu_discovery',
]

export default {
  components: { ModalShell, DocLink, Dial, Headers, QuicFields, ToggleSwitch },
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
      client: <HttpClient>createHttpClient(''),
      engines: [
        { title: 'Go', value: 'go' },
        { title: 'Apple', value: 'apple' },
      ],
      versions: [
        { title: 'Auto', value: 0 },
        { title: 'HTTP/1.1', value: 1 },
        { title: 'HTTP/2', value: 2 },
        { title: 'HTTP/3', value: 3 },
      ],
    }
  },
  computed: {
    fieldGroup(): string {
      return httpFieldGroup(this.client.version)
    },
    tagError(): string {
      const tag = this.client.tag?.trim() ?? ''
      if (tag.length == 0) return i18n.global.t('error.invalidData') + ": " + i18n.global.t('objects.tag')
      const others = <string[]>(this.$props.tags ?? [])
      const taken = this.$props.index == -1
        ? others
        : others.filter((_, i) => i != this.$props.index)
      if (taken.includes(tag)) return i18n.global.t('error.dplData') + ": " + i18n.global.t('objects.tag')
      return ''
    },
    detour: {
      get(): string { return this.client.detour ?? '' },
      set(v: string) {
        const detour = v.trim()
        if (detour) this.client.detour = detour
        else delete this.client.detour
      },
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
        this.client = <HttpClient>JSON.parse(this.$props.data)
      } else {
        this.title = "add"
        this.client = createHttpClient("hc-" + RandomUtil.randomSeq(3))
      }
    },
    changeVersion(version: HttpVersion) {
      this.client.version = version
      const group = httpFieldGroup(version)
      if (group == 'none') {
        versionKeys.forEach(key => delete this.client[key])
        return
      }
      if (group == 'http2') {
        delete this.client.initial_packet_size
        delete this.client.disable_path_mtu_discovery
      }
    },
    setEngine(engine: string) {
      if (engine == 'go' || engine == 'apple') this.client.engine = engine
      else delete this.client.engine
    },
    closeModal() {
      this.$emit('close')
    },
    saveChanges() {
      this.loading = true
      this.$emit('save', this.client)
      this.loading = false
    },
  },
}
</script>
