import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Outbound from './Outbound.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

// The compact outbound modal, built like the inbound one: identity strip,
// one tile for the protocol, a modules strip, the TLS tile and the summary
// pill.
describe('compact outbound modal', () => {
  const t = (key: string) => i18n.global.t(key)

  const mountModal = async (props: Record<string, unknown> = {}) => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.post).mockClear()
    const modal = mount(Outbound, {
      attachTo: document.body,
      props: { visible: false, id: 0, tags: ['direct', 'proxy-a'], ...props },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('opens as a compact dialog with the identity strip, tabs, modules strip and summary pill', async () => {
    const modal = await mountModal()
    expect(modal.find('#outbound-modal-title').text()).toBe(t('actions.add') + ' ' + t('objects.outbound'))
    const tabs = modal.findAll('#outbound-tabs [role="tab"]')
    expect(tabs.map(el => el.text())).toEqual([t('client.basics'), t('client.external')])
    expect(tabs[0].attributes('aria-selected')).toBe('true')

    const typeSelect = modal.find('#outb-type')
    expect((typeSelect.element as HTMLSelectElement).value).toBe('direct')
    const tagInput = modal.find('#outb-tag')
    expect((tagInput.element as HTMLInputElement).value).toMatch(/^direct-/)
    // Direct dials through the system and names no server.
    expect(modal.find('#outb-server').exists()).toBe(false)
    expect(modal.find('#tile-protocol').exists()).toBe(false)
    // Only the dial options module sits in the strip.
    const modules = modal.find('#tile-modules')
    expect(modules.exists()).toBe(true)
    expect(modules.classes()).toContain('sm:grid-cols-1')
    expect(modules.text()).toContain(t('objects.dial'))
    expect(modal.find('#tile-tls').exists()).toBe(false)

    const pill = modal.find('#modal-summary-pill')
    expect(pill.text()).toBe('Direct · ' + (tagInput.element as HTMLInputElement).value)
    modal.unmount()
  })

  it('switches to a protocol tile with its fields, modules and the TLS tile', async () => {
    const modal = await mountModal()
    await modal.find('#outb-type').setValue('vless')
    await flushPromises()
    expect((modal.find('#outb-tag').element as HTMLInputElement).value).toMatch(/^vless-/)

    expect(modal.find('#outb-server').exists()).toBe(true)
    expect(modal.find('#outb-port').exists()).toBe(true)
    const tile = modal.find('#tile-protocol')
    expect(tile.text()).toContain(t('out.protoSettings'))
    expect(tile.find('#proto-tile-badge').text()).toBe('VLESS')
    expect(tile.find('#proto-tile-body').classes()).toContain('sm:grid-cols-4')
    expect(tile.text()).toContain('UUID')
    expect(tile.text()).toContain(t('types.vless.flow'))

    // Transport, multiplex and dial share the strip.
    const modules = modal.find('#tile-modules')
    expect(modules.classes()).toContain('sm:grid-cols-3')
    expect(modules.text()).toContain(t('transport.enable'))
    expect(modules.text()).toContain(t('mux.enable'))
    expect(modules.text()).toContain(t('objects.dial'))

    // TLS starts disabled on an outbound that carries an empty tls block.
    const tls = modal.find('#tile-tls')
    expect(tls.exists()).toBe(true)
    expect(tls.text()).toContain(t('objects.tls'))
    const enable = tls.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('tls.enable'))!
    expect(enable).toBeDefined()
    expect(enable.attributes('aria-checked')).toBe('false')
    await enable.trigger('click')
    expect(modal.find('#tile-tls').text()).toContain(t('tls.insecure'))

    expect(modal.find('#modal-summary-pill').text()).toMatch(/^VLESS · vless-/)

    modal.unmount()
  })

  it('draws each outbound type in its own compact grid', async () => {
    const modal = await mountModal()
    const body = () => modal.find('#proto-tile-body')

    const cases: { type: string, badge: string, grid: string, field: string }[] = [
      { type: 'socks', badge: 'SOCKS', grid: 'sm:grid-cols-3', field: t('version') },
      { type: 'http', badge: 'HTTP', grid: 'sm:grid-cols-3', field: t('transport.path') },
      { type: 'shadowsocks', badge: 'Shadowsocks', grid: 'sm:grid-cols-4', field: t('in.ssMethod') },
      { type: 'snell', badge: 'Snell', grid: 'sm:grid-cols-4', field: t('types.snell.psk') },
      { type: 'vmess', badge: 'VMess', grid: 'sm:grid-cols-4', field: 'Alter ID' },
      { type: 'trojan', badge: 'Trojan', grid: 'sm:grid-cols-4', field: t('types.pw') },
      { type: 'hysteria', badge: 'Hysteria', grid: 'grid-cols-2', field: t('types.hy.auth') },
      { type: 'naive', badge: 'Naive', grid: 'grid-cols-2', field: t('types.naive.quicCongestion') },
      { type: 'shadowtls', badge: 'ShadowTLS', grid: 'sm:grid-cols-4', field: t('version') },
      { type: 'tuic', badge: 'TUIC', grid: 'sm:grid-cols-4', field: 'UDP Over Stream' },
      { type: 'hysteria2', badge: 'Hysteria2', grid: 'grid-cols-2', field: t('types.hy.obfs') },
      { type: 'anytls', badge: 'AnyTls', grid: 'sm:grid-cols-4', field: t('types.anytls.idleInterval') },
      { type: 'tor', badge: 'Tor', grid: 'sm:grid-cols-4', field: t('types.tor.execPath') },
      { type: 'ssh', badge: 'SSH', grid: 'sm:grid-cols-4', field: t('types.ssh.options') },
      { type: 'selector', badge: 'Selector', grid: 'grid-cols-2', field: t('types.lb.defaultOut') },
      { type: 'urltest', badge: 'URLTest', grid: 'sm:grid-cols-3', field: t('types.lb.urlTestOptions') },
      { type: 'bridge', badge: 'Bridge', grid: 'sm:grid-cols-4', field: t('types.bridge.interface') },
    ]

    for (const c of cases) {
      await modal.find('#outb-type').setValue(c.type)
      await flushPromises()
      expect(modal.find('#proto-tile-badge').text(), c.type).toBe(c.badge)
      expect(body().classes(), c.type).toContain(c.grid)
      expect(body().text(), c.type).toContain(c.field)
    }

    modal.unmount()
  })

  it('keeps the selector outbound tags as toggle pills that write the list back', async () => {
    const modal = await mountModal()
    await modal.find('#outb-type').setValue('selector')
    await flushPromises()
    const pills = modal.findAll('#proto-tile-body button[aria-pressed]')
    expect(pills.map(p => p.text().replace(/check/g, '').trim())).toEqual(['direct', 'proxy-a'])
    await pills[1].trigger('click')
    const vm = modal.vm as unknown as { outbound: { outbounds: string[] } }
    expect(vm.outbound.outbounds).toEqual(['proxy-a'])
    await pills[0].trigger('click')
    expect(vm.outbound.outbounds).toEqual(['proxy-a', 'direct'])
    modal.unmount()
  })

  it('converts an external link from the second tab and saves the outbound', async () => {
    const modal = await mountModal()
    const tabs = modal.findAll('#outbound-tabs [role="tab"]')
    await tabs[1].trigger('click')
    expect(modal.find('#panel-external').isVisible()).toBe(true)
    const textarea = modal.find('#outb-link')
    await textarea.setValue('vless://uuid@example.com:443?security=tls#node-name')
    vi.mocked(HttpUtils.post).mockImplementationOnce(async () => ({
      success: true,
      msg: '',
      obj: { type: 'vless', tag: 'node-name', server: 'example.com', server_port: 443, tls: { enabled: true } },
    }))
    const convert = modal.findAll('#panel-external button').find(b => b.text() == t('submit'))!
    await convert.trigger('click')
    await flushPromises()
    expect(HttpUtils.post).toHaveBeenCalledWith('api/linkConvert', { link: 'vless://uuid@example.com:443?security=tls#node-name' })
    // The converted outbound lands on the first tab.
    expect(modal.findAll('#outbound-tabs [role="tab"]')[0].attributes('aria-selected')).toBe('true')
    expect((modal.find('#outb-tag').element as HTMLInputElement).value).toBe('node-name')

    vi.mocked(HttpUtils.post).mockClear()
    const save = modal.findAll('footer button').find(b => b.text().includes(t('actions.save')))!
    await save.trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    expect(saves[0][1]).toMatchObject({ object: 'outbounds', action: 'new' })
    expect(JSON.parse((saves[0][1] as { data: string }).data)).toMatchObject({ type: 'vless', tag: 'node-name' })
    modal.unmount()
  })

  it('opens an existing outbound for editing with its values filled in', async () => {
    const data = JSON.stringify({ id: 7, type: 'trojan', tag: 'proxy-a', server: 'example.com', server_port: 8443, password: 'secret', tls: { enabled: true }, multiplex: {}, transport: {} })
    const modal = await mountModal({ id: 7, data })
    expect(modal.find('#outbound-modal-title').text()).toBe(t('actions.edit') + ' ' + t('objects.outbound'))
    expect(modal.find('#proto-tile-badge').text()).toBe('Trojan')
    expect((modal.find('#outb-tag').element as HTMLInputElement).value).toBe('proxy-a')
    expect((modal.find('#outb-server').element as HTMLInputElement).value).toBe('example.com')
    expect((modal.find('#outb-port').element as HTMLInputElement).value).toBe('8443')
    expect(modal.find('#modal-summary-pill').text()).toBe('Trojan · proxy-a')
    modal.unmount()
  })
})
