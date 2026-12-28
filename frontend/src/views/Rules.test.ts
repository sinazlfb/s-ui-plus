import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import type { LoadedData } from '@/store/modules/data'
import Rules from './Rules.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const baseConfig = () => ({
  route: {
    rule_set: [
      { type: 'remote', tag: 'geosite-ir', format: 'binary', url: 'https://example.com/geo.srs', update_interval: '1d' },
    ],
    final: 'direct',
    default_domain_resolver: 'google',
    auto_detect_interface: true,
  },
  http_clients: [{ tag: 'hc-cdn' }],
})

const baseRules = () => [
  { id: 1, name: '', enable: true, stamp: 'a', rule: { action: 'sniff' } },
  { id: 2, name: '', enable: true, stamp: 'b', rule: { action: 'hijack-dns', inbound: ['in-1'] } },
  {
    id: 3,
    name: '',
    enable: true,
    stamp: 'c',
    rule: {
      type: 'logical',
      mode: 'and',
      rules: [{ domain: ['example.com'] }, { domain_suffix: ['example.org'] }],
      action: 'route',
      outbound: 'proxy',
      invert: true,
    },
  },
]

let nextRuleId = 4

const installSaveMock = () => {
  vi.mocked(HttpUtils.post).mockImplementation(async (_path, body) => {
    const form = body as { object: string, action: string, data: string }
    const payload = JSON.parse(form.data)
    if (form.object === 'rules') {
      let list = [...Data().rules]
      if (form.action === 'new') list.push({ id: nextRuleId++, stamp: 'new', name: payload.name ?? '', rule: payload.rule, enable: payload.enable ?? true })
      else if (form.action === 'edit') {
        const at = list.findIndex(r => r.id == payload.id)
        if (at >= 0) list[at] = { ...list[at], name: payload.name, rule: payload.rule, enable: payload.enable ?? list[at].enable, stamp: 'new' }
      } else if (form.action === 'del') {
        list = list.filter(r => r.id != payload.id)
      } else if (form.action === 'sort') {
        const byId = new Map(list.map(r => [r.id, r]))
        list = (payload.ids as number[]).map(id => byId.get(id)).filter((r): r is NonNullable<typeof r> => r != undefined)
      } else if (form.action === 'import') {
        const added = (payload.rules as { name: string, rule: Record<string, unknown> }[]).map((r, i) => ({
          id: 100 + i, stamp: 'i', name: r.name, enable: true, rule: r.rule,
        }))
        list = payload.mode === 'replace' ? added : [...list, ...added]
        const config = structuredClone(Data().config) as unknown as { route: Record<string, unknown> }
        config.route = { ...config.route, rule_set: payload.rule_set }
        if (payload.final) config.route.final = payload.final
        return { success: true, msg: '', obj: { rules: list, config, time: 1700000001 } } as never
      }
      return { success: true, msg: '', obj: { rules: list, time: 1700000001 } } as never
    }
    if (form.object === 'config') {
      return { success: true, msg: '', obj: { config: payload, time: 1700000001 } } as never
    }
    return { success: true, msg: '', obj: {} } as never
  })
}

const mountPage = async () => {
  setActivePinia(createPinia())
  nextRuleId = 4
  Data().setNewData({
    time: 1700000000,
    config: baseConfig(),
    rules: baseRules(),
    dnsservers: [{ id: 1, tag: 'google', type: 'local', stamp: 'd1' }],
    dnsrules: [],
    outbounds: [
      { id: 1, type: 'direct', tag: 'direct' },
      { id: 2, type: 'socks', tag: 'proxy', server: '127.0.0.1', server_port: 1080 },
    ],
    endpoints: [],
    inbounds: [{ id: 1, tag: 'in-1' }],
    clients: [],
  } as never)
  installSaveMock()
  const page = mount(Rules, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
  await flushPromises()
  return page
}

const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

describe('rules page', () => {
  beforeEach(() => {
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('shows compact toolbar, summary, routing card, rule sets strip and rule tiles', async () => {
    const page = await mountPage()
    const text = page.text()

    expect(text).toContain(t('rule.add'))
    expect(text).toContain(t('ruleset.add'))
    expect(text).toContain(t('rule.tools'))
    expect(text).toContain(t('rule.generalRouting'))

    // Summary strip
    expect(text).toContain(t('basic.routing.defaultOut'))
    expect(text).toContain(t('basic.routing.defaultDns'))
    expect(text).toContain('direct')
    expect(text).toContain('google')
    expect(text).toContain(t('rule.rulesetCount', { count: 1 }))
    expect(text).toContain(t('rule.count', { count: 3 }))

    // Routing fields are bound to the config
    expect((page.find('#routing-default-out').element as HTMLSelectElement).value).toBe('direct')
    expect((page.find('#routing-default-dns').element as HTMLSelectElement).value).toBe('google')
    expect((page.find('#routing-mark').element as HTMLInputElement).value).toBe('0')
    expect(page.find('#routing-iface').exists()).toBe(true)
    expect((page.find('#routing-http').element as HTMLSelectElement).value).toBe('')

    // Rule sets strip keeps edit and delete for each chip
    expect(text).toContain('geosite-ir (binary)')
    expect(page.find('button[aria-label="' + t('actions.edit') + ' geosite-ir"]').exists()).toBe(true)
    expect(page.find('button[aria-label="' + t('actions.del') + ' geosite-ir"]').exists()).toBe(true)

    // Rule tiles: original priority, kind, action, outbound, count and invert
    const cards = page.findAll('[data-rule-card]')
    expect(cards).toHaveLength(3)
    expect(cards[0].text()).toContain(t('rule.priority', { n: 1 }))
    expect(cards[0].text()).toContain(t('rule.simple'))
    expect(cards[0].text()).toContain('sniff')
    expect(cards[0].text()).toContain('-')
    expect(cards[1].text()).toContain(t('rule.priority', { n: 2 }))
    expect(cards[1].text()).toContain('hijack-dns')
    expect(cards[2].text()).toContain(t('rule.priority', { n: 3 }))
    expect(cards[2].text()).toContain(t('rule.logical') + ' (and)')
    expect(cards[2].text()).toContain('proxy')
    expect(cards[2].text()).toContain(t('yes'))
    expect(cards[2].text()).toContain('2')
    // Rule conditions are summarised on the tile
    expect(cards[2].text()).toContain('domain: example.com')
    expect(cards[2].text()).toContain('domain_suffix: example.org')

    // Move buttons disable at the ends; edit and delete keep their actions
    expect(cards[0].find('button[aria-label="' + t('actions.moveUp') + ' 1"]').attributes('disabled')).toBeDefined()
    expect(cards[2].find('button[aria-label="' + t('actions.moveDown') + ' 3"]').attributes('disabled')).toBeDefined()
    expect(page.find('button[aria-label="' + t('actions.edit') + ' ' + t('objects.rule') + ' 1"]').exists()).toBe(true)
    expect(page.find('button[aria-label="' + t('actions.del') + ' ' + t('objects.rule') + ' 1"]').exists()).toBe(true)

    // Starts saved
    const saveBtn = page.findAll('button').find(b => b.text().includes(t('actions.save')))!
    expect(saveBtn.attributes('disabled')).toBeDefined()

    page.unmount()
  })

  it('searches rules while keeping their priority numbers and shows the empty state', async () => {
    const page = await mountPage()
    const search = page.find('#rules-search')

    await search.setValue('sniff')
    let cards = page.findAll('[data-rule-card]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain(t('rule.priority', { n: 1 }))
    expect(page.text()).not.toContain('hijack-dns')

    // The third rule is matched by one of its condition values.
    await search.setValue('example.com')
    cards = page.findAll('[data-rule-card]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain(t('rule.priority', { n: 3 }))
    expect(cards[0].text()).toContain('proxy')

    await search.setValue('nothing-matches')
    expect(page.findAll('[data-rule-card]')).toHaveLength(0)
    expect(page.text()).toContain(t('rule.noMatch'))
    expect(page.text()).toContain(t('rule.noMatchHint'))

    await search.setValue('')
    expect(page.findAll('[data-rule-card]')).toHaveLength(3)

    page.unmount()
  })

  it('edits general routing fields and saves the config once dirty', async () => {
    const page = await mountPage()
    const config = () => Data().config as unknown as { route: Record<string, unknown> }
    const saveBtn = () => page.findAll('button').find(b => b.text().includes(t('actions.save')))!

    expect(saveBtn().attributes('disabled')).toBeDefined()

    await page.find('#routing-default-out').setValue('proxy')
    expect(config().route.final).toBe('proxy')
    expect(saveBtn().attributes('disabled')).toBeUndefined()

    await page.find('#routing-default-dns').setValue('')
    expect(config().route.default_domain_resolver).toBeUndefined()
    await page.find('#routing-default-dns').setValue('google')

    await page.find('#routing-iface').setValue('eth0')
    expect(config().route.default_interface).toBe('eth0')
    await page.find('#routing-iface').setValue('')
    expect(config().route.default_interface).toBeUndefined()

    await page.find('#routing-mark').setValue('5')
    expect(config().route.default_mark).toBe(5)
    await page.find('#routing-mark').setValue('0')
    expect(config().route.default_mark).toBeUndefined()

    const autoSwitch = page.find('button[aria-label="' + t('basic.routing.autoBind') + '"]')
    await autoSwitch.trigger('click')
    expect(config().route.auto_detect_interface).toBeUndefined()
    await autoSwitch.trigger('click')
    expect(config().route.auto_detect_interface).toBe(true)

    await page.find('#routing-http').setValue('hc-cdn')
    expect(config().route.default_http_client).toBe('hc-cdn')

    await saveBtn().trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'config', action: 'set' })
    expect(JSON.parse(form.data).route.final).toBe('proxy')
    expect(saveBtn().attributes('disabled')).toBeDefined()

    page.unmount()
  })

  it('reorders, drags and deletes rules', async () => {
    const page = await mountPage()
    const actions = () => Data().rules.map(r => (r.rule as { action?: string }).action)

    // Move the second rule up through the button.
    await page.find('button[aria-label="' + t('actions.moveUp') + ' 2"]').trigger('click')
    await flushPromises()
    expect(actions()).toEqual(['hijack-dns', 'sniff', 'route'])
    expect(page.findAll('[data-rule-card]')[0].text()).toContain('hijack-dns')
    expect(page.findAll('[data-rule-card]')[1].text()).toContain('sniff')

    // Drag the first rule onto the last slot.
    const cards = page.findAll('[data-rule-card]')
    await cards[0].trigger('dragstart')
    await cards[2].trigger('drop')
    await flushPromises()
    expect(actions()).toEqual(['sniff', 'route', 'hijack-dns'])

    // Delete with the confirm dialog.
    await page.find('button[aria-label="' + t('actions.del') + ' ' + t('objects.rule') + ' 2"]').trigger('click')
    const dialog = page.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.text()).toContain(t('confirm'))
    await dialog.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()
    expect(actions()).toEqual(['sniff', 'hijack-dns'])
    expect(page.findAll('[data-rule-card]')).toHaveLength(2)
    expect(page.text()).toContain(t('rule.priority', { n: 2 }))
    expect(page.text()).toContain(t('rule.count', { count: 2 }))

    page.unmount()
  })

  it('turns a rule off and on again, leaving the rest of it as it is', async () => {
    const page = await mountPage()
    const toggle = () => page.findAll('[data-rule-card]')[1].find('button[role="switch"][aria-label="' + t('enable') + '"]')

    expect(toggle().attributes('aria-checked')).toBe('true')
    await toggle().trigger('click')
    await flushPromises()

    const form = vi.mocked(HttpUtils.post).mock.calls[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'rules', action: 'edit' })
    expect(JSON.parse(form.data)).toMatchObject({
      id: 2, stamp: 'b', enable: false, rule: { action: 'hijack-dns', inbound: ['in-1'] },
    })
    expect(Data().rules[1].enable).toBe(false)
    expect(page.findAll('[data-rule-card]')[1].classes()).toContain('opacity-60')
    expect(toggle().attributes('aria-checked')).toBe('false')

    await toggle().trigger('click')
    await flushPromises()
    const second = vi.mocked(HttpUtils.post).mock.calls[1][1] as { data: string }
    expect(JSON.parse(second.data)).toMatchObject({ id: 2, enable: true })
    expect(Data().rules[1].enable).toBe(true)

    page.unmount()
  })

  it('adds, edits and deletes rule sets through the compact modal', async () => {
    const page = await mountPage()
    const modal = () => page.find('[role="dialog"]')

    // Create a local rule set.
    const addBtn = page.findAll('button').find(b => b.text().includes(t('rule.rulesetAdd')))!
    await addBtn.trigger('click')
    await flushPromises()
    expect(modal().exists()).toBe(true)
    await modal().find('input[placeholder="rs-..."]').setValue('geosite-cn')
    await modal().find('select').setValue('local')
    const formatSelect = modal().findAll('select')[1]
    await formatSelect.setValue('source')
    await modal().find('input[placeholder="/etc/sing-box/..."]').setValue('/etc/sing-box/geosite-cn.srs')
    const footerAdd = modal().findAll('footer button').find(b => b.text().includes(t('actions.add')))!
    await footerAdd.trigger('click')
    await flushPromises()
    expect(modal().exists()).toBe(false)
    expect(page.text()).toContain('geosite-cn (source)')
    expect((Data().config as unknown as { route: { rule_set: unknown[] } }).route.rule_set).toHaveLength(2)

    // Edit the remote set: prefilled, switching to local reveals the path and drops remote fields.
    await page.find('button[aria-label="' + t('actions.edit') + ' geosite-ir"]').trigger('click')
    await flushPromises()
    expect((modal().find('input[placeholder="rs-..."]').element as HTMLInputElement).value).toBe('geosite-ir')
    expect((modal().find('select').element as HTMLSelectElement).value).toBe('remote')
    expect((modal().find('input[placeholder="https://..."]').element as HTMLInputElement).value).toBe('https://example.com/geo.srs')
    expect((modal().find('input[type="number"]').element as HTMLInputElement).value).toBe('1')

    await modal().find('select').setValue('local')
    expect(modal().find('input[placeholder="https://..."]').exists()).toBe(false)
    await modal().find('input[placeholder="/etc/sing-box/..."]').setValue('/tmp/geo.srs')
    await modal().findAll('footer button').find(b => b.text().includes(t('actions.save')))!.trigger('click')
    await flushPromises()
    const saved = (Data().config as unknown as { route: { rule_set: Record<string, unknown>[] } }).route.rule_set[0]
    expect(saved.type).toBe('local')
    expect(saved.path).toBe('/tmp/geo.srs')
    expect(saved.url).toBeUndefined()
    expect(saved.http_client).toBeUndefined()
    expect(saved.update_interval).toBeUndefined()

    // Back to remote: picks a shared client, or an inline detour, and an interval.
    const editSet = async () => {
      await page.find('button[aria-label="' + t('actions.edit') + ' geosite-ir"]').trigger('click')
      await flushPromises()
      await modal().find('select').setValue('remote')
    }
    const saveSet = async () => {
      await modal().findAll('footer button').find(b => b.text().includes(t('actions.save')))!.trigger('click')
      await flushPromises()
      return (Data().config as unknown as { route: { rule_set: Record<string, unknown>[] } }).route.rule_set[0]
    }

    await editSet()
    await modal().findAll('select')[2].setValue('hc-cdn')
    await modal().find('input[type="number"]').setValue('2')
    let remote = await saveSet()
    expect(remote.http_client).toBe('hc-cdn')
    expect(remote.update_interval).toBe('2d')

    // Choosing the plain direct outbound is a no-op detour, so it clears it.
    await editSet()
    await modal().findAll('select')[3].setValue('direct')
    remote = await saveSet()
    expect(remote.http_client).toBeUndefined()

    // Choosing a real proxy writes the inline detour instead.
    await editSet()
    await modal().findAll('select')[3].setValue('proxy')
    await modal().find('input[type="number"]').setValue('0')
    remote = await saveSet()
    expect(remote.http_client).toEqual({ detour: 'proxy' })
    expect(remote.update_interval).toBeUndefined()

    // Delete the rule set through its confirm dialog.
    await page.find('button[aria-label="' + t('actions.del') + ' geosite-ir"]').trigger('click')
    const confirm = page.find('[role="dialog"]')
    expect(confirm.text()).toContain('geosite-ir')
    await confirm.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()
    expect(page.text()).not.toContain('geosite-ir (binary)')
    expect((Data().config as unknown as { route: { rule_set: unknown[] } }).route.rule_set).toHaveLength(1)
    expect(page.text()).toContain(t('rule.rulesetCount', { count: 1 }))

    page.unmount()
  })

  it('stays saved on open when the route has no rule_set list yet', async () => {
    setActivePinia(createPinia())
    const config = baseConfig() as { route: Record<string, unknown> }
    delete config.route.rule_set
    Data().setNewData({
      time: 1700000000,
      config,
      rules: baseRules(),
      dnsservers: [{ id: 1, tag: 'google', type: 'local', stamp: 'd1' }],
      dnsrules: [],
      outbounds: [{ id: 1, type: 'direct', tag: 'direct' }],
      endpoints: [],
      inbounds: [],
      clients: [],
    } as never)
    installSaveMock()
    const page = mount(Rules, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    const saveBtn = page.findAll('button').find(b => b.text().includes(t('actions.save')))!
    expect(saveBtn.attributes('disabled')).toBeDefined()
    expect((Data().config as unknown as { route: { rule_set?: unknown } }).route.rule_set).toBeUndefined()
    expect(page.text()).toContain(t('rule.rulesetEmpty'))

    // Adding one saves it at once and updates the summary.
    await page.findAll('button').find(b => b.text().includes(t('rule.rulesetAdd')))!.trigger('click')
    await flushPromises()
    const dialog = page.find('[role="dialog"]')
    await dialog.findAll('footer button').find(b => b.text().includes(t('actions.add')))!.trigger('click')
    await flushPromises()
    expect((Data().config as unknown as { route: { rule_set: unknown[] } }).route.rule_set).toHaveLength(1)
    expect(page.text()).toContain(t('rule.rulesetCount', { count: 1 }))
    expect(saveBtn.attributes('disabled')).toBeDefined()

    page.unmount()
  })

  it('opens the rule modal and appends a newly saved rule', async () => {
    const page = await mountPage()

    await page.findAll('button').find(b => b.text().includes(t('rule.add')))!.trigger('click')
    await flushPromises()
    const dialog = page.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.text()).toContain(t('rule.conditions'))

    await dialog.findAll('footer button').find(b => b.text().includes(t('actions.save')))!.trigger('click')
    await flushPromises()
    expect(page.find('[role="dialog"]').exists()).toBe(false)
    expect(page.findAll('[data-rule-card]')).toHaveLength(4)
    const last = page.findAll('[data-rule-card]')[3]
    expect(last.text()).toContain(t('rule.priority', { n: 4 }))
    expect(last.text()).toContain('route')
    expect(last.text()).toContain('direct')

    page.unmount()
  })
})

// From upstream v1.7.0: what a rule-set delete leaves in the config, and the
// stamp of a deleted rule.
describe('the rules page server answers', () => {
  type Vm = { delRuleset: (tag: string) => Promise<void>, delRule: (row: unknown) => Promise<void> }

  const open = async () => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.post).mockReset()
    const config = { route: { final: 'a', rule_set: [{ type: 'local', tag: 'x' }, { type: 'local', tag: 'y' }] } }
    Data().setNewData({ time: 1, config, rules: [{ id: 3, stamp: 's', name: '', enable: true, rule: {} }] } as unknown as LoadedData)
    const page = mount(Rules, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()
    return page.vm as unknown as Vm
  }

  it('keeps what is edited while a rule-set is being deleted, and deletes one at a time', async () => {
    const page = await open()
    let answer: (msg: unknown) => void = () => {}
    vi.mocked(HttpUtils.post).mockImplementation(() => new Promise(resolve => { answer = resolve as never }) as never)
    const deleted = page.delRuleset('x')
    void page.delRuleset('y')
    const route = Data().config.route as unknown as Record<string, unknown>
    route.final = 'b'
    expect(HttpUtils.post).toHaveBeenCalledTimes(1)

    answer({ success: true, msg: '', obj: { time: 2, config: { route: { final: 'a', rule_set: [{ type: 'local', tag: 'y' }] } } } })
    await deleted
    expect(Data().config.route).toEqual({ final: 'b', rule_set: [{ type: 'local', tag: 'y' }] })
  })

  it('names the content of the rule it deletes', async () => {
    const page = await open()
    vi.mocked(HttpUtils.post).mockResolvedValue({ success: true, msg: '', obj: {} } as never)
    await page.delRule(Data().rules[0])
    const form = vi.mocked(HttpUtils.post).mock.calls[0][1] as { data: string }
    expect(JSON.parse(form.data)).toEqual({ id: 3, stamp: 's' })
  })
})
