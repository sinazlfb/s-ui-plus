<template>
  <CompactModal
    :visible="optionsOpen"
    icon="filter_list"
    :title="$t('rule.options')"
    width="2xl"
    @close="optionsOpen = false"
  >
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div
        v-for="opt in menuOptions"
        :key="opt.key"
        role="switch"
        tabindex="0"
        :aria-checked="opt.value"
        :aria-label="$t(opt.label)"
        :class="rowCls"
        @click="opt.set(!opt.value)"
        @keydown.enter.prevent="opt.set(!opt.value)"
        @keydown.space.prevent="opt.set(!opt.value)"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t(opt.label) }}</span>
        <ToggleSwitch :model-value="opt.value" :label="$t(opt.label)" @update:model-value="opt.set($event)" />
      </div>
    </div>
  </CompactModal>

  <FormSection icon="filter_list" :title="$t('rule.conditions')">
    <template #actions>
      <button
        type="button"
        :aria-label="$t('rule.options')"
        class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-primary dark:hover:text-dark-primary font-label text-label-sm transition-colors cursor-pointer"
        @click="optionsOpen = true"
      >
        <span class="material-symbols-outlined text-[14px]" aria-hidden="true">tune</span>
        <span>{{ $t('rule.options') }}</span>
      </button>
    </template>

    <!-- Inbound, client, IP version and protocol conditions -->
    <div
      v-if="optionInbound || optionClient || optionIPver || optionProtocol || optionQueryType || optionNetwork || optionClashMode"
      class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2"
    >
      <MultiSelect
        v-if="optionInbound"
        class="sm:col-span-2 xl:col-span-3"
        :model-value="rule.inbound ?? []"
        :items="inboundItems"
        :label="$t('pages.inbounds')"
        @update:model-value="rule.inbound = $event as string[]"
      />
      <MultiSelect
        v-if="optionClient"
        class="sm:col-span-2 xl:col-span-3"
        :model-value="rule.auth_user ?? []"
        :items="clientItems"
        :label="$t('pages.clients')"
        @update:model-value="rule.auth_user = $event as string[]"
      />
      <label v-if="optionIPver" for="dns-rule-ip-ver" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.ipVer') }}</span>
        <select
          id="dns-rule-ip-ver"
          :value="rule.ip_version"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="rule.ip_version = Number(($event.target as HTMLSelectElement).value)"
        >
          <option :value="4">4</option>
          <option :value="6">6</option>
        </select>
      </label>
      <MultiSelect
        v-if="optionProtocol"
        :model-value="rule.protocol ?? []"
        :items="protocolItems"
        :label="$t('protocol')"
        @update:model-value="rule.protocol = $event as string[]"
      />
      <ChipsInput
        v-if="optionQueryType"
        class="sm:col-span-2 xl:col-span-3"
        :model-value="queryType"
        :label="$t('dns.rule.queryType')"
        :placeholder="queryTypes.slice(0, 3).join(', ')"
        @update:model-value="queryType = $event"
      />
      <MultiSelect
        v-if="optionNetwork"
        :model-value="network"
        :items="networkItems"
        :label="$t('network')"
        @update:model-value="network = $event as string[]"
      />
      <label v-if="optionClashMode" for="dns-rule-clash-mode" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.clashMode') }}</span>
        <input
          id="dns-rule-clash-mode"
          v-model="rule.clash_mode"
          type="text"
          dir="ltr"
          list="dns-rule-clash-modes"
          :class="fieldCls"
        >
        <datalist id="dns-rule-clash-modes">
          <option value="Rule" />
          <option value="Global" />
          <option value="Direct" />
        </datalist>
      </label>
    </div>

    <!-- Domain conditions -->
    <div v-if="optionDomain" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label for="dns-rule-domain-option" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domainRules') }}</span>
        <select
          id="dns-rule-domain-option"
          :value="domainOption"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="updateDomainOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in domainKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <label v-if="rule.domain != undefined" for="dns-rule-domain" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domain') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-domain" v-model="domain" type="text" dir="ltr" :class="fieldCls">
      </label>
      <label v-if="rule.domain_suffix != undefined" for="dns-rule-domain-suffix" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domainSufix') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-domain-suffix" v-model="domain_suffix" type="text" dir="ltr" :class="fieldCls">
      </label>
      <label v-if="rule.domain_keyword != undefined" for="dns-rule-domain-keyword" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domainKw') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-domain-keyword" v-model="domain_keyword" type="text" dir="ltr" :class="fieldCls">
      </label>
      <label v-if="rule.domain_regex != undefined" for="dns-rule-domain-regex" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domainRgx') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-domain-regex" v-model="domain_regex" type="text" dir="ltr" :class="fieldCls">
      </label>
    </div>

    <!-- Port conditions -->
    <div v-if="optionPort" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label for="dns-rule-port-option" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('in.port') }}</span>
        <select
          id="dns-rule-port-option"
          :value="portOption"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="updatePortOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in portKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <label v-if="rule.port != undefined" for="dns-rule-port" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.port') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-port" v-model="port" type="text" dir="ltr" :class="fieldCls">
      </label>
      <label v-if="rule.port_range != undefined" for="dns-rule-port-range" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.portRange') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-port-range" v-model="port_range" type="text" dir="ltr" :class="fieldCls">
      </label>
    </div>

    <!-- Source IP conditions -->
    <div v-if="optionSrcIP" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2 items-end">
      <label for="dns-rule-srcip-option" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcIpRules') }}</span>
        <select
          id="dns-rule-srcip-option"
          :value="srcIPOption"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="updateSrcIPOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in srcIPKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <label v-if="rule.source_ip_cidr != undefined" for="dns-rule-src-cidr" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcCidr') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-src-cidr" v-model="source_ip_cidr" type="text" dir="ltr" :class="fieldCls">
      </label>
      <div
        v-if="rule.source_ip_is_private != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!rule.source_ip_is_private"
        :aria-label="$t('rule.srcPrivateIp')"
        :class="rowCls"
        @click="rule.source_ip_is_private = !rule.source_ip_is_private"
        @keydown.enter.prevent="rule.source_ip_is_private = !rule.source_ip_is_private"
        @keydown.space.prevent="rule.source_ip_is_private = !rule.source_ip_is_private"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.srcPrivateIp') }}</span>
        <ToggleSwitch :model-value="!!rule.source_ip_is_private" :label="$t('rule.srcPrivateIp')" @update:model-value="rule.source_ip_is_private = $event" />
      </div>
    </div>

    <!-- Source port conditions -->
    <div v-if="optionSrcPort" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label for="dns-rule-srcport-option" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcPortRules') }}</span>
        <select
          id="dns-rule-srcport-option"
          :value="srcPortOption"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="updateSrcPortOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in srcPortKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <label v-if="rule.source_port != undefined" for="dns-rule-src-port" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcPort') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-src-port" v-model="source_port" type="text" dir="ltr" :class="fieldCls">
      </label>
      <label v-if="rule.source_port_range != undefined" for="dns-rule-src-port-range" class="sm:col-span-2 flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcPortRange') + ' ' + $t('commaSeparated') }}</span>
        <input id="dns-rule-src-port-range" v-model="source_port_range" type="text" dir="ltr" :class="fieldCls">
      </label>
    </div>

    <!-- Rule set conditions -->
    <div v-if="optionRuleSet" class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <MultiSelect
        :model-value="rule.rule_set ?? []"
        :items="rulesetItems"
        :label="$t('rule.ruleset')"
        @update:model-value="rule.rule_set = $event as string[]"
      />
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import CompactModal from '@/components/CompactModal.vue'
import FormSection from '@/components/FormSection.vue'
import ChipsInput from '@/components/ChipsInput.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, onMounted, ref } from 'vue'
import type { dnsRule as DnsRuleType } from '@/types/dns'

// Only the fields this form reads or writes. The option groups are addressed
// by key name at runtime, so the shape also carries a string index.
interface DnsRuleShape {
  [key: string]: unknown
  inbound?: string[]
  auth_user?: string[]
  ip_version?: number
  protocol?: string[]
  domain?: string[]
  domain_suffix?: string[]
  domain_keyword?: string[]
  domain_regex?: string[]
  port?: number[]
  port_range?: string[]
  source_ip_cidr?: string[]
  source_ip_is_private?: boolean
  source_port?: number[]
  source_port_range?: string[]
  rule_set?: string[]
  // sing-box takes a single value as well as a list of them
  query_type?: string | number | (string | number)[]
  network?: string | string[]
  clash_mode?: string
}

// The parent owns the rule object and this form edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<DnsRuleType>('rule', { required: true })

// The parent holds a wider rule type than this form touches, so narrow once
// here. The computed returns the same object, so edits still reach the parent.
const rule = computed(() => model.value as unknown as DnsRuleShape)

const props = defineProps<{
  clients?: string[]
  inTags?: string[]
  rsTags?: string[]
  deleteable?: boolean
  ruleSets?: string[]
}>()

const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'
const rowCls = 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer'

const toItems = (list?: string[]) => (list ?? []).map((v: string) => ({ title: v, value: v }))

const inboundItems = computed(() => toItems(props.inTags))
const clientItems = computed(() => toItems(props.clients))
const rulesetItems = computed(() => toItems(props.ruleSets ?? props.rsTags))
const protocolItems = [
  { title: 'HTTP', value: 'http' },
  { title: 'TLS', value: 'tls' },
  { title: 'QUIC', value: 'quic' },
  { title: 'STUN', value: 'stun' },
  { title: 'DNS', value: 'dns' },
]
const networkItems = [
  { title: 'tcp', value: 'tcp' },
  { title: 'udp', value: 'udp' },
]

const optionsOpen = ref(false)
const domainKeys = ['domain', 'domain_suffix', 'domain_keyword', 'domain_regex']
const portKeys = ['port', 'port_range']
const srcIPKeys = ['source_ip_cidr', 'source_ip_is_private']
const srcPortKeys = ['source_port', 'source_port_range']
const domainOption = ref('domain')
const portOption = ref('port')
const srcIPOption = ref('source_ip_cidr')
const srcPortOption = ref('source_port')

const optionInbound = computed({
  get() { return rule.value.inbound != undefined },
  set(v: boolean) { rule.value.inbound = v ? [] : undefined }
})
const optionClient = computed({
  get() { return rule.value.auth_user != undefined },
  set(v: boolean) { rule.value.auth_user = v ? [] : undefined }
})
const optionIPver = computed({
  get() { return rule.value.ip_version != undefined },
  set(v: boolean) { rule.value.ip_version = v ? 4 : undefined }
})
const optionProtocol = computed({
  get() { return rule.value.protocol != undefined },
  set(v: boolean) { rule.value.protocol = v ? ['http'] : undefined }
})
const optionQueryType = computed({
  get() { return rule.value.query_type != undefined },
  set(v: boolean) { rule.value.query_type = v ? [] : undefined }
})
const optionNetwork = computed({
  get() { return rule.value.network != undefined },
  set(v: boolean) { rule.value.network = v ? [] : undefined }
})
const optionClashMode = computed({
  get() { return rule.value.clash_mode != undefined },
  set(v: boolean) { rule.value.clash_mode = v ? 'Rule' : undefined }
})
const queryTypes = ['A', 'AAAA', 'HTTPS', 'SVCB', 'CNAME', 'MX', 'TXT', 'NS', 'PTR', 'SRV', 'SOA', 'ANY']
// A type is an upper case name, or a number for one without a name.
const queryType = computed({
  get() { return [rule.value.query_type ?? []].flat().map(String) },
  set(v: string[]) {
    rule.value.query_type = v.map(t => t.trim()).filter(t => t.length > 0)
      .map(t => /^\d+$/.test(t) ? Number(t) : t.toUpperCase())
  }
})
const network = computed({
  get() { return [rule.value.network ?? []].flat() },
  set(v: string[]) { rule.value.network = v }
})
const optionDomain = computed({
  get() { return Object.keys(rule.value).some(r => domainKeys.includes(r)) },
  set(v: boolean) {
    if (v) {
      rule.value.domain = []
    } else {
      domainKeys.forEach(k => delete rule.value[k])
    }
    domainOption.value = 'domain'
  }
})
const optionPort = computed({
  get() { return Object.keys(rule.value).some(r => portKeys.includes(r)) },
  set(v: boolean) {
    if (v) {
      rule.value.port = []
    } else {
      portKeys.forEach(k => delete rule.value[k])
    }
    portOption.value = 'port'
  }
})
const optionSrcIP = computed({
  get() { return Object.keys(rule.value).some(r => srcIPKeys.includes(r)) },
  set(v: boolean) {
    if (v) {
      rule.value.source_ip_cidr = []
    } else {
      srcIPKeys.forEach(k => delete rule.value[k])
    }
    srcIPOption.value = 'source_ip_cidr'
  }
})
const optionSrcPort = computed({
  get() { return Object.keys(rule.value).some(r => srcPortKeys.includes(r)) },
  set(v: boolean) {
    if (v) {
      rule.value.source_port = []
    } else {
      srcPortKeys.forEach(k => delete rule.value[k])
    }
    srcPortOption.value = 'source_port'
  }
})
const optionRuleSet = computed({
  get() { return rule.value.rule_set != undefined },
  set(v: boolean) {
    if (v) {
      rule.value.rule_set = []
    } else {
      delete rule.value.rule_set
    }
  }
})

// The options menu lists every condition group by the name the panel calls it.
const menuOptions = computed(() => [
  { key: 'inbound', label: 'pages.inbounds', value: optionInbound.value, set: (v: boolean) => { optionInbound.value = v } },
  { key: 'client', label: 'pages.clients', value: optionClient.value, set: (v: boolean) => { optionClient.value = v } },
  { key: 'ipVersion', label: 'rule.ipVer', value: optionIPver.value, set: (v: boolean) => { optionIPver.value = v } },
  { key: 'protocol', label: 'protocol', value: optionProtocol.value, set: (v: boolean) => { optionProtocol.value = v } },
  { key: 'queryType', label: 'dns.rule.queryType', value: optionQueryType.value, set: (v: boolean) => { optionQueryType.value = v } },
  { key: 'network', label: 'network', value: optionNetwork.value, set: (v: boolean) => { optionNetwork.value = v } },
  { key: 'clashMode', label: 'rule.clashMode', value: optionClashMode.value, set: (v: boolean) => { optionClashMode.value = v } },
  { key: 'domain', label: 'rule.domainRules', value: optionDomain.value, set: (v: boolean) => { optionDomain.value = v } },
  { key: 'port', label: 'in.port', value: optionPort.value, set: (v: boolean) => { optionPort.value = v } },
  { key: 'sourceIP', label: 'rule.srcIpRules', value: optionSrcIP.value, set: (v: boolean) => { optionSrcIP.value = v } },
  { key: 'sourcePort', label: 'rule.srcPortRules', value: optionSrcPort.value, set: (v: boolean) => { optionSrcPort.value = v } },
  { key: 'ruleSet', label: 'rule.ruleset', value: optionRuleSet.value, set: (v: boolean) => { optionRuleSet.value = v } },
])

const domain = computed({
  get() { return rule.value.domain?.join(',') },
  set(v: string) { rule.value.domain = v.length>0 ? v.split(',') : [] }
})
const domain_suffix = computed({
  get() { return rule.value.domain_suffix?.join(',') },
  set(v: string) { rule.value.domain_suffix = v.length>0 ? v.split(',') : [] }
})
const domain_keyword = computed({
  get() { return rule.value.domain_keyword?.join(',') },
  set(v: string) { rule.value.domain_keyword = v.length>0 ? v.split(',') : [] }
})
const domain_regex = computed({
  get() { return rule.value.domain_regex?.join(',') },
  set(v: string) { rule.value.domain_regex = v.length>0 ? v.split(',') : [] }
})
const port = computed({
  get() { return rule.value.port?.join(',') },
  set(v: string) {
    if(!v.endsWith(',')) {
      rule.value.port = v.length > 0 ? v.split(',').map(str => parseInt(str, 10)) : []
    }
  }
})
const port_range = computed({
  get() { return rule.value.port_range?.join(',') },
  set(v: string) { rule.value.port_range = v.length>0 ? v.split(',') : [] }
})
const source_ip_cidr = computed({
  get() { return rule.value.source_ip_cidr?.join(',') },
  set(v: string) { rule.value.source_ip_cidr = v.length>0 ? v.split(',') : [] }
})
const source_port = computed({
  get() { return rule.value.source_port?.join(',') },
  set(v: string) {
    if(!v.endsWith(',')) {
      rule.value.source_port = v.length > 0 ? v.split(',').map(str => parseInt(str, 10)) : []
    }
  }
})
const source_port_range = computed({
  get() { return rule.value.source_port_range?.join(',') },
  set(v: string) { rule.value.source_port_range = v.length>0 ? v.split(',') : [] }
})

onMounted(() => {
  const ruleKeys = Object.keys(rule.value)
  if (optionDomain.value) {
    const enabledOption = domainKeys.filter(k => ruleKeys.includes(k))
    domainOption.value = enabledOption.length>0 ? enabledOption[0] : 'domain'
  }
  if (optionPort.value) {
    const enabledOption = portKeys.filter(k => ruleKeys.includes(k))
    portOption.value = enabledOption.length>0 ? enabledOption[0] : 'port'
  }
  if (optionSrcIP.value) {
    const enabledOption = srcIPKeys.filter(k => ruleKeys.includes(k))
    srcIPOption.value = enabledOption.length>0 ? enabledOption[0] : 'source_ip_cidr'
  }
  if (optionSrcPort.value) {
    const enabledOption = srcPortKeys.filter(k => ruleKeys.includes(k))
    srcPortOption.value = enabledOption.length>0 ? enabledOption[0] : 'source_port'
  }
})

function updateDomainOption(option: string) {
  domainOption.value = option
  domainKeys.forEach(k => delete rule.value[k])
  rule.value[option] = []
}
function updatePortOption(option: string) {
  portOption.value = option
  portKeys.forEach(k => delete rule.value[k])
  rule.value[option] = []
}
function updateSrcIPOption(option: string) {
  srcIPOption.value = option
  srcIPKeys.forEach(k => delete rule.value[k])
  rule.value[option] = option == 'source_ip_is_private' ? false : []
}
function updateSrcPortOption(option: string) {
  srcPortOption.value = option
  srcPortKeys.forEach(k => delete rule.value[k])
  rule.value[option] = []
}
</script>
