<template>
  <Editor
    v-model="enableEditor"
    :data="model.subClashExt"
    :visible="enableEditor"
    :title="$t('editor') + ' - ' + $t('setting.clashSub')"
    @close="enableEditor = false"
    @save="saveEditor"
  />
  <article class="rounded-xl bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant p-3 flex flex-col gap-2.5">
    <header class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-light-outline-variant/60 dark:border-dark-outline-variant/60">
      <div class="flex items-center gap-2 min-w-0">
        <div class="w-7 h-7 shrink-0 rounded-lg bg-light-primary-container dark:bg-dark-primary-container flex items-center justify-center text-light-primary dark:text-dark-primary">
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">settings_ethernet</span>
        </div>
        <h2 class="font-headline text-title-md text-light-on-surface dark:text-dark-on-surface truncate">{{ $t('setting.clashTitle') }}</h2>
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

    <!-- 3-column unified switch row -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-2">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="subClashNoDefGrp"
        :aria-label="$t('setting.clashNoDefGrp')"
        class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="subClashNoDefGrp = !subClashNoDefGrp"
        @keydown.enter.prevent="subClashNoDefGrp = !subClashNoDefGrp"
        @keydown.space.prevent="subClashNoDefGrp = !subClashNoDefGrp"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.clashNoDefGrp') }}</span>
        <ToggleSwitch :model-value="subClashNoDefGrp" :label="$t('setting.clashNoDefGrp')" @update:model-value="subClashNoDefGrp = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="subClashSprtAll"
        :aria-label="$t('setting.clashSprtAll')"
        class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="subClashSprtAll = !subClashSprtAll"
        @keydown.enter.prevent="subClashSprtAll = !subClashSprtAll"
        @keydown.space.prevent="subClashSprtAll = !subClashSprtAll"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.clashSprtAll') }}</span>
        <ToggleSwitch :model-value="subClashSprtAll" :label="$t('setting.clashSprtAll')" @update:model-value="subClashSprtAll = $event" />
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="subClashUdp"
        :aria-label="$t('setting.clashUdp')"
        class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="subClashUdp = !subClashUdp"
        @keydown.enter.prevent="subClashUdp = !subClashUdp"
        @keydown.space.prevent="subClashUdp = !subClashUdp"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.clashUdp') }}</span>
        <ToggleSwitch :model-value="subClashUdp" :label="$t('setting.clashUdp')" @update:model-value="subClashUdp = $event" />
      </div>
    </div>

    <!-- Sections the options menu turns on -->
    <div
      v-if="optionMixed || optionExt || optionLog || optionTun || optionDns || optionRules"
      class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-1.5 pt-2 border-t border-light-outline-variant/60 dark:border-dark-outline-variant/60"
    >
      <label v-if="optionMixed" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('setting.mixedPort') }}</span>
        <input
          v-model.number="mixedPort"
          type="number"
          min="1"
          max="65535"
          dir="ltr"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 tabular-nums focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <div
        v-if="optionMixed"
        role="switch"
        tabindex="0"
        :aria-checked="allowLan"
        :aria-label="$t('types.ts.allowLanAccess')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="allowLan = !allowLan"
        @keydown.enter.prevent="allowLan = !allowLan"
        @keydown.space.prevent="allowLan = !allowLan"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('types.ts.allowLanAccess') }}</span>
        <ToggleSwitch :model-value="allowLan" :label="$t('types.ts.allowLanAccess')" @update:model-value="allowLan = $event" />
      </div>
      <label v-if="optionExt" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.exp.extController') }}</span>
        <input
          v-model="externalController"
          type="text"
          dir="ltr"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
        >
      </label>
      <label v-if="optionLog" class="flex flex-col gap-1">
        <span class="font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant">{{ $t('basic.log.title') }} - {{ $t('basic.log.level') }}</span>
        <select
          :value="logLevel"
          class="w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary"
          dir="ltr"
          data-digits="latin"
          @change="logLevel = ($event.target as HTMLSelectElement).value"
        >
          <option v-for="l in logLevels" :key="l" :value="l">{{ l }}</option>
        </select>
      </label>
      <div
        v-if="optionTun"
        role="switch"
        tabindex="0"
        :aria-checked="tun"
        :aria-label="$t('setting.tun')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="tun = !tun"
        @keydown.enter.prevent="tun = !tun"
        @keydown.space.prevent="tun = !tun"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('setting.tun') }}</span>
        <ToggleSwitch :model-value="tun" :label="$t('setting.tun')" @update:model-value="tun = $event" />
      </div>
      <div
        v-if="optionDns"
        role="switch"
        tabindex="0"
        :aria-checked="dns"
        :aria-label="$t('pages.dns')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2.5 rounded-lg border border-light-outline-variant/60 dark:border-dark-outline-variant/60 bg-light-surface-container-low dark:bg-dark-surface-container-low cursor-pointer"
        @click="dns = !dns"
        @keydown.enter.prevent="dns = !dns"
        @keydown.space.prevent="dns = !dns"
      >
        <span class="font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('pages.dns') }}</span>
        <ToggleSwitch :model-value="dns" :label="$t('pages.dns')" @update:model-value="dns = $event" />
      </div>
      <div v-if="optionRules" class="flex flex-col gap-1 md:col-span-2 xl:col-span-3">
        <MultiSelect
          :model-value="rules"
          :items="rulesIP"
          :label="$t('pages.rules')"
          @update:model-value="rules = $event as string[]"
        />
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { push } from 'notivue'
import Editor from './Editor.vue'
import MultiSelect from './MultiSelect.vue'
import ToggleSwitch from './ToggleSwitch.vue'
import yaml from 'yaml'
import { i18n } from '@/locales'

// Only the settings rows this form touches. The parent owns the whole
// settings object and keeps the rest of it.
interface ClashSettings {
  subClashExt: string
  subClashNoDefGrp: string
  subClashSprtAll: string
  subClashUdp: string
}

// The clash config the editor round-trips, parsed out of the stored YAML.
// Its values are whatever the operator typed, so every read asserts the
// shape it expects.
type MetaJson = Record<string, unknown>

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<ClashSettings>('settings', { required: true })

const enableEditor = ref(false)
const menu = ref(false)
const logLevels = ['debug', 'info', 'warning', 'error']

const defaultConfig = {
  "mixed-port": 7890,
  "allow-lan": false,
  "mode": "rule",
  "log-level": "info",
  "external-controller": "127.0.0.1:9090",
  "tun": {
    "enable": true,
    "stack": "system",
    "auto-route": true,
    "auto-detect-interface": true,
    "dns-hijack": ["any:53"],
  },
  "dns": {
    "enable": true,
    "ipv6": false,
    "enhanced-mode": "fake-ip",
    "fake-ip-range": "198.18.0.1/16",
    "default-nameserver": ["8.8.8.8","1.1.1.1"],
    "nameserver": [
      "https://doh.pub/dns-query",
      "https://1.0.0.1/dns-query"
    ],
    "fallback": ["tcp://9.9.9.9:53"],
    "fake-ip-filter": ["*.lan", "localhost", "*.local"]
  },
  "rules": [
    "GEOIP,Private,DIRECT",
    "MATCH,Proxy"
  ]
}

const rulesIP = [
  { title: 'Private-Direct', value: 'GEOIP,Private,DIRECT' },
  { title: 'Private-Block', value: 'GEOIP,Private,REJECT' },
  { title: 'LAN-Direct', value: 'GEOIP,LAN,DIRECT' },
  { title: 'LAN-Block', value: 'GEOIP,LAN,REJECT' },
  { title: 'Ads-Direct', value: 'GEOIP,Ads,DIRECT' },
  { title: 'Ads-Block', value: 'GEOIP,Ads,REJECT' },
  { title: '🇨🇳 China-Direct', value: 'GEOIP,CN,DIRECT' },
  { title: '🇨🇳 China-Block', value: 'GEOIP,CN,REJECT' },
  { title: '🇮🇷 Iran-Direct', value: 'GEOIP,CATEGORY-IR,DIRECT' },
  { title: '🇮🇷 Iran-Block', value: 'GEOIP,CATEGORY-IR,REJECT' },
  { title: '🇻🇳 Vietnam-Direct', value: 'GEOIP,CATEGORY-VN,DIRECT' },
  { title: '🇻🇳 Vietnam-Block', value: 'GEOIP,CATEGORY-VN,REJECT' },
  { title: '🇯🇵 Japan-Direct', value: 'GEOIP,JP,DIRECT' },
  { title: '🇯🇵 Japan-Block', value: 'GEOIP,JP,REJECT' },
]

const metaJson = computed({
  get: (): MetaJson => {
    try {
      return yaml.parse(model.value.subClashExt)??{}
    } catch {
      return {}
    }
  },
  set: (v:MetaJson) => {
    model.value.subClashExt = Object.keys(v).length==0 ? "" : yaml.stringify(v)
  },
})

const optionMixed = computed({
  get: (): boolean => (metaJson.value['mixed-port'] as number)>0,
  set: (v:boolean) => {
    updateMetaJson(v ? defaultConfig['mixed-port'] : null, 'mixed-port')
    updateMetaJson(v ? defaultConfig['allow-lan'] : null, 'allow-lan')
  },
})

const optionTun = computed({
  get: (): boolean => (metaJson.value['tun'] as MetaJson | undefined)?.['enable'] as boolean?? false,
  set: (v:boolean) => { updateMetaJson(v ? defaultConfig['tun'] : null, 'tun') },
})

const optionExt = computed({
  get: (): boolean => ((metaJson.value['external-controller'] as string | undefined)?.length?? 0)>0,
  set: (v:boolean) => { updateMetaJson(v ? defaultConfig['external-controller'] : null, 'external-controller') },
})

const optionLog = computed({
  get: (): boolean => ((metaJson.value['log-level'] as string | undefined)?.length?? 0)>0,
  set: (v:boolean) => { updateMetaJson(v ? defaultConfig['log-level'] : null, 'log-level') },
})

const optionDns = computed({
  get: (): boolean => (metaJson.value['dns'] as MetaJson | undefined)?.['enable'] as boolean?? false,
  set: (v:boolean) => { updateMetaJson(v ? defaultConfig['dns'] : null, 'dns') },
})

const optionRules = computed({
  get: (): boolean => ((metaJson.value['rules'] as string[] | undefined)?.length?? 0)>0,
  set: (v:boolean) => {
    updateMetaJson(v ? defaultConfig['rules'] : null, 'rules')
    updateMetaJson(v ? defaultConfig['mode'] : null, 'mode')
  },
})

const mixedPort = computed({
  get: (): number => metaJson.value['mixed-port'] as number,
  set: (v:number) => { updateMetaJson(v, 'mixed-port') },
})

const allowLan = computed({
  get: (): boolean => metaJson.value['allow-lan'] as boolean,
  set: (v:boolean) => { updateMetaJson(v, 'allow-lan') },
})

const externalController = computed({
  get: (): string => metaJson.value['external-controller'] as string,
  set: (v:string) => { updateMetaJson(v, 'external-controller') },
})

const logLevel = computed({
  get: (): string => metaJson.value['log-level'] as string,
  set: (v:string) => { updateMetaJson(v, 'log-level') },
})

const dns = computed({
  get: (): boolean => (metaJson.value['dns'] as MetaJson | undefined)?.['enable'] as boolean ?? false,
  set: (v:boolean) => { updateMetaJson({ ...(metaJson.value['dns'] as MetaJson | undefined), 'enable': v }, 'dns') },
})

const tun = computed({
  get: (): boolean => (metaJson.value['tun'] as MetaJson | undefined)?.['enable'] as boolean ?? false,
  set: (v:boolean) => { updateMetaJson({ ...(metaJson.value['tun'] as MetaJson | undefined), 'enable': v }, 'tun') },
})

const rules = computed({
  get: (): string[] => {
    const current = metaJson.value.rules as string[]
    return current.length > 0 ? current.filter((r:string) => r != "MATCH,Proxy") : []
  },
  set: (v:string[]) => {
    let newRules = <string[]>[]
    v.forEach((r:string) => { newRules.push(r) })
    updateMetaJson([ ...newRules, "MATCH,Proxy" ], 'rules')
  },
})

const subClashNoDefGrp = computed({
  get: (): boolean => model.value.subClashNoDefGrp == "true",
  set: (v:boolean) => { model.value.subClashNoDefGrp = v ? "true" : "false" },
})

const subClashSprtAll = computed({
  get: (): boolean => model.value.subClashSprtAll == "true",
  set: (v:boolean) => { model.value.subClashSprtAll = v ? "true" : "false" },
})

const subClashUdp = computed({
  get: (): boolean => model.value.subClashUdp == "true",
  set: (v:boolean) => { model.value.subClashUdp = v ? "true" : "false" },
})

const optionRows = computed(() => [
  { key: 'mixed', label: 'setting.mixedPort', value: optionMixed.value },
  { key: 'tun', label: 'setting.tun', value: optionTun.value },
  { key: 'ext', label: 'basic.exp.extController', value: optionExt.value },
  { key: 'log', label: 'basic.log.title', value: optionLog.value },
  { key: 'dns', label: 'pages.dns', value: optionDns.value },
  { key: 'rules', label: 'pages.rules', value: optionRules.value },
])

function toggleOption(key: string) {
  if (key === 'mixed') optionMixed.value = !optionMixed.value
  if (key === 'tun') optionTun.value = !optionTun.value
  if (key === 'ext') optionExt.value = !optionExt.value
  if (key === 'log') optionLog.value = !optionLog.value
  if (key === 'dns') optionDns.value = !optionDns.value
  if (key === 'rules') optionRules.value = !optionRules.value
}

function setOption(key: string, v: boolean) {
  if (key === 'mixed') optionMixed.value = v
  if (key === 'tun') optionTun.value = v
  if (key === 'ext') optionExt.value = v
  if (key === 'log') optionLog.value = v
  if (key === 'dns') optionDns.value = v
  if (key === 'rules') optionRules.value = v
}

function openEditor() {
  enableEditor.value = true
}

function saveEditor(data:string) {
  try {
    const result = yaml.parse(data)
    if (typeof result != 'object' || Array.isArray(result)) throw new Error()
  } catch {
    push.error({
      message: i18n.global.t('failed') + ": " + i18n.global.t('error.invalidData'),
      duration: 5000,
    })
    return
  }
  model.value.subClashExt = data
  enableEditor.value = false
}

function updateMetaJson(data:unknown, key:string) {
  let newMetaJson = metaJson.value
  if (data==null) {
    delete newMetaJson[key]
  } else {
    newMetaJson[key] = data
  }
  metaJson.value = newMetaJson
}
</script>