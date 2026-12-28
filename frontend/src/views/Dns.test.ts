import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Dns from './Dns.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const baseConfig = () => ({
  dns: {
    final: 'google',
    strategy: 'ipv4_only',
    cache_capacity: 4096,
    disable_cache: false,
    disable_expire: true,
    reverse_mapping: true,
    client_subnet: '1.0.0.1/24',
  },
  route: { rule_set: [{ type: 'remote', tag: 'geosite-ir', format: 'binary' }] },
})

const baseServers = () => [
  { id: 1, tag: 'google', type: 'tls', server: '8.8.8.8', server_port: 853, tls: { enabled: true }, stamp: 's1' },
  { id: 2, tag: 'local', type: 'local', stamp: 's2' },
]

const baseRules = () => [
  { id: 1, name: '', enable: true, stamp: 'r1', rule: { action: 'route', server: 'google' } },
  {
    id: 2,
    name: '',
    enable: true,
    stamp: 'r2',
    rule: {
      type: 'logical',
      mode: 'and',
      rules: [{ domain: ['example.com'] }, { query_type: ['A'] }],
      action: 'reject',
      invert: true,
    },
  },
]

let nextServerId = 3
let nextRuleId = 3

// A small stand-in for the server: rows and rules are saved one at a time and
// the answer carries the list as the server now holds it.
const installSaveMock = () => {
  vi.mocked(HttpUtils.post).mockImplementation(async (_path, body) => {
    const form = body as { object: string, action: string, data: string }
    const payload = JSON.parse(form.data)
    if (form.object === 'dnsservers') {
      let list = [...Data().dnsServers]
      if (form.action === 'new') list.push({ ...payload, id: nextServerId++, stamp: 's-new' })
      else if (form.action === 'edit') {
        const at = list.findIndex(s => s.id == payload.id)
        if (at >= 0) list[at] = { ...payload }
      } else if (form.action === 'del') {
        list = list.filter(s => s.tag != payload)
      }
      return { success: true, msg: '', obj: { dnsservers: list, time: 1700000001 } } as never
    }
    if (form.object === 'dnsrules') {
      let list = [...Data().dnsRules]
      if (form.action === 'new') list.push({ ...payload, enable: payload.enable ?? true, id: nextRuleId++, stamp: 'r-new' })
      else if (form.action === 'edit') {
        const at = list.findIndex(r => r.id == payload.id)
        if (at >= 0) list[at] = { ...list[at], ...payload, enable: payload.enable ?? list[at].enable, id: payload.id, stamp: 'r-new' }
      } else if (form.action === 'del') {
        list = list.filter(r => r.id != payload.id)
      } else if (form.action === 'sort') {
        const byId = new Map(list.map(r => [r.id, r]))
        list = (payload.ids as number[]).map(id => byId.get(id)).filter((r): r is NonNullable<typeof r> => r != undefined)
      }
      return { success: true, msg: '', obj: { dnsrules: list, time: 1700000001 } } as never
    }
    if (form.object === 'config') {
      return { success: true, msg: '', obj: { config: payload, time: 1700000001 } } as never
    }
    return { success: true, msg: '', obj: {} } as never
  })
}

const mountPage = async () => {
  setActivePinia(createPinia())
  nextServerId = 3
  nextRuleId = 3
  Data().setNewData({
    time: 1700000000,
    config: baseConfig(),
    dnsservers: baseServers(),
    dnsrules: baseRules(),
    endpoints: [],
    services: [],
    inbounds: [{ id: 1, tag: 'in-1' }],
    clients: [],
  } as never)
  installSaveMock()
  const page = mount(Dns, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
  await flushPromises()
  return page
}

const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

describe('dns page', () => {
  beforeEach(() => {
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('shows compact toolbar, summary, general settings and both bento columns', async () => {
    const page = await mountPage()
    const text = page.text()

    expect(text).toContain(t('dns.addShort'))
    expect(text).toContain(t('dns.addRuleShort'))
    expect(text).toContain(t('actions.save'))
    expect(text).toContain(t('dns.generalHint'))

    // Summary strip
    expect(text).toContain(t('dns.final'))
    expect(text).toContain('google')
    expect(text).toContain(t('dns.domainStrategy'))
    expect(text).toContain('ipv4_only')
    expect(text).toContain(t('dns.summaryCache'))
    expect(text).toContain('4096')
    expect(text).toContain(t('dns.serverCount', { count: 2 }))

    // General fields reflect the config
    expect((page.find('#dns-final-server').element as HTMLSelectElement).value).toBe('google')
    expect((page.find('#dns-strategy').element as HTMLSelectElement).value).toBe('ipv4_only')
    expect((page.find('#dns-subnet').element as HTMLInputElement).value).toBe('1.0.0.1/24')
    expect((page.find('#dns-cache-cap').element as HTMLInputElement).value).toBe('4096')
    const checks = page.findAll('input.sui-checkbox')
    expect(checks.map(c => (c.element as HTMLInputElement).checked)).toEqual([false, true, true])

    // Server cards
    expect(page.findAll('.dns-server-card')).toHaveLength(2)
    const google = page.find('[data-dns-server="google"]')
    expect(google.exists()).toBe(true)
    expect(google.text()).toContain('google')
    expect(google.text()).toContain('tls')
    expect(google.text()).toContain('8.8.8.8')
    expect(google.text()).toContain('853')
    expect(google.text()).toContain('DoT')
    expect(google.text()).toContain(t('enable'))
    expect(google.text()).toContain('tls://8.8.8.8:853')
    expect(google.find('button[aria-label="' + t('actions.edit') + ' google"]').exists()).toBe(true)
    expect(google.find('button[aria-label="' + t('actions.del') + ' google"]').exists()).toBe(true)
    const local = page.find('[data-dns-server="local"]')
    expect(local.text()).toContain('Local')
    expect(local.text()).toContain('-')

    // DNS rule cards
    expect(page.findAll('.dns-rule-card')).toHaveLength(2)
    const ruleCards = page.findAll('.dns-rule-card')
    expect(ruleCards[0].text()).toContain(t('dns.rule.title') + ' 1')
    expect(ruleCards[0].text()).toContain(t('rule.simple'))
    expect(ruleCards[0].text()).toContain('route')
    expect(ruleCards[0].text()).toContain('google')
    expect(ruleCards[1].text()).toContain(t('dns.rule.title') + ' 2')
    expect(ruleCards[1].text()).toContain(t('rule.logical') + ' (and)')
    expect(ruleCards[1].text()).toContain('reject')
    expect(ruleCards[1].text()).toContain(t('yes'))
    expect(ruleCards[1].text()).toContain('2')
    // Rule conditions are summarised on the tile
    expect(ruleCards[1].text()).toContain('domain: example.com')
    expect(ruleCards[1].text()).toContain('query_type: A')
    expect(page.find('button[aria-label="' + t('actions.edit') + ' 1"]').exists()).toBe(true)
    expect(page.find('button[aria-label="' + t('actions.del') + ' 1"]').exists()).toBe(true)

    // Starts saved
    const saveBtn = page.findAll('button').find(b => b.text().includes(t('actions.save')))!
    expect(saveBtn.attributes('disabled')).toBeDefined()

    page.unmount()
  })

  it('searches servers and rules, keeping their original numbers', async () => {
    const page = await mountPage()
    const search = page.find('#dns-search')

    await search.setValue('8.8.8.8')
    expect(page.findAll('.dns-server-card')).toHaveLength(1)
    expect(page.find('[data-dns-server="google"]').exists()).toBe(true)
    expect(page.findAll('.dns-rule-card')).toHaveLength(0)

    await search.setValue('google')
    expect(page.findAll('.dns-server-card')).toHaveLength(1)
    expect(page.findAll('.dns-rule-card')).toHaveLength(1)
    expect(page.findAll('.dns-rule-card')[0].text()).toContain(t('dns.rule.title') + ' 1')

    await search.setValue('reject')
    expect(page.findAll('.dns-server-card')).toHaveLength(0)
    expect(page.findAll('.dns-rule-card')).toHaveLength(1)
    expect(page.findAll('.dns-rule-card')[0].text()).toContain(t('dns.rule.title') + ' 2')

    await search.setValue('nothing-matches')
    expect(page.findAll('.dns-server-card')).toHaveLength(0)
    expect(page.findAll('.dns-rule-card')).toHaveLength(0)

    await search.setValue('')
    expect(page.findAll('.dns-server-card')).toHaveLength(2)
    expect(page.findAll('.dns-rule-card')).toHaveLength(2)

    page.unmount()
  })

  it('edits general DNS settings and saves the config once dirty', async () => {
    const page = await mountPage()
    const dns = () => (Data().config as unknown as { dns: Record<string, unknown> }).dns
    const saveBtn = () => page.findAll('button').find(b => b.text().includes(t('actions.save')))!

    expect(saveBtn().attributes('disabled')).toBeDefined()

    const checks = page.findAll('input.sui-checkbox')
    await checks[0].setValue(true)
    expect(dns().disable_cache).toBe(true)
    await checks[1].setValue(false)
    expect(dns().disable_expire).toBe(false)
    await checks[2].setValue(false)
    expect(dns().reverse_mapping).toBe(false)
    expect(saveBtn().attributes('disabled')).toBeUndefined()

    await page.find('#dns-final-server').setValue('local')
    expect(dns().final).toBe('local')
    await page.find('#dns-final-server').setValue('')
    expect(dns().final).toBeUndefined()
    await page.find('#dns-final-server').setValue('google')

    await page.find('#dns-strategy').setValue('prefer_ipv4')
    expect(dns().strategy).toBe('prefer_ipv4')
    await page.find('#dns-strategy').setValue('')
    expect(dns().strategy).toBeUndefined()

    await page.find('#dns-subnet').setValue('9.9.9.9/32')
    expect(dns().client_subnet).toBe('9.9.9.9/32')
    await page.find('#dns-subnet').setValue('')
    expect(dns().client_subnet).toBeUndefined()

    await page.find('#dns-cache-cap').setValue('2048')
    expect(dns().cache_capacity).toBe(2048)
    expect(page.text()).toContain('2048')
    await page.find('#dns-cache-cap').setValue('')
    expect(dns().cache_capacity).toBeUndefined()

    await saveBtn().trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'config', action: 'set' })
    expect(JSON.parse(form.data).dns.final).toBe('google')
    expect(saveBtn().attributes('disabled')).toBeDefined()

    page.unmount()
  })

  it('reorders, drags and deletes DNS rules', async () => {
    const page = await mountPage()
    const actions = () => Data().dnsRules.map(r => (r.rule as { action?: string }).action)

    // Move the second rule up.
    await page.findAll('button[aria-label="' + t('actions.moveUp') + '"]')[1].trigger('click')
    await flushPromises()
    expect(actions()).toEqual(['reject', 'route'])
    expect(page.findAll('.dns-rule-card')[0].text()).toContain('reject')
    expect(page.findAll('.dns-rule-card')[1].text()).toContain('route')

    // Drag the first rule onto the last slot.
    const cards = page.findAll('.dns-rule-card')
    await cards[0].trigger('dragstart')
    await cards[1].trigger('drop')
    await flushPromises()
    expect(actions()).toEqual(['route', 'reject'])

    // Delete the second rule through the confirm dialog.
    await page.find('button[aria-label="' + t('actions.del') + ' 2"]').trigger('click')
    const dialog = page.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.text()).toContain(t('confirm'))
    await dialog.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()
    expect(actions()).toEqual(['route'])
    expect(page.findAll('.dns-rule-card')).toHaveLength(1)
    expect(page.text()).toContain(t('dns.ruleCount', { count: 1 }))

    page.unmount()
  })

  it('turns a DNS rule off and on again, leaving the rest of it as it is', async () => {
    const page = await mountPage()
    const toggle = () => page.findAll('.dns-rule-card')[1].find('button[role="switch"][aria-label="' + t('enable') + '"]')

    expect(toggle().attributes('aria-checked')).toBe('true')
    await toggle().trigger('click')
    await flushPromises()

    const form = vi.mocked(HttpUtils.post).mock.calls[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'dnsrules', action: 'edit' })
    expect(JSON.parse(form.data)).toMatchObject({
      id: 2, stamp: 'r2', enable: false, rule: { type: 'logical', mode: 'and', action: 'reject', invert: true },
    })
    expect(Data().dnsRules[1].enable).toBe(false)
    expect(page.findAll('.dns-rule-card')[1].classes()).toContain('opacity-60')
    expect(toggle().attributes('aria-checked')).toBe('false')

    await toggle().trigger('click')
    await flushPromises()
    const second = vi.mocked(HttpUtils.post).mock.calls[1][1] as { data: string }
    expect(JSON.parse(second.data)).toMatchObject({ id: 2, enable: true })
    expect(Data().dnsRules[1].enable).toBe(true)

    page.unmount()
  })

  it('adds, edits and deletes DNS servers through the compact modal', async () => {
    const page = await mountPage()
    const modal = () => page.find('[role="dialog"]')
    const servers = () => Data().dnsServers

    // Add a TLS server.
    await page.findAll('button').find(b => b.text().includes(t('dns.addShort')))!.trigger('click')
    await flushPromises()
    expect(modal().exists()).toBe(true)
    expect(modal().text()).toContain(t('actions.add') + ' ' + t('objects.dnsserver'))
    const typeSelect = modal().find('select')
    expect([...typeSelect.findAll('option')].map(o => o.text())).toContain('TLS (DoT)')
    await typeSelect.setValue('tls')
    await modal().find('input[placeholder="dns-..."]').setValue('cloudflare')
    await modal().find('input[placeholder="1.1.1.1"]').setValue('1.1.1.1')
    expect((modal().find('input[type="number"]').element as HTMLInputElement).value).toBe('853')
    await modal().findAll('footer button').find(b => b.text().includes(t('actions.add')))!.trigger('click')
    await flushPromises()
    expect(modal().exists()).toBe(false)
    expect(servers()).toHaveLength(3)
    const added = page.find('[data-dns-server="cloudflare"]')
    expect(added.exists()).toBe(true)
    expect(added.text()).toContain('DoT')
    expect(added.text()).toContain('1.1.1.1')
    expect(added.text()).toContain('853')
    expect(page.text()).toContain(t('dns.serverCount', { count: 3 }))

    // Edit google: switching to https resets to its defaults and shows the new fields.
    await page.find('button[aria-label="' + t('actions.edit') + ' google"]').trigger('click')
    await flushPromises()
    expect((modal().find('input[placeholder="dns-..."]').element as HTMLInputElement).value).toBe('google')
    expect((modal().find('input[placeholder="1.1.1.1"]').element as HTMLInputElement).value).toBe('8.8.8.8')
    await modal().find('select').setValue('https')
    expect((modal().find('input[placeholder="1.1.1.1"]').element as HTMLInputElement).value).toBe('')
    expect((modal().find('input[type="number"]').element as HTMLInputElement).value).toBe('443')
    await modal().find('input[placeholder="1.1.1.1"]').setValue('1.0.0.1')
    await modal().findAll('footer button').find(b => b.text().includes(t('actions.save')))!.trigger('click')
    await flushPromises()
    const edited = page.find('[data-dns-server="google"]')
    expect(edited.text()).toContain('https')
    expect(edited.text()).toContain('DoH')
    expect(edited.text()).toContain('1.0.0.1')
    expect(edited.text()).toContain('443')

    // Delete the local server.
    await page.find('button[aria-label="' + t('actions.del') + ' local"]').trigger('click')
    const confirm = page.find('[role="dialog"]')
    expect(confirm.text()).toContain('local')
    await confirm.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()
    expect(page.find('[data-dns-server="local"]').exists()).toBe(false)
    expect(servers()).toHaveLength(2)

    page.unmount()
  })

  it('keeps the hosts editor working from the compact server modal', async () => {
    const page = await mountPage()

    await page.findAll('button').find(b => b.text().includes(t('dns.addShort')))!.trigger('click')
    await flushPromises()
    const dialog = page.find('[role="dialog"]')
    await dialog.find('select').setValue('hosts')
    await dialog.find('input[placeholder="dns-..."]').setValue('hosts-test')
    expect(dialog.text()).toContain('Predefined')

    await dialog.find('button[aria-label="' + t('actions.add') + '"]').trigger('click')
    expect((dialog.find('input[placeholder="localhost"]').element as HTMLInputElement).value).toBe('localhost')
    expect((dialog.find('input[placeholder="127.0.0.1,::1"]').element as HTMLInputElement).value).toBe('127.0.0.1,::1')
    await dialog.findAll('footer button').find(b => b.text().includes(t('actions.add')))!.trigger('click')
    await flushPromises()

    const saved = Data().dnsServers[2] as unknown as Record<string, unknown>
    expect(saved).toMatchObject({
      type: 'hosts',
      tag: 'hosts-test',
      path: ['/etc/hosts'],
      predefined: { localhost: ['127.0.0.1', '::1'] },
    })
    expect(page.find('[data-dns-server="hosts-test"]').exists()).toBe(true)

    page.unmount()
  })

  it('adds and toggles actions in the DNS rule modal', async () => {
    const page = await mountPage()
    const rules = () => Data().dnsRules.map(r => r.rule as Record<string, unknown>)

    await page.findAll('button').find(b => b.text().includes(t('dns.addRuleShort')))!.trigger('click')
    await flushPromises()
    const dialog = () => page.find('[role="dialog"]')
    expect(dialog().text()).toContain(t('rule.conditions'))

    // Adding a rule with the default route action uses the first server.
    await dialog().findAll('footer button').find(b => b.text().includes(t('actions.add')))!.trigger('click')
    await flushPromises()
    expect(rules()).toHaveLength(3)
    expect(rules()[2]).toMatchObject({ action: 'route', server: 'google' })
    expect(page.findAll('.dns-rule-card')[2].text()).toContain('route')

    // A simple rule with the reject action writes its own fields.
    await page.findAll('button').find(b => b.text().includes(t('dns.addRuleShort')))!.trigger('click')
    await flushPromises()
    const actionSelect = dialog().findAll('select').find(s => [...s.findAll('option')].some(o => o.text() == t('dns.rule.action.reject')))!
    await actionSelect.setValue('reject')
    expect(dialog().text()).toContain(t('rule.noDrop'))
    await dialog().findAll('footer button').find(b => b.text().includes(t('actions.add')))!.trigger('click')
    await flushPromises()
    expect(rules()).toHaveLength(4)
    expect(rules()[3]).toMatchObject({ action: 'reject' })
    expect(rules()[3].method).toBeUndefined()

    page.unmount()
  })

  it('stays saved on open when the dns block has no lists yet', async () => {
    setActivePinia(createPinia())
    Data().setNewData({
      time: 1700000000,
      config: { dns: { final: 'google' } },
      dnsservers: [],
      dnsrules: [],
      endpoints: [],
      services: [],
      inbounds: [],
      clients: [],
    } as never)
    const page = mount(Dns, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    expect(page.text()).toContain(t('dns.none'))
    expect(page.text()).toContain(t('dns.rule.none'))
    const saveBtn = page.findAll('button').find(b => b.text().includes(t('actions.save')))!
    expect(saveBtn.attributes('disabled')).toBeDefined()

    page.unmount()
  })
})
