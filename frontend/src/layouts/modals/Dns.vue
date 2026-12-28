<template>
  <CompactModal
    :visible="visible"
    icon="dns"
    :title="$t('actions.' + title) + ' ' + $t('objects.dnsserver')"
    :doc-url="docUrl"
    :summary="summary"
    width="2xl"
    @close="close"
  >
    <!-- Identity strip: type and tag -->
    <div :key="formKey" class="flex flex-col gap-2">
    <section :aria-label="$t('objects.dnsserver')" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div class="flex flex-col gap-1">
        <label for="dns-type" :class="labelCls">{{ $t('type') }}</label>
        <select
          id="dns-type"
          :value="dnsServer.type"
          dir="ltr"
          data-digits="latin"
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-primary dark:border-dark-primary font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          @change="changeType(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="item in dnsTypes" :key="item.value" :value="item.value">{{ item.title }}</option>
        </select>
      </div>
      <div class="flex flex-col gap-1">
        <label for="dns-tag" :class="labelCls">{{ $t('objects.tag') }}</label>
        <input
          id="dns-tag"
          v-model="dnsServer.tag"
          type="text"
          dir="ltr"
          placeholder="dns-..."
          class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </div>
    </section>

    <FormSection v-if="HasServer.includes(dnsServer.type)" icon="dns" :title="$t('objects.dnsserver')" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 items-end">
        <label for="dns-server-addr" class="sm:col-span-2 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.fieldServerAddress') }}</span>
          <input
            id="dns-server-addr"
            v-model="dnsServer.server"
            type="text"
            dir="ltr"
            placeholder="1.1.1.1"
            :class="fieldCls"
          >
        </label>
        <label for="dns-server-port" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('in.port') }}</span>
          <input
            id="dns-server-port"
            v-model.number="dnsServer.server_port"
            type="number"
            dir="ltr"
            min="0"
            placeholder="853"
            :class="fieldCls + ' tabular-nums'"
          >
        </label>
      </div>
      <label v-if="HasHeaders.includes(dnsServer.type)" for="dns-path" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('transport.path') }}</span>
        <input
          id="dns-path"
          v-model="dnsServer.path"
          type="text"
          dir="ltr"
          placeholder="/dns-query"
          :class="fieldCls"
        >
      </label>
    </FormSection>

    <DialVue
      v-if="!WithoutDial.includes(dnsServer.type)"
      :dial="dnsServer"
    />
    <oTlsVue
      v-if="HasTls.includes(dnsServer.type)"
      :outbound="dnsServer"
    />
    <Headers
      v-if="HasHeaders.includes(dnsServer.type)"
      :data="dnsServer"
    />

    <FormSection v-if="dnsServer.type == 'hosts'" icon="list" title="Predefined">
      <template #actions>
        <button
          type="button"
          :aria-label="$t('actions.add')"
          :title="$t('actions.add')"
          class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
          @click="addHostsPredefined"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
        </button>
      </template>

      <label for="dns-hosts-path" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('transport.path') }} {{ $t('commaSeparated') }}</span>
        <input
          id="dns-hosts-path"
          v-model="hostsPath"
          type="text"
          dir="ltr"
          :class="fieldCls"
        >
      </label>

      <div
        v-for="(pd, pdIndex) in hostsPredefined"
        :key="pdIndex"
        class="rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 grid grid-cols-1 sm:grid-cols-12 gap-2 items-end"
      >
        <label :for="'dns-pd-name-' + pdIndex" class="sm:col-span-5 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('setting.domain') }}</span>
          <input
            :id="'dns-pd-name-' + pdIndex"
            v-model="pd.name"
            type="text"
            dir="ltr"
            placeholder="localhost"
            :class="cardFieldCls"
            @input="update_pds_key(pdIndex, ($event.target as HTMLInputElement).value)"
          >
        </label>
        <label :for="'dns-pd-value-' + pdIndex" class="sm:col-span-6 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('types.tun.addr') }} {{ $t('commaSeparated') }}</span>
          <input
            :id="'dns-pd-value-' + pdIndex"
            v-model="pd.value"
            type="text"
            dir="ltr"
            placeholder="127.0.0.1,::1"
            :class="cardFieldCls"
            @input="update_pds_value(pdIndex, ($event.target as HTMLInputElement).value)"
          >
        </label>
        <div class="sm:col-span-1 flex justify-end">
          <button
            type="button"
            :aria-label="$t('actions.del')"
            :title="$t('actions.del')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
            @click="delHostsPredefined(pdIndex)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
          </button>
        </div>
      </div>
    </FormSection>

    <section v-if="dnsServer.type == 'local'" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!dnsServer.prefer_go"
        :aria-label="$t('dns.local.preferGo')"
        :class="rowCls"
        @click="dnsServer.prefer_go = !dnsServer.prefer_go"
        @keydown.enter.prevent="dnsServer.prefer_go = !dnsServer.prefer_go"
        @keydown.space.prevent="dnsServer.prefer_go = !dnsServer.prefer_go"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.local.preferGo') }}</span>
        <ToggleSwitch
          :model-value="!!dnsServer.prefer_go"
          :label="$t('dns.local.preferGo')"
          @update:model-value="dnsServer.prefer_go = $event"
        />
      </div>
    </section>

    <section v-if="dnsServer.type == 'dhcp'" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5">
      <label for="dns-dhcp-iface" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('types.tun.ifName') }}</span>
        <input
          id="dns-dhcp-iface"
          v-model="dnsServer.interface"
          type="text"
          dir="ltr"
          placeholder="eth0"
          :class="fieldCls"
        >
      </label>
    </section>

    <section v-if="dnsServer.type == 'fakeip'" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2">
      <label for="dns-fakeip-v4" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('dns.rule.inet4Range') }}</span>
        <input
          id="dns-fakeip-v4"
          v-model="dnsServer.inet4_range"
          type="text"
          dir="ltr"
          placeholder="198.18.0.0/15"
          :class="fieldCls"
        >
      </label>
      <label for="dns-fakeip-v6" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('dns.rule.inet6Range') }}</span>
        <input
          id="dns-fakeip-v6"
          v-model="dnsServer.inet6_range"
          type="text"
          dir="ltr"
          placeholder="fc00::/18"
          :class="fieldCls"
        >
      </label>
    </section>

    <section
      v-if="HasEndpoint.includes(dnsServer.type) || dnsServer.type == 'resolved'"
      class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2 items-end"
    >
      <label v-if="HasEndpoint.includes(dnsServer.type)" for="dns-tailscale-endpoint" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('objects.endpoint') }}</span>
        <select
          id="dns-tailscale-endpoint"
          v-model="dnsServer.endpoint"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
        >
          <option v-for="tag in endpointTags" :key="tag" :value="tag">{{ tag }}</option>
        </select>
      </label>
      <label v-if="dnsServer.type == 'resolved'" for="dns-resolved-service" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('objects.service') }}</span>
        <select
          id="dns-resolved-service"
          v-model="dnsServer.service"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
        >
          <option v-for="tag in rslvdTags" :key="tag" :value="tag">{{ tag }}</option>
        </select>
      </label>
      <div
        v-if="dnsServer.accept_default_resolvers != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!dnsServer.accept_default_resolvers"
        :aria-label="$t('dns.rule.acceptDefault')"
        :class="rowCls + ' sm:col-span-2'"
        @click="dnsServer.accept_default_resolvers = !dnsServer.accept_default_resolvers"
        @keydown.enter.prevent="dnsServer.accept_default_resolvers = !dnsServer.accept_default_resolvers"
        @keydown.space.prevent="dnsServer.accept_default_resolvers = !dnsServer.accept_default_resolvers"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.rule.acceptDefault') }}</span>
        <ToggleSwitch
          :model-value="!!dnsServer.accept_default_resolvers"
          :label="$t('dns.rule.acceptDefault')"
          @update:model-value="dnsServer.accept_default_resolvers = $event"
        />
      </div>
      <div
        v-if="HasEndpoint.includes(dnsServer.type) && dnsServer.accept_search_domain != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!dnsServer.accept_search_domain"
        :aria-label="$t('dns.rule.acceptSearch')"
        :class="rowCls + ' sm:col-span-2'"
        @click="dnsServer.accept_search_domain = !dnsServer.accept_search_domain"
        @keydown.enter.prevent="dnsServer.accept_search_domain = !dnsServer.accept_search_domain"
        @keydown.space.prevent="dnsServer.accept_search_domain = !dnsServer.accept_search_domain"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.rule.acceptSearch') }}</span>
        <ToggleSwitch
          :model-value="!!dnsServer.accept_search_domain"
          :label="$t('dns.rule.acceptSearch')"
          @update:model-value="dnsServer.accept_search_domain = $event"
        />
      </div>
      <div class="sm:col-span-2 flex justify-end">
        <OptionsMenu
          :label="$t('dns.serverOptions')"
          :options="serverOptions"
        />
      </div>
    </section>
    </div>

    <template #footer>
      <JsonEdit
        :source="() => dnsServer"
        lock-type
        @apply="applyJson"
      />
      <button
        type="button"
        :disabled="saving"
        class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
        @click="save"
      >
        <svg v-if="saving" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ title == 'add' ? 'add' : 'save' }}</span>
        <span class="font-label text-label-lg">{{ title == 'add' ? $t('actions.add') : $t('actions.save') }}</span>
      </button>
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
        @click="close"
      >
        <span class="font-label text-label-lg">{{ $t('actions.cancel') }}</span>
      </button>
    </template>
  </CompactModal>
</template>

<script lang="ts">
import DialVue from '@/components/Dial.vue'
import CompactModal from '@/components/CompactModal.vue'
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import OptionsMenu from '@/components/OptionsMenu.vue'
import { FormOption, fieldOption } from '@/plugins/formOptions'
import oTlsVue from '@/components/tls/OutTLS.vue'
import Headers from '@/components/Headers.vue'
import RandomUtil from '@/plugins/randomUtil'
import { DNS_SERVER_DOC } from '@/plugins/docs'
import { PropType } from 'vue'
import { DnsTypes, createDnsServer } from '@/types/dns'

// One row of the predefined-hosts editor: a hostname and its comma-joined
// answers, which the getter flattens from the stored record and the setter
// splits back out.
interface PredefinedHost {
  name: string
  value: string
}

const dnsTypeTitles: Record<string, string> = {
  Local: 'Local',
  MDNS: 'mDNS',
  Hosts: 'Hosts',
  TCP: 'TCP',
  UDP: 'UDP',
  TLS: 'TLS (DoT)',
  QUIC: 'QUIC (DoQ)',
  HTTPS: 'HTTPS (DoH)',
  HTTP3: 'HTTP3 (DoH3)',
  DHCP: 'DHCP',
  FakeIP: 'FakeIP',
  Tailscale: 'Tailscale',
  OpenConnect: 'OpenConnect',
  OpenVPN: 'OpenVPN',
  Resolved: 'Resolved',
}

export default {
  components: { CompactModal, FormSection, ToggleSwitch, JsonEdit, OptionsMenu, DialVue, oTlsVue, Headers },
  props: {
    visible: { type: Boolean, required: true },
    // The page is sending what this form gave it.
    saving: { type: Boolean, default: false },
    // A JSON string of the DNS server being edited, empty when adding one.
    data: { type: String, default: '' },
    index: { type: Number, required: true },
    tsTags: { type: Array as PropType<string[]>, default: () => [] },
    ocTags: { type: Array as PropType<string[]>, default: () => [] },
    ovpnTags: { type: Array as PropType<string[]>, default: () => [] },
    rslvdTags: { type: Array as PropType<string[]>, default: () => [] },
  },
  emits: ['close', 'save'],
  data() {
    return {
      title: "add",
      // Goes up when the JSON editor replaces the object, see Inbound.vue
      formKey: 0,
      labelCls: 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant',
      fieldCls: 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary',
      cardFieldCls: 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary',
      rowCls: 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer',
      dnsServer: createDnsServer("local",{tag: "dns-" + RandomUtil.randomSeq(3)}),
      dnsTypes: Object.keys(DnsTypes).map((key,index) => ({title: dnsTypeTitles[key] ?? key, value: Object.values(DnsTypes)[index]})),
      HasServer: [DnsTypes.TCP, DnsTypes.UDP, DnsTypes.TLS, DnsTypes.QUIC, DnsTypes.HTTPS, DnsTypes.HTTP3],
      HasHeaders: [DnsTypes.HTTPS, DnsTypes.HTTP3],
      HasTls: [DnsTypes.TLS, DnsTypes.QUIC, DnsTypes.HTTPS, DnsTypes.HTTP3],
      // These ask the DNS servers that an endpoint learned from its network.
      HasEndpoint: [DnsTypes.Tailscale, DnsTypes.OpenConnect, DnsTypes.OpenVPN],
      WithoutDial: [DnsTypes.Hosts, DnsTypes.Tailscale, DnsTypes.OpenConnect, DnsTypes.OpenVPN, DnsTypes.FakeIP, DnsTypes.Resolved],
    }
  },
  computed:{
    serverOptions(): FormOption[] {
      const options = [fieldOption(this.dnsServer, this.$t('dns.rule.acceptDefault'), 'accept_default_resolvers', true)]
      if (this.HasEndpoint.includes(this.dnsServer.type)) {
        options.push(fieldOption(this.dnsServer, this.$t('dns.rule.acceptSearch'), 'accept_search_domain', true))
      }
      return options
    },
    endpointTags(): string[] {
      switch (this.dnsServer.type) {
        case DnsTypes.OpenConnect: return this.ocTags
        case DnsTypes.OpenVPN: return this.ovpnTags
        default: return this.tsTags
      }
    },
    docUrl(): string {
      return DNS_SERVER_DOC
    },
    summary(): string {
      const item = this.dnsTypes.find(t => t.value == this.dnsServer.type)
      return `${item ? item.title : this.dnsServer.type} · ${this.dnsServer.tag || '-'}`
    },
    hostsPath: {
      get(): string {
        const path = this.dnsServer.path
        return Array.isArray(path) ? path.join(',') : (path ?? '')
      },
      set(v: string) {
        this.dnsServer.path = v.length > 0 ? v.split(',').map((item: string) => item.trim()) : undefined
      }
    },
    hostsPredefined: {
      get(): PredefinedHost[] {
        const pds: PredefinedHost[] = []
        const h = this.dnsServer.predefined
        if (h) {
          Object.keys(h).forEach(key => {
            if (Array.isArray(h[key])){
              pds.push({ name: key, value: h[key].join(',') })
            } else {
              pds.push({ name: key, value: h[key] })
            }
          })
        }
        return pds
       },
      set(v: PredefinedHost[]) {
        if (v.length>0) {
          const pds: Record<string, string[]> = {}
          v.forEach(pd => {
            pds[pd.name] = pd.value.split(',').map((item: string) => item.trim())
          })
          this.dnsServer.predefined = pds
        } else {
          this.dnsServer.predefined = undefined
        }
      }
    },
  },
  watch: {
    visible(v) {
      if (v) {
        this.updateData()
      }
    },
  },
  methods: {
    load(data: Record<string, unknown>) {
      // A server saved before a field had its default shape (an https entry
      // without its tls block) still opens with a complete form.
      this.dnsServer = createDnsServer(data.type as string, data as Partial<typeof this.dnsServer>)
    },
    applyJson(data: Record<string, unknown>) {
      this.load(data)
      this.formKey++
    },
    updateData() {
      if (this.$props.index != -1) {
        this.load(JSON.parse(this.$props.data))
        this.title = 'edit'
      }
      else {
        this.dnsServer = createDnsServer("local",{tag: "dns-" + RandomUtil.randomSeq(3)})
        this.title = 'add'
      }
    },
    changeType(dnsType: string) {
      this.dnsServer = createDnsServer(dnsType,{tag: this.dnsServer.tag})
    },
    close() {
      this.$emit('close')
    },
    save() {
      this.$emit('save', this.dnsServer)
    },
    addHostsPredefined() {
      const newPredefined = { name:'localhost', value: '127.0.0.1,::1' }
      this.hostsPredefined = [...this.hostsPredefined, newPredefined]
    },
    delHostsPredefined(i:number) {
      let pds = this.hostsPredefined
      pds.splice(i,1)
      this.hostsPredefined = pds
    },
    update_pds_key(i:number,k:string) {
      let pds = this.hostsPredefined
      pds[i].name = k
      this.hostsPredefined = pds
    },
    update_pds_value(i:number,v:string) {
      let pds = this.hostsPredefined
      pds[i].value = v
      this.hostsPredefined = pds
    },
  }
}
</script>
