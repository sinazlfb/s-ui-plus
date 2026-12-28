<template>
  <CompactModal
    :visible="visible"
    icon="dns"
    :title="$t('actions.' + title) + ' ' + $t('objects.service')"
    :doc-url="docUrl"
    :summary="summary"
    width="3xl"
    @close="closeModal"
  >
    <!-- Identity strip: type and tag -->
    <div :key="formKey" class="flex flex-col gap-2">
    <section :aria-label="$t('objects.service')" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div class="flex flex-col gap-1">
        <label for="srv-type" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</label>
        <select
          id="srv-type"
          :value="srv.type"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-primary dark:border-dark-primary font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="changeType(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="(val, key) in srvTypes" :key="key" :value="val">{{ typeLabel(val) }}</option>
        </select>
      </div>
      <div class="flex flex-col gap-1">
        <label for="srv-tag" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</label>
        <input
          id="srv-tag"
          v-model="srv.tag"
          type="text"
          dir="ltr"
          placeholder="derp-edge-01"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
    </section>

    <div class="grid gap-2 items-start" :class="tileGridClass">
      <Listen
        v-if="!NoListen.includes(srv.type)"
        :data="srv"
        :in-tags="inTags"
      />
      <Derp
        v-if="srv.type == srvTypes.DERP"
        :data="srv"
        :in-tags="inTags"
        :ts-tags="tsTags"
      />
      <SSMapi
        v-if="srv.type == srvTypes.SSMAPI"
        :data="srv"
        :ss-tags="ssTags"
      />
      <Api
        v-if="srv.type == srvTypes.API"
        :data="srv"
      />
      <OomKiller
        v-if="srv.type == srvTypes.OOMKiller"
        :data="srv"
      />
      <HysteriaRealm
        v-if="srv.type == srvTypes.HysteriaRealm"
        :data="srv"
      />
      <InTLS
        v-if="HasTls.includes(srv.type)"
        class="justify-self-start"
        :inbound="srv"
        :tls-configs="tlsConfigs"
        :tls_id="srv.tls_id"
      />
    </div>
    </div>

    <template #footer>
      <JsonEdit
        :source="() => srv"
        lock-type
        @apply="applyJson"
      />
      <button
        type="button"
        :disabled="loading"
        class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
        @click="saveChanges"
      >
        <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span class="font-label text-label-lg">{{ $t('actions.save') + ' ' + $t('objects.service') }}</span>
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
import { PropType } from 'vue'
import CompactModal from '@/components/CompactModal.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import { SrvTypes, createSrv, Srv } from '@/types/services'
import { tls } from '@/types/tls'
import { serviceDoc } from '@/plugins/docs'
import RandomUtil from '@/plugins/randomUtil'
import Listen from '@/components/Listen.vue'
import Derp from '@/components/services/Derp.vue'
import Api from '@/components/services/Api.vue'
import OomKiller from '@/components/services/OomKiller.vue'
import HysteriaRealm from '@/components/services/HysteriaRealm.vue'
import InTLS from '@/components/tls/InTLS.vue'
import SSMapi from '@/components/services/SSMAPI.vue'
import Data from '@/store/modules/data'
export default {
  components: { CompactModal, JsonEdit, Listen, InTLS, Derp, SSMapi, Api, OomKiller, HysteriaRealm },
  props: {
    visible: { type: Boolean, required: true },
    // A JSON string of the service being edited, empty when adding a new one.
    data: { type: String, default: '' },
    id: { type: Number, required: true },
    inTags: { type: Array as PropType<string[]>, default: () => [] },
    tsTags: { type: Array as PropType<string[]>, default: () => [] },
    ssTags: { type: Array as PropType<string[]>, default: () => [] },
    tlsConfigs: { type: Array as PropType<tls[]>, default: () => [] },
  },
  emits: ['close'],
  data() {
    return {
      srv: createSrv("derp",{ "tag": "" }),
      title: "add",
      // Goes up when the JSON editor replaces the object, see Inbound.vue
      formKey: 0,
      tab: "t1",
      loading: false,
      srvTypes: SrvTypes,
      HasTls: [SrvTypes.DERP, SrvTypes.SSMAPI, SrvTypes.API, SrvTypes.HysteriaRealm],
      // oom-killer has no listen options at all
      NoListen: [SrvTypes.OOMKiller],
    }
  },
  computed: {
    docUrl(): string {
      return serviceDoc(this.srv.type)
    },
    summary(): string {
      return `${this.typeLabel(this.srv.type)} · ${this.srv.tag || '-'}`
    },
    tileGridClass(): string {
      // DERP carries the widest sub-forms (mesh peers, their dial and TLS
      // options), so it takes the whole width; the small services pair up.
      if (this.NoListen.includes(this.srv.type) || this.srv.type == this.srvTypes.DERP) return 'grid-cols-1'
      return 'grid-cols-1 md:grid-cols-2'
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData(this.$props.id)
      }
    },
  },
  methods: {
    typeLabel(type: string): string {
      const labels: Record<string, string> = {
        derp: 'DERP',
        'ssm-api': 'SSM API',
        resolved: 'Resolved',
        api: 'API',
        'oom-killer': 'OOM Killer',
        'hysteria-realm': 'Hysteria Realm',
      }
      return labels[type] ?? type
    },
    applyJson(data: Record<string, unknown>) {
      this.srv = createSrv(data.type as string, data)
      this.formKey++
    },
    async updateData(id: number) {
      if (id > 0) {
        const newData = JSON.parse(this.$props.data)
        this.srv = createSrv(newData.type, newData)
        this.title = "edit"
      }
      else {
        const port = RandomUtil.randomIntRange(10000, 60000)
        this.srv = createSrv("derp", {
          tag: "derp-" + RandomUtil.randomSeq(3),
          listen: '::',
          listen_port: port,
        })
        this.title = "add"
      }
      this.tab = "t1"
    },
    changeType(value?: string) {
      if (typeof value === 'string' && value.length > 0) {
        this.srv.type = value as Srv['type']
      }
      // Tag change only in add service
      const tag = this.$props.id > 0 ? this.srv.tag : this.srv.type + "-" + RandomUtil.randomSeq(3)
      // Use previous data
      // Only carry the listen settings across to a type that actually listens;
      // sing-box rejects listen options on oom-killer.
      const prevConfig: Record<string, unknown> = { id: this.srv.id, tag: tag }
      if (!this.NoListen.includes(this.srv.type)) {
        prevConfig.listen = this.srv.listen
        prevConfig.listen_port = this.srv.listen_port
      }
      this.srv = createSrv(this.srv.type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      if (!this.$props.visible) return

      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("service",this.srv.id, this.srv.tag)
      if (isDuplicatedTag) return

      // A service switched over from a listening type may still carry listen
      // settings the new type does not accept.
      if (this.NoListen.includes(this.srv.type)) {
        const srv = this.srv as Partial<Srv>
        delete srv.listen
        delete srv.listen_port
        delete srv.tls_id
      }

      // save data
      this.loading = true
      const success = await Data().save("services", this.$props.id == 0 ? "new" : "edit", this.srv)
      if (success) this.closeModal()
      this.loading = false
    },
  },
}
</script>
