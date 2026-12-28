<template>
  <Editor
    v-model="enableEditor"
    :data="settings.subJsonExt"
    :visible="enableEditor"
    :title="$t('editor') + ' - ' + $t('setting.jsonSub')"
    @close="enableEditor = false"
    @save="saveEditor"
  />
  <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2.5">
    <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
      <div class="flex items-center gap-2 min-w-0">
        <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">data_object</span>
        </div>
        <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('setting.jsonTitle') }}</h2>
      </div>
      <div class="flex items-center gap-1.5">
        <button
          type="button"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-label text-label-sm hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
          @click="openEditor"
        >
          <span class="material-symbols-outlined text-[14px]" aria-hidden="true">code</span>
          <span>{{ $t('editor') }}</span>
        </button>
        <div class="relative">
          <button
            type="button"
            :aria-expanded="menu"
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-label text-label-sm hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
            @click="menu = !menu"
          >
            <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
            <span>{{ $t('setting.jsonSubOptions') }}</span>
          </button>
          <div v-if="menu" class="fixed inset-0 z-20" @click="menu = false"></div>
          <div
            v-if="menu"
            class="absolute top-full end-0 mt-1 z-30 w-64 rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-1.5 flex flex-col gap-1 shadow-lg"
          >
            <div
              v-for="opt in optionRows"
              :key="opt.key"
              role="switch"
              tabindex="0"
              :aria-checked="opt.value"
              class="min-h-[36px] w-full flex items-center justify-between gap-3 px-2.5 rounded-lg hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high transition-colors cursor-pointer"
              @click="toggleOption(opt.key)"
              @keydown.enter.prevent="toggleOption(opt.key)"
              @keydown.space.prevent="toggleOption(opt.key)"
            >
              <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t(opt.label) }}</span>
              <ToggleSwitch
                :model-value="opt.value"
                :label="$t(opt.label)"
                @update:model-value="setOption(opt.key, $event)"
              />
            </div>
          </div>
        </div>
      </div>
    </header>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
      <!-- Zone 1: Routing and rules -->
      <div
        class="flex flex-col gap-1.5"
        :class="enableDns ? 'lg:pl-3 lg:border-l lg:border-light-outline-variant/60 lg:dark:border-dark-outline-variant/60' : 'lg:col-span-2'"
      >
        <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
          <span class="material-symbols-outlined text-[15px]" aria-hidden="true">alt_route</span>
          <span class="font-label text-label-sm">{{ $t('setting.zoneRouting') }}</span>
        </div>
        <div class="grid grid-cols-2 gap-1.5">
          <MultiSelect
            :model-value="selectedDefaultRules"
            :items="defaultRuleItems"
            :label="$t('setting.defaultRules')"
            @update:model-value="selectedDefaultRules = $event as number[]"
          />
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.routeFinal') }}</span>
            <select
              :value="routeFinal"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              dir="ltr"
              data-digits="latin"
              @change="routeFinal = ($event.target as HTMLSelectElement).value"
            >
              <option value="">-</option>
              <option value="proxy">Proxy</option>
              <option value="direct">Direct</option>
            </select>
          </label>
          <MultiSelect
            :model-value="ruleToProxy"
            :items="geoOptions"
            :label="$t('setting.toProxy')"
            @update:model-value="ruleToProxy = $event as string[]"
          />
          <MultiSelect
            :model-value="ruleToBlock"
            :items="geoOptions"
            :label="$t('setting.toBlock')"
            @update:model-value="ruleToBlock = $event as string[]"
          />
          <div class="col-span-2">
            <MultiSelect
              :model-value="ruleToDirect"
              :items="geoOptions"
              :label="$t('setting.toDirect')"
              @update:model-value="ruleToDirect = $event as string[]"
            />
          </div>
        </div>
      </div>

      <!-- Zone 2: DNS settings -->
      <div v-if="enableDns" class="flex flex-col gap-1.5">
        <div class="flex items-center gap-1.5 text-light-primary dark:text-dark-primary">
          <span class="material-symbols-outlined text-[15px]" aria-hidden="true">dns</span>
          <span class="font-label text-label-sm">{{ $t('setting.zoneDns') }}</span>
        </div>
        <div class="grid grid-cols-2 gap-1.5">
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('dns.final') }}</span>
            <select
              :value="subJsonExt.dns!.final ?? ''"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              dir="ltr"
              data-digits="latin"
              @change="subJsonExt.dns!.final = ($event.target as HTMLSelectElement).value"
            >
              <option v-if="subJsonExt.dns!.final == undefined" value="">-</option>
              <option v-for="tag in dnsTags" :key="tag" :value="tag">{{ tag }}</option>
            </select>
          </label>
          <SimpleDNS
            :data="directDns"
            :label="$t('setting.directDns')"
          />
          <div class="col-span-2">
            <SimpleDNS
              :data="proxyDns"
              :label="$t('setting.globalDns')"
            />
          </div>
          <label class="flex flex-col gap-1">
            <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.routing.defaultDns') }}</span>
            <select
              :value="subJsonExt.default_domain_resolver ?? ''"
              class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
              dir="ltr"
              data-digits="latin"
              @change="setDefaultDns(($event.target as HTMLSelectElement).value)"
            >
              <option value="">-</option>
              <option v-for="tag in dnsTags" :key="tag" :value="tag">{{ tag }}</option>
            </select>
          </label>
          <MultiSelect
            :model-value="dnsToDirect"
            :items="geositeOptions"
            :label="$t('setting.toDirectDns')"
            @update:model-value="dnsToDirect = $event as string[]"
          />
        </div>
      </div>
    </div>

    <!-- Log section, when enabled -->
    <div
      v-if="enableLog"
      class="grid grid-cols-1 md:grid-cols-2 gap-1.5 pt-2 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60"
    >
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.log.level') }}</span>
        <select
          v-model="subJsonExt.log!.level"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
        >
          <option v-for="l in levels" :key="l" :value="l">{{ l }}</option>
        </select>
      </label>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="subJsonExt.log!.timestamp"
        :aria-label="$t('setting.timestamp')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="subJsonExt.log!.timestamp = !subJsonExt.log!.timestamp"
        @keydown.enter.prevent="subJsonExt.log!.timestamp = !subJsonExt.log!.timestamp"
        @keydown.space.prevent="subJsonExt.log!.timestamp = !subJsonExt.log!.timestamp"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.timestamp') }}</span>
        <ToggleSwitch
          :model-value="subJsonExt.log!.timestamp"
          :label="$t('setting.timestamp')"
          @update:model-value="subJsonExt.log!.timestamp = $event"
        />
      </div>
    </div>

    <!-- Inbounds section, when enabled -->
    <div
      v-if="enableInb"
      class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-1.5 pt-2 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60"
    >
      <MultiSelect
        :model-value="inbounds[0].address ?? []"
        :items="addressItems"
        :label="$t('in.addr')"
        @update:model-value="inbounds[0].address = $event as string[]"
      />
      <label class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">MTU</span>
        <input
          v-model.number="inbounds[0].mtu"
          type="number"
          dir="ltr"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <MultiSelect
        :model-value="inbounds[0].exclude_package ?? []"
        :items="excludeItems"
        :label="$t('setting.excludePkg')"
        @update:model-value="inbounds[0].exclude_package = $event as string[]"
      />
      <div
        role="switch"
        tabindex="0"
        :aria-checked="platformProxy"
        aria-label="Platform HTTP proxy"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="platformProxy = !platformProxy"
        @keydown.enter.prevent="platformProxy = !platformProxy"
        @keydown.space.prevent="platformProxy = !platformProxy"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">Platform HTTP proxy</span>
        <ToggleSwitch
          :model-value="platformProxy"
          label="Platform HTTP proxy"
          @update:model-value="platformProxy = $event"
        />
      </div>
    </div>
  </article>
</template>

<script lang="ts">
import { PropType } from 'vue'
import Editor from './Editor.vue'
import SimpleDNS from './SimpleDNS.vue'
import MultiSelect from './MultiSelect.vue'
import ToggleSwitch from './ToggleSwitch.vue'
import { push } from 'notivue'
import { i18n } from '@/locales'
import { geoCatalog, geoList, geositeList } from '@/plugins/rulesetCatalog'
import { RuleCategory, categoryRuleSets, normalizeRouteRules, setCategoryRuleSets, sortRouteRules } from '@/plugins/subJsonRules'

// The one setting this form reads and writes, as a string of sing-box JSON.
interface Settings {
  subJsonExt: string
}

// The config below is user-supplied sing-box JSON and carries far more than the
// panel touches. Each shape names only what the form reads or writes; anything
// else the user wrote is parsed, kept and written back untouched.
interface SbRule {
  action?: string
  outbound?: string
  protocol?: string
  clash_mode?: string
  rule_set?: string[]
}

interface SbDnsServer {
  type?: string
  tag?: string
  server?: string
  server_port?: number
  detour?: string
  domain_resolver?: string
}

interface SbDnsRule {
  action?: string
  server?: string
  clash_mode?: string
  source_ip_cidr?: string[]
  rule_set?: string[]
}

interface SbDns {
  servers: SbDnsServer[]
  rules: SbDnsRule[]
  final?: string
  strategy?: string
}

// A rule-set entry is matched against the catalog by tag; the rest of it is
// whatever the catalog or the user put there.
interface SbRuleSet {
  tag: string
}

interface SbInbound {
  type: string
  address?: string[]
  mtu?: number
  auto_route?: boolean
  strict_route?: boolean
  stack?: string
  exclude_package?: string[]
  listen?: string
  listen_port?: number
  users?: string[]
  platform?: {
    http_proxy: {
      enabled: boolean
      server: string
      server_port: number
    }
  }
}

interface SbLog {
  level: string
  timestamp: boolean
}

interface SbExperimental {
  clash_api: {
    external_controller: string
    external_ui: string
    secret: string
    external_ui_download_url: string
    external_ui_download_detour: string
    default_mode: string
  }
  cache_file: {
    enabled: boolean
    store_fakeip: boolean
  }
}

// Every section is optional: the switches in the options menu add and remove
// them, and an empty config is written back as an empty string.
interface SubJson {
  log?: SbLog
  dns?: SbDns
  inbounds?: SbInbound[]
  experimental?: SbExperimental
  rules?: SbRule[]
  rule_set?: SbRuleSet[]
  final?: string
  default_domain_resolver?: string
}

export default {
  components: { Editor, SimpleDNS, MultiSelect, ToggleSwitch },
  props: {
    settings: { type: Object as PropType<Settings>, required: true }
  },
  data() {
    return {
      menu: false,
      enableEditor: false,
      subJsonExt: <SubJson>{},
      levels: ["trace", "debug", "info", "warn", "error", "fatal", "panic"],
      defaultRules: [
        { action: "sniff" },
        { clash_mode: "Direct", action: "route", outbound: "direct" },
        { clash_mode: "Global", action: "route", outbound: "proxy" },
      ],
      defaultRuleItems: [
        { title: "Sniff", value: 0 },
        { title: "Clash Direct", value: 1 },
        { title: "Clash Global", value: 2 },
      ],
      defaultLog: {
        "level": "info",
        "timestamp": true
      },
      defaultInb: [
        {
          "type": "tun",
          "address": [
            "172.19.0.1/30",
            "fdfe:dcba:9876::1/126"
          ],
          "mtu": 9000,
          "auto_route": true,
          "strict_route": false,
          "stack": "mixed",
          "exclude_package": [],
          "platform": {
            "http_proxy": {
              "enabled": true,
              "server": "127.0.0.1",
              "server_port": 2080
            }
          }
        },
        {
          "type": "mixed",
          "listen": "127.0.0.1",
          "listen_port": 2080,
          "users": []
        }
      ],
      defaultExp: {
        "clash_api": {
          "external_controller": "127.0.0.1:9090",
          "external_ui": "ui",
          "secret": "",
          "external_ui_download_url": "https://mirror.ghproxy.com/https://github.com/MetaCubeX/Yacd-meta/archive/gh-pages.zip",
          "external_ui_download_detour": "direct",
          "default_mode": "rule"
        },
        "cache_file": {
          "enabled": true,
          "store_fakeip": false
        }
      },
      defaultDns: {
        "servers": [
          {
            "type": "tcp",
            "tag": "proxy-dns",
            "server": "8.8.8.8",
            "server_port": 53,
            "detour": "proxy",
            "domain_resolver": "local-dns",
          },
          { 
            "tag": "direct-dns",
            "type": "local",
          },
          {
            "tag": "local-dns",
            "type": "local",
          }
        ],
        "rules": [
          {
            "clash_mode": "Global",
            "source_ip_cidr": [
              "172.19.0.0/30",
              "fdfe:dcba:9876::1/126"
            ],
            "action": "route",
            "server": "proxy-dns"
          },
          {
            "clash_mode": "Direct",
            "action": "route",
            "server": "direct-dns"
          },
          {
            "source_ip_cidr": [
              "172.19.0.0/30",
              "fdfe:dcba:9876::1/126"
            ],
            "action": "route",
            "server": "proxy-dns"
          },
        ],
        "final": "local-dns",
        "strategy": "prefer_ipv4"
      },
      geositeList: geositeList,
      geoList: geoList,
      geo: geoCatalog,
      excludePackages: ['ir.mci.ecareapp', 'com.myirancell'],
    }
  },
  computed: {
    enableLog: {
      get() :boolean { return this.subJsonExt?.log != undefined },
      set(v:boolean) {
        if (v) this.subJsonExt.log = this.defaultLog
        else delete this.subJsonExt.log
      }
    },
    enableDns: {
      get() :boolean { return this.subJsonExt?.dns != undefined },
      set(v:boolean) {
        if (v) {
          this.subJsonExt.dns = this.defaultDns
          if (this.rules == undefined) this.subJsonExt.rules = [{ action: 'sniff' }]
          this.subJsonExt.rules!.unshift({ protocol: "dns", action: "hijack-dns" })
        } else {
          delete this.subJsonExt.dns
          const rules = this.subJsonExt?.rules?.filter((r) => r.protocol != "dns") ?? []
          if (rules.length >= 0) this.subJsonExt.rules = rules
          if (this.rules.length == 0) delete this.subJsonExt.rules
        }
      }
    },
    enableInb: {
      get() :boolean { return this.subJsonExt?.inbounds != undefined },
      set(v:boolean) {
        if (v) this.subJsonExt.inbounds = this.defaultInb.slice()
        else delete this.subJsonExt.inbounds
      }
    },
    enableExp: {
      get() :boolean { return this.subJsonExt?.experimental != undefined },
      set(v:boolean) {
        if (v) this.subJsonExt.experimental = this.defaultExp
        else delete this.subJsonExt.experimental
      }
    },
    // Absent until the DNS switch is turned on; every reader guards with ?.
    // before it reaches in.
    dns():SbDns { return <SbDns>this.subJsonExt?.dns?? undefined },
    proxyDns: {
      get() :SbDnsServer { return this.dns?.servers?.findLast((d) => d.tag == "proxy-dns")?? {} },
      set(v:SbDnsServer) { 
        let sIndex = this.dns.servers.findIndex((d) => d.tag == "proxy-dns")
        if (sIndex === -1 || sIndex == undefined) {
          this.dns.servers.push({ ...this.defaultDns.servers[0], ...v })
        } else {
          this.dns.servers[sIndex] = { ...this.defaultDns.servers[0], ...v }
        }
      }
    },
    directDns: {
      get() :SbDnsServer { return this.dns?.servers?.findLast((d) => d.tag == "direct-dns")?? {} },
      set(v:SbDnsServer) {
        const sIndex = this.dns.servers.findIndex((d) => d.tag == "direct-dns")
        if (sIndex === -1 || sIndex == undefined) {
          this.dns.servers.push({ ...this.defaultDns.servers[1], ...v })
        } else {
          this.dns.servers[sIndex] = { ...this.defaultDns.servers[1], ...v }
        }
      },
    },
    dnsTags() { return this.dns?.servers?.map((d) => d.tag) ?? [] },
    final: {
      get() :string { return this.dns.final?? "" },
      set(v:string) { this.dns.final = v.length>0 ? v : undefined }
    },
    dnsToDirect: {
      get() :string[] {
        const ruleIndex = this.dns?.rules?.findIndex((r) => r.server == "direct-dns" && Object.hasOwn(r,'rule_set'))
        return ruleIndex >= 0 ? <string[]>this.dns.rules[ruleIndex].rule_set : []
      },
      set(v:string[]) {
        const ruleIndex = this.dns?.rules?.findIndex((r) => r.server == "direct-dns" && Object.hasOwn(r,'rule_set'))
        if (v.length>0) {
          if (ruleIndex >= 0){
            this.dns.rules[ruleIndex].rule_set = v
          } else {
            this.dns.rules.push({ rule_set: v, action: "route", server: "direct-dns" })
          }
        } else {
          if (ruleIndex != -1) this.dns.rules.splice(ruleIndex,1)
        }
        this.updateRuleSets()
      }
    },
    // Absent until the inbound switch is turned on; every reader guards with ?.
    // before it reaches in.
    inbounds():SbInbound[] { return <SbInbound[]>this.subJsonExt?.inbounds?? undefined },
    platformProxy: {
      get() :boolean { return this.inbounds[0]?.platform != undefined },
      set(v:boolean) { this.subJsonExt.inbounds![0].platform = v ? this.defaultInb[0].platform : undefined }
    },
    // Absent until a rule is added; every reader guards with ?. before it
    // reaches in.
    rules():SbRule[] { return <SbRule[]>this.subJsonExt?.rules?? undefined },
    selectedDefaultRules: {
      get(): number[] {
        return this.defaultRules
          .map((d, i:number) => this.hasDefaultRule(d) ? i : -1)
          .filter((i:number) => i >= 0)
      },
      set(v:number[]) {
        this.defaultRules.forEach((d, i:number) => this.toggleDefaultRule(d, v.includes(i)))
      }
    },
    customRuleSetTags() :string[] {
      return (this.subJsonExt?.rule_set ?? [])
        .filter((rs) => !this.geo.some((g) => g.tag == rs.tag))
        .map((rs) => rs.tag)
    },
    geoOptions() :{ title: string, value: string }[] {
      return [...this.geoList, ...this.customRuleSetTags.map((t:string) => ({ title: t, value: t }))]
    },
    geositeOptions() :{ title: string, value: string }[] {
      return [...this.geositeList, ...this.customRuleSetTags.map((t:string) => ({ title: t, value: t }))]
    },
    optionRows(): { key: string, label: string, value: boolean }[] {
      return [
        { key: 'log', label: 'basic.log.title', value: this.enableLog },
        { key: 'dns', label: 'pages.dns', value: this.enableDns },
        { key: 'inb', label: 'objects.inbound', value: this.enableInb },
        { key: 'exp', label: 'basic.exp.title', value: this.enableExp },
      ]
    },
    addressItems(): { title: string, value: string }[] {
      return (this.defaultInb[0].address ?? []).map((a: string) => ({ title: a, value: a }))
    },
    excludeItems(): { title: string, value: string }[] {
      return this.excludePackages.map((p: string) => ({ title: p, value: p }))
    },
    routeFinal: {
      get() :string { return this.subJsonExt?.final ?? "" },
      set(v:string|null) {
        if (v && v.length > 0) this.subJsonExt.final = v
        else delete this.subJsonExt.final
      }
    },
    ruleToProxy: {
      get() :string[] { return categoryRuleSets(this.rules, 'proxy') },
      set(v:string[]) { this.setCategory('proxy', v) }
    },
    ruleToDirect: {
      get() :string[] { return categoryRuleSets(this.rules, 'direct') },
      set(v:string[]) { this.setCategory('direct', v) }
    },
    ruleToBlock: {
      get() :string[] { return categoryRuleSets(this.rules, 'block') },
      set(v:string[]) { this.setCategory('block', v) }
    }
  },
  watch:{
    subJsonExt:{
      handler(v:SubJson) {
        this.$props.settings.subJsonExt = Object.keys(v).length>0 ? JSON.stringify(v, null, 2) : ""
      },
      deep: true
    },
    // The parent replaces its settings object once api/settings answers, after
    // this component has mounted with the defaults, so reload when the stored
    // JSON arrives from outside. Writes this form made itself already match.
    'settings.subJsonExt'(value:string) {
      const current = Object.keys(this.subJsonExt).length>0 ? JSON.stringify(this.subJsonExt, null, 2) : ""
      if ((value ?? '') != current) this.loadData()
    },
  },
  mounted(){
    this.loadData()
  },
  methods: {
    loadData() {
      if (this.$props.settings?.subJsonExt?.length>0){
        const subJsonExt = <SubJson>JSON.parse(this.$props.settings.subJsonExt)
        // Rules saved before the Site/IP split put both kinds in one rule.
        if (Array.isArray(subJsonExt.rules)) subJsonExt.rules = normalizeRouteRules(subJsonExt.rules)
        this.subJsonExt = subJsonExt
      } else {
        this.subJsonExt = <SubJson>{}
      }
    },
    hasDefaultRule(rule:SbRule): boolean {
      return Array.isArray(this.rules) && this.rules.some((r) => JSON.stringify(r) === JSON.stringify(rule))
    },
    toggleDefaultRule(rule:SbRule, v:boolean) {
      if (v) {
        if (!Array.isArray(this.subJsonExt.rules)) this.subJsonExt.rules = []
        if (!this.subJsonExt.rules.some((r) => JSON.stringify(r) === JSON.stringify(rule))) {
          this.subJsonExt.rules.push(JSON.parse(JSON.stringify(rule)))
          this.normalizeRulesOrder()
        }
      } else if (Array.isArray(this.subJsonExt.rules)) {
        this.subJsonExt.rules = this.subJsonExt.rules.filter((r) => JSON.stringify(r) !== JSON.stringify(rule))
        if (this.subJsonExt.rules.length === 0) delete this.subJsonExt.rules
      }
    },
    normalizeRulesOrder() {
      if (Array.isArray(this.subJsonExt?.rules)) {
        this.subJsonExt.rules = sortRouteRules(this.subJsonExt.rules)
      }
    },
    setCategory(category:RuleCategory, v:string[]) {
      const rules = setCategoryRuleSets(this.rules, category, v)
      if (rules.length > 0) this.subJsonExt.rules = rules
      else delete this.subJsonExt.rules
      this.updateRuleSets()
    },
    updateRuleSets(){
      let tags = <string[]>[]
      if (this.dns?.rules?.length>0) this.dns.rules.forEach((r) => { if (r.rule_set) tags.push(...r.rule_set) })
      if (this.rules?.length>0) this.rules.forEach((r) => { if (r.rule_set) tags.push(...r.rule_set) })
      const existing = <SbRuleSet[]>(this.subJsonExt?.rule_set ?? [])
      const byTag = new Map(existing.map((rs) => [rs.tag, rs]))
      const custom = existing.filter((rs) => !this.geo.some((g) => g.tag == rs.tag))
      if (tags.length>0 || custom.length>0){
        this.subJsonExt.rule_set = [
          ...this.geo.filter((g) => tags.includes(g.tag)).map((g) => byTag.get(g.tag) ?? g),
          ...custom,
        ]
      } else {
        delete this.subJsonExt.rule_set
      }
      if (this.rules?.length == 0) delete this.subJsonExt.rules
    },
    setDefaultDns(v: string) {
      if (v.length > 0) this.subJsonExt.default_domain_resolver = v
      else delete this.subJsonExt.default_domain_resolver
    },
    toggleOption(key: string) {
      if (key === 'log') this.enableLog = !this.enableLog
      if (key === 'dns') this.enableDns = !this.enableDns
      if (key === 'inb') this.enableInb = !this.enableInb
      if (key === 'exp') this.enableExp = !this.enableExp
    },
    setOption(key: string, v: boolean) {
      if (key === 'log') this.enableLog = v
      if (key === 'dns') this.enableDns = v
      if (key === 'inb') this.enableInb = v
      if (key === 'exp') this.enableExp = v
    },
    openEditor() {
      this.enableEditor = true
    },
    saveEditor(data:string) {
      try {
        this.subJsonExt = JSON.parse(data)
      } catch {
        push.error({
          message: i18n.global.t('failed') + ": " + i18n.global.t('error.invalidData'),
          duration: 5000,
        })
        return
      }
      this.enableEditor = false
    }
  }
}
</script>