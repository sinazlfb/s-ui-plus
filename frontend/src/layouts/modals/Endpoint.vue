<template>
  <CompactModal
    :visible="visible"
    icon="router"
    :title="$t('actions.' + title) + ' ' + $t('objects.endpoint')"
    :doc-url="docUrl"
    :summary="summary"
    width="2xl"
    @close="closeModal"
  >
    <!-- Identity strip: type and tag -->
    <div :key="formKey" class="flex flex-col gap-2">
    <section :aria-label="$t('objects.endpoint')" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div class="flex flex-col gap-1">
        <label for="ep-type" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</label>
        <select
          id="ep-type"
          :value="endpoint.type"
          :disabled="endpoint.id > 0"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-primary dark:border-dark-primary font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary disabled:opacity-55 disabled:cursor-not-allowed"
          @change="changeType(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="(val, key) in epTypes" :key="key" :value="val">{{ key }}</option>
        </select>
      </div>
      <div class="flex flex-col gap-1">
        <label for="ep-tag" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</label>
        <input
          id="ep-tag"
          v-model="endpoint.tag"
          type="text"
          dir="ltr"
          placeholder="wireguard-xmC"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
    </section>

    <Wireguard
      v-if="endpoint.type == epTypes.Wireguard && endpoint.ext"
      :data="endpoint"
      @get-wg-pub-key="getWgPubKey"
      @new-wg-key="newWgKey"
      @add-peer="addWgPeer"
      @del-peer="delWgPeer"
      @refresh-peer-key="refreshWgPeerKey"
    />
    <Warp
      v-if="endpoint.type == epTypes.Warp && endpoint.ext"
      :data="endpoint"
    />
    <TailscaleVue
      v-if="endpoint.type == epTypes.Tailscale"
      :data="endpoint"
    />
    <OpenConnect
      v-if="endpoint.type == epTypes.OpenConnect"
      :data="endpoint"
    />
    <OpenConnectTls
      v-if="endpoint.type == epTypes.OpenConnect"
      :data="endpoint"
    />
    <OpenVpn
      v-if="isOpenVpn"
      :data="endpoint"
    />
    <!-- static_key mode has no TLS session to configure. Switching between
         client and server replaces the endpoint object, but the v-if holds
         for both, so the key forces a remount: the form sets up its tls
         block and its server/client defaults only when it is created. -->
    <OpenVpnTls
      v-if="isOpenVpn && endpoint.mode == 'tls'"
      :key="endpoint.type"
      :data="endpoint"
    />
    <Dial
      v-if="!NoDial.includes(endpoint.type)"
      :dial="endpoint"
    />
    </div>

    <template #footer>
      <JsonEdit
        :source="() => endpoint"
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
import { PropType } from 'vue'
import CompactModal from '@/components/CompactModal.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import { EpTypes, createEndpoint, Endpoint } from '@/types/endpoints'
import { endpointDoc } from '@/plugins/docs'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '@/components/Dial.vue'
import Wireguard from '@/components/protocols/Wireguard.vue'
import Warp from '@/components/protocols/Warp.vue'
import TailscaleVue from '@/components/protocols/Tailscale.vue'
import OpenConnect from '@/components/protocols/OpenConnect.vue'
import OpenVpn from '@/components/protocols/OpenVpn.vue'
import OpenVpnTls from '@/components/tls/OpenVpnTls.vue'
import OpenConnectTls from '@/components/tls/OpenConnectTls.vue'
import HttpUtils from '@/plugins/httputil'
import { push } from 'notivue'
import { i18n } from '@/locales'
import Data from '@/store/modules/data'
export default {
  components: { CompactModal, JsonEdit, Dial, Wireguard, Warp, TailscaleVue, OpenConnect, OpenConnectTls, OpenVpn, OpenVpnTls },
  props: {
    visible: { type: Boolean, required: true },
    // A JSON string of the endpoint being edited, empty when adding a new one.
    data: { type: String, default: '' },
    id: { type: Number, required: true },
    tags: { type: Array as PropType<string[]>, default: () => [] },
  },
  emits: ['close'],
  data() {
    return {
      endpoint: createEndpoint("wireguard",{ "tag": "" }),
      title: "add",
      // Goes up when the JSON editor replaces the object, see Inbound.vue
      formKey: 0,
      tab: "t1",
      loading: false,
      epTypes: EpTypes,
      // openvpn-server listens rather than dials, so it takes no dialer options.
      NoDial: [EpTypes.OpenVPNServer],
    }
  },
  computed: {
    isOpenVpn(): boolean {
      return [EpTypes.OpenVPNClient, EpTypes.OpenVPNServer].includes(this.endpoint.type)
    },
    docUrl(): string {
      return endpointDoc(this.endpoint.type)
    },
    typeLabel(): string {
      const key = Object.keys(EpTypes).find(k => EpTypes[k as keyof typeof EpTypes] == this.endpoint.type)
      return key ? key : (this.endpoint.type ?? '').toUpperCase()
    },
    summary(): string {
      return `${this.typeLabel} · ${this.endpoint.tag || '-'}`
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
    load(data: Record<string, unknown>) {
      this.endpoint = createEndpoint(data.type as string, data)
      // An openvpn-server saved before it had client-config extras comes
      // back with a null ext, and the form edits that object in place.
      if (this.endpoint.type == EpTypes.OpenVPNServer && !this.endpoint.ext) {
        this.endpoint.ext = {}
      }
    },
    applyJson(data: Record<string, unknown>) {
      this.load(data)
      this.formKey++
    },
    async updateData(id: number) {
      if (id > 0) {
        this.load(JSON.parse(this.$props.data))
        this.title = "edit"
      }
      else {
        this.endpoint.type = "wireguard"
        this.endpoint.listen_port = RandomUtil.randomIntRange(10000, 60000)
        this.changeType()
        this.title = "add"
      }
      this.tab = "t1"
    },
    async changeType(value?: string) {
      if (typeof value === 'string' && value.length > 0) {
        this.endpoint.type = value as Endpoint['type']
      }
      // Tag change only in add endpoint
      const tag = this.endpoint.type + "-" + RandomUtil.randomSeq(3)
      
      // Use previous data
      let prevConfig = {}
      switch (this.endpoint.type) {
        case EpTypes.Wireguard: {
          const wgKeys = (await this.genWgKey())
          const randomIPoctet = RandomUtil.randomIntRange(1, 255)
          prevConfig = {
            tag: tag,
            listen_port: this.endpoint.listen_port ?? RandomUtil.randomIntRange(10000, 60000),
            address: ['10.0.0.'+ randomIPoctet.toString() +'/32','fe80::'+ randomIPoctet.toString(16) +'/128'],
            private_key: wgKeys.private_key,
            peers: [],
            ext: {
              public_key: wgKeys.public_key,
              keys: []
            }
          }
          break
        }
        case EpTypes.Warp:
          prevConfig = {
            tag: tag,
          }
          break
        case EpTypes.Tailscale:
          prevConfig = { tag: tag }
          break
        case EpTypes.OpenConnect:
        case EpTypes.OpenVPNClient:
          prevConfig = { tag: tag }
          break
        case EpTypes.OpenVPNServer:
          prevConfig = {
            tag: tag,
            listen: '::',
            listen_port: this.endpoint.listen_port ?? RandomUtil.randomIntRange(10000, 60000),
          }
          break
      }
      this.endpoint = createEndpoint(this.endpoint.type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    // Drops empty strings, empty lists and objects left empty by the above,
    // one nesting level down (control_wrap).
    pruneEmpty(target: Record<string, unknown>) {
      for (const [key, value] of Object.entries(target)) {
        if (value != null && typeof value === 'object' && !Array.isArray(value)) {
          this.pruneEmpty(value as Record<string, unknown>)
        }
        const isEmpty = value === '' || value == null ||
          (Array.isArray(value) && value.length == 0) ||
          (typeof value === 'object' && !Array.isArray(value) && Object.keys(value as object).length == 0)
        if (isEmpty) delete target[key]
      }
    },
    async saveChanges() {
      if (!this.$props.visible) return
      
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("endpoint",this.endpoint.id, this.endpoint.tag)
      if (isDuplicatedTag) return

      // A field the operator emptied has to leave as a missing key, not as "":
      // sing-box reads an empty path as one it cannot open. An option switched
      // on and then left alone drops out the same way, and a TLS form that ends
      // up with nothing in it at all goes with it.
      //
      // All of that is done to a copy. The TLS forms stay mounted while the
      // save is in flight and read endpoint.tls without a guard, so deleting it
      // from the live object threw on the next render; and when the server
      // refuses the save, the form must still hold what the operator typed.
      const endpoint = JSON.parse(JSON.stringify(this.endpoint))
      if (endpoint.tls) {
        this.pruneEmpty(endpoint.tls)
        if (Object.keys(endpoint.tls).length == 0) delete endpoint.tls
      }
      // A user row left without a name can never log in.
      if (Array.isArray(endpoint.users)) {
        endpoint.users = endpoint.users.filter((u: { username?: string }) => u.username?.trim())
      }

      // save data
      this.loading = true
      const success = await Data().save("endpoints", this.$props.id == 0 ? "new" : "edit", endpoint)
      if (success) this.closeModal()
      this.loading = false
    },
    async genWgKey(){
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: "wireguard" })
      this.loading = false
      let result = { private_key: "", public_key: "" }
      if (msg.success) {
        msg.obj.forEach(line => {
          if (line.startsWith("PrivateKey")){
            result.private_key = line.substring(12)
          }
          if (line.startsWith("PublicKey")){
            result.public_key = line.substring(11)
          }
        })
      } else {
        push.error({
          message: i18n.global.t('error') + ": " + msg.obj
        })
      }
      return result
    },
    async newWgKey(){
      this.loading = true
      const newKeys = await this.genWgKey()
      this.endpoint.private_key = newKeys.private_key
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      this.endpoint.ext.public_key = newKeys.public_key
      this.loading = false
    },
    async getWgPubKey(private_key: string) {
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      this.loading = true
      const msg = await HttpUtils.get<string[]>('api/keypairs', { k: "wireguard", o: private_key })
      if (msg.success) {
        this.endpoint.ext.public_key = msg.obj[0]
      }
      this.loading = false
    },
    async addWgPeer(){
      if (this.endpoint.type != EpTypes.Wireguard) return
      this.loading = true
      const newKeys = await this.genWgKey()
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      this.endpoint.ext.keys.push(newKeys)
      this.endpoint.peers.push({
        public_key: newKeys.public_key,
        allowed_ips: [this.findFreeIP()]
      })
      this.loading = false
    },
    findFreeIP(): string{
      const peerAllowedIPs = this.endpoint.peers.map((peer: { allowed_ips?: string[] }) => peer.allowed_ips).flat()
      for (let i = 2; i < 255; i++) {
        const newIP = '10.0.1.'+ i.toString() +'/32'
        if (!peerAllowedIPs.includes(newIP)) return newIP
      }
      return '0.0.0.0/0'
    },
    delWgPeer(index: number){
      if (this.endpoint.type != EpTypes.Wireguard) return
      this.endpoint.ext.keys = this.endpoint.ext.keys.filter((key: { public_key: string }) => key.public_key != this.endpoint.peers[index].public_key)
      this.endpoint.peers.splice(index, 1)
    },
    async refreshWgPeerKey(index: number) {
      this.loading = true
      const newKeys = await this.genWgKey()
      if (!this.endpoint.ext) this.endpoint.ext = {keys: []}
      const indexKeys = this.endpoint.ext.keys.findIndex((key: { public_key: string }) => key.public_key == this.endpoint.peers[index].public_key)
      this.endpoint.ext.keys[indexKeys == -1 ? this.endpoint.ext.keys.length : indexKeys] = newKeys
      this.endpoint.peers[index].public_key = newKeys.public_key
      this.loading = false
    },
  }
}
</script>
