import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { i18n } from '@/locales'
import type { dnsRule } from '@/types/dns'
import ChipsInput from './ChipsInput.vue'
import MultiSelect from './MultiSelect.vue'
import DnsRule from './DnsRule.vue'

const mountForm = (rule: Record<string, unknown>) => {
  const data = reactive(rule)
  const wrapper = mount(DnsRule, {
    props: { rule: data as unknown as dnsRule },
    global: { plugins: [i18n] },
  })
  const chips = () => wrapper.findAllComponents(ChipsInput)
    .find(c => c.props('label') === i18n.global.t('dns.rule.queryType'))
  const select = () => wrapper.findAllComponents(MultiSelect)
    .find(c => c.props('label') === i18n.global.t('network'))
  const clashMode = () => wrapper.find('#dns-rule-clash-mode').exists() ? wrapper.find('#dns-rule-clash-mode') : undefined
  return { data, chips, select, clashMode }
}

describe('DNS rule conditions', () => {
  it('shows a single query type and stores names in upper case and numbers as numbers', () => {
    const { data, chips } = mountForm({ query_type: 'AAAA' })
    const types = chips()!
    expect(types.props('modelValue')).toEqual(['AAAA'])
    types.vm.$emit('update:modelValue', ['AAAA', 'https', '65280', ' '])
    expect(data.query_type).toEqual(['AAAA', 'HTTPS', 65280])
  })

  it('shows a single network', () => {
    expect(mountForm({ network: 'udp' }).select()!.props('modelValue')).toEqual(['udp'])
  })

  it('leaves the conditions out until they are switched on', () => {
    const { chips, select, clashMode } = mountForm({})
    expect(chips()).toBeUndefined()
    expect(select()).toBeUndefined()
    expect(clashMode()).toBeUndefined()
  })
})
