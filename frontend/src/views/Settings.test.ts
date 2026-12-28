import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import type { DOMWrapper } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import yaml from 'yaml'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Settings from './Settings.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

const baseSettings = () => ({
  webListen: '0.0.0.0',
  webDomain: 'family.newsfv.sbs',
  webPort: '2053',
  webCertFile: '/root/cert/family.newsfv.sbs/fullchain.pem',
  webKeyFile: '/root/cert/family.newsfv.sbs/privkey.pem',
  webPath: '/app/',
  webURI: 'https://family.newsfv.sbs:2053/app/',
  trustedProxies: '127.0.0.0/8,::1/128',
  sessionMaxAge: '0',
  trafficAge: '30',
  statsBucketSeconds: '60',
  timeLocation: 'Asia/Tehran',
  subListen: '0.0.0.0',
  subPort: '2097',
  subPath: '/sub/',
  subDomain: 'family.newsfv.sbs',
  subCertFile: '/root/cert/family.newsfv.sbs/fullchain.pem',
  subKeyFile: '/root/cert/family.newsfv.sbs/privkey.pem',
  subUpdates: '12',
  subEncode: 'true',
  subShowInfo: 'false',
  subPage: 'true',
  subRemarkPrefix: 'true',
  subURI: 'https://family.newsfv.sbs:2096/sub/',
  subCustomHeaders: 'Profile-Title: S-UI\nSupport-Url: https://family.newsfv.sbs',
  subJsonExt: '',
  subClashExt: '',
  subClashNoDefGrp: 'false',
  subClashSprtAll: 'true',
  subClashUdp: 'true',
  globalReset: '',
  changesLog: 'true',
  changesAge: '0',
})

let serverSettings: Record<string, unknown> = {}
let postCalls: { path: string, data: unknown }[] = []

const mountPage = async (options?: { settings?: Record<string, unknown>, maintenance?: boolean }) => {
  setActivePinia(createPinia())
  Data().maintenance = options?.maintenance ?? false
  serverSettings = structuredClone(options?.settings ?? baseSettings())
  postCalls = []

  vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
    if (path == 'api/settings') return { success: true, msg: '', obj: structuredClone(serverSettings) }
    return { success: true, msg: '', obj: {} }
  })
  vi.mocked(HttpUtils.post).mockImplementation(async (path: string, data: unknown) => {
    postCalls.push({ path, data })
    if (path == 'api/save') {
      const form = data as { object: string, action: string, data: string }
      if (form.object == 'settings') {
        const changed = JSON.parse(form.data)
        serverSettings = { ...serverSettings, ...changed }
        return { success: true, msg: '', obj: { settings: structuredClone(serverSettings) } }
      }
    }
    return { success: true, msg: '', obj: null }
  })

  const page = mount(Settings, {
    global: {
      plugins: [createVuetify({ components, directives }), i18n],
      provide: { loading: ref(false) },
    },
  })
  await flushPromises()
  return page
}

const hidden = (page: { find(selector: string): DOMWrapper<Element> }, selector: string) => {
  return (page.find(selector).element as HTMLElement).style.display == 'none'
}

const field = (root: { findAll(selector: string): DOMWrapper<Element>[] }, label: string, tag = 'input') => {
  const row = root.findAll('label').find(l => l.text().includes(label))
  return row ? row.find(tag) : undefined
}

describe('settings page', () => {
  beforeEach(() => {
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('shows compact toolbar, summary, segmented tabs and the unified general tile', async () => {
    const page = await mountPage()
    const text = page.text()

    expect(text).toContain(t('actions.save'))
    expect(text).toContain(t('actions.restartApp'))
    expect(text).toContain(t('actions.stopCore'))
    expect(text).toContain(t('setting.generalTitle'))

    // Segmented tabs, with t1 active and only its panel shown.
    const tabs = page.findAll('[role="tab"]')
    expect(tabs).toHaveLength(4)
    expect(tabs.map(tab => tab.text().trim())).toEqual([
      t('setting.interface'),
      t('setting.sub'),
      t('setting.jsonTab'),
      t('setting.clashTab'),
    ])
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(hidden(page, '#panel-general')).toBe(false)
    expect(hidden(page, '#panel-sub')).toBe(true)
    expect(hidden(page, '#panel-json')).toBe(true)
    expect(hidden(page, '#panel-clash')).toBe(true)

    // Summary strip reads the settings.
    const summary = page.findAll('section').find(s => s.attributes('aria-label') == t('setting.summary'))!
    const cards = Array.from(summary.element.children).map(el => el.textContent ?? '')
    expect(cards.find(c => c.includes(t('setting.summaryPort')))).toContain('2053')
    expect(cards.find(c => c.includes(t('setting.domain')))).toContain('family.newsfv.sbs')
    expect(cards.find(c => c.includes(t('setting.timeLoc')))).toContain('Asia/Tehran')
    expect(cards.find(c => c.includes(t('setting.summarySubPort')))).toContain('2097')

    // General fields, split into three hairline zones.
    const general = page.find('#panel-general')
    expect(general.text()).toContain(t('setting.zoneNetwork'))
    expect(general.text()).toContain(t('setting.zoneSsl'))
    expect(general.text()).toContain(t('setting.zoneSchedule'))
    expect((field(general, t('setting.addr'))!.element as HTMLInputElement).value).toBe('0.0.0.0')
    expect((field(general, t('setting.port'))!.element as HTMLInputElement).value).toBe('2053')
    expect((field(general, t('setting.webPath'))!.element as HTMLInputElement).value).toBe('/app/')
    expect((field(general, t('setting.domain'))!.element as HTMLInputElement).value).toBe('family.newsfv.sbs')
    expect((field(general, t('setting.webUri'))!.element as HTMLInputElement).value).toBe('https://family.newsfv.sbs:2053/app/')
    expect((field(general, t('setting.sslKey'))!.element as HTMLInputElement).value).toContain('privkey.pem')
    expect((field(general, t('setting.sslCert'))!.element as HTMLInputElement).value).toContain('fullchain.pem')
    expect((field(general, t('setting.trustedProxies'))!.element as HTMLInputElement).value).toBe('127.0.0.0/8,::1/128')
    expect((field(general, t('setting.sessionAgeShort'))!.element as HTMLInputElement).value).toBe('0')
    expect((field(general, t('setting.trafficAgeShort'))!.element as HTMLInputElement).value).toBe('30')
    expect((field(general, t('setting.statsBucketShort'))!.element as HTMLInputElement).value).toBe('60')
    expect((field(general, t('setting.globalResetShort'))!.element as HTMLInputElement).value).toBe('')
    expect((field(general, t('setting.timeLocShort'))!.element as HTMLInputElement).value).toBe('Asia/Tehran')
    expect((field(general, t('setting.changesAge'))!.element as HTMLInputElement).value).toBe('0')

    const changesLogSwitch = general.find('div[role="switch"][aria-label="' + t('setting.changesLog') + '"]')
    expect(changesLogSwitch.attributes('aria-checked')).toBe('true')
    expect((field(general, t('setting.changesAge'))!.element as HTMLInputElement).disabled).toBe(false)
    const ageRow = general.findAll('label').find(l => l.text().includes(t('setting.sessionAgeShort')))!
    expect(ageRow.find('.field-unit-suffix').text()).toBe(t('date.m'))

    // Starts clean and disables save/restart/core actions.
    const saveBtn = page.find('#save-settings-btn')
    expect(saveBtn.attributes('disabled')).toBeDefined()
    expect(page.findAll('button').find(b => b.text().includes(t('actions.restartApp')))!.attributes('disabled')).toBeUndefined()
    expect(page.findAll('button').find(b => b.text().includes(t('actions.stopCore')))!.attributes('disabled')).toBeUndefined()

    page.unmount()
  })

  it('switches tabs, edits general and subscription fields, and saves only the changed keys', async () => {
    const page = await mountPage()

    // Edit general domain; the summary follows.
    const general = page.find('#panel-general')
    await field(general, t('setting.domain'))!.setValue('panel.example.com')
    await flushPromises()
    expect(page.text()).toContain('panel.example.com')
    expect(page.find('#save-settings-btn').attributes('disabled')).toBeUndefined()

    // Switch to the subscription tile.
    await page.findAll('[role="tab"]')[1].trigger('click')
    expect(hidden(page, '#panel-general')).toBe(true)
    expect(hidden(page, '#panel-sub')).toBe(false)
    expect(hidden(page, '#panel-json')).toBe(true)
    expect(hidden(page, '#panel-clash')).toBe(true)

    const sub = page.find('#panel-sub')
    expect(sub.text()).toContain(t('setting.subTitle'))
    expect(sub.text()).toContain(t('setting.subZoneNetwork'))
    expect(sub.text()).toContain(t('setting.subZoneHttp'))
    expect((field(sub, t('setting.addr'))!.element as HTMLInputElement).value).toBe('0.0.0.0')
    expect((field(sub, t('setting.port'))!.element as HTMLInputElement).value).toBe('2097')
    expect((field(sub, t('setting.domain'))!.element as HTMLInputElement).value).toBe('family.newsfv.sbs')
    expect((field(sub, t('setting.path'))!.element as HTMLInputElement).value).toBe('/sub/')
    expect((field(sub, t('setting.subUpdatesShort'))!.element as HTMLInputElement).value).toBe('12')
    expect((field(sub, t('setting.subUriShort'))!.element as HTMLInputElement).value).toBe('https://family.newsfv.sbs:2096/sub/')
    expect((field(sub, t('setting.sslKey'))!.element as HTMLInputElement).value).toContain('privkey.pem')
    expect((field(sub, t('setting.sslCert'))!.element as HTMLInputElement).value).toContain('fullchain.pem')
    expect((field(sub, t('setting.subCustomHeaders'), 'textarea')!.element as HTMLTextAreaElement).value).toContain('Profile-Title: S-UI')

    // Second toggle row is subPage on, third subRemarkPrefix on.
    const subEncodeSwitch = sub.find('div[role="switch"][aria-label="' + t('setting.subEncode') + '"]')
    expect(subEncodeSwitch.attributes('aria-checked')).toBe('true')
    expect(sub.find('div[role="switch"][aria-label="' + t('setting.subInfo') + '"]').attributes('aria-checked')).toBe('false')
    expect(sub.find('div[role="switch"][aria-label="' + t('setting.subRemarkPrefix') + '"]').attributes('aria-checked')).toBe('true')
    expect(sub.find('div[role="switch"][aria-label="' + t('setting.subPage') + '"]').attributes('aria-checked')).toBe('true')

    await field(sub, t('setting.domain'))!.setValue('sub.example.com')
    await subEncodeSwitch.trigger('click')
    await sub.find('div[role="switch"][aria-label="' + t('setting.subInfo') + '"]').trigger('click')
    await flushPromises()

    // Save posts only changed keys.
    await page.find('#save-settings-btn').trigger('click')
    await flushPromises()
    const save = postCalls.find(call => call.path == 'api/save')!
    expect(save).toBeDefined()
    const form = save.data as { object: string, action: string, data: string }
    expect(form.object).toBe('settings')
    expect(form.action).toBe('set')
    const changed = JSON.parse(form.data)
    expect(changed).toMatchObject({
      webDomain: 'panel.example.com',
      subDomain: 'sub.example.com',
      subEncode: 'false',
      subShowInfo: 'true',
    })
    expect(changed.webPath).toBeUndefined()
    expect(changed.subPath).toBeUndefined()
    expect(page.find('#save-settings-btn').attributes('disabled')).toBeDefined()

    // The last two tabs show their own unified tiles.
    await page.findAll('[role="tab"]')[2].trigger('click')
    expect(hidden(page, '#panel-json')).toBe(false)
    expect(hidden(page, '#panel-sub')).toBe(true)
    expect(page.find('#panel-json').text()).toContain(t('setting.jsonTitle'))

    await page.findAll('[role="tab"]')[3].trigger('click')
    expect(hidden(page, '#panel-clash')).toBe(false)
    expect(hidden(page, '#panel-json')).toBe(true)
    expect(page.find('#panel-clash').text()).toContain(t('setting.clashTitle'))

    page.unmount()
  })

  it('turns the changes log switch off and disables its retention field', async () => {
    const page = await mountPage()
    const general = page.find('#panel-general')
    const changesLogSwitch = general.find('div[role="switch"][aria-label="' + t('setting.changesLog') + '"]')
    const ageInput = field(general, t('setting.changesAge'))!.element as HTMLInputElement

    await changesLogSwitch.trigger('click')
    expect(changesLogSwitch.attributes('aria-checked')).toBe('false')
    expect(ageInput.disabled).toBe(true)
    expect(page.find('#save-settings-btn').attributes('disabled')).toBeUndefined()

    await changesLogSwitch.trigger('click')
    expect(changesLogSwitch.attributes('aria-checked')).toBe('true')
    expect(ageInput.disabled).toBe(false)

    page.unmount()
  })

  it('stops and starts the core with confirmation and shows the maintenance banner', async () => {
    const confirmMock = vi.fn(() => false)
    vi.stubGlobal('confirm', confirmMock)
    const page = await mountPage({ maintenance: true })

    expect(page.text()).toContain(t('setting.maintenanceOnHint'))
    const startBtn = () => page.findAll('button').find(b => b.text().includes(t('actions.startCore')))
    const stopBtn = () => page.findAll('button').find(b => b.text().includes(t('actions.stopCore')))

    // Starting the core back up needs no confirmation.
    await startBtn()!.trigger('click')
    await flushPromises()
    expect(confirmMock).not.toHaveBeenCalled()
    expect(postCalls.find(call => call.path == 'api/maintenance')!.data).toEqual({ enable: false })
    expect(Data().maintenance).toBe(false)
    expect(page.text()).not.toContain(t('setting.maintenanceOnHint'))
    expect(stopBtn()).toBeDefined()

    // Stopping it asks first; declining posts nothing.
    await stopBtn()!.trigger('click')
    expect(confirmMock).toHaveBeenCalledWith(t('setting.maintenanceConfirm'))
    expect(postCalls.filter(call => call.path == 'api/maintenance')).toHaveLength(1)

    confirmMock.mockReturnValue(true)
    await stopBtn()!.trigger('click')
    await flushPromises()
    expect(postCalls.filter(call => call.path == 'api/maintenance')).toHaveLength(2)
    expect(postCalls.filter(call => call.path == 'api/maintenance')[1].data).toEqual({ enable: true })
    expect(Data().maintenance).toBe(true)
    expect(page.text()).toContain(t('setting.maintenanceOnHint'))
    expect(startBtn()).toBeDefined()

    vi.unstubAllGlobals()
    page.unmount()
  })

  it('shows the JSON subscription tile with routing/DNS fields and compact options menu', async () => {
    const subJson = {
      rules: [{ action: 'sniff' }],
      final: 'proxy',
      default_domain_resolver: 'local-dns',
      log: { level: 'warn', timestamp: true },
      dns: {
        servers: [
          { type: 'udp', tag: 'proxy-dns', server: '8.8.8.8', server_port: 53 },
          { type: 'local', tag: 'direct-dns' },
          { type: 'local', tag: 'local-dns' },
        ],
        rules: [],
        final: 'local-dns',
        strategy: 'prefer_ipv4',
      },
    }
    const page = await mountPage({ settings: { ...baseSettings(), subJsonExt: JSON.stringify(subJson, null, 2) } })
    await page.findAll('[role="tab"]')[2].trigger('click')
    const panel = page.find('#panel-json')
    expect(panel.text()).toContain(t('setting.jsonTitle'))
    expect(panel.text()).toContain(t('setting.zoneRouting'))
    expect(panel.text()).toContain(t('setting.zoneDns'))
    expect(panel.text()).toContain(t('editor'))
    expect(panel.text()).toContain(t('setting.jsonSubOptions'))

    // Routing defaults select, final select and DNS defaults.
    const routeSelect = field(panel, t('setting.routeFinal'), 'select')!
    expect((routeSelect.element as HTMLSelectElement).value).toBe('proxy')
    const defaultDns = field(panel, t('basic.routing.defaultDns'), 'select')!
    expect((defaultDns.element as HTMLSelectElement).value).toBe('local-dns')
    expect((panel.findAll('select').find(s => s.attributes('aria-label') == t('setting.globalDns'))!.element as HTMLSelectElement).value).toBe('udp')
    expect((panel.findAll('input').find(i => i.attributes('aria-label') == t('in.addr'))!.element as HTMLInputElement).value).toBe('8.8.8.8')
    expect((panel.findAll('input').find(i => i.attributes('aria-label') == t('in.port'))!.element as HTMLInputElement).value).toBe('53')
    expect((panel.findAll('select').find(s => s.attributes('aria-label') == t('setting.directDns'))!.element as HTMLSelectElement).value).toBe('local')

    // Log section is visible until the options menu turns it off.
    expect((field(panel, t('basic.log.level'), 'select')!.element as HTMLSelectElement).value).toBe('warn')
    await panel.findAll('button').find(b => b.text().includes(t('setting.jsonSubOptions')))!.trigger('click')
    expect(panel.text()).toContain(t('basic.log.title'))
    expect(panel.text()).toContain(t('pages.dns'))
    expect(panel.text()).toContain(t('objects.inbound'))
    const logRow = panel.findAll('[role="switch"]').find(el => el.text().includes(t('basic.log.title')))!
    await logRow.trigger('click')
    expect(field(panel, t('basic.log.level'))).toBeUndefined()

    // Changing the final outbound and saving writes the updated JSON.
    await routeSelect.setValue('direct')
    await flushPromises()
    await page.find('#save-settings-btn').trigger('click')
    await flushPromises()
    const save = postCalls.find(call => call.path == 'api/save')!
    const changed = JSON.parse((save.data as { data: string }).data)
    const savedJson = JSON.parse(changed.subJsonExt)
    expect(savedJson.final).toBe('direct')
    expect(savedJson.log).toBeUndefined()
    expect(savedJson.dns.final).toBe('local-dns')

    page.unmount()
  })

  it('shows the CLASH subscription tile with compact switches and options menu', async () => {
    const clash = {
      'mixed-port': 7890,
      'allow-lan': true,
      'mode': 'rule',
      'log-level': 'info',
      'external-controller': '127.0.0.1:9090',
      'rules': ['GEOIP,Private,DIRECT', 'MATCH,Proxy'],
      'tun': { enable: true },
      'dns': { enable: true },
    }
    const page = await mountPage({
      settings: { ...baseSettings(), subClashExt: yaml.stringify(clash) },
    })
    await page.findAll('[role="tab"]')[3].trigger('click')
    const panel = page.find('#panel-clash')
    expect(panel.text()).toContain(t('setting.clashTitle'))
    expect(panel.text()).toContain(t('setting.clashNoDefGrp'))
    expect(panel.text()).toContain(t('setting.clashSprtAll'))
    expect(panel.text()).toContain(t('setting.clashUdp'))
    expect(panel.text()).toContain(t('setting.mixedPort'))
    expect(panel.text()).toContain(t('basic.exp.extController'))

    const noDefSwitch = panel.find('div[role="switch"][aria-label="' + t('setting.clashNoDefGrp') + '"]')
    expect(noDefSwitch.attributes('aria-checked')).toBe('false')
    expect(panel.find('div[role="switch"][aria-label="' + t('setting.clashSprtAll') + '"]').attributes('aria-checked')).toBe('true')
    expect(panel.find('div[role="switch"][aria-label="' + t('setting.clashUdp') + '"]').attributes('aria-checked')).toBe('true')

    await noDefSwitch.trigger('click')
    expect(noDefSwitch.attributes('aria-checked')).toBe('true')
    expect((field(panel, t('setting.mixedPort'))!.element as HTMLInputElement).value).toBe('7890')
    expect((field(panel, t('basic.exp.extController'))!.element as HTMLInputElement).value).toBe('127.0.0.1:9090')

    // Options menu turns the rules section off.
    await panel.findAll('button').find(b => b.text().includes(t('setting.jsonSubOptions')))!.trigger('click')
    expect(panel.text()).toContain(t('pages.rules'))
    const rulesRow = panel.findAll('[role="switch"]').find(el => el.text().trim() == t('pages.rules'))!
    await rulesRow.trigger('click')
    expect(field(panel, t('pages.rules'))).toBeUndefined()

    await page.find('#save-settings-btn').trigger('click')
    await flushPromises()
    const save = postCalls.find(call => call.path == 'api/save')!
    const changed = JSON.parse((save.data as { data: string }).data)
    expect(changed.subClashNoDefGrp).toBe('true')
    const savedClash = yaml.parse(changed.subClashExt)
    expect(savedClash.rules).toBeUndefined()
    expect(savedClash['mixed-port']).toBe(7890)

    page.unmount()
  })
})
