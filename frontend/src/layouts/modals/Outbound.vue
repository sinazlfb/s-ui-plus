<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    aria-labelledby="outbound-modal-title"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="closeModal"
  >
    <div class="w-full max-w-3xl max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact modal header + method tabs -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2 min-w-0">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">logout</span>
          </div>
          <h2 id="outbound-modal-title" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.' + title) + " " + $t('objects.outbound') }}</h2>
          <a
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            :aria-label="$t('docs')"
            :title="$t('docs')"
            class="w-6 h-6 rounded-full text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">info</span>
          </a>
        </div>

        <div class="flex items-center gap-2">
          <div
            id="outbound-tabs"
            role="tablist"
            :aria-label="$t('objects.outbound')"
            class="inline-flex items-center p-0.5 rounded-lg bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant"
          >
            <button
              v-for="t in tabs"
              :key="t.value"
              type="button"
              role="tab"
              :aria-selected="tab === t.value"
              class="outbound-tab-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="tab === t.value
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="tab = t.value"
            >
              {{ $t(t.label) }}
            </button>
          </div>

          <button
            type="button"
            :aria-label="$t('actions.close')"
            :title="$t('actions.close')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface flex items-center justify-center transition-colors cursor-pointer"
            @click="closeModal"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </header>

      <!-- Modal body -->
      <div :key="formKey" class="overflow-y-auto flex-1 flex flex-col gap-2">
        <!-- TAB 1: the outbound itself -->
        <div v-show="tab === 't1'" id="panel-basic" class="flex flex-col gap-2">
          <!-- Identity strip: type, tag, and the server it dials when it has one -->
          <section :aria-label="$t('objects.outbound')" class="grid grid-cols-1 sm:grid-cols-2 gap-2" :class="showServer ? 'lg:grid-cols-4' : ''">
            <div class="flex flex-col gap-1">
              <label for="outb-type" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</label>
              <select
                id="outb-type"
                :value="outbound.type"
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-primary dark:border-dark-primary font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="typeChanged(($event.target as HTMLSelectElement).value)"
              >
                <option v-for="(val, key) in outTypes" :key="key" :value="val">{{ key }}</option>
              </select>
            </div>
            <div class="flex flex-col gap-1">
              <label for="outb-tag" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</label>
              <input
                id="outb-tag"
                v-model="outbound.tag"
                type="text"
                dir="ltr"
                placeholder="direct-xmC"
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </div>
            <template v-if="showServer">
              <div class="flex flex-col gap-1">
                <label for="outb-server" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.addr') }}</label>
                <input
                  id="outb-server"
                  v-model="outbound.server"
                  type="text"
                  dir="ltr"
                  placeholder="example.com"
                  class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </div>
              <div class="flex flex-col gap-1">
                <label for="outb-port" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('out.port') }}</label>
                <input
                  id="outb-port"
                  v-model.number="outbound.server_port"
                  type="number"
                  dir="ltr"
                  min="0"
                  placeholder="443"
                  class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                >
              </div>
            </template>
          </section>

          <!-- Protocol tile -->
          <article v-if="hasProtocolComponent" id="tile-protocol" class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
            <header class="flex items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
              <div class="flex items-center gap-1.5">
                <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">tune</span>
                <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('out.protoSettings') }}</h3>
              </div>
              <span id="proto-tile-badge" class="px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm" dir="ltr" data-digits="latin">{{ typeLabel }}</span>
            </header>

            <div id="proto-tile-body" class="grid gap-1.5" :class="protoGridClass">
              <Socks v-if="outbound.type == outTypes.SOCKS" :data="outbound" />
              <Http v-if="outbound.type == outTypes.HTTP" :data="outbound" />
              <Shadowsocks v-if="outbound.type == outTypes.Shadowsocks" direction="out" :data="outbound" />
              <Snell v-if="outbound.type == outTypes.Snell" direction="out" :data="outbound" />
              <Bridge v-if="outbound.type == outTypes.Bridge" direction="out" :data="outbound" />
              <Vmess v-if="outbound.type == outTypes.VMess" :data="outbound" />
              <Trojan v-if="outbound.type == outTypes.Trojan" :data="outbound" />
              <Hysteria v-if="outbound.type == outTypes.Hysteria" direction="out" :data="outbound" />
              <Naive v-if="outbound.type == outTypes.Naive" direction="out" :data="outbound" />
              <ShadowTls v-if="outbound.type == outTypes.ShadowTLS" :data="outbound" />
              <Vless v-if="outbound.type == outTypes.VLESS" :data="outbound" />
              <Tuic v-if="outbound.type == outTypes.TUIC" direction="out" :data="outbound" />
              <Hysteria2 v-if="outbound.type == outTypes.Hysteria2" direction="out" :data="outbound" />
              <AnyTls v-if="outbound.type == outTypes.AnyTls" :data="outbound" direction="out" />
              <Tor v-if="outbound.type == outTypes.Tor" :data="outbound" />
              <Ssh v-if="outbound.type == outTypes.SSH" :data="outbound" />
              <Selector v-if="outbound.type == outTypes.Selector" :data="outbound" :tags="tags" />
              <UrlTest v-if="outbound.type == outTypes.URLTest" :data="outbound" :tags="tags" />
            </div>
          </article>

          <!-- Modules strip: transport, multiplex and dial options -->
          <article v-if="showModules" id="tile-modules" class="items-start rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 gap-2" :class="moduleGridClass">
            <Transport
              v-if="Object.hasOwn(outbound,'transport')"
              :data="outbound"
            />
            <Multiplex
              v-if="Object.hasOwn(outbound,'multiplex')"
              direction="out"
              :data="outbound"
            />
            <Dial
              v-if="!NoDial.includes(outbound.type)"
              :dial="outbound"
            />
          </article>

          <OutTLS
            v-if="Object.hasOwn(outbound,'tls')"
            :outbound="outbound"
          />
        </div>

        <!-- TAB 2: external link -->
        <div v-show="tab === 't2'" id="panel-external" class="flex flex-col gap-2">
          <div class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
            <label for="outb-link" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('client.external') }}</label>
            <textarea
              id="outb-link"
              v-model="link"
              rows="4"
              dir="ltr"
              placeholder="vless://uuid@example.com:443?security=tls#node-name"
              class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
            ></textarea>
            <div class="flex items-center justify-end">
              <button
                type="button"
                :disabled="loading"
                class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                @click="linkConvert"
              >
                <svg v-if="loading" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
                <span class="font-label text-label-lg">{{ $t('submit') }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Compact footer -->
      <footer class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <div class="flex items-center gap-2">
          <JsonEdit
            :source="() => outbound"
            lock-type
            @apply="applyJson"
          />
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
        </div>
        <span id="modal-summary-pill" class="px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums truncate" dir="ltr" data-digits="latin">{{ summaryText }}</span>
      </footer>
    </div>
  </div>
</template>

<script lang="ts">
import { PropType } from 'vue'
import { OutTypes, createOutbound, Outbound } from '@/types/outbounds'
import JsonEdit from '@/components/JsonEdit.vue'
import { outboundDoc } from '@/plugins/docs'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '@/components/Dial.vue'
import Multiplex from '@/components/Multiplex.vue'
import Transport from '@/components/Transport.vue'
import OutTLS from '@/components/tls/OutTLS.vue'
import Socks from '@/components/protocols/Socks.vue'
import Http from '@/components/protocols/Http.vue'
import Shadowsocks from '@/components/protocols/Shadowsocks.vue'
import Snell from '@/components/protocols/Snell.vue'
import Bridge from '@/components/protocols/Bridge.vue'
import Vmess from '@/components/protocols/Vmess.vue'
import Trojan from '@/components/protocols/Trojan.vue'
import Hysteria from '@/components/protocols/Hysteria.vue'
import Naive from '@/components/protocols/Naive.vue'
import ShadowTls from '@/components/protocols/OutShadowTls.vue'
import Vless from '@/components/protocols/Vless.vue'
import Tuic from '@/components/protocols/Tuic.vue'
import Hysteria2 from '@/components/protocols/Hysteria2.vue'
import Tor from '@/components/protocols/Tor.vue'
import Ssh from '@/components/protocols/Ssh.vue'
import Selector from '@/components/protocols/Selector.vue'
import UrlTest from '@/components/protocols/UrlTest.vue'
import HttpUtils from '@/plugins/httputil'
import AnyTls from '@/components/protocols/AnyTls.vue'
import Data from '@/store/modules/data'
export default {
  components: { JsonEdit, Dial, Multiplex, Transport, OutTLS,
    Socks, Http, Shadowsocks, Vmess, Trojan,
    Hysteria, Naive, ShadowTls, Vless, Tuic,
    Hysteria2, AnyTls, Tor, Ssh, Selector, UrlTest, Snell, Bridge },
  props: {
    visible: { type: Boolean, required: true },
    // A JSON string of the outbound being edited, empty when adding a new one.
    data: { type: String, default: '' },
    id: { type: Number, required: true },
    tags: { type: Array as PropType<string[]>, default: () => [] },
  },
  emits: ['close'],
  data() {
    return {
      outbound: createOutbound("direct",{ "tag": "" }),
      title: "add",
      // Goes up when the JSON editor replaces the object, see Inbound.vue
      formKey: 0,
      tab: "t1",
      link: "",
      loading: false,
      outTypes: OutTypes,
      NoDial: [OutTypes.Selector, OutTypes.URLTest],
      NoServer: [OutTypes.Direct, OutTypes.Selector, OutTypes.URLTest, OutTypes.Tor],
    }
  },
  computed: {
    // A hysteria2 outbound on a realm finds the server there and names none.
    viaRealm(): boolean {
      return (this.outbound as { realm?: object }).realm != undefined
    },
    showServer(): boolean {
      return !this.NoServer.includes(this.outbound.type) && !this.viaRealm
    },
    tabs(): { value: string, label: string }[] {
      return [
        { value: 't1', label: 'client.basics' },
        { value: 't2', label: 'client.external' },
      ]
    },
    docUrl(): string {
      return outboundDoc(this.outbound.type)
    },
    typeLabel(): string {
      const key = Object.keys(OutTypes).find(k => OutTypes[k as keyof typeof OutTypes] == this.outbound.type)
      return key ? key : (this.outbound.type ?? '').toUpperCase()
    },
    summaryText(): string {
      return `${this.typeLabel} · ${this.outbound.tag}`
    },
    hasProtocolComponent(): boolean {
      return this.outbound.type != OutTypes.Direct
    },
    // The columns each type's fields sit in, matching the tile the protocol
    // draws: dense rows of four where the fields are narrow, three for the
    // longer ones, and two for the wide forms.
    protoGridClass(): string {
      switch (this.outbound.type) {
        case OutTypes.SOCKS:
        case OutTypes.HTTP: return 'grid-cols-2 sm:grid-cols-3 items-end'
        case OutTypes.Naive:
        case OutTypes.Hysteria:
        case OutTypes.Hysteria2:
        case OutTypes.Selector: return 'grid-cols-2 items-end'
        case OutTypes.URLTest: return 'grid-cols-2 sm:grid-cols-3 items-end'
        case OutTypes.Shadowsocks:
        case OutTypes.Snell:
        case OutTypes.VMess:
        case OutTypes.VLESS:
        case OutTypes.Trojan:
        case OutTypes.ShadowTLS:
        case OutTypes.TUIC:
        case OutTypes.Bridge:
        case OutTypes.AnyTls:
        case OutTypes.Tor:
        case OutTypes.SSH: return 'grid-cols-2 sm:grid-cols-4 items-end'
        default: return 'grid-cols-2'
      }
    },
    // The strip lays out however many modules the outbound actually shows.
    moduleGridClass(): string {
      let count = 0
      if (Object.hasOwn(this.outbound, 'transport')) count++
      if (Object.hasOwn(this.outbound, 'multiplex')) count++
      if (!this.NoDial.includes(this.outbound.type)) count++
      if (count >= 3) return 'sm:grid-cols-3'
      return count == 2 ? 'sm:grid-cols-2' : 'sm:grid-cols-1'
    },
    showModules(): boolean {
      return Object.hasOwn(this.outbound, 'transport') || Object.hasOwn(this.outbound, 'multiplex') || !this.NoDial.includes(this.outbound.type)
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData(this.$props.id)
      }
    },
  },
  methods: {
    typeChanged(v: string) {
      this.outbound.type = v as typeof this.outbound.type
      this.changeType()
    },
    applyJson(data: Record<string, unknown>) {
      this.outbound = createOutbound(data.type as string, data)
      this.formKey++
    },
    updateData(id: number) {
      if (id > 0) {
        const newData = JSON.parse(this.$props.data)
        this.outbound = createOutbound(newData.type, newData)
        this.title = "edit"
      }
      else {
        this.outbound = createOutbound("direct",{ tag: "direct-" + RandomUtil.randomSeq(3) })
        this.title = "add"
      }
      this.tab = "t1"
    },
    changeType() {
      // Tag change only in add outbound
      const tag = this.$props.id > 0 ? this.outbound.tag : this.outbound.type + "-" + RandomUtil.randomSeq(3)
      // Use previous data
      const prevConfig = { id: this.outbound.id, tag: tag, listen: this.outbound.listen, listen_port: this.outbound.listen_port }
      this.outbound = createOutbound(this.outbound.type, prevConfig)
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      if (!this.$props.visible) return
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("outbound",this.$props.id, this.outbound.tag)
      if (isDuplicatedTag) return

      // save data
      this.loading = true
      const success = await Data().save("outbounds", this.$props.id == 0 ? "new" : "edit", this.outbound)
      if (success) this.closeModal()
      this.loading = false
    },
    async linkConvert() {
      if (this.link.length>0){
        this.loading = true
        const msg = await HttpUtils.post<Outbound>('api/linkConvert', { link: this.link })
        this.loading = false
        if (msg.success) {
          this.outbound = msg.obj
          if (this.$props.id > 0) this.outbound.id = this.$props.id
          this.tab = "t1"
          this.link = ""
        }
      }
    }
  }
}
</script>
