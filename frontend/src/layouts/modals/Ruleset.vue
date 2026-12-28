<template>
  <ModalShell
    :visible="visible"
    icon="library_add"
    width="md"
    @close="closeModal"
  >
    <template #title>
      {{ $t('actions.' + title) + " " + $t('objects.ruleset') }}
    </template>
    <template #actions>
      <DocLink section="ruleset" />
    </template>

    <label class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('objects.tag') }}</span>
      <input
        v-model="rule_set.tag"
        type="text"
        dir="ltr"
        placeholder="rs-..."
        class="w-full h-10 sui-field"
      >
    </label>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('type') }}</span>
        <select
          :value="rule_set.type"
          class="w-full h-10 sui-field"
          dir="ltr"
          data-digits="latin"
          @change="changeType(($event.target as HTMLSelectElement).value)"
        >
          <option value="local">{{ $t('ruleset.local') }}</option>
          <option value="remote">{{ $t('ruleset.remote') }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('ruleset.format') }}</span>
        <select
          :value="rule_set.format"
          class="w-full h-10 sui-field"
          dir="ltr"
          data-digits="latin"
          @change="setFormat(($event.target as HTMLSelectElement).value)"
        >
          <option value="source">source</option>
          <option value="binary">binary</option>
        </select>
      </label>
    </div>

    <label v-if="rule_set.type == 'local'" class="flex flex-col gap-1.5">
      <span class="sui-field-label">{{ $t('transport.path') }}</span>
      <input
        v-model="rule_set.path"
        type="text"
        dir="ltr"
        placeholder="/etc/sing-box/..."
        class="w-full h-10 sui-field"
      >
    </label>

    <template v-else>
      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">URL</span>
        <input
          v-model="rule_set.url"
          type="text"
          dir="ltr"
          placeholder="https://..."
          class="w-full h-10 sui-field"
        >
      </label>

      <!-- Download over a shared client, or over a single outbound. The two
           are alternatives, so choosing one clears the other. -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-gutter-md">
        <label class="flex flex-col gap-1.5">
          <span class="sui-field-label">{{ $t('basic.httpClient.title') }}</span>
          <select
            :value="http_client ?? ''"
            class="w-full h-10 sui-field"
            dir="ltr"
            data-digits="latin"
            @change="setHttpClient(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="tag in httpClients" :key="tag" :value="tag">{{ tag }}</option>
          </select>
          <span v-if="httpClients.length == 0" class="font-body text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.httpClient.none') }}</span>
        </label>
        <label class="flex flex-col gap-1.5">
          <span class="sui-field-label">{{ $t('objects.outbound') }}</span>
          <select
            :value="download_detour ?? ''"
            class="w-full h-10 sui-field"
            dir="ltr"
            data-digits="latin"
            @change="setDetour(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="tag in outTags" :key="tag" :value="tag">{{ tag }}</option>
          </select>
        </label>
      </div>

      <label class="flex flex-col gap-1.5">
        <span class="sui-field-label">{{ $t('ruleset.interval') }}</span>
        <div class="flex items-center gap-1.5">
          <input
            :value="update_intervals ?? 0"
            type="number"
            dir="ltr"
            min="0"
            class="h-10 sui-field flex-1 min-w-0 tabular-nums"
            @input="setUpdateInterval(($event.target as HTMLInputElement).value)"
          >
          <span class="shrink-0 font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('date.d') }}</span>
        </div>
      </label>
    </template>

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
        :disabled="saving"
        class="inline-flex items-center justify-center gap-2 px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed sui-btn"
        @click="saveChanges"
      >
        <svg v-if="saving" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ title == 'add' ? 'add' : 'save' }}</span>
        <span class="font-label text-label-lg">{{ title == 'add' ? $t('actions.add') : $t('actions.save') }}</span>
      </button>
    </template>
  </ModalShell>
</template>

<script lang="ts">
import RandomUtil from '@/plugins/randomUtil'
import ModalShell from '@/components/ModalShell.vue'
import { ruleset } from '@/types/rules'
import DocLink from '@/components/DocLink.vue'
import { downloadHttpClient, httpClientTags, refDetour, refTag } from '@/plugins/httpClient'
import type { PropType } from 'vue'
export default {
  components: { ModalShell, DocLink },
  props: {
    visible: { type: Boolean, required: true },
    // The page is sending what this form gave it.
    saving: { type: Boolean, default: false },
    data: { type: String, required: true },
    index: { type: Number, required: true },
    outTags: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close', 'save'],
  data() {
    return {
      title: "add",
      rule_set: <ruleset>{},
    }
  },
  computed: {
    httpClients(): string[] {
      return httpClientTags()
    },
    // Naming a shared client replaces any inline options, since http_client
    // holds one or the other.
    http_client: {
      get() { return refTag(this.rule_set.http_client) },
      set(v: string | undefined) {
        if (v) this.rule_set.http_client = v
        else delete this.rule_set.http_client
      }
    },
    // The inline form, carrying just the outbound to download over. An empty
    // choice drops http_client entirely rather than leaving an empty transport.
    download_detour: {
      get() { return refDetour(this.rule_set.http_client) },
      set(v: string | undefined) {
        const httpClient = v ? downloadHttpClient(v) : undefined
        if (httpClient) this.rule_set.http_client = httpClient
        else delete this.rule_set.http_client
      }
    },
    update_intervals: {
      get() { return this.rule_set.update_interval != undefined ? parseInt(this.rule_set.update_interval.replace('d','')) : 0 },
      set(v:number) { this.rule_set.update_interval = v>0 ?  v + 'd' : undefined }
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData()
      }
    },
  },
  methods: {
    updateData() {
      if (this.$props.index != -1) {
        this.title = "edit"
        this.rule_set = <ruleset>JSON.parse(this.$props.data)
      }
      else {
        this.title = "add"
        this.rule_set = <ruleset>{type: 'local', tag: "rs-" + RandomUtil.randomSeq(3), format: 'binary'}
      }
    },
    changeType(value: string) {
      const type = value == 'remote' ? 'remote' : 'local'
      this.rule_set.type = type
      this.updateType(type)
    },
    setFormat(value: string) {
      this.rule_set.format = value == 'binary' ? 'binary' : 'source'
    },
    setHttpClient(value: string) {
      if (value) this.rule_set.http_client = value
      else delete this.rule_set.http_client
    },
    setDetour(value: string) {
      const httpClient = value ? downloadHttpClient(value) : undefined
      if (httpClient) this.rule_set.http_client = httpClient
      else delete this.rule_set.http_client
    },
    setUpdateInterval(value: string) {
      const days = parseInt(value, 10)
      if (!Number.isNaN(days) && days > 0) this.rule_set.update_interval = days + 'd'
      else delete this.rule_set.update_interval
    },
    updateType(t:string) {
      if (t == 'local') {
        delete this.rule_set.url
        delete this.rule_set.http_client
        delete this.rule_set.update_interval
      } else {
        delete this.rule_set.path
      }
    },
    closeModal() {
      this.$emit('close')
    },
    saveChanges() {
      this.$emit('save', this.rule_set)
    },
  },
}
</script>
