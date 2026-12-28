<template>
  <div
    v-if="visible"
    role="dialog"
    aria-modal="true"
    aria-labelledby="qr-modal-title"
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-light-on-background/45 dark:bg-dark-background/75 backdrop-blur-xs"
    @click.self="$emit('close')"
  >
    <div class="w-full max-w-md max-h-[92vh] sm:max-h-[90vh] rounded-t-2xl sm:rounded-2xl sheet-animate bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2 shadow-xl overflow-hidden">
      <div class="w-10 h-1 rounded-full bg-light-outline-variant dark:bg-dark-outline-variant mx-auto mb-0.5 shrink-0 sm:hidden" />

      <!-- Compact header: title + tabs + close -->
      <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant dark:border-dark-outline-variant shrink-0">
        <div class="flex items-center gap-2.5 min-w-0">
          <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
            <span class="material-symbols-outlined text-[17px]" aria-hidden="true">qr_code_2</span>
          </div>
          <h2 id="qr-modal-title" class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('a11y.qrCode') }}</h2>
        </div>

        <div class="flex items-center gap-1.5">
          <!-- Segmented tabs: links | configs -->
          <div
            id="qr-tabs"
            role="tablist"
            :aria-label="$t('a11y.qrCode')"
            class="inline-flex items-center p-0.5 rounded-lg bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant"
          >
            <button
              v-for="t in tabs"
              :key="t.value"
              type="button"
              role="tab"
              :aria-selected="tab === t.value"
              class="qr-tab-btn px-2.5 py-1 rounded-md font-label text-label-sm transition-colors cursor-pointer"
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
            @click="$emit('close')"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </header>

      <!-- Modal body -->
      <div class="overflow-y-auto flex-1 flex flex-col gap-2">
        <div v-if="loading" class="grid grid-cols-2 gap-2">
          <div v-for="n in 4" :key="n" class="h-44 rounded-xl bg-light-surface-container dark:bg-dark-surface-container-high animate-pulse" />
        </div>

        <template v-else>
          <!-- TAB 1: the subscription links of every server the user is on -->
          <section v-show="tab === 'links'" id="panel-links" :aria-label="$t('client.links')" class="flex flex-col gap-2">
            <template v-if="linkGroups.length > 0">
              <template v-for="group in linkGroups" :key="group.key">
                <div v-if="hasServerTitles" class="flex items-center gap-1.5 pt-1">
                  <span class="material-symbols-outlined text-[15px] text-light-primary dark:text-dark-primary" aria-hidden="true">{{ group.node > 0 ? 'dns' : 'computer' }}</span>
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ group.node > 0 ? group.title : $t('node.local') }}</span>
                </div>
                <div class="grid grid-cols-2 gap-2">
                  <div
                    v-for="code in group.items"
                    :key="group.key + '-' + code.key"
                    class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col items-center gap-2"
                  >
                    <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface text-center truncate max-w-full" :dir="code.ltr ? 'ltr' : undefined" :title="code.label" data-digits="latin">{{ code.label }}</span>
                    <div class="w-full max-w-[140px] rounded-lg bg-light-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex items-center justify-center">
                      <QrcodeVue
                        :value="code.value"
                        :size="132"
                        :margin="0"
                        class="w-full h-auto block cursor-copy"
                        dir="ltr"
                        @click="copyToClipboard(code.value)"
                      />
                    </div>
                    <button
                      type="button"
                      class="w-full py-1 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm hover:opacity-90 transition-opacity cursor-pointer truncate sui-btn sui-btn-sm"
                      @click="copyToClipboard(code.value)"
                    >{{ code.copyLabel }}</button>
                  </div>
                </div>
              </template>
            </template>
            <p v-else class="rounded-xl border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-6 text-center font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">
              {{ $t('client.noLinks') }}
            </p>
          </section>

          <!-- TAB 2: the proxy configs of every server the user is on -->
          <section v-show="tab === 'configs'" id="panel-configs" :aria-label="$t('client.configs')" class="flex flex-col gap-2">
            <template v-if="configGroups.length > 0">
              <template v-for="group in configGroups" :key="group.key">
                <div v-if="hasServerTitles" class="flex items-center gap-1.5 pt-1">
                  <span class="material-symbols-outlined text-[15px] text-light-primary dark:text-dark-primary" aria-hidden="true">{{ group.node > 0 ? 'dns' : 'computer' }}</span>
                  <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant truncate">{{ group.node > 0 ? group.title : $t('node.local') }}</span>
                </div>
                <div class="grid grid-cols-2 gap-2">
                  <div
                    v-for="code in group.items"
                    :key="group.key + '-' + code.key"
                    class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col items-center gap-2"
                  >
                    <span class="font-label text-label-sm text-light-on-surface dark:text-dark-on-surface text-center truncate max-w-full" :dir="code.ltr ? 'ltr' : undefined" :title="code.label" data-digits="latin">{{ code.label }}</span>
                    <div class="w-full max-w-[140px] rounded-lg bg-light-surface border border-light-outline-variant dark:border-dark-outline-variant p-2 flex items-center justify-center">
                      <QrcodeVue
                        :value="code.value"
                        :size="132"
                        :margin="0"
                        class="w-full h-auto block cursor-copy"
                        dir="ltr"
                        @click="copyToClipboard(code.value)"
                      />
                    </div>
                    <button
                      type="button"
                      class="w-full py-1 rounded-lg bg-light-primary-container dark:bg-dark-primary-container text-light-on-primary-container dark:text-dark-on-primary-container font-label text-label-sm hover:opacity-90 transition-opacity cursor-pointer truncate sui-btn sui-btn-sm"
                      @click="copyToClipboard(code.value)"
                    >{{ code.copyLabel }}</button>
                  </div>
                </div>
              </template>
            </template>
            <p v-else class="rounded-xl border border-dashed border-light-outline-variant dark:border-dark-outline-variant p-6 text-center font-body text-body-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">
              {{ $t('client.noConfigs') }}
            </p>
          </section>
        </template>
      </div>

      <footer class="pt-2 border-t border-light-outline-variant dark:border-dark-outline-variant flex items-center justify-between gap-2 shrink-0">
        <span id="qr-footer-pill" class="px-2.5 py-1 rounded-full bg-light-surface-container dark:bg-dark-surface-container border border-light-outline-variant dark:border-dark-outline-variant font-mono text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant tabular-nums truncate" dir="ltr" data-digits="latin">{{ name }} · {{ tabLabel }}</span>
      </footer>
    </div>
  </div>
</template>

<script lang="ts">
import QrcodeVue from 'qrcode.vue'
import Data from '@/store/modules/data'
import { copyText } from '@/plugins/clipboard'
import { i18n } from '@/locales'
import { push } from 'notivue'
import { Client, Link } from '@/types/clients'

// One QR code in a tab: what it is called, the text it carries and the copy
// button under it.
interface QrCodeItem {
  key: string
  label: string
  value: string
  copyLabel: string
  ltr: boolean
}

// One server's codes: a node the user lives on, or this server when node is 0.
interface QrGroup {
  key: string
  node: number
  title: string
  items: QrCodeItem[]
}

// A server the user exists on: the client read from it.
interface QrServer {
  node: number
  title: string
  client: Client | null
}

export default {
  components: { QrcodeVue },
  props: {
    visible: { type: Boolean, required: true },
    // The user's name: the same name is the same user on every server.
    name: { type: String, required: true },
  },
  emits: ['close'],
  data() {
    return {
      loading: false,
      tab: 'links',
      servers: <QrServer[]>[],
    }
  },
  computed: {
    tabs(): { value: string, label: string }[] {
      return [
        { value: 'links', label: 'client.links' },
        { value: 'configs', label: 'client.configs' },
      ]
    },
    tabLabel(): string {
      return i18n.global.t(this.tab == 'configs' ? 'client.configs' : 'client.links')
    },
    // The configs tab heads each server's group once the user is on more than
    // one server; the links tab has the one sub link of the user.
    hasServerTitles(): boolean {
      return this.tab == 'configs' && (this.configGroups.length > 1 || this.configGroups.some(g => g.node > 0))
    },
    // The one subscription of the user: this panel's sub link carries every
    // config of every server the user lives on, so its QR codes are the one
    // group the links tab shows.
    linkGroups(): QrGroup[] {
      const items = this.subCodes(Data().subURI ?? '')
      const seen = new Set<string>()
      for (const server of this.servers) {
        const extra = (server.client?.links ?? []).filter(l => l.type != 'local' && l.uri != '')
        extra.forEach((l, i) => {
          const key = l.type + '-' + l.uri
          if (seen.has(key)) return
          seen.add(key)
          items.push({
            key: l.type + i,
            label: this.linkLabel(l),
            value: l.uri,
            copyLabel: i18n.global.t('client.copyLink'),
            ltr: true,
          })
        })
      }
      return items.length > 0 ? [{ key: 'links-0', node: 0, title: '', items }] : []
    },
    configGroups(): QrGroup[] {
      const groups: QrGroup[] = []
      for (const server of this.servers) {
        const items: QrCodeItem[] = []
        ;(server.client?.links ?? []).filter(l => l.type == 'local' && l.uri != '').forEach((l, i) => {
          items.push({
            key: 'local' + i,
            label: this.linkLabel(l),
            value: l.uri,
            copyLabel: i18n.global.t('client.copyLink'),
            ltr: true,
          })
        })
        if (items.length > 0) {
          groups.push({ key: 'configs-' + server.node, node: server.node, title: server.title, items })
        }
      }
      return groups
    },
  },
  watch: {
    visible(v) {
      if (v) this.load()
    },
  },
  methods: {
    async load() {
      this.tab = 'links'
      this.servers = []
      const name = this.$props.name
      if (!name) return
      this.loading = true

      const jobs: Promise<QrServer | null>[] = []

      // This server's client, read by its id so its config links come along.
      const local = (Data().clients ?? []).find(c => c.name == name)
      if (local) {
        jobs.push((async (): Promise<QrServer | null> => {
          const full = await Data().loadClients(local.id ?? 0)
          return { node: 0, title: '', client: full?.name ? full : null }
        })())
      }

      // Every node the same user exists on, read through that node.
      for (const nc of (Data().nodeClients ?? []).filter(c => c.name == name)) {
        jobs.push((async (): Promise<QrServer | null> => {
          const full = await Data().loadClients(nc.id ?? 0, nc.node_id)
          const client = full?.name ? full : null
          return client ? { node: nc.node_id, title: nc.node_name, client } : null
        })())
      }

      const results = await Promise.all(jobs)
      this.servers = results.filter((r): r is QrServer => r !== null)
      this.loading = false
    },
    // The QR codes of the one subscription link: this panel's sub link, which
    // serves this server's configs and every node's together.
    subCodes(subURI: string): QrCodeItem[] {
      if (!subURI) return []
      const name = this.$props.name
      const sub = subURI + name
      const json = sub + '?format=json'
      return [
        { key: 'sub', label: i18n.global.t('setting.sub'), value: sub, copyLabel: i18n.global.t('client.copyLink'), ltr: false },
        { key: 'json', label: i18n.global.t('setting.jsonSub'), value: json, copyLabel: i18n.global.t('client.copyJson'), ltr: true },
        { key: 'clash', label: i18n.global.t('setting.clashSub'), value: sub + '?format=clash', copyLabel: i18n.global.t('client.copy'), ltr: false },
        { key: 'singbox', label: 'SING-BOX (scan only)', value: 'sing-box://import-remote-profile?url=' + encodeURIComponent(json) + '#' + name, copyLabel: i18n.global.t('client.copy'), ltr: true },
        { key: 'happ', label: 'HAPP (scan only)', value: 'happ://add/' + sub + '?format=happ', copyLabel: i18n.global.t('client.copy'), ltr: true },
        { key: 'ghostlane', label: 'GHOSTLANE (scan only)', value: 'ghostlane://add/' + sub, copyLabel: i18n.global.t('client.copy'), ltr: true },
      ]
    },
    linkLabel(l: Link): string {
      if (l.remark) return l.remark
      if (l.type == 'external' || l.type == 'sub') return i18n.global.t('client.' + l.type)
      return l.uri
    },
    async copyToClipboard(txt: string) {
      const copied = await copyText(txt)
      if (copied) {
        push.success({
          message: i18n.global.t('success') + ': ' + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      } else {
        push.error({
          message: i18n.global.t('failed') + ': ' + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      }
    },
  },
}
</script>
