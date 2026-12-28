<template>
  <CompactModal
    :visible="visible"
    icon="rule"
    :title="$t('actions.' + title) + ' ' + $t('objects.rule')"
    :doc-url="docUrl"
    :summary="summary"
    width="2xl"
    @close="closeModal"
  >
    <!-- Rule identity: action and invert -->
    <div :key="formKey" class="flex flex-col gap-2">
    <section class="rounded-xl bg-light-surface-container-low dark:bg-dark-surface-container-low border border-light-outline-variant dark:border-dark-outline-variant p-2.5 grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
      <div class="sm:col-span-2 flex flex-col gap-1">
        <label for="rule-name" :class="labelCls">{{ $t('rule.name') }}</label>
        <div class="flex items-center gap-1">
          <input
            id="rule-name"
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
        <label for="rule-action" :class="labelCls">{{ $t('admin.action') }}</label>
        <select
          id="rule-action"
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
        <label for="rule-mode" class="flex-1 min-w-0 flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.mode') }}</span>
          <select
            id="rule-mode"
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
          @click="ruleData.rules.push(<rule>{})"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">add</span>
          <span class="font-label text-label-sm">{{ $t('actions.add') }}</span>
        </button>
      </div>
    </section>

    <!-- Logical rule: one conditions card per rule -->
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
          :out-tags="outTags"
          :rs-tags="rsTags"
        />
      </div>
    </template>
    <RuleOptions
      v-else
      :rule="ruleData.rules[0]"
      :clients="clients"
      :in-tags="inTags"
      :out-tags="outTags"
      :rs-tags="rsTags"
    />

    <!-- Route -->
    <FormSection v-if="ruleData.action == 'route'" icon="alt_route" title="Route" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <label for="rule-outbound" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('objects.outbound') }}</span>
          <select
            id="rule-outbound"
            v-model="ruleData.outbound"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
          >
            <option v-for="tag in outTags" :key="tag" :value="tag">{{ tag }}</option>
          </select>
        </label>
      </div>
    </FormSection>

    <!-- Route Option -->
    <FormSection v-if="ruleData.action == 'route-options'" icon="alt_route" title="Route Option" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2 items-end">
        <label for="rule-override-addr" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('types.direct.overrideAddr') }}</span>
          <input
            id="rule-override-addr"
            v-model="ruleData.override_address"
            type="text"
            dir="ltr"
            :class="fieldCls"
          >
        </label>
        <label for="rule-override-port" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('types.direct.overridePort') }}</span>
          <input
            id="rule-override-port"
            v-model.number="ruleData.override_port"
            type="number"
            min="0"
            max="65534"
            dir="ltr"
            :class="fieldCls + ' tabular-nums'"
          >
        </label>
        <label for="rule-udp-timeout" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.udpTimeout') }}</span>
          <input
            id="rule-udp-timeout"
            v-model="ruleData.udp_timeout"
            type="text"
            dir="ltr"
            :class="fieldCls"
          >
        </label>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.udp_disable_domain_unmapping"
          :aria-label="$t('rule.udpDisableDomainUnmapping')"
          :class="rowCls"
          @click="ruleData.udp_disable_domain_unmapping = !ruleData.udp_disable_domain_unmapping"
          @keydown.enter.prevent="ruleData.udp_disable_domain_unmapping = !ruleData.udp_disable_domain_unmapping"
          @keydown.space.prevent="ruleData.udp_disable_domain_unmapping = !ruleData.udp_disable_domain_unmapping"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.udpDisableDomainUnmapping') }}</span>
          <ToggleSwitch :model-value="!!ruleData.udp_disable_domain_unmapping" :label="$t('rule.udpDisableDomainUnmapping')" @update:model-value="ruleData.udp_disable_domain_unmapping = $event" />
        </div>
        <div
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.udp_connect"
          :aria-label="$t('rule.udpConnect')"
          :class="rowCls"
          @click="ruleData.udp_connect = !ruleData.udp_connect"
          @keydown.enter.prevent="ruleData.udp_connect = !ruleData.udp_connect"
          @keydown.space.prevent="ruleData.udp_connect = !ruleData.udp_connect"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('rule.udpConnect') }}</span>
          <ToggleSwitch :model-value="!!ruleData.udp_connect" :label="$t('rule.udpConnect')" @update:model-value="ruleData.udp_connect = $event" />
        </div>
      </div>
    </FormSection>

    <!-- TLS Options -->
    <FormSection
      v-if="['route', 'route-options'].includes(ruleData.action ?? '')"
      icon="lock"
      :title="$t('rule.tlsOptions')"
      ltr
    >
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2 items-end">
        <div
          v-if="ruleData.tls_record_fragment != undefined"
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.tls_record_fragment"
          :aria-label="$t('tls.recordFragment')"
          :class="rowCls"
          @click="ruleData.tls_record_fragment = !ruleData.tls_record_fragment"
          @keydown.enter.prevent="ruleData.tls_record_fragment = !ruleData.tls_record_fragment"
          @keydown.space.prevent="ruleData.tls_record_fragment = !ruleData.tls_record_fragment"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.recordFragment') }}</span>
          <ToggleSwitch :model-value="!!ruleData.tls_record_fragment" :label="$t('tls.recordFragment')" @update:model-value="ruleData.tls_record_fragment = $event" />
        </div>
        <div
          v-if="tlsFragment.on"
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.tls_fragment"
          :aria-label="$t('tls.fragment')"
          :class="rowCls"
          @click="ruleData.tls_fragment = !ruleData.tls_fragment"
          @keydown.enter.prevent="ruleData.tls_fragment = !ruleData.tls_fragment"
          @keydown.space.prevent="ruleData.tls_fragment = !ruleData.tls_fragment"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('tls.fragment') }}</span>
          <ToggleSwitch :model-value="!!ruleData.tls_fragment" :label="$t('tls.fragment')" @update:model-value="ruleData.tls_fragment = $event" />
        </div>
        <label v-if="tlsFragment.on" for="rule-tls-fragment-delay" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('tls.fragmentDelay') }}</span>
          <input
            id="rule-tls-fragment-delay"
            v-model="ruleData.tls_fragment_fallback_delay"
            type="text"
            dir="ltr"
            placeholder="500ms"
            :class="fieldCls"
          >
        </label>
        <label v-if="tlsSpoof.on" for="rule-tls-spoof" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('tls.spoof') }}</span>
          <input
            id="rule-tls-spoof"
            v-model="ruleData.tls_spoof"
            type="text"
            dir="ltr"
            placeholder="example.com"
            :class="fieldCls"
          >
        </label>
        <label v-if="tlsSpoof.on" for="rule-tls-spoof-method" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('tls.spoofMethod') }}</span>
          <select
            id="rule-tls-spoof-method"
            :value="ruleData.tls_spoof_method ?? ''"
            dir="ltr"
            data-digits="latin"
            :class="fieldCls"
            @change="setSpoofMethod(($event.target as HTMLSelectElement).value)"
          >
            <option value="">-</option>
            <option v-for="m in spoofMethods" :key="m.value" :value="m.value">{{ m.title }}</option>
          </select>
        </label>
      </div>
      <div class="flex justify-end">
        <OptionsMenu
          :label="$t('rule.tlsOptions')"
          :options="tlsMenu"
        />
      </div>
    </FormSection>

    <!-- Reject -->
    <FormSection v-if="ruleData.action == 'reject'" icon="block" title="Reject" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <label for="rule-method" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.method') }}</span>
          <select
            id="rule-method"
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

    <!-- Sniff -->
    <FormSection v-if="ruleData.action == 'sniff'" icon="search" title="Sniff" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <MultiSelect
          :model-value="ruleData.sniffer ?? []"
          :items="sniffers"
          :label="$t('rule.sniffer')"
          @update:model-value="ruleData.sniffer = $event as string[]"
        />
        <label for="rule-timeout" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.timeout') }}</span>
          <input
            id="rule-timeout"
            v-model="ruleData.timeout"
            type="text"
            dir="ltr"
            :class="fieldCls"
          >
        </label>
      </div>
    </FormSection>

    <!-- Resolve -->
    <FormSection v-if="ruleData.action == 'resolve'" icon="dns" title="Resolve" ltr>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-end">
        <label for="rule-strategy" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.strategy') }}</span>
          <select
            id="rule-strategy"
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
        <label for="rule-server" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.server') }}</span>
          <input
            id="rule-server"
            v-model="ruleData.server"
            type="text"
            dir="ltr"
            :class="fieldCls"
          >
        </label>
        <label v-if="ruleData.timeout != undefined" for="rule-resolve-timeout" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('rule.timeout') }}</span>
          <input
            id="rule-resolve-timeout"
            v-model="ruleData.timeout"
            type="text"
            dir="ltr"
            placeholder="10s"
            :class="fieldCls"
          >
        </label>
        <label v-if="ruleData.rewrite_ttl != undefined" for="rule-resolve-rewrite-ttl" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.rewriteTtl') }}</span>
          <input
            id="rule-resolve-rewrite-ttl"
            v-model.number="ruleData.rewrite_ttl"
            type="number"
            min="0"
            dir="ltr"
            :class="fieldCls + ' tabular-nums'"
          >
        </label>
        <label v-if="ruleData.client_subnet != undefined" for="rule-resolve-client-subnet" class="flex flex-col gap-1">
          <span :class="labelCls">{{ $t('dns.rule.action.clientSubnet') }}</span>
          <input
            id="rule-resolve-client-subnet"
            v-model="ruleData.client_subnet"
            type="text"
            dir="ltr"
            placeholder="1.0.0.1/24"
            :class="fieldCls"
          >
        </label>
        <div
          v-if="ruleData.disable_cache != undefined"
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
        <div
          v-if="ruleData.disable_optimistic_cache != undefined"
          role="switch"
          tabindex="0"
          :aria-checked="!!ruleData.disable_optimistic_cache"
          :aria-label="$t('dns.disableOptimistic')"
          :class="rowCls"
          @click="ruleData.disable_optimistic_cache = !ruleData.disable_optimistic_cache"
          @keydown.enter.prevent="ruleData.disable_optimistic_cache = !ruleData.disable_optimistic_cache"
          @keydown.space.prevent="ruleData.disable_optimistic_cache = !ruleData.disable_optimistic_cache"
        >
          <span class="min-w-0 font-body text-label-sm text-light-on-surface dark:text-dark-on-surface">{{ $t('dns.disableOptimistic') }}</span>
          <ToggleSwitch :model-value="!!ruleData.disable_optimistic_cache" :label="$t('dns.disableOptimistic')" @update:model-value="ruleData.disable_optimistic_cache = $event" />
        </div>
      </div>
      <div class="flex justify-end">
        <OptionsMenu
          :label="$t('rule.resolveOptions')"
          :options="resolveMenu"
        />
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
import FormSection from '@/components/FormSection.vue'
import MultiSelect from '@/components/MultiSelect.vue'
import ToggleSwitch from '@/components/ToggleSwitch.vue'
import JsonEdit from '@/components/JsonEdit.vue'
import OptionsMenu from '@/components/OptionsMenu.vue'
import { FormOption, fieldOption } from '@/plugins/formOptions'
import { rule, actionKeys } from '@/types/rules'
import RuleOptions from '@/components/Rule.vue'
import { ROUTE_RULE_DOC } from '@/plugins/docs'
import { spoofMethods } from '@/types/tls'
import { hiddenOptions } from '@/plugins/ruleOptions'

// The form assembles a rule field by field and also addresses fields by key
// name at runtime, so it carries an index signature alongside what it reads.
interface RuleFields {
  type?: string
  mode?: string
  rules?: rule[]
  invert?: boolean
  action?: string
  outbound?: string
  override_address?: string
  override_port?: number
  udp_disable_domain_unmapping?: boolean
  udp_connect?: boolean
  udp_timeout?: string
  sniffer?: string[]
  timeout?: string
  method?: string
  no_drop?: boolean
  server?: string
  strategy?: string
  rewrite_ttl?: number
  client_subnet?: string
  disable_cache?: boolean
  disable_optimistic_cache?: boolean
  tls_fragment?: boolean
  tls_fragment_fallback_delay?: string
  tls_record_fragment?: boolean
  tls_spoof?: string
  tls_spoof_method?: string
  [key: string]: unknown
}

// The form's own state always has the core fields; a rule being assembled
// for saving starts empty and fills in as the action is inspected.
// `action` and `invert` stay optional: when an existing simple rule is
// loaded they are copied in field by field, so they are absent for a moment.
type RuleDraft = RuleFields & { type: string, mode: string, rules: rule[] }

// Taken by both the route and the route-options action.
const tlsInputs = ['tls_fragment', 'tls_fragment_fallback_delay', 'tls_record_fragment', 'tls_spoof', 'tls_spoof_method']

// What the form has an input for, by action.
const inputs: Record<string, string[]> = {
  'route': ['outbound', ...tlsInputs],
  'route-options': ['override_address', 'override_port', 'udp_disable_domain_unmapping', 'udp_connect', 'udp_timeout', ...tlsInputs],
  'reject': ['method', 'no_drop'],
  'sniff': ['sniffer', 'timeout'],
  'resolve': ['strategy', 'server', 'timeout', 'rewrite_ttl', 'client_subnet', 'disable_cache', 'disable_optimistic_cache'],
}

export default {
  components: { CompactModal, FormSection, MultiSelect, ToggleSwitch, JsonEdit, OptionsMenu, RuleOptions },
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
    outTags: { type: Array as PropType<string[]>, default: () => [] },
    rsTags: { type: Array as PropType<string[]>, default: () => [] },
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
      ruleData: <RuleDraft>{
        type: 'logical',
        mode: 'and',
        rules: <rule[]>[{}],
        invert: false,
        action: 'route',
        outbound: 'direct',
      },
      actions: [
        { title: 'Route', value: 'route'},
        { title: 'Route Options', value: 'route-options'},
        { title: 'Bypass', value: 'bypass'},
        { title: 'Reject', value: 'reject'},
        { title: 'Hijack DNS', value: 'hijack-dns'},
        { title: 'Sniff', value: 'sniff'},
        { title: 'Resolve', value: 'resolve'}
      ],
      sniffers: [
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
      ],
      strategies: [
        { title: 'Prefer IPv4', value: 'prefer_ipv4' },
        { title: 'Prefer IPv6', value: 'prefer_ipv6' },
        { title: 'IPv4 Only', value: 'ipv4_only' },
        { title: 'IPv6 Only', value: 'ipv6_only' },
      ],
      spoofMethods,
    }
  },
  computed: {
    tlsFragment(): FormOption {
      return fieldOption(this.ruleData, this.$t('tls.fragment'), 'tls_fragment', true, ['tls_fragment_fallback_delay'])
    },
    tlsSpoof(): FormOption {
      return fieldOption(this.ruleData, this.$t('tls.spoof'), 'tls_spoof', '', ['tls_spoof_method'])
    },
    tlsMenu(): FormOption[] {
      return [
        fieldOption(this.ruleData, this.$t('tls.recordFragment'), 'tls_record_fragment', true),
        this.tlsFragment,
        this.tlsSpoof,
      ]
    },
    resolveMenu(): FormOption[] {
      return [
        fieldOption(this.ruleData, this.$t('rule.timeout'), 'timeout', ''),
        fieldOption(this.ruleData, this.$t('dns.rule.action.rewriteTtl'), 'rewrite_ttl', 0),
        fieldOption(this.ruleData, this.$t('dns.rule.action.clientSubnet'), 'client_subnet', ''),
        fieldOption(this.ruleData, this.$t('dns.disableCache'), 'disable_cache', true),
        fieldOption(this.ruleData, this.$t('dns.disableOptimistic'), 'disable_optimistic_cache', true),
      ]
    },
    logical: {
      get() { return this.ruleData.type == 'logical' },
      set(v:boolean) {
        this.ruleData.type = v? 'logical' : 'simple'
      }
    },
    docUrl(): string {
      return ROUTE_RULE_DOC
    },
    summary(): string {
      const mode = this.ruleData.type == 'logical' ? 'logical' : 'simple'
      return `${mode} · ${this.ruleData.action ?? '-'}`
    }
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
          rules: <rule[]>[{}],
        }
        Object.keys(newData).forEach(key => {
          if (actionKeys.includes(key)) {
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
        this.ruleData = <RuleDraft>{
            type: 'simple',
            mode: 'and',
            rules: <rule[]>[{}],
            invert: false,
            action: 'route',
            outbound: this.$props.outTags[0]?? 'direct',
          }
        this.ruleName = ''
        this.title = 'add'
      }
    },
    setMethod(value: string) {
      if (value.length > 0) {
        this.ruleData.method = value
      } else {
        delete this.ruleData.method
      }
    },
    setStrategy(value: string) {
      if (value.length > 0) {
        this.ruleData.strategy = value
      } else {
        delete this.ruleData.strategy
      }
    },
    setSpoofMethod(value: string) {
      if (value.length > 0) {
        this.ruleData.tls_spoof_method = value
      } else {
        delete this.ruleData.tls_spoof_method
      }
    },
    closeModal() {
      this.updateData() // reset
      this.$emit('close')
    },
    tlsOptions(): RuleFields {
      const data = this.ruleData
      return {
        tls_fragment: data.tls_fragment ? true : undefined,
        tls_fragment_fallback_delay: data.tls_fragment_fallback_delay || undefined,
        tls_record_fragment: data.tls_record_fragment ? true : undefined,
        tls_spoof: data.tls_spoof || undefined,
        // sing-box refuses the method on its own
        tls_spoof_method: data.tls_spoof ? data.tls_spoof_method || undefined : undefined,
      }
    },
    buildRule(): RuleFields {
      let newRule: RuleFields = {
        action: this.ruleData.action,
        invert: this.ruleData.invert? this.ruleData.invert : undefined,
      }

      // Filter action data
      switch (newRule.action){
        case 'route':
          newRule.outbound = this.ruleData.outbound
          Object.assign(newRule, this.tlsOptions())
          break
        case 'route-options':
          newRule.override_address = (this.ruleData.override_address?.length ?? 0) > 0 ? this.ruleData.override_address : undefined
          newRule.override_port = (this.ruleData.override_port ?? 0) > 0 ? this.ruleData.override_port : undefined
          newRule.udp_disable_domain_unmapping = this.ruleData.udp_disable_domain_unmapping? true : undefined
          newRule.udp_connect = this.ruleData.udp_connect? true : undefined
          Object.assign(newRule, this.tlsOptions())
          newRule.udp_timeout = (this.ruleData.udp_timeout?.length ?? 0) > 0 ? this.ruleData.udp_timeout : undefined
          break
        case 'reject':
          newRule.method = (this.ruleData.method?.length ?? 0) > 0 ? this.ruleData.method : undefined
          newRule.no_drop = this.ruleData.no_drop? true : undefined
          break
        case 'sniff':
          newRule.sniffer = (this.ruleData.sniffer?.length ?? 0) > 0 ? this.ruleData.sniffer : undefined
          newRule.timeout = (this.ruleData.timeout?.length ?? 0) > 0 ? this.ruleData.timeout : undefined
          break
        case 'resolve':
          newRule.strategy = (this.ruleData.strategy?.length ?? 0) > 0 ? this.ruleData.strategy : undefined
          newRule.server = (this.ruleData.server?.length ?? 0) > 0 ? this.ruleData.server : undefined
          newRule.timeout = this.ruleData.timeout || undefined
          newRule.rewrite_ttl = this.ruleData.rewrite_ttl === 0 || (this.ruleData.rewrite_ttl ?? 0) > 0 ? this.ruleData.rewrite_ttl : undefined
          newRule.client_subnet = this.ruleData.client_subnet || undefined
          newRule.disable_cache = this.ruleData.disable_cache ? true : undefined
          newRule.disable_optimistic_cache = this.ruleData.disable_optimistic_cache ? true : undefined
          break
      }

      newRule = { ...hiddenOptions(this.stored, newRule.action, actionKeys, inputs), ...newRule }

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
