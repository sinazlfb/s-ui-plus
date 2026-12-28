import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Inbound from './Inbound.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

// Creating an inbound on a node: the form reads that node's tls templates
// and clients, and the save is posted to the node.
describe('target node', () => {
  it('reads the node tls and clients and saves the inbound there', async () => {
    setActivePinia(createPinia())
    Data().nodes = [{ id: 3, enable: true, name: 'de', remark: '' }] as never
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/tls') return { success: true, msg: '', obj: { tls: [{ id: 9, name: 'de-cert' }] } }
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ id: 5, name: 'bob', enable: true, group: '' }] } }
      return { success: true, msg: '', obj: {} }
    })

    const modal = mount(Inbound, {
      attachTo: document.body,
      props: { visible: false, id: 0, nodeId: 3 },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    const vm = modal.vm as unknown as {
      targetNode: number,
      inbound: { type: string, tag: string, listen_port: number, tls_id: number },
      initUsers: { model: string, values: (number | string)[] },
      nodeClients: { id: number }[],
      effectiveTlsConfigs: { id: number, name: string }[],
      updateData: (id: number) => void,
      changeType: () => void,
      saveChanges: () => Promise<void>
    }
    vm.updateData(0)
    await flushPromises()

    expect(vm.targetNode).toBe(3)
    const tlsCall = vi.mocked(HttpUtils.get).mock.calls.find(([path]) => path == 'api/tls')
    expect(tlsCall?.[1]).toMatchObject({ node: 3 })
    const clientsCall = vi.mocked(HttpUtils.get).mock.calls.find(([path]) => path == 'api/clients')
    expect(clientsCall?.[1]).toMatchObject({ node: 3 })
    expect(vm.effectiveTlsConfigs).toEqual([{ id: 9, name: 'de-cert' }])
    expect(vm.nodeClients).toHaveLength(1)

    vm.inbound.type = 'vless'
    vm.changeType()
    vm.inbound.tag = 'de-443'
    vm.inbound.listen_port = 443
    vm.inbound.tls_id = 9
    vm.initUsers = { model: 'all', values: [] }
    await vm.saveChanges()
    await flushPromises()

    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string, initUsers?: string, node?: number }
    expect(form).toMatchObject({ object: 'inbounds', action: 'new', initUsers: '5', node: 3 })
    expect(JSON.parse(form.data)).toMatchObject({ tag: 'de-443', tls_id: 9, type: 'vless' })
  })
})

// The compact create modal: identity strip, server/client tabs, one tile per
// concern and the summary pill. The node-target test above still covers the
// node plumbing; these cover the layout and preserved controls.
describe('compact create modal', () => {
  const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

  const mountModal = async () => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.get).mockImplementation(async () => ({ success: true, msg: '', obj: {} }))
    const modal = mount(Inbound, {
      attachTo: document.body,
      props: { visible: false, id: 0 },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('shows the VLESS server tile, modules strip, summary pill and client side tab', async () => {
    const modal = await mountModal()
    const text = modal.text()

    expect(text).toContain(t('actions.add') + ' ' + t('objects.inbound'))
    expect(text).toContain(t('in.protoUsers'))
    expect(text).toContain(t('objects.listen'))

    // Core identity strip.
    const typeSelect = modal.find('#inb-model')
    expect((typeSelect.element as HTMLSelectElement).value).toBe('vless')
    const tagInput = modal.find('#inb-tag')
    expect((tagInput.element as HTMLInputElement).value).toMatch(/^vless-\d+$/)
    expect(modal.find('#inb-server').exists()).toBe(true)

    // Server/client tabs.
    const tabs = modal.findAll('#side-tabs [role="tab"]')
    expect(tabs).toHaveLength(2)
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(tabs[1].attributes('aria-selected')).toBe('false')

    // Server side tiles: Listen, protocol/users, modules strip.
    expect(modal.find('#panel-server').exists()).toBe(true)
    const protoTile = modal.find('#tile-protocol')
    expect(protoTile.find('#proto-tile-badge').text()).toBe('VLESS')
    expect(protoTile.find('select').exists()).toBe(true)
    const modules = modal.find('#tile-modules')
    expect(modules.exists()).toBe(true)
    expect(modules.text()).toContain(t('transport.enable'))
    expect(modules.text()).toContain(t('mux.enable'))
    expect(modules.find('#tls-template-select').exists()).toBe(true)

    // Summary pill.
    const pill = modal.find('#modal-summary-pill')
    const port = (modal.find('#toggle-listen-opts').element.closest('article')!.querySelectorAll('input')[1] as HTMLInputElement).value
    expect(pill.text()).toBe(`VLESS · :::${port}`)

    // Client side tab swaps to the balances, dial and multi-domain tiles.
    await tabs[1].trigger('click')
    expect(modal.find('#panel-server').exists()).toBe(false)
    expect(modal.find('#panel-client').exists()).toBe(true)
    expect(modal.find('#panel-client').text()).toContain(t('pages.basics'))
    expect(modal.find('#panel-client').text()).toContain(t('objects.dial'))
    expect(modal.find('#panel-client').text()).toContain(t('in.multiDomain'))
    expect(modal.find('#panel-client').text()).toContain(t('dial.options'))

    // Adding and deleting a multi-domain address still works.
    await modal.find('#tile-multidomain button[aria-label="' + t('actions.add') + '"]').trigger('click')
    expect(modal.find('#tile-multidomain input').exists()).toBe(true)
    await modal.find('#tile-multidomain button[aria-label="' + t('actions.del') + '"]').trigger('click')
    expect(modal.find('#tile-multidomain input').exists()).toBe(false)

    // Switching back keeps the server side.
    await tabs[0].trigger('click')
    expect(modal.find('#panel-server').exists()).toBe(true)

    modal.unmount()
  })

  it('switches protocol tiles and hides modules for direct and tun', async () => {
    const modal = await mountModal()
    const typeSelect = () => modal.find('#inb-model')

    await typeSelect().setValue('direct')
    await flushPromises()
    expect(modal.find('#proto-tile-badge').text()).toBe('Direct')
    expect(modal.find('#tile-protocol').text()).toContain(t('in.protoDirect'))
    expect(modal.find('#tile-modules').exists()).toBe(false)
    expect(modal.find('#modal-summary-pill').text()).toMatch(/^Direct · :::\d+$/)

    await typeSelect().setValue('tun')
    await flushPromises()
    expect(modal.find('#proto-tile-badge').text()).toBe('Tun')
    expect(modal.find('#tile-protocol').text()).toContain(t('in.protoTun'))
    expect(modal.find('#tile-modules').exists()).toBe(false)
    expect(modal.find('#modal-summary-pill').text()).toBe('Tun')
    // TUN has no listen block, so the protocol tile takes both columns.
    expect(modal.find('#tile-protocol').classes()).toContain('md:col-span-2')

    await typeSelect().setValue('cloudflared')
    await flushPromises()
    expect(modal.find('#tile-protocol').text()).toContain(t('in.protoCloudflared'))
    expect(modal.find('#tile-modules').exists()).toBe(false)

    modal.unmount()
  })

  it('draws every type section as its own compact grid in the protocol tile', async () => {
    const modal = await mountModal()
    const typeSelect = () => modal.find('#inb-model')
    const body = () => modal.find('#proto-tile-body')

    const cases: { type: string, grid: string, fields: string[] }[] = [
      { type: 'direct', grid: 'grid-cols-3', fields: [t('types.direct.overrideAddr'), t('types.direct.overridePort')] },
      { type: 'shadowsocks', grid: 'sm:grid-cols-4', fields: [t('in.ssMethod'), t('in.ssManageable')] },
      { type: 'snell', grid: 'sm:grid-cols-4', fields: [t('types.snell.version'), t('types.snell.psk')] },
      { type: 'naive', grid: 'grid-cols-3', fields: [t('types.naive.quicCongestion')] },
      { type: 'hysteria', grid: 'grid-cols-3', fields: [t('types.hy.obfs')] },
      { type: 'hysteria2', grid: 'grid-cols-3', fields: [t('types.hy.ignoreBw'), t('types.hy.obfs'), t('types.hy.realm')] },
      { type: 'anytls', grid: 'sm:grid-cols-3', fields: ['Padding scheme', t('types.anytls.paddingDefault')] },
      { type: 'tproxy', grid: 'grid-cols-1', fields: [t('network')] },
      { type: 'tun', grid: 'sm:grid-cols-4', fields: [t('types.tun.addr'), t('types.tun.ifName')] },
      { type: 'cloudflared', grid: 'sm:grid-cols-4', fields: [t('types.cloudflared.token'), t('types.cloudflared.postQuantum')] },
      { type: 'shadowtls', grid: 'sm:grid-cols-4', fields: [t('types.shdwTls.hs')] },
      { type: 'tuic', grid: 'sm:grid-cols-4', fields: [t('types.tuic.authTimeout')] },
      { type: 'vless', grid: 'grid-cols-2', fields: [t('pages.clients')] },
    ]

    for (const c of cases) {
      await typeSelect().setValue(c.type)
      await flushPromises()
      expect(body().classes(), c.type).toContain(c.grid)
      for (const field of c.fields) {
        expect(body().text(), c.type).toContain(field)
      }
    }

    modal.unmount()
  })

  it('draws the Hysteria2 option strip, its inline inputs and the QUIC module', async () => {
    const modal = await mountModal()
    const typeSelect = () => modal.find('#inb-model')

    await typeSelect().setValue('hysteria2')
    await flushPromises()
    const body = modal.find('#proto-tile-body')
    const strip = body.findAll('[role="group"]').find(g => g.attributes('aria-label') == t('types.hy.hy2Options'))!

    // The bandwidth row comes first, the option strip sits on a rule under it.
    const ignoreSwitch = body.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('types.hy.ignoreBw'))!
    expect(ignoreSwitch).toBeDefined()
    expect(body.find('#hy-obfs').exists()).toBe(false)

    const pill = (label: string) => strip.findAll('button[aria-pressed]').find(b => b.text() == label)!
    const obfsPill = pill(t('types.hy.obfs'))
    expect(obfsPill.attributes('aria-pressed')).toBe('false')
    await obfsPill.trigger('click')
    expect(obfsPill.attributes('aria-pressed')).toBe('true')
    expect((body.find('#hy-obfs').element as HTMLInputElement).placeholder).toBe('salamander-secret')
    await obfsPill.trigger('click')
    expect(body.find('#hy-obfs').exists()).toBe(false)

    const masqPill = pill('Masquerade')
    await masqPill.trigger('click')
    expect(masqPill.attributes('aria-pressed')).toBe('true')
    expect(body.find('#hy-masq-type').exists()).toBe(true)
    expect((body.find('#hy-masq').element as HTMLInputElement).placeholder).toBe('https://example.com')
    await masqPill.trigger('click')
    expect(body.find('#hy-masq-type').exists()).toBe(false)

    const realmPill = pill(t('types.hy.realm'))
    await realmPill.trigger('click')
    expect(realmPill.attributes('aria-pressed')).toBe('true')
    expect((body.find('#hy-realm').element as HTMLInputElement).placeholder).toBe('realm-name')
    // The realm settings box follows the inline realm id row.
    expect(body.text()).toContain(t('types.hy.realmUrl'))
    await realmPill.trigger('click')
    expect(body.find('#hy-realm').exists()).toBe(false)

    // The modules strip for Hysteria carries TLS and QUIC in two columns.
    const modules = modal.find('#tile-modules')
    expect(modules.classes()).toContain('sm:grid-cols-2')
    expect(modules.find('#quic-module-title').text()).toBe('QUIC')
    expect(modules.find('#quic-module-sub').text()).toBe(t('disable'))
    expect(modules.find('#quic-extra-opts').exists()).toBe(false)

    const quicSwitch = modules.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('quic.enable'))!
    await quicSwitch.trigger('click')
    expect(modules.find('#quic-module-sub').text()).toBe(t('enable'))
    const quicOpts = modules.find('#quic-extra-opts')
    expect(quicOpts.exists()).toBe(true)
    expect(quicOpts.text()).toContain(t('quic.idleTimeout'))
    expect(quicOpts.text()).toContain(t('quic.keepAlive'))
    expect(quicOpts.text()).toContain(t('quic.maxStreams'))
    expect(quicOpts.text()).toContain(t('quic.initialPacketSize'))
    expect(quicOpts.text()).toContain(t('quic.streamWindow'))
    expect(quicOpts.text()).toContain(t('quic.connectionWindow'))
    expect(quicOpts.text()).toContain(t('quic.disableMtuDiscovery'))
    await quicSwitch.trigger('click')
    expect(modules.find('#quic-extra-opts').exists()).toBe(false)

    modal.unmount()
  })

  it('keeps the listen options, TLS, transport and multiplex controls working', async () => {
    const modal = await mountModal()
    const listenTile = modal.find('#toggle-listen-opts').element.closest('article')!

    const listenInputs = listenTile.querySelectorAll('input')
    expect((listenInputs[0] as HTMLInputElement).value).toBe('::')
    expect((listenInputs[1] as HTMLInputElement).value).not.toBe('')
    await (listenInputs[0] as HTMLInputElement).dispatchEvent(new Event('input'))
    const addressInput = modal.find('#toggle-listen-opts').element.closest('article')!.querySelectorAll('input')[0]
    const inputWrapper = modal.findAll('input').find(i => (i.element as HTMLInputElement).value == '::')!
    await inputWrapper.setValue('127.0.0.1')
    await flushPromises()
    expect(modal.find('#modal-summary-pill').text()).toContain('VLESS · 127.0.0.1:')
    expect(addressInput).toBeDefined()

    // Opening the listen options reveals the extra switch rows.
    await modal.find('#toggle-listen-opts').trigger('click')
    expect(modal.find('#toggle-listen-opts').attributes('aria-expanded')).toBe('true')
    const listenSwitches = modal.findAll('#toggle-listen-opts, [role="switch"]').map(el => el.attributes('aria-label')).filter(Boolean)
    expect(listenSwitches).toContain(t('listen.tcpOptions'))
    const tcpSwitch = modal.findAll('[role="switch"]').find(el => el.attributes('aria-label') == t('listen.tcpOptions'))!
    await tcpSwitch.trigger('click')
    expect(modal.text()).toContain('TCP Fast Open')
    expect(modal.text()).toContain('TCP Multi Path')

    // Modules strip controls: TLS select, transport toggle, multiplex toggle.
    expect((modal.find('#tls-template-select').element as HTMLSelectElement).value).toBe('0')
    const modules = modal.find('#tile-modules')
    const transportSwitch = modules.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('transport.enable'))!
    await transportSwitch.trigger('click')
    expect(modules.text()).toContain(t('type'))
    expect(modules.text()).toContain(t('transport.httpMethod'))
    expect(modules.text()).toContain(t('objects.headers'))
    const muxSwitch = modules.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('mux.enable'))!
    await muxSwitch.trigger('click')
    expect(modal.text()).toContain(t('mux.padding'))
    expect(modal.text()).toContain(t('mux.enableBrutal'))

    // Clearing the tag disables saving.
    const saveBtn = () => modal.findAll('footer button').find(b => b.text().includes(t('actions.save')))!
    expect(saveBtn().attributes('disabled')).toBeUndefined()
    await modal.find('#inb-tag').setValue('')
    await flushPromises()
    expect(saveBtn().attributes('disabled')).toBeDefined()
    await modal.find('#inb-tag').setValue('vless-443')
    await flushPromises()
    expect(saveBtn().attributes('disabled')).toBeUndefined()

    modal.unmount()
  })
})
