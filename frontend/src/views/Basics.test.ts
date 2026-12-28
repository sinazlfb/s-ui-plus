import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Basics from './Basics.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const baseConfig = () => ({
  log: { disabled: false, level: 'info', output: 'box.log', timestamp: true },
  ntp: { enabled: true, server: 'time.apple.com', server_port: 123, interval: '30m' },
  http_clients: [
    { tag: 'hc-cdn', version: 2, engine: 'go', detour: 'direct' },
  ],
  experimental: {
    cache_file: { enabled: true, path: 'cache.db' },
  },
})

const mountPage = async () => {
  setActivePinia(createPinia())
  Data().lastLoad = 1700000000
  Data().config = structuredClone(baseConfig()) as never
  const page = mount(Basics, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
  await flushPromises()
  return page
}

describe('basics page', () => {
  beforeEach(() => {
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('shows compact summary, tiles and section filters', async () => {
    const page = await mountPage()

    const text = page.text()
    expect(text).toContain(i18n.global.t('basic.logLevel'))
    expect(text).toContain('info')
    expect(text).toContain(i18n.global.t('basic.ntpSync'))
    expect(text).toContain(`1 ${i18n.global.t('basic.httpCountUnit')}`)
    expect(text).toContain(i18n.global.t('basic.expCount', { active: 1, total: 3 }))
    expect(text).toContain(i18n.global.t('basic.subtitle'))
    expect(text).not.toContain(i18n.global.t('basic.unsaved'))

    // Tiles are all visible in the default filter.
    const hidden = (selector: string) => (page.find(selector).element as HTMLElement).style.display == 'none'
    expect(hidden('[data-section-card="log"]')).toBe(false)
    expect(hidden('[data-section-card="ntp"]')).toBe(false)
    expect(hidden('[data-section-card="exp"]')).toBe(false)
    expect(hidden('[data-section-card="http"]')).toBe(false)

    // HTTP client row keeps its edit and delete actions.
    expect(text).toContain('hc-cdn')
    expect(text).toContain('HTTP/2')
    expect(text).toContain('go')
    expect(text).toContain('direct')
    const edit = page.find('button[aria-label="' + i18n.global.t('actions.edit') + ' hc-cdn"]')
    const del = page.find('button[aria-label="' + i18n.global.t('actions.del') + ' hc-cdn"]')
    expect(edit.exists()).toBe(true)
    expect(del.exists()).toBe(true)

    const allCount = `${i18n.global.t('all')} (4)`
    const pills = page.findAll('button.sui-pill')
    await pills.find(b => b.text().includes(i18n.global.t('basic.httpClient.title')))!.trigger('click')
    expect(hidden('[data-section-card="http"]')).toBe(false)
    expect(hidden('[data-section-card="log"]')).toBe(true)
    expect(hidden('[data-section-card="ntp"]')).toBe(true)
    expect(hidden('[data-section-card="exp"]')).toBe(true)

    await pills.find(b => b.text().trim() == 'Experimental')!.trigger('click')
    expect(hidden('[data-section-card="exp"]')).toBe(false)
    expect(hidden('[data-section-card="http"]')).toBe(true)

    await pills.find(b => b.text().trim() == allCount)!.trigger('click')
    expect(hidden('[data-section-card="log"]')).toBe(false)
    expect(hidden('[data-section-card="http"]')).toBe(false)

    page.unmount()
  })

  it('saves only once the config is dirty and resets the button after success', async () => {
    const page = await mountPage()

    const saveBtn = () => page.findAll('button').find(b => b.text().includes(i18n.global.t('actions.save')))!
    expect(saveBtn().attributes('disabled')).toBeDefined()

    await page.find('#log-output-input').setValue('new.log')
    expect(saveBtn().attributes('disabled')).toBeUndefined()
    expect(page.text()).toContain(i18n.global.t('basic.unsaved'))

    await saveBtn().trigger('click')
    await flushPromises()

    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'config', action: 'set' })
    expect(JSON.parse(form.data).log.output).toBe('new.log')

    expect(saveBtn().attributes('disabled')).toBeDefined()
    expect(page.text()).toContain(i18n.global.t('basic.subtitle'))

    page.unmount()
  })

  it('edits log level, NTP fields and experimental modules', async () => {
    const page = await mountPage()

    await page.find('#log-level-select').setValue('debug')
    expect((Data().config as { log: { level?: string } }).log.level).toBe('debug')
    await page.find('button[aria-label="' + i18n.global.t('basic.clearLogLevel') + '"]').trigger('click')
    expect((Data().config as { log: { level?: string } }).log.level).toBeUndefined()
    expect(page.text()).toContain('-')

    // Turning NTP off hides the dial but keeps the typed fields.
    const ntpCard = page.find('[data-section-card="ntp"]')
    await ntpCard.find('button[role="switch"]').trigger('click')
    expect((Data().config as { ntp?: { enabled: boolean, server: string } }).ntp?.enabled).toBe(false)
    await page.find('#ntp-server-input').setValue('pool.ntp.org')
    expect((Data().config as { ntp?: { server: string } }).ntp?.server).toBe('pool.ntp.org')
    await ntpCard.find('button[role="switch"]').trigger('click')
    expect((Data().config as { ntp?: { enabled: boolean, server: string } }).ntp?.enabled).toBe(true)
    expect((Data().config as { ntp?: { server: string } }).ntp?.server).toBe('pool.ntp.org')

    // Cache File starts on; turning it off deletes the block and updates the count.
    const expCard = page.find('[data-section-card="exp"]')
    expect(page.text()).toContain(i18n.global.t('basic.expCount', { active: 1, total: 3 }))
    const cacheSwitch = expCard.find('summary button[role="switch"]')
    await cacheSwitch.trigger('click')
    expect((Data().config as { experimental: { cache_file?: unknown } }).experimental.cache_file).toBeUndefined()
    expect(page.text()).toContain(i18n.global.t('basic.expCount', { active: 0, total: 3 }))

    // Enabling Clash API creates its default controller and reveals its fields.
    const clashSwitch = expCard.findAll('summary button[role="switch"]')[1]
    await clashSwitch.trigger('click')
    expect((Data().config as { experimental: { clash_api?: { external_controller?: string } } }).experimental.clash_api?.external_controller).toBe('127.0.0.1:9090')
    expect(page.text()).toContain(i18n.global.t('basic.expCount', { active: 1, total: 3 }))
    expect(expCard.text()).toContain(i18n.global.t('basic.exp.extController'))

    page.unmount()
  })

  it('stays saved on open when the config has no http_clients list yet', async () => {
    setActivePinia(createPinia())
    Data().lastLoad = 1700000000
    const config = baseConfig() as Record<string, unknown>
    delete config.http_clients
    Data().config = config as never
    const page = mount(Basics, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    expect(page.text()).toContain(i18n.global.t('basic.subtitle'))
    const saveBtn = page.findAll('button').find(b => b.text().includes(i18n.global.t('actions.save')))!
    expect(saveBtn.attributes('disabled')).toBeDefined()
    expect((Data().config as { http_clients?: unknown }).http_clients).toBeUndefined()

    // Adding a client creates the list without tripping the duplicate check.
    await page.findAll('button').find(b => b.text().includes(i18n.global.t('basic.httpClient.title')) && !b.classes('sui-pill'))!.trigger('click')
    await flushPromises()
    const dialog = page.find('[role="dialog"]')
    await dialog.find('input[placeholder="hc-..."]').setValue('hc-new')
    await dialog.findAll('footer button').find(b => b.text().includes(i18n.global.t('actions.add')))!.trigger('click')
    await flushPromises()
    expect((Data().config as { http_clients?: unknown[] }).http_clients).toHaveLength(1)
    expect(page.text()).toContain('hc-new')

    page.unmount()
  })

  it('adds, edits and deletes HTTP clients through the native modal', async () => {
    const page = await mountPage()

    // Open the create modal from the toolbar button.
    const addToolbar = page.findAll('button').find(b => b.text().includes(i18n.global.t('basic.httpClient.title')) && !b.classes('sui-pill'))
    await addToolbar!.trigger('click')
    await flushPromises()

    const dialog = () => page.find('[role="dialog"]')
    expect(dialog().exists()).toBe(true)
    const tagInput = dialog().find('input[placeholder="hc-..."]')
    await tagInput.setValue('hc-cdn')
    expect(dialog().text()).toContain(i18n.global.t('error.dplData') + ': ' + i18n.global.t('objects.tag'))
    const modalAdd = dialog().findAll('footer button').find(b => b.text().includes(i18n.global.t('actions.add')))!
    expect(modalAdd.attributes('disabled')).toBeDefined()

    await tagInput.setValue('hc-edge')
    expect(modalAdd.attributes('disabled')).toBeUndefined()
    // Choosing HTTP/3 reveals the transport fields and the fallback switch.
    const versionSelect = dialog().find('select')
    await versionSelect.setValue('3')
    expect(dialog().text()).toContain(i18n.global.t('basic.httpClient.noFallback'))
    expect(dialog().text()).toContain('QUIC')

    await modalAdd.trigger('click')
    await flushPromises()
    expect(dialog().exists()).toBe(false)
    const text = page.text()
    expect(text).toContain('hc-edge')
    expect(text).toContain('HTTP/3')
    expect(text).toContain(`2 ${i18n.global.t('basic.httpCountUnit')}`)
    expect((Data().config as { http_clients: unknown[] }).http_clients).toHaveLength(2)

    // Editing keeps the route detour editable.
    const editBtn = page.find('button[aria-label="' + i18n.global.t('actions.edit') + ' hc-cdn"]')
    await editBtn.trigger('click')
    await flushPromises()
    const detourInput = dialog().find('input[placeholder="direct"]')
    expect((detourInput.element as HTMLInputElement).value).toBe('direct')
    await detourInput.setValue('proxy')
    const modalSave = dialog().findAll('footer button').find(b => b.text().includes(i18n.global.t('actions.save')))!
    await modalSave.trigger('click')
    await flushPromises()
    expect(page.text()).toContain('proxy')
    expect(page.find('button[aria-label="' + i18n.global.t('actions.edit') + ' hc-cdn"]').exists()).toBe(true)

    // Deleting removes the row and its client.
    await page.find('button[aria-label="' + i18n.global.t('actions.del') + ' hc-cdn"]').trigger('click')
    await flushPromises()
    expect(page.find('button[aria-label="' + i18n.global.t('actions.edit') + ' hc-cdn"]').exists()).toBe(false)
    expect((Data().config as { http_clients: unknown[] }).http_clients).toHaveLength(1)

    page.unmount()
  })
})
