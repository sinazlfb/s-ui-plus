<template>
  <ExpTextarea
    v-model="expTextarea.visible"
    :visible="expTextarea.visible"
    :label="expTextarea.title"
    :content="expTextarea.content"
    @update="saveExpTextarea"
    @close="closeExpTextarea"
  />
  <ModalShell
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
        class="min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="opt.set(!opt.value)"
        @keydown.enter.prevent="opt.set(!opt.value)"
        @keydown.space.prevent="opt.set(!opt.value)"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t(opt.label) }}</span>
        <ToggleSwitch variant="toggle" :model-value="opt.value" :label="$t(opt.label)" @update:model-value="opt.set($event)" />
      </div>
    </div>
    <template #footer>
      <button
        type="button"
        class="inline-flex items-center justify-center px-gutter-lg py-2 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary hover:opacity-90 transition-opacity cursor-pointer sui-btn"
        @click="optionsOpen = false"
      >
        <span class="font-label text-label-lg">{{ $t('actions.close') }}</span>
      </button>
    </template>
  </ModalShell>
  <FormSection icon="filter_list" :title="$t('rule.conditions')" :subtitle="$t('rule.conditionsHint')">
    <template #actions>
      <button
        type="button"
        :aria-label="$t('rule.options')"
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface hover:border-light-primary dark:hover:border-dark-primary hover:text-light-primary dark:hover:text-dark-primary transition-colors cursor-pointer sui-btn sui-btn-sm"
        @click="optionsOpen = true"
      >
        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">tune</span>
        <span class="font-label text-label-sm">{{ $t('rule.options') }}</span>
      </button>
    </template>

    <!-- Inbound, client, IP version, network and protocol conditions -->
    <div
      v-if="optionInbound || optionClient || optionIPver || optionNetwork || optionProtocol"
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
      <label v-if="optionIPver" class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.ipVer') }}</span>
        <select v-model.number="rule.ip_version" :class="fieldCls">
          <option :value="4">4</option>
          <option :value="6">6</option>
        </select>
      </label>
      <MultiSelect
        v-if="optionNetwork"
        :model-value="rule.network ?? []"
        :items="networkItems"
        :label="$t('network')"
        @update:model-value="rule.network = $event as string[]"
      />
      <MultiSelect
        v-if="optionProtocol"
        :model-value="rule.protocol ?? []"
        :items="protocols"
        :label="$t('protocol')"
        @update:model-value="rule.protocol = $event as string[]"
      />
    </div>

    <!-- Domain and IP conditions -->
    <div v-if="optionDomain" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.domainRules') }}</span>
        <select
          :value="domainOption"
          :class="fieldCls"
          @change="updateDomainOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in domainKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="rule.domain != undefined"
        v-model="domain"
        :label="$t('rule.domain')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.domain'), 'domain')"
      />
      <LinesField
        v-if="rule.domain_suffix != undefined"
        v-model="domain_suffix"
        :label="$t('rule.domainSufix')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.domainSufix'), 'domain_suffix')"
      />
      <LinesField
        v-if="rule.domain_keyword != undefined"
        v-model="domain_keyword"
        :label="$t('rule.domainKw')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.domainKw'), 'domain_keyword')"
      />
      <LinesField
        v-if="rule.domain_regex != undefined"
        v-model="domain_regex"
        :label="$t('rule.domainRgx')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.domainRgx'), 'domain_regex')"
      />
      <LinesField
        v-if="rule.ip_cidr != undefined"
        v-model="ip_cidr"
        :label="$t('rule.ip')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.ip'), 'ip_cidr')"
      />
      <div
        v-if="rule.ip_is_private != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!rule.ip_is_private"
        :aria-label="$t('rule.privateIp')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="rule.ip_is_private = !rule.ip_is_private"
        @keydown.enter.prevent="rule.ip_is_private = !rule.ip_is_private"
        @keydown.space.prevent="rule.ip_is_private = !rule.ip_is_private"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.privateIp') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!rule.ip_is_private" :label="$t('rule.privateIp')" @update:model-value="rule.ip_is_private = $event" />
      </div>
    </div>

    <!-- Destination port conditions -->
    <div v-if="optionPort" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('in.port') }}</span>
        <select
          :value="portOption"
          :class="fieldCls"
          @change="updatePortOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in portKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="rule.port != undefined"
        v-model="port"
        :label="$t('rule.port')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.port'), 'port')"
      />
      <LinesField
        v-if="rule.port_range != undefined"
        v-model="port_range"
        :label="$t('rule.portRange')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.portRange'), 'port_range')"
      />
    </div>

    <!-- Source IP conditions -->
    <div v-if="optionSrcIP" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcIpRules') }}</span>
        <select
          :value="srcIPOption"
          :class="fieldCls"
          @change="updateSrcIPOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in srcIPKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="rule.source_ip_cidr != undefined"
        v-model="source_ip_cidr"
        :label="$t('rule.srcCidr')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.srcCidr'), 'source_ip_cidr')"
      />
      <div
        v-if="rule.source_ip_is_private != undefined"
        role="switch"
        tabindex="0"
        :aria-checked="!!rule.source_ip_is_private"
        :aria-label="$t('rule.srcPrivateIp')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="rule.source_ip_is_private = !rule.source_ip_is_private"
        @keydown.enter.prevent="rule.source_ip_is_private = !rule.source_ip_is_private"
        @keydown.space.prevent="rule.source_ip_is_private = !rule.source_ip_is_private"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.srcPrivateIp') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!rule.source_ip_is_private" :label="$t('rule.srcPrivateIp')" @update:model-value="rule.source_ip_is_private = $event" />
      </div>
    </div>

    <!-- Source port conditions -->
    <div v-if="optionSrcPort" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.srcPortRules') }}</span>
        <select
          :value="srcPortOption"
          :class="fieldCls"
          @change="updateSrcPortOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in srcPortKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="rule.source_port != undefined"
        v-model="source_port"
        :label="$t('rule.srcPort')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.srcPort'), 'source_port')"
      />
      <LinesField
        v-if="rule.source_port_range != undefined"
        v-model="source_port_range"
        :label="$t('rule.srcPortRange')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.srcPortRange'), 'source_port_range')"
      />
    </div>

    <!-- Process conditions -->
    <div v-if="optionProcess" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.process') }}</span>
        <select
          :value="processOption"
          :class="fieldCls"
          @change="updateProcessOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in processKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="processKeys.some(k => rule[k] != undefined)"
        v-model="process"
        :label="$t('rule.process')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.process'), processOption)"
      />
    </div>

    <!-- Preferred outbound condition -->
    <MultiSelect
      v-if="optionPreferredBy"
      :model-value="rule.preferred_by ?? []"
      :items="preferredItems"
      :label="$t('rule.preferredBy')"
      @update:model-value="rule.preferred_by = $event as string[]"
    />

    <!-- Interface conditions -->
    <div v-if="optionInterface" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <label class="flex flex-col gap-1">
        <span :class="labelCls">{{ $t('rule.interfaceAddr') }}</span>
        <select
          :value="interfaceOption"
          :class="fieldCls"
          @change="updateInterfaceOption(($event.target as HTMLSelectElement).value)"
        >
          <option v-for="k in interfaceKeys" :key="k" :value="k">{{ k }}</option>
        </select>
      </label>
      <LinesField
        v-if="rule.interface_address != undefined || rule.network_interface_address != undefined || rule.default_interface_address != undefined"
        v-model="interface_addr"
        :label="$t('rule.interfaceAddr')"
        span-class="sm:col-span-2"
        @expand="openExpTextarea($t('rule.interfaceAddr'), 'interface_address')"
      />
    </div>

    <!-- Rule set conditions -->
    <div v-if="optionRuleSet" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
      <MultiSelect
        class="sm:col-span-2"
        :model-value="rule.rule_set ?? []"
        :items="rulesetItems"
        :label="$t('rule.ruleset')"
        @update:model-value="rule.rule_set = $event as string[]"
      />
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!rule.rule_set_ip_cidr_match_source"
        :aria-label="$t('rule.rulesetMatchSrc')"
        class="self-end min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer"
        @click="rule.rule_set_ip_cidr_match_source = !rule.rule_set_ip_cidr_match_source"
        @keydown.enter.prevent="rule.rule_set_ip_cidr_match_source = !rule.rule_set_ip_cidr_match_source"
        @keydown.space.prevent="rule.rule_set_ip_cidr_match_source = !rule.rule_set_ip_cidr_match_source"
      >
        <span class="font-body text-body-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.rulesetMatchSrc') }}</span>
        <ToggleSwitch variant="toggle" :model-value="!!rule.rule_set_ip_cidr_match_source" :label="$t('rule.rulesetMatchSrc')" @update:model-value="rule.rule_set_ip_cidr_match_source = $event" />
      </div>
    </div>
  </FormSection>
</template>

<script setup lang="ts">
import FormSection from '@/components/FormSection.vue'
import ModalShell from '@/components/ModalShell.vue'
import ExpTextarea from '@/components/ExpTextarea.vue'
import LinesField from '@/components/LinesField.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import { computed, onMounted, ref } from 'vue'
import type { rule as RouteRule } from '@/types/rules'

// Only the fields this form reads or writes. The option groups are addressed
// by key name at runtime, so the shape also carries a string index.
interface RuleShape {
  [key: string]: unknown
  inbound?: string[]
  auth_user?: string[]
  ip_version?: number
  network?: string[]
  protocol?: string[]
  domain?: string[]
  domain_suffix?: string[]
  domain_keyword?: string[]
  domain_regex?: string[]
  ip_cidr?: string[]
  ip_is_private?: boolean
  port?: number[]
  port_range?: string[]
  source_ip_cidr?: string[]
  source_ip_is_private?: boolean
  source_port?: number[]
  source_port_range?: string[]
  process_name?: string[]
  process_path?: string[]
  process_path_regex?: string[]
  preferred_by?: string[]
  interface_address?: string[]
  network_interface_address?: string[]
  default_interface_address?: string[]
  rule_set?: string[]
  rule_set_ip_cidr_match_source?: boolean
}

// The parent owns the rule object and this form edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<RouteRule>('rule', { required: true })

// The parent holds a wider rule type than this form touches, so narrow once
// here. The computed returns the same object, so edits still reach the parent.
const rule = computed(() => model.value as unknown as RuleShape)

const props = defineProps<{
  clients?: string[]
  inTags?: string[]
  outTags?: string[]
  rsTags?: string[]
  deleteable?: boolean
}>()

// Every field and list box of the form shares the design's box.
const labelCls = 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant'
const fieldCls = 'w-full rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-on-surface dark:text-dark-on-surface font-mono text-mono-sm px-2.5 py-1.5 focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary'

const toItems = (list?: string[]) => (list ?? []).map((v: string) => ({ title: v, value: v }))

const inboundItems = computed(() => toItems(props.inTags))
const clientItems = computed(() => toItems(props.clients))
const rulesetItems = computed(() => toItems(props.rsTags))
const networkItems = computed(() => toItems(['tcp', 'udp', 'icmp']))
const preferredItems = computed(() => toItems((props.outTags?.length ?? 0) > 0 ? props.outTags : props.inTags))

const optionsOpen = ref(false)
const domainKeys = ['domain', 'domain_suffix', 'domain_keyword', 'domain_regex', 'ip_cidr', 'ip_is_private']
const interfaceKeys = ['interface_address', 'network_interface_address', 'default_interface_address']
const portKeys = ['port', 'port_range']
const srcIPKeys = ['source_ip_cidr', 'source_ip_is_private']
const srcPortKeys = ['source_port', 'source_port_range']
// Matched against the local process that opened the connection, so these
// only see traffic originating on the server itself (e.g. through a Tun
// inbound), never the clients' traffic.
const processKeys = ['process_name', 'process_path', 'process_path_regex']
const domainOption = ref('domain')
const interfaceOption = ref('interface_address')
const portOption = ref('port')
const srcIPOption = ref('source_ip_cidr')
const srcPortOption = ref('source_port')
const processOption = ref('process_name')
const protocols = [
  { title: 'HTTP', value: 'http' },
  { title: 'TLS', value: 'tls' },
  { title: 'QUIC', value: 'quic' },
  { title: 'STUN', value: 'stun' },
  { title: 'DNS', value: 'dns' },
  { title: 'BitTorrent', value: 'bittorrent' },
  { title: 'DTLS', value: 'dtls' },
  { title: 'SSH', value: 'ssh' },
  { title: 'RDP', value: 'rdp' },
  { title: 'NTP', value: 'ntp' },
]
const expTextarea = ref<{ visible: boolean, title: string, content: string, object: string }>({
  visible: false,
  title: '',
  content: '',
  object: '',
})

// The list fields are edited as newline separated text; a missing field reads
// as an empty box.
function toLines(v: unknown): string {
  return Array.isArray(v) ? v.join('\n') : ''
}

function splitLines(v: string): string[] {
  return v.length > 0 ? v.split('\n').map((s: string) => s.trim()).filter((s: string) => s.length > 0) : []
}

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
const optionProcess = computed({
  get() { return processKeys.some(k => rule.value[k] != undefined) },
  set(v: boolean) {
    if (v) {
      rule.value.process_name = []
    } else {
      processKeys.forEach(k => delete rule.value[k])
    }
    processOption.value = 'process_name'
  }
})
const optionPreferredBy = computed({
  get() { return rule.value.preferred_by != undefined },
  set(v: boolean) { rule.value.preferred_by = v ? [] : undefined }
})
const optionInterface = computed({
  get() { return interfaceKeys.some(k => rule.value[k] != undefined) },
  set(v: boolean) {
    if (v) {
      rule.value.interface_address = []
    } else {
      interfaceKeys.forEach(k => delete rule.value[k])
    }
    interfaceOption.value = 'interface_address'
  }
})
const optionRuleSet = computed({
  get() { return rule.value.rule_set != undefined },
  set(v: boolean) {
    if (v) {
      rule.value.rule_set = []
      rule.value.rule_set_ip_cidr_match_source = false
    } else {
      delete rule.value.rule_set
      delete rule.value.rule_set_ip_cidr_match_source
    }
  }
})
const optionNetwork = computed({
  get() { return rule.value.network != undefined },
  set(v: boolean) { rule.value.network = v ? [] : undefined }
})

// The options menu lists every condition group by the name the panel calls it.
const menuOptions = computed(() => [
  { key: 'inbound', label: 'pages.inbounds', value: optionInbound.value, set: (v: boolean) => { optionInbound.value = v } },
  { key: 'client', label: 'pages.clients', value: optionClient.value, set: (v: boolean) => { optionClient.value = v } },
  { key: 'ipVersion', label: 'rule.ipVer', value: optionIPver.value, set: (v: boolean) => { optionIPver.value = v } },
  { key: 'network', label: 'network', value: optionNetwork.value, set: (v: boolean) => { optionNetwork.value = v } },
  { key: 'protocol', label: 'protocol', value: optionProtocol.value, set: (v: boolean) => { optionProtocol.value = v } },
  { key: 'domain', label: 'rule.domainRules', value: optionDomain.value, set: (v: boolean) => { optionDomain.value = v } },
  { key: 'port', label: 'in.port', value: optionPort.value, set: (v: boolean) => { optionPort.value = v } },
  { key: 'sourceIP', label: 'rule.srcIpRules', value: optionSrcIP.value, set: (v: boolean) => { optionSrcIP.value = v } },
  { key: 'sourcePort', label: 'rule.srcPortRules', value: optionSrcPort.value, set: (v: boolean) => { optionSrcPort.value = v } },
  { key: 'process', label: 'rule.process', value: optionProcess.value, set: (v: boolean) => { optionProcess.value = v } },
  { key: 'preferredBy', label: 'rule.preferredBy', value: optionPreferredBy.value, set: (v: boolean) => { optionPreferredBy.value = v } },
  { key: 'interface', label: 'rule.interfaceAddr', value: optionInterface.value, set: (v: boolean) => { optionInterface.value = v } },
  { key: 'ruleSet', label: 'rule.ruleset', value: optionRuleSet.value, set: (v: boolean) => { optionRuleSet.value = v } },
])

const domain = computed({
  get() { return rule.value.domain?.join('\n') ?? '' },
  set(v: string) { rule.value.domain = splitLines(v) }
})
const domain_suffix = computed({
  get() { return rule.value.domain_suffix?.join('\n') ?? '' },
  set(v: string) { rule.value.domain_suffix = splitLines(v) }
})
const domain_keyword = computed({
  get() { return rule.value.domain_keyword?.join('\n') ?? '' },
  set(v: string) { rule.value.domain_keyword = splitLines(v) }
})
const domain_regex = computed({
  get() { return rule.value.domain_regex?.join('\n') ?? '' },
  set(v: string) { rule.value.domain_regex = splitLines(v) }
})
const ip_cidr = computed({
  get() { return rule.value.ip_cidr?.join('\n') ?? '' },
  set(v: string) { rule.value.ip_cidr = splitLines(v) }
})
const port = computed({
  get() { return rule.value.port?.join('\n') ?? '' },
  set(v: string) {
    const lines = splitLines(v)
    if (!v.endsWith('\n')) {
      rule.value.port = lines.length > 0 ? lines.map((str: string) => parseInt(str, 10)).filter((n: number) => !isNaN(n)) : []
    }
  }
})
const port_range = computed({
  get() { return rule.value.port_range?.join('\n') ?? '' },
  set(v: string) { rule.value.port_range = splitLines(v) }
})
const source_ip_cidr = computed({
  get() { return rule.value.source_ip_cidr?.join('\n') ?? '' },
  set(v: string) { rule.value.source_ip_cidr = splitLines(v) }
})
const source_port = computed({
  get() { return rule.value.source_port?.join('\n') ?? '' },
  set(v: string) {
    const lines = splitLines(v)
    if (!v.endsWith('\n')) {
      rule.value.source_port = lines.length > 0 ? lines.map((str: string) => parseInt(str, 10)).filter((n: number) => !isNaN(n)) : []
    }
  }
})
const source_port_range = computed({
  get() { return rule.value.source_port_range?.join('\n') ?? '' },
  set(v: string) { rule.value.source_port_range = splitLines(v) }
})
const process = computed({
  get() {
    const k = processKeys.find(k => rule.value[k] != undefined)
    return k ? toLines(rule.value[k]) : ''
  },
  set(v: string) {
    const k = processKeys.find(k => rule.value[k] != undefined)
    if (k) rule.value[k] = splitLines(v)
  }
})
const interface_addr = computed({
  get() {
    const k = interfaceKeys.find(k => rule.value[k] != undefined)
    return k ? toLines(rule.value[k]) : ''
  },
  set(v: string) {
    const k = interfaceKeys.find(k => rule.value[k] != undefined)
    if (k) rule.value[k] = splitLines(v)
  }
})

onMounted(() => {
  const ruleKeys = Object.keys(rule.value)
  if (optionDomain.value) {
    const enabledOption = domainKeys.filter(k => ruleKeys.includes(k))
    domainOption.value = enabledOption.length > 0 ? enabledOption[0] : 'domain'
  }
  if (optionPort.value) {
    const enabledOption = portKeys.filter(k => ruleKeys.includes(k))
    portOption.value = enabledOption.length > 0 ? enabledOption[0] : 'port'
  }
  if (optionSrcIP.value) {
    const enabledOption = srcIPKeys.filter(k => ruleKeys.includes(k))
    srcIPOption.value = enabledOption.length > 0 ? enabledOption[0] : 'source_ip_cidr'
  }
  if (optionSrcPort.value) {
    const enabledOption = srcPortKeys.filter(k => ruleKeys.includes(k))
    srcPortOption.value = enabledOption.length > 0 ? enabledOption[0] : 'source_port'
  }
  if (optionProcess.value) {
    const enabledOption = processKeys.filter(k => ruleKeys.includes(k))
    processOption.value = enabledOption.length > 0 ? enabledOption[0] : 'process_name'
  }
  if (optionInterface.value) {
    const enabledOption = interfaceKeys.filter(k => ruleKeys.includes(k))
    interfaceOption.value = enabledOption.length > 0 ? enabledOption[0] : 'interface_address'
  }
})

function updateDomainOption(option: string) {
  domainOption.value = option
  domainKeys.forEach(k => delete rule.value[k])
  rule.value[option] = option == 'ip_is_private' ? false : []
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
function updateProcessOption(option: string) {
  processOption.value = option
  processKeys.forEach(k => delete rule.value[k])
  rule.value[option] = []
}
function updateInterfaceOption(option: string) {
  interfaceOption.value = option
  interfaceKeys.forEach(k => delete rule.value[k])
  rule.value[option] = []
}
function openExpTextarea(title: string, object: string) {
  expTextarea.value.visible = !expTextarea.value.visible
  expTextarea.value.title = title
  expTextarea.value.content = toLines(rule.value[object])
  expTextarea.value.object = object
}
function saveExpTextarea(results: string[]) {
  rule.value[expTextarea.value.object] = results
  closeExpTextarea()
}
function closeExpTextarea() {
  expTextarea.value.visible = false
  expTextarea.value.title = ''
  expTextarea.value.object = ''
}
</script>
