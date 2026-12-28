<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    aria-labelledby="inbound-modal-title"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="closeModal"
  >
    <div class="w-full max-w-3xl max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact modal header + mode tabs -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">login</span>
          </div>
          <h2 id="inbound-modal-title" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('actions.' + title) + " " + $t('objects.inbound') }}</h2>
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
            v-if="HasInData.includes(inbound.type)"
            id="side-tabs"
            role="tablist"
            :aria-label="$t('pages.inbounds')"
            class="inline-flex items-center p-0.5 rounded-lg bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant"
          >
            <button
              type="button"
              role="tab"
              :aria-selected="side === 's'"
              class="side-tab-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="side === 's'
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="side = 's'"
            >
              {{ $t('in.sSide') }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="side === 'c'"
              class="side-tab-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
              :class="side === 'c'
                ? 'bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary'
                : 'text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-on-surface dark:hover:text-dark-on-surface'"
              @click="side = 'c'"
            >
              {{ $t('in.cSide') }}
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
        <div v-if="loading" class="flex flex-col gap-2">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-9 rounded-lg bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-2">
            <div class="h-32 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
            <div class="h-32 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
          </div>
          <div class="h-16 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
        </div>

        <template v-else>
          <!-- Core identity strip -->
          <section :aria-label="$t('pages.inbounds')" class="grid grid-cols-1 gap-2" :class="showTarget ? 'sm:grid-cols-3' : 'sm:grid-cols-2'">
            <div class="flex flex-col gap-1">
              <label for="inb-model" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('type') }}</label>
              <select
                id="inb-model"
                :value="inbound.type"
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-primary dark:border-dark-primary font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                dir="ltr"
                data-digits="latin"
                @change="typeChanged(($event.target as HTMLSelectElement).value)"
              >
                <option v-for="(val, key) in inTypes" :key="key" :value="val">{{ key }}</option>
              </select>
            </div>

            <div class="flex flex-col gap-1">
              <label for="inb-tag" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('objects.tag') }}</label>
              <input
                id="inb-tag"
                v-model="inbound.tag"
                type="text"
                dir="ltr"
                placeholder="vless-13452"
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              >
            </div>

            <div v-if="id == 0" class="flex flex-col gap-1">
              <label for="inb-server" class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.target') }}</label>
              <select
                id="inb-server"
                :value="targetNode"
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
                @change="targetChanged(Number(($event.target as HTMLSelectElement).value))"
              >
                <option v-for="n in nodeItems" :key="n.value" :value="n.value">{{ n.title }}</option>
              </select>
            </div>
            <div v-else-if="nodeId > 0" class="flex flex-col gap-1">
              <label class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('node.target') }}</label>
              <input
                :value="targetName"
                type="text"
                readonly
                class="w-full px-2.5 py-1.5 rounded-lg bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant font-body text-body-sm text-light-on-surface dark:text-dark-on-surface opacity-70 focus:outline-none"
              >
            </div>
          </section>

          <!-- Server side (سمت سرور) -->
          <template v-if="side === 's'">
            <section id="panel-server" class="grid grid-cols-1 md:grid-cols-2 gap-2">
              <Listen
                v-if="!NoListen.includes(inbound.type)"
                :data="inbound"
                :in-tags="effectiveInTags"
              />

              <article
                v-if="hasUser || hasProtocolComponent"
                id="tile-protocol"
                class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2"
                :class="NoListen.includes(inbound.type) ? 'md:col-span-2' : ''"
              >
                <header class="flex items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
                  <div class="flex items-center gap-1.5">
                    <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">tune</span>
                    <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ protoTileTitle }}</h3>
                  </div>
                  <span id="proto-tile-badge" class="px-2 py-0.5 rounded-full bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-mono text-label-sm" dir="ltr" data-digits="latin">{{ typeLabel }}</span>
                </header>

                <div id="proto-tile-body" class="grid gap-1.5" :class="protoGridClass">
                  <Direct v-if="inbound.type == inTypes.Direct" :data="inbound" />
                  <Shadowsocks v-if="inbound.type == inTypes.Shadowsocks" direction="in" :data="inbound" />
                  <Snell v-if="inbound.type == inTypes.Snell" direction="in" :data="inbound" />
                  <Cloudflared v-if="inbound.type == inTypes.Cloudflared" :data="inbound" />
                  <Hysteria v-if="inbound.type == inTypes.Hysteria" direction="in" :data="inbound" />
                  <Hysteria2 v-if="inbound.type == inTypes.Hysteria2" direction="in" :data="inbound" />
                  <Naive v-if="inbound.type == inTypes.Naive" direction="in" :data="inbound" />
                  <ShadowTls v-if="inbound.type == inTypes.ShadowTLS" :data="inbound" />
                  <Tuic v-if="inbound.type == inTypes.TUIC" direction="in" :data="inbound" />
                  <Tun v-if="inbound.type == inTypes.Tun" :data="inbound" />
                  <AnyTls v-if="inbound.type == inTypes.AnyTls" :data="inbound" direction="in" />
                  <TProxy v-if="inbound.type == inTypes.TProxy" :inbound="inbound" />

                  <Users
                    v-if="hasUser"
                    :clients="clients"
                    :data="initUsers"
                    :span="hasProtocolComponent ? '' : usersSpan"
                    :cell="usersCell"
                  />
                </div>
              </article>

              <article
                v-if="showModules"
                id="tile-modules"
                class="md:col-span-2 items-start rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 gap-2"
                :class="moduleGridClass"
              >
                <Transport
                  v-if="Object.hasOwn(inbound,'transport')"
                  :data="inbound"
                />
                <InTls
                  v-if="HasTls.includes(inbound.type)"
                  :inbound="inbound"
                  :tls-configs="effectiveTlsConfigs"
                  :tls_id="inbound.tls_id"
                />
                <Multiplex
                  v-if="MuxAvailable.includes(inbound.type)"
                  direction="in"
                  :data="inbound"
                />
                <!-- Hysteria carries its QUIC tuning on the inbound itself, so
                     the strip holds the QUIC switch in place of multiplex. -->
                <QuicModule
                  v-if="isHysteria"
                  :data="inbound"
                />
              </article>
            </section>
          </template>

          <!-- Client side (سمت کاربر) -->
          <template v-else>
            <section id="panel-client" class="grid grid-cols-1 md:grid-cols-2 gap-2">
              <div class="md:col-span-2">
                <OutJsonVue
                  :in-data="inbound"
                  :type="inbound.type"
                />
              </div>
              <!-- The guard tests the inbound for multiplex support but the form
                   edits the client block, which only exists once out_json is
                   initialised. -->
              <Multiplex
                v-if="Object.hasOwn(inbound,'multiplex') && inbound.out_json"
                direction="out"
                :data="inbound.out_json"
              />
              <Dial
                v-if="inbound.out_json"
                :dial="inbound.out_json"
                mode="client"
              />
              <article id="tile-multidomain" class="md:col-span-2 rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 flex flex-col gap-2">
                <header class="flex items-center justify-between gap-2 pb-1.5 border-b border-light-outline-variant dark:border-dark-outline-variant">
                  <div class="flex items-center gap-1.5">
                    <span class="material-symbols-outlined text-[16px] text-light-primary dark:text-dark-primary" aria-hidden="true">dns</span>
                    <h3 class="font-headline text-label-lg text-light-on-surface dark:text-dark-on-surface">{{ $t('in.multiDomain') }}</h3>
                  </div>
                  <button
                    type="button"
                    :aria-label="$t('actions.add')"
                    :title="$t('actions.add')"
                    class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container flex items-center justify-center transition-colors cursor-pointer"
                    @click="add_addr"
                  >
                    <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
                  </button>
                </header>
                <template
                  v-for="(addr, index) in inbound.addrs"
                  :key="index"
                >
                  <div class="flex flex-col gap-2 pt-2 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60">
                    <div class="flex items-center justify-between gap-2">
                      <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('in.addr') }} #{{ index + 1 }}</span>
                      <button
                        type="button"
                        :aria-label="$t('actions.del')"
                        :title="$t('actions.del')"
                        class="sui-icon-btn sui-icon-btn-sm sui-icon-btn-error"
                        @click="inbound.addrs?.splice(index,1)"
                      >
                        <span class="material-symbols-outlined" aria-hidden="true">delete</span>
                      </button>
                    </div>
                    <AddrVue
                      :addr="addr"
                      :has-tls="HasTls.includes(inbound.type)"
                    />
                  </div>
                </template>
              </article>
            </section>
          </template>
        </template>
      </div>

      <!-- Compact footer -->
      <footer class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <div class="flex items-center gap-2">
          <JsonEdit
            :source="() => inbound"
            lock-type
            @apply="applyJson"
          />
          <!-- validate has been a computed property all along with no caller, so
               an inbound with no tag or a port outside 1-65535 was saved and the
               failure only surfaced when sing-box refused to start. -->
          <button
            type="button"
            :disabled="!validate || loading"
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
import { InTypes, createInbound, Addr, ShadowTLS } from '@/types/inbounds'
import { tls } from '@/types/tls'
import { Client } from '@/types/clients'
import HttpUtils from '@/plugins/httputil'
import { inboundDoc } from '@/plugins/docs'
import RandomUtil from '@/plugins/randomUtil'
import Dial from '@/components/Dial.vue'
import Listen from '@/components/Listen.vue'
import Direct from '@/components/protocols/Direct.vue'
import Users from '@/components/Users.vue'
import Shadowsocks from '@/components/protocols/Shadowsocks.vue'
import Snell from '@/components/protocols/Snell.vue'
import Cloudflared from '@/components/protocols/Cloudflared.vue'
import Hysteria from '@/components/protocols/Hysteria.vue'
import Hysteria2 from '@/components/protocols/Hysteria2.vue'
import Naive from '@/components/protocols/Naive.vue'
import ShadowTls from '@/components/protocols/ShadowTls.vue'
import Tuic from '@/components/protocols/Tuic.vue'
import Tun from '@/components/protocols/Tun.vue'
import AnyTls from '@/components/protocols/AnyTls.vue'
import InTls from '@/components/tls/InTLS.vue'
import TProxy from '@/components/protocols/TProxy.vue'
import Multiplex from '@/components/Multiplex.vue'
import QuicModule from '@/components/QuicModule.vue'
import Transport from '@/components/Transport.vue'
import AddrVue from '@/components/Addr.vue'
import OutJsonVue from '@/components/OutJson.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import Data from '@/store/modules/data'
export default {
  components: {
    Listen, InTls, Hysteria2, Naive, Direct, Shadowsocks,
    Users, Hysteria, ShadowTls, TProxy, Multiplex, Tuic, Tun,
    AnyTls, Transport, AddrVue, OutJsonVue, JsonEdit, Dial, Snell, Cloudflared, QuicModule
  },
  props: {
    visible: { type: Boolean, required: true },
    id: { type: Number, required: true },
    inTags: { type: Array as PropType<string[]>, default: () => [] },
    tlsConfigs: { type: Array as PropType<tls[]>, default: () => [] },
    // The node an inbound is edited on; 0 for this server.
    nodeId: { type: Number, default: 0 },
  },
  emits: ['close'],
  data() {
    return {
      inbound: createInbound("vless",{ id:0, "tag": "" }),
      title: "add",
      // Goes up when the JSON editor replaces the object: the forms read some of
      // it only when they are created.
      formKey: 0,
      loading: false,
      side: "s",
      // The server the new inbound is created on: 0 is this one.
      targetNode: 0,
      // The node's own tls templates and clients, read when a node is picked.
      nodeTls: <tls[]>[],
      nodeClients: <Client[]>[],
      inTypes: InTypes,
      inboundWithUsers: ['mixed', 'socks', 'http', 'shadowsocks', 'vmess', 'trojan', 'naive', 'hysteria', 'shadowtls', 'tuic', 'hysteria2', 'vless', 'anytls', 'snell'],
      initUsers: {
        model: 'none',
        values: <(number | string)[]>[],
      },
      HasInData: [
        InTypes.SOCKS,
        InTypes.HTTP,
        InTypes.Mixed,
        InTypes.Shadowsocks,
        InTypes.VMess,
        InTypes.ShadowTLS,
        InTypes.Trojan,
        InTypes.Hysteria,
        InTypes.VLESS,
        InTypes.AnyTls,
        InTypes.TUIC,
        InTypes.Hysteria2,
        InTypes.Naive,
        InTypes.Snell,
      ],
      HasTls: [
        InTypes.HTTP,
        InTypes.VMess,
        InTypes.Trojan,
        InTypes.Naive,
        InTypes.Hysteria,
        InTypes.TUIC,
        InTypes.Hysteria2,
        InTypes.VLESS,
        InTypes.AnyTls,
      ],
      MuxAvailable: [
        InTypes.VLESS,
        InTypes.VMess,
        InTypes.Trojan,
        InTypes.Shadowsocks,
      ],
      OnlyTLS: [InTypes.Hysteria, InTypes.Hysteria2, InTypes.TUIC, InTypes.Naive, InTypes.AnyTls ],
      // tun brings its own interface options; cloudflared dials out to the
      // Cloudflare edge and sing-box rejects listen fields on it.
      NoListen: [InTypes.Tun, InTypes.Cloudflared],
    }
  },
  computed: {
    validate() {
      if (this.inbound == undefined) return false
      if (this.inbound.tag == "") return false
      if (this.inbound.listen_port > 65535 || this.inbound.listen_port < 1) return false
      if (this.OnlyTLS.includes(this.inbound.type) && this.inbound.tls_id == 0) return false
      return true
    },
    // The server field sits in the top row when it is a choice (a new inbound)
    // or fixed (an inbound edited on its node).
    showTarget(): boolean {
      return this.$props.id == 0 || this.$props.nodeId > 0
    },
    docUrl(): string {
      return inboundDoc(this.inbound.type)
    },
    typeLabel(): string {
      const key = Object.keys(InTypes).find(k => InTypes[k as keyof typeof InTypes] == this.inbound.type)
      return key ? key : (this.inbound.type ?? '').toUpperCase()
    },
    summaryText(): string {
      if (this.NoListen.includes(this.inbound.type)) return this.typeLabel
      const addr = this.inbound.listen || '::'
      const port = this.inbound.listen_port ?? ''
      return `${this.typeLabel} · ${addr}:${port}`
    },
    protoTileTitle(): string {
      switch (this.inbound.type) {
        case InTypes.Direct: return this.$t('in.protoDirect')
        case InTypes.Redirect: return this.$t('in.protoRedirect')
        case InTypes.Shadowsocks: return this.$t('in.protoSs')
        case InTypes.Hysteria:
        case InTypes.Hysteria2: return this.$t('in.protoBandwidth')
        case InTypes.Cloudflared: return this.$t('in.protoCloudflared')
        case InTypes.Tun: return this.$t('in.protoTun')
        case InTypes.TProxy: return this.$t('in.protoTproxy')
        default: return this.$t('in.protoUsers')
      }
    },
    hasProtocolComponent(): boolean {
      return [
        InTypes.Direct,
        InTypes.Shadowsocks,
        InTypes.Snell,
        InTypes.Cloudflared,
        InTypes.Hysteria,
        InTypes.Hysteria2,
        InTypes.Naive,
        InTypes.ShadowTLS,
        InTypes.TUIC,
        InTypes.Tun,
        InTypes.AnyTls,
        InTypes.TProxy,
      ].includes(this.inbound.type)
    },
    // The columns each type's fields sit in, matching the section layout the
    // protocol tile draws: dense rows of four for the option-heavy types,
    // three across where the fields are wider, and two for the plain ones.
    protoGridClass(): string {
      switch (this.inbound.type) {
        case InTypes.Direct: return 'grid-cols-3'
        case InTypes.Naive: return 'grid-cols-3 items-end'
        case InTypes.AnyTls: return 'grid-cols-1 sm:grid-cols-3 items-end'
        case InTypes.TProxy: return 'grid-cols-1'
        case InTypes.Shadowsocks:
        case InTypes.Snell:
        case InTypes.Cloudflared:
        case InTypes.Tun:
        case InTypes.ShadowTLS:
        case InTypes.TUIC: return 'grid-cols-2 sm:grid-cols-4 items-end'
        case InTypes.Hysteria:
        case InTypes.Hysteria2: return 'grid-cols-3 items-end'
        default: return 'grid-cols-2'
      }
    },
    // Hysteria draws its bandwidth row first, with the users picker in the
    // third column and the option strip under it, so the picker is ordered
    // into that row while the strip is pushed below it.
    isHysteria(): boolean {
      return [InTypes.Hysteria, InTypes.Hysteria2].includes(this.inbound.type)
    },
    usersCell(): string {
      return this.isHysteria ? 'order-3' : ''
    },
    // The strip lays out however many modules the type actually shows: one
    // module fills the row, two share it and three split it.
    moduleGridClass(): string {
      let count = 0
      if (Object.hasOwn(this.inbound, 'transport')) count++
      if (this.HasTls.includes(this.inbound.type)) count++
      if (this.MuxAvailable.includes(this.inbound.type) || this.isHysteria) count++
      if (count >= 3) return 'sm:grid-cols-3'
      return count == 2 ? 'sm:grid-cols-2' : 'sm:grid-cols-1'
    },
    // A tile with nothing beside the users picker fills the row when the picker
    // has no second control next to it.
    usersSpan(): string {
      if (this.initUsers.model == 'group' || this.initUsers.model == 'client') return ''
      return 'col-span-2'
    },
    showModules(): boolean {
      if ([InTypes.Direct, InTypes.Redirect, InTypes.Cloudflared, InTypes.Tun, InTypes.TProxy].includes(this.inbound.type)) return false
      return Object.hasOwn(this.inbound, 'transport') || this.HasTls.includes(this.inbound.type) || this.MuxAvailable.includes(this.inbound.type)
    },
    nodeItems(): { title: string, value: number }[] {
      return [
        { title: this.$t('node.local'), value: 0 },
        ...(Data().nodes ?? []).filter(n => n.enable).map(n => ({ title: n.name, value: n.id })),
      ]
    },
    targetName(): string {
      return (Data().nodes ?? []).find(n => n.id == this.targetNode)?.name ?? this.$t('node.local')
    },
    clients(): Client[] {
      if (this.targetNode > 0) return this.nodeClients
      return Data().clients?? []
    },
    effectiveTlsConfigs(): tls[] {
      return this.targetNode > 0 ? this.nodeTls : this.tlsConfigs
    },
    effectiveInTags(): string[] {
      if (this.targetNode > 0) {
        return (Data().nodeInbounds ?? []).filter(i => i.node_id == this.targetNode).map(i => i.tag)
      }
      return this.inTags
    },
    hasUser() {
      if (this.$props.id > 0) return false
      if (!this.inboundWithUsers.includes(this.inbound.type)) return false
      if (this.inbound.type == InTypes.ShadowTLS && (<ShadowTLS>this.inbound).version < 3 ) return false
      // `managed` is set by the backend on inbounds it owns; not part of the type.
      if ((this.inbound as { managed?: boolean }).managed) return false
      return true
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) this.updateData(this.$props.id)
    },
  },
  methods: {
    typeChanged(v: string) {
      this.inbound.type = v as typeof this.inbound.type
      this.changeType()
    },
    targetChanged(v: number) {
      this.targetNode = v
      this.changeTarget()
    },
    async loadData(id: number) {
      this.loading = true
      const [inboundArray] = await Promise.all([
        Data().loadInbounds([id], this.targetNode || undefined),
        this.loadNodeLists(),
      ])
      this.inbound = inboundArray[0]
      if (this.HasInData.includes(this.inbound.type) && this.inbound.out_json == null) {
        this.inbound.out_json = {}
      }
      this.loading = false
    },
    applyJson(data: Record<string, unknown>) {
      this.inbound = data as unknown as typeof this.inbound
      if (this.HasInData.includes(this.inbound.type)) {
        this.inbound.addrs ??= []
        this.inbound.out_json ??= {}
      }
      this.formKey++
    },
    updateData(id: number) {
      // The target is the node the form was opened for: the node of the
      // inbound being edited, or the one the Add button picked.
      this.targetNode = this.$props.nodeId || 0
      if (id > 0) {
        this.loadData(id)
        this.title = "edit"
      }
      else {
        const port = RandomUtil.randomIntRange(10000, 60000)
        this.inbound = createInbound("vless",{ id: 0, tag: "vless-"+port ,listen: "::", listen_port: port })
        if (this.HasInData.includes(this.inbound.type)){
          this.inbound.addrs = []
          this.inbound.out_json = {}
        } else {
          delete this.inbound.addrs
          delete this.inbound.out_json
        }
        this.title = "add"
        this.loading = false
      }
      this.side = "s"
      this.initUsers = {
        model: 'none',
        values: [],
      }
      if (id == 0) this.loadNodeLists()
    },
    // The node's tls templates and clients are the ones its inbound's form
    // picks from: tls_id and the initial clients are the node's own ids.
    async loadNodeLists() {
      if (this.targetNode <= 0) {
        this.nodeTls = []
        this.nodeClients = []
        return
      }
      const node = this.targetNode
      const [tlsMsg, clientMsg] = await Promise.all([
        HttpUtils.get<{ tls?: tls[] }>('api/tls', { node: node }),
        HttpUtils.get<{ clients?: Client[] }>('api/clients', { node: node }),
      ])
      // A slow answer from a node that is no longer picked must not fill the
      // lists the form is showing.
      if (this.targetNode != node) return
      this.nodeTls = tlsMsg.success ? tlsMsg.obj?.tls ?? [] : []
      this.nodeClients = clientMsg.success ? clientMsg.obj?.clients ?? [] : []
    },
    changeTarget() {
      // tls_id names a template of the server the inbound is made on, and
      // the clients picked so far are of the one it was picked for.
      this.inbound.tls_id = 0
      this.initUsers = {
        model: 'none',
        values: [],
      }
      this.loadNodeLists()
    },
    changeType() {
      if (!this.inbound.listen_port) this.inbound.listen_port = RandomUtil.randomIntRange(10000, 60000)
      const noListen = this.NoListen.includes(this.inbound.type)
      // Tag change only in add inbound
      const tag = this.$props.id > 0
        ? this.inbound.tag
        : this.inbound.type + "-" + (noListen ? RandomUtil.randomSeq(3) : this.inbound.listen_port)
      // Use previous data. Types that do not listen must not carry the listen
      // settings over, sing-box rejects them as unknown fields.
      const prevConfig = noListen
        ? { id: this.inbound.id, tag: tag }
        : { id: this.inbound.id, tag: tag, listen: this.inbound.listen?? "::", listen_port: this.inbound.listen_port }
      // The switch is not part of the type: a disabled inbound stays disabled
      if (this.inbound.enable !== undefined) Object.assign(prevConfig, { enable: this.inbound.enable })
      this.inbound = createInbound(this.inbound.type, prevConfig)
      if (this.HasInData.includes(this.inbound.type)){
        this.inbound.addrs = []
        this.inbound.out_json = {}
      } else {
        delete this.inbound.addrs
        delete this.inbound.out_json
      }
      this.side = "s"
    },
    add_addr() {
      this.inbound.addrs?.push(<Addr>{ server: location.hostname, server_port: this.inbound.listen_port })
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    async saveChanges() {
      if (!this.$props.visible) return
      // check duplicate tag
      const isDuplicatedTag = Data().checkTag("inbound", this.inbound.id, this.inbound.tag, this.targetNode || undefined)
      if (isDuplicatedTag) return

      // save data
      this.loading = true
      // Persisted clients always carry an id, and in 'client' mode the
      // selection holds ids rather than group names.
      let clientIds: number[] = []
      if (this.hasUser) {
        switch (this.initUsers.model) {
          case 'all':
            clientIds = this.clients.map(c => c.id as number)
            break
          case 'group':
            clientIds = this.clients.filter(c => this.initUsers.values.includes(c.group)).map(c => c.id as number)
            break
          case 'client':
            clientIds = this.initUsers.values as number[]
        }
      }
      const success = await Data().save("inbounds", this.$props.id == 0 ? "new" : "edit", this.inbound, clientIds, this.targetNode || undefined)
      if (success) this.closeModal()
      this.loading = false
    },
  }
}
</script>
