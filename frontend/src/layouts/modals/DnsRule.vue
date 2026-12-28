<template>
  <CompactModal
    :visible="visible"
    icon="rule"
    :title="$t('actions.' + title) + ' ' + $t('objects.dnsrule')"
    :doc-url="docUrl"
    :summary="summary"
    width="2xl"
    @close="closeModal"
  >
    <!-- Rule identity: action and invert -->
    <div :key="formKey" class="flex flex-col gap-2">
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <div class="sm:col-span-2 flex flex-col gap-1">
        <label for="dns-rule-name" :class="labelCls">{{ $t('rule.name') }}</label>
        <div class="flex items-center gap-1">
          <input
            id="dns-rule-name"
            v-model="ruleName"
            type="text"
            :class="fieldCls + ' flex-1 min-w-0'"
          >
          <button
            v-if="ruleName"
            type="button"
            :aria-label="$t('actions.del')"
            :title="$t('actions.del')"
            class="w-7 h-7 shrink-0 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-on-surface-variant dark:text-dark-on-surface-variant hover:text-light-error dark:hover:text-dark-error flex items-center justify-center transition-colors cursor-pointer"
            @click="ruleName = ''"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">close</span>
          </button>
        </div>
      </div>
      <div class="flex flex-col gap-1">
        <label for="dns-rule-action" :class="labelCls">{{ $t('dns.rule.action.title') }}</label>
        <select
          id="dns-rule-action"
          v-model="ruleData.action"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
        >
          <option v-for="a in actions" :key="a.value" :value="a.value">{{ a.title }}</option>
        </select>
      </div>
      <div
        role="switch"
        tabindex="0"
        :aria-checked="!!ruleData.invert"
        :aria-label="$t('rule.invert')"
        :class="rowCls"
        @click="ruleData.invert = !ruleData.invert"
        @keydown.enter.prevent="ruleData.invert = !ruleData.invert"
        @keydown.space.prevent="ruleData.invert = !ruleData.invert"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.invert') }}</span>
        <ToggleSwitch :model-value="!!ruleData.invert" :label="$t('rule.invert')" @update:model-value="ruleData.invert = $event" />
      </div>
    </section>

    <!-- Logical condition switch and controls -->
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <div
        role="switch"
        tabindex="0"
        :aria-checked="logical"
        :aria-label="$t('rule.logical')"
        :class="rowCls"
        @click="logical = !logical"
        @keydown.enter.prevent="logical = !logical"
        @keydown.space.prevent="logical = !logical"
      >
        <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.logical') }}</span>
        <ToggleSwitch :model-value="logical" :label="$t('rule.logical')" @update:model-value="logical = $event" />
      </div>
      <div v-if="logical" class="flex items-end gap-1.5">
        <label for="dns-rule-mode" class="flex-1 min-w-0 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.mode') }}</span>
          <select
            id="dns-rule-mode"
            v-model="ruleData.mode"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
          >
            <option value="and">and</option>
            <option value="or">or</option>
          </select>
        </label>
        <button
          type="button"
          class="shrink-0 inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface dark:bg-dark-surface text-light-primary dark:text-dark-primary hover:bg-light-primary-container dark:hover:bg-dark-primary-container transition-colors cursor-pointer"
          @click="ruleData.rules.push(<dnsRule>{})"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
          <span class="font-label text-label-sm">{{ $t('actions.add') }}</span>
        </button>
      </div>
    </section>

    <template v-if="logical">
      <div
        v-for="(r, ruleIndex) in ruleData.rules"
        :key="ruleIndex"
        class="flex flex-col gap-1.5"
      >
        <div class="flex items-center justify-between gap-2 px-0.5">
          <span class="font-title text-title-md text-light-on-surface dark:text-dark-on-surface">{{ $t('objects.rule') + ' ' + (Number(ruleIndex)+1) }}</span>
          <button
            v-if="ruleData.rules.length>1"
            type="button"
            :aria-label="$t('actions.del') + ' ' + $t('objects.rule') + ' ' + (Number(ruleIndex)+1)"
            :title="$t('actions.del')"
            class="w-7 h-7 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant bg-light-surface-container-low dark:bg-dark-surface-container-low text-light-error dark:text-dark-error hover:bg-light-error-container dark:hover:bg-dark-error-container flex items-center justify-center transition-colors cursor-pointer"
            @click="ruleData.rules.splice(ruleIndex,1)"
          >
            <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete</span>
          </button>
        </div>
        <RuleOptions
          :rule="r"
          :clients="clients"
          :in-tags="inTags"
          :rule-sets="ruleSets"
        />
      </div>
    </template>
    <RuleOptions
      v-else
      :rule="ruleData.rules[0]"
      :clients="clients"
      :in-tags="inTags"
      :rule-sets="ruleSets"
    />

    <!-- Route / Route options -->
    <FormSection
      v-if="['route', 'route-options'].includes(ruleData.action ?? '')"
      icon="alt_route"
      :title="$t('dns.rule.action.route')"
      ltr
    >
      <div v-if="ruleData.action == 'route'" class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <label for="dns-rule-server" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.server') }}</span>
          <select
            id="dns-rule-server"
            v-model="ruleData.server"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
          >
            <option v-for="tag in serverTags" :key="tag" :value="tag">{{ tag }}</option>
          </select>
        </label>
        <label for="dns-rule-strategy" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.strategy') }}</span>
          <select
            id="dns-rule-strategy"
            :value="ruleData.strategy ?? ''"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
            @change="setStrategy(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="s in strategies" :key="s.value" :value="s.value">{{ s.title }}</option>
          </select>
        </label>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.disable_cache"
          :aria-label="$t('dns.disableCache')"
          :class="rowCls"
          @click="ruleData.disable_cache = !ruleData.disable_cache"
          @keydown.enter.prevent="ruleData.disable_cache = !ruleData.disable_cache"
          @keydown.space.prevent="ruleData.disable_cache = !ruleData.disable_cache"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.disableCache') }}</span>
          <ToggleSwitch :model-value="!!ruleData.disable_cache" :label="$t('dns.disableCache')" @update:model-value="ruleData.disable_cache = $event" />
        </div>
        <label for="dns-rule-rewrite-ttl" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.rewriteTtl') }}</span>
          <input
            id="dns-rule-rewrite-ttl"
            v-model.number="ruleData.rewrite_ttl"
            type="number"
            min="0"
            dir="ltr"
            :class="fieldCls + ' tabular-nums'"
          >
        </label>
        <label for="dns-rule-client-subnet" class="sm:col-span-2 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.clientSubnet') }}</span>
          <input
            id="dns-rule-client-subnet"
            v-model="ruleData.client_subnet"
            type="text"
            dir="ltr"
            placeholder="1.0.0.1/24"
            :class="fieldCls"
          >
        </label>
      </div>
    </FormSection>

    <!-- Reject -->
    <FormSection
      v-if="ruleData.action == 'reject'"
      icon="block"
      title="Reject"
      ltr
    >
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <label for="dns-rule-method" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.method') }}</span>
          <select
            id="dns-rule-method"
            :value="ruleData.method ?? ''"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
            @change="setMethod(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option value="default">Default</option>
            <option value="drop">Drop</option>
          </select>
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.no_drop"
          :aria-label="$t('rule.noDrop')"
          :class="rowCls"
          @click="ruleData.no_drop = !ruleData.no_drop"
          @keydown.enter.prevent="ruleData.no_drop = !ruleData.no_drop"
          @keydown.space.prevent="ruleData.no_drop = !ruleData.no_drop"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.noDrop') }}</span>
          <ToggleSwitch :model-value="!!ruleData.no_drop" :label="$t('rule.noDrop')" @update:model-value="ruleData.no_drop = $event" />
        </div>
      </div>
    </FormSection>

    <!-- Predefined -->
    <FormSection
      v-if="ruleData.action == 'predefined'"
      icon="dns"
      :title="$t('dns.rule.action.predefined')"
      ltr
    >
      <label for="dns-rule-rcode" class="flex flex-col gap-1 sm:w-1/2">
        <span :class="labelCls">{{ $t('dns.rule.action.rcode') }}</span>
        <select
          id="dns-rule-rcode"
          :value="ruleData.rcode ?? ''"
          dir="ltr"
          data-digits="latin"
          :class="fieldCls"
          @change="setRcode(($event.target as HTMLSelectElement).value)"
        >
          <option value="">-</option>
          <option v-for="r in predefinedRcode" :key="r.value" :value="r.value">{{ r.title }}</option>
        </select>
      </label>
      <div v-if="ruleData.rcode == 'NOERROR'" class="grid grid-cols-1 gap-2">
        <label for="dns-rule-answer" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.answer') + ' ' + $t('commaSeparated') }}</span>
          <input id="dns-rule-answer" v-model="answer" type="text" dir="ltr" :class="fieldCls">
        </label>
        <label for="dns-rule-ns" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.ns') + ' ' + $t('commaSeparated') }}</span>
          <input id="dns-rule-ns" v-model="ns" type="text" dir="ltr" :class="fieldCls">
        </label>
        <label for="dns-rule-extra" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.extra') + ' ' + $t('commaSeparated') }}</span>
          <input id="dns-rule-extra" v-model="extra" type="text" dir="ltr" :class="fieldCls">
        </label>
      </div>
    </FormSection>
    </div>

    <template #footer>
      <JsonEdit
        :source="buildRule"
        @apply="applyJson"
      />
      <button
        type="button"
        :disabled="saving"
        class="inline-flex items-center justify-center gap-2 px-4 py-1.5 rounded-lg bg-light-primary dark:bg-dark-primary text-light-on-primary dark:text-dark-on-primary font-label text-label-lg hover:opacity-90 transition-opacity cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
        @click="saveChanges"
      >
        <svg v-if="saving" class="w-4 h-4 animate-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"></path></svg>
        <span v-else class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ title == 'add' ? 'add' : 'save' }}</span>
        <span class="font-label text-label-lg">{{ title == 'add' ? $t('actions.add') : $t('actions.save') }}</span>
      </button>
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg border border-light-outline-variant dark:border-dark-outline-variant text-light-on-surface-variant dark:text-dark-on-surface-variant hover:bg-light-surface-container dark:hover:bg-dark-surface-container-high font-label text-label-lg transition-colors cursor-pointer"
        @click="closeModal"
      >
        <span class="font-label text-label-lg">{{ $t('actions.cancel') }}</span>
      </button>
    </template>
  </CompactModal>
</template>

<script lang="ts">
import { PropType } from 'vue'
import CompactModal from '@/components/CompactModal.vue'
import FormSection from '@/components/FormSection.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import { dnsRule, actionDnsRuleKeys } from '@/types/dns'
import { DNS_RULE_DOC } from '@/plugins/docs'
import RuleOptions from '@/components/DnsRule.vue'
import { hiddenOptions } from '@/plugins/ruleOptions'
import { i18n } from '@/locales'

// The form assembles a rule field by field and also addresses fields by key
// name at runtime, so it carries an index signature alongside what it reads.
interface DnsRuleFields {
  type?: string
  mode?: string
  rules?: dnsRule[]
  invert?: boolean
  action?: string
  server?: string
  strategy?: string
  disable_cache?: boolean
  rewrite_ttl?: number
  client_subnet?: string
  method?: string
  no_drop?: boolean
  rcode?: string
  answer?: string[]
  ns?: string[]
  extra?: string[]
  [key: string]: unknown
}

// `action` and `invert` stay optional: when an existing simple rule is
// loaded they are copied in field by field, so they are absent for a moment.
type DnsRuleDraft = DnsRuleFields & { type: string, mode: string, rules: dnsRule[] }

// What the form has an input for, by action.
const inputs: Record<string, string[]> = {
  'route': ['server', 'strategy', 'disable_cache', 'rewrite_ttl', 'client_subnet'],
  'route-options': ['disable_cache', 'rewrite_ttl', 'client_subnet'],
  'reject': ['method', 'no_drop'],
  'predefined': ['rcode', 'answer', 'ns', 'extra'],
}

export default {
  components: { CompactModal, FormSection, ToggleSwitch, JsonEdit, RuleOptions },
  props: {
    visible: { type: Boolean, required: true },
    // The page is sending what this form gave it.
    saving: { type: Boolean, default: false },
    // A JSON string of the rule being edited, empty when adding a new one.
    data: { type: String, default: '' },
    // The name of the rule being edited.
    name: { type: String, default: '' },
    index: { type: Number, required: true },
    clients: { type: Array as PropType<string[]>, default: () => [] },
    inTags: { type: Array as PropType<string[]>, default: () => [] },
    serverTags: { type: Array as PropType<string[]>, default: () => [] },
    ruleSets: { type: Array as PropType<string[]>, default: () => [] },
  },
  emits: ['close', 'save'],
  data() {
    return {
      title: 'add',
      // Goes up when the JSON editor replaces the rule, see Inbound.vue
      formKey: 0,
      ruleName: '',
      // the rule as it was opened
      stored: <Record<string, unknown>>{},
      labelCls: 'font-label text-label-sm text-light-on-surface-variant dark:text-dark-on-surface-variant',
      fieldCls: 'w-full px-2.5 py-1.5 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant dark:border-dark-outline-variant font-mono text-mono-sm text-light-on-surface dark:text-dark-on-surface placeholder:text-light-outline dark:placeholder:text-dark-outline focus:outline-none focus-visible:ring-2 focus-visible:ring-light-primary dark:focus-visible:ring-dark-primary',
      rowCls: 'min-h-[36px] flex items-center justify-between gap-2 px-2 rounded-lg bg-light-surface dark:bg-dark-surface border border-light-outline-variant/60 dark:border-dark-outline-variant/60 cursor-pointer',
      ruleData: <DnsRuleDraft>{
        type: 'logical',
        mode: 'and',
        rules: <dnsRule[]>[{}],
        invert: false,
        action: 'route',
        server: 'local',
      },
      actions: [
        { title: i18n.global.t('dns.rule.action.route'), value: 'route'},
        { title: i18n.global.t('dns.rule.action.routeOptions'), value: 'route-options'},
        { title: i18n.global.t('dns.rule.action.reject'), value: 'reject'},
        { title: i18n.global.t('dns.rule.action.predefined'), value: 'predefined'},
      ],
      strategies: [
        { title: 'Prefer IPv4', value: 'prefer_ipv4' },
        { title: 'Prefer IPv6', value: 'prefer_ipv6' },
        { title: 'IPv4 Only', value: 'ipv4_only' },
        { title: 'IPv6 Only', value: 'ipv6_only' },
      ],
      predefinedRcode: [
        { title: i18n.global.t('dns.rule.action.rcodes.noError'), value: 'NOERROR' },
        { title: i18n.global.t('dns.rule.action.rcodes.formerr'), value: 'FORMERR' },
        { title: i18n.global.t('dns.rule.action.rcodes.servFail'), value: 'SERVFAIL' },
        { title: i18n.global.t('dns.rule.action.rcodes.nxDomain'), value: 'NXDOMAIN' },
        { title: i18n.global.t('dns.rule.action.rcodes.notImp'), value: 'NOTIMP' },
        { title: i18n.global.t('dns.rule.action.rcodes.refused'), value: 'REFUSED' },
      ],
    }
  },
  computed: {
    logical: {
      get() { return this.ruleData.type == 'logical' },
      set(v:boolean) {
        this.ruleData.type = v? 'logical' : 'simple'
      }
    },
    docUrl(): string {
      return DNS_RULE_DOC
    },
    summary(): string {
      const mode = this.ruleData.type == 'logical' ? 'logical' : 'simple'
      return `${mode} · ${this.ruleData.action ?? '-'}`
    },
    answer: {
      get() { return this.ruleData.answer?.length ? this.ruleData.answer.join(',') : "" },
      set(v:string) { this.ruleData.answer = v.length > 0 ? v.split(',') : undefined }
    },
    ns: {
      get() { return this.ruleData.ns?.length ? this.ruleData.ns.join(',') : "" },
      set(v:string) { this.ruleData.ns = v.length > 0 ? v.split(',') : undefined }
    },
    extra: {
      get() { return this.ruleData.extra?.length ? this.ruleData.extra.join(',') : "" },
      set(v:string) { this.ruleData.extra = v.length > 0 ? v.split(',') : undefined }
    },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData()
      }
    },
  },
  methods: {
    load(json: string) {
      const newData = JSON.parse(json)
      this.stored = JSON.parse(json)
      // sing-box takes a rule without one for a route
      newData.action ??= 'route'
      if (newData.type == 'logical') {
        newData.mode ??= 'and'
        if (!Array.isArray(newData.rules) || newData.rules.length == 0) newData.rules = [{}]
        this.ruleData = newData
      } else {
        this.ruleData = {
          type: 'simple',
          mode: 'and',
          rules: <dnsRule[]>[{}],
        }
        Object.keys(newData).forEach(key => {
          if (actionDnsRuleKeys.includes(key)) {
            this.ruleData[key] = newData[key]
          } else {
            (this.ruleData.rules[0] as Record<string, unknown>)[key] = newData[key]
          }
        })
      }
    },
    applyJson(data: Record<string, unknown>) {
      this.load(JSON.stringify(data))
      this.formKey++
    },
    updateData() {
      if (this.$props.index != -1) {
        this.load(this.$props.data)
        this.ruleName = this.$props.name
        this.title = 'edit'
      }
      else {
        this.stored = {}
        this.ruleData = <DnsRuleDraft>{
            type: 'simple',
            mode: 'and',
            rules: <dnsRule[]>[{}],
            invert: false,
            action: 'route',
            server: this.$props.serverTags[0]?? 'local',
          }
        this.ruleName = ''
        this.title = 'add'
      }
    },
    setStrategy(value: string) {
      if (value.length > 0) {
        this.ruleData.strategy = value
      } else {
        delete this.ruleData.strategy
      }
    },
    setMethod(value: string) {
      if (value.length > 0) {
        this.ruleData.method = value
      } else {
        delete this.ruleData.method
      }
    },
    setRcode(value: string) {
      if (value.length > 0) {
        this.ruleData.rcode = value
      } else {
        delete this.ruleData.rcode
      }
    },
    closeModal() {
      this.$emit('close')
    },
    buildRule(): DnsRuleFields {
      let newRule: DnsRuleFields = {
        action: this.ruleData.action,
        invert: this.ruleData.invert? this.ruleData.invert : undefined,
      }

      // Filter action data
      switch (newRule.action){
        case 'route':
          newRule.server = this.ruleData.server
          newRule.strategy = (this.ruleData.strategy?.length ?? 0) > 0 ? this.ruleData.strategy : undefined
          newRule.disable_cache = this.ruleData.disable_cache? true : undefined
          newRule.rewrite_ttl = this.ruleData.rewrite_ttl === 0 || (this.ruleData.rewrite_ttl ?? 0) > 0 ? this.ruleData.rewrite_ttl : undefined
          newRule.client_subnet = (this.ruleData.client_subnet?.length ?? 0) > 0 ? this.ruleData.client_subnet : undefined
          break
        case 'route-options':
          newRule.disable_cache = this.ruleData.disable_cache? true : undefined
          newRule.rewrite_ttl = this.ruleData.rewrite_ttl === 0 || (this.ruleData.rewrite_ttl ?? 0) > 0 ? this.ruleData.rewrite_ttl : undefined
          newRule.client_subnet = (this.ruleData.client_subnet?.length ?? 0) > 0 ? this.ruleData.client_subnet : undefined
          break
        case 'reject':
          newRule.method = (this.ruleData.method?.length ?? 0) > 0 ? this.ruleData.method : undefined
          newRule.no_drop = this.ruleData.no_drop? true : undefined
          break
        case 'predefined':
          newRule.rcode = (this.ruleData.rcode?.length ?? 0) > 0 ? this.ruleData.rcode : undefined
          // The inputs of these show for NOERROR only, but any code may have them.
          if (this.ruleData.rcode == 'NOERROR' || this.stored.action == 'predefined' && this.ruleData.rcode == this.stored.rcode) {
            newRule.answer = this.ruleData.answer
            newRule.ns = this.ruleData.ns
            newRule.extra = this.ruleData.extra
          }
          break
      }

      newRule = { ...hiddenOptions(this.stored, newRule.action, actionDnsRuleKeys, inputs), ...newRule }

      // Add rules
      if (this.ruleData.type == 'simple'){
        newRule = { ...this.ruleData.rules[0], ...newRule }
      } else {
        newRule.type = 'logical'
        newRule.mode = this.ruleData.mode
        newRule.rules = this.ruleData.rules
      }
      return newRule
    },
    saveChanges() {
      this.$emit('save', this.buildRule(), (this.ruleName ?? '').trim())
    },
    deleteRule(index:number) {
      this.ruleData.rules.splice(index,1)
    }
  }
}
</script>
