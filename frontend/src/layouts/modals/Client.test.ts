import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Client from './Client.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

// The client form: its name is the username users log in with, and its
// description the person's full name. A new client starts with a 16-character
// username that holds a digit.
describe('client form', () => {
  it('labels the username and the full name and prefills a 16-character username', async () => {
    setActivePinia(createPinia())
    const modal = mount(Client, {
      attachTo: document.body,
      // The page opens the dialog with v-model on its modelValue, which the
      // modal hands down to its own v-dialog.
      props: { modelValue: true, visible: true, id: 0, inboundTags: [], groups: [] },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await flushPromises()
    const text = document.body.textContent ?? ''
    expect(text).toContain(`${i18n.global.t('actions.add')} ${i18n.global.t('objects.client')}`)

    const vm = modal.vm as unknown as { client: { name: string } }
    expect(vm.client.name).toMatch(/^[a-z0-9]{16}$/)
    expect(vm.client.name).toMatch(/[0-9]/)
    for (const label of [i18n.global.t('client.username'), i18n.global.t('client.fullName')]) {
      const field = Array.from(document.body.querySelectorAll('label'))
        .find(l => (l.textContent ?? '').trim() == label)
      expect(field, `no field labelled ${label}`).toBeDefined()
    }
    modal.unmount()
  })
})

// The compact create modal: the enable switch moves into the header next to
// the title, the tabs become a segmented control, and each tab draws its own
// compact cards. The form test above still covers the labels and the prefilled
// username; these cover the layout and the preserved controls.
describe('compact client modal', () => {
  const t = (key: string) => i18n.global.t(key)

  const mountModal = async () => {
    setActivePinia(createPinia())
    const modal = mount(Client, {
      attachTo: document.body,
      props: {
        modelValue: true,
        visible: false,
        id: 0,
        inboundTags: [{ title: 'vless-37484', value: 1 }, { title: 'Direct-AnyTLS', value: 2 }],
        groups: ['g1'],
      },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('keeps the enable switch in the header and the segmented tabs in the same bar', async () => {
    const modal = await mountModal()
    const header = modal.find('header')
    const vm = modal.vm as unknown as { client: { enable: boolean } }
    expect(vm.client.enable).toBe(true)

    const enableSwitch = header.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('enable'))!
    expect(enableSwitch, 'no enable switch in the header').toBeDefined()
    await enableSwitch.trigger('click')
    expect(vm.client.enable).toBe(false)

    const tabs = modal.findAll('#user-tabs [role="tab"]')
    expect(tabs.map(el => el.text())).toEqual([t('client.basics'), t('client.config'), t('client.links')])
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(tabs[1].attributes('aria-selected')).toBe('false')

    modal.unmount()
  })

  it('draws the identity strip, quota row, inline switches and inbound tag pills', async () => {
    const modal = await mountModal()
    const basic = modal.find('#panel-basic')

    for (const id of ['usr-username', 'usr-fullname', 'usr-group', 'usr-display']) {
      expect(basic.find('#' + id).exists(), id).toBe(true)
    }
    expect(basic.find('#usr-volume').exists()).toBe(true)
    expect(basic.text()).toContain('GiB')
    expect(basic.find('#usr-expiry').exists()).toBe(true)

    const switches = basic.findAll('button[role="switch"]')
    const autoReset = switches.find(b => b.attributes('aria-label') == t('client.autoReset'))!
    expect(autoReset, 'no auto reset switch').toBeDefined()
    expect(basic.find('#usr-reset-days').exists()).toBe(false)
    await autoReset.trigger('click')
    expect(basic.find('#usr-reset-days').exists()).toBe(true)

    const pills = basic.findAll('button[aria-pressed]')
    expect(pills).toHaveLength(2)
    expect(pills[0].attributes('aria-pressed')).toBe('false')
    await pills[0].trigger('click')
    expect(basic.findAll('button[aria-pressed]')[0].attributes('aria-pressed')).toBe('true')

    modal.unmount()
  })

  it('lists every protocol credential in the config grid and keeps vless flow and refresh', async () => {
    const modal = await mountModal()
    await modal.findAll('#user-tabs [role="tab"]')[1].trigger('click')
    const config = modal.find('#panel-config')
    expect(config.text()).toContain(t('client.credentialsHint'))

    for (const key of ['mixed', 'socks', 'http', 'shadowsocks', 'shadowsocks16', 'shadowtls', 'vmess', 'vless', 'trojan', 'hysteria', 'snell', 'tuic', 'hysteria2']) {
      expect(config.text(), key).toContain(key)
    }
    const flow = config.find('select[aria-label="vless Flow"]')
    expect(flow.exists()).toBe(true)
    expect((flow.element as HTMLSelectElement).value).toBe('xtls-rprx-vision')

    const vm = modal.vm as unknown as { clientConfig: { vless: { uuid?: string } } }
    const before = vm.clientConfig.vless.uuid
    await config.find('button[aria-label="' + t('reset') + ' vless"]').trigger('click')
    expect(vm.clientConfig.vless.uuid).not.toBe(before)

    modal.unmount()
  })

  it('opens the links panel with the two add buttons and the summary pill in the footer', async () => {
    const modal = await mountModal()
    await modal.findAll('#user-tabs [role="tab"]')[2].trigger('click')
    const links = modal.find('#panel-links')
    expect(links.text()).toContain(t('client.linksHint'))
    expect(links.text()).toContain(t('actions.add') + ' ' + t('client.external'))
    expect(links.text()).toContain(t('actions.add') + ' ' + t('client.sub'))

    const addExternal = links.findAll('button').find(b => b.text().includes(t('client.external')))!
    await addExternal.trigger('click')
    expect(links.findAll('input')).toHaveLength(1)

    const vm = modal.vm as unknown as { client: { name: string } }
    expect(modal.find('#modal-summary-pill').text()).toBe(vm.client.name)

    modal.unmount()
  })
})

// The same user is the same name on every server: the form lists this
// server's inbounds and each node's own, keeps the pick per server, and
// saves the clients of the servers inbounds were picked on.
describe('user across servers', () => {
  const node = { id: 3, enable: true, name: 'de', region: '', remark: '', scheme: 'https', address: 'de.example', port: 2095, basePath: '/app/', token: 'tok' }
  const nodeInbound = { id: 7, node_id: 3, node_name: 'de', type: 'vless', tag: 'de-443', users: ['bob'] }
  const nodeClient = { id: 5, node_id: 3, node_name: 'de', enable: true, name: 'bob', inbounds: [7], up: 0, down: 0, volume: 0, expiry: 0, desc: '', group: '' }
  const localClient = { id: 2, enable: true, name: 'bob', inbounds: [1], up: 0, down: 0, volume: 0, expiry: 0, desc: '', group: '', config: {} }
  const localTag = { title: 'local-1', value: 1 }

  const mountModal = async (props: Record<string, unknown>) => {
    const modal = mount(Client, {
      attachTo: document.body,
      props: { modelValue: true, visible: false, id: 0, name: '', inboundTags: [localTag], groups: [], ...props },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('lists the local and node inbounds and saves the new user on both', async () => {
    setActivePinia(createPinia())
    const store = Data()
    store.nodes = [node] as never
    store.nodeInbounds = [nodeInbound] as never
    store.nodeClients = [nodeClient] as never
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockResolvedValue({ success: true, msg: '', obj: {} } as never)
    vi.mocked(HttpUtils.post).mockClear()

    const modal = await mountModal({})
    expect(modal.find('#usr-server').exists()).toBe(false)

    const basic = modal.find('#panel-basic')
    expect(basic.text()).toContain('local-1')
    expect(basic.text()).toContain('de-443')
    // Both servers' inbounds sit in the one field, the node's tag carrying
    // the node it belongs to.
    expect(basic.text()).toContain('de')
    expect(basic.findAll('button[aria-pressed]')).toHaveLength(2)

    const pill = (label: string) => basic.findAll('button[aria-pressed]').find(b => b.text().includes(label))!
    expect(pill('local-1').attributes('aria-pressed')).toBe('false')
    expect(pill('de-443').attributes('aria-pressed')).toBe('false')
    await pill('local-1').trigger('click')
    await pill('de-443').trigger('click')
    expect(pill('local-1').attributes('aria-pressed')).toBe('true')
    expect(pill('de-443').attributes('aria-pressed')).toBe('true')

    await modal.find('footer button').trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(2)
    const local = saves.find(([, data]) => !(data as { node?: number }).node)
    expect(local?.[1]).toMatchObject({ object: 'clients', action: 'new' })
    expect(JSON.parse((local?.[1] as { data: string }).data)).toMatchObject({ inbounds: [1] })
    const remote = saves.find(([, data]) => (data as { node?: number }).node == 3)
    expect(remote?.[1]).toMatchObject({ object: 'clients', action: 'new', node: 3 })
    expect(JSON.parse((remote?.[1] as { data: string }).data)).toMatchObject({ inbounds: [7] })
    expect(modal.emitted('close')).toBeTruthy()

    modal.unmount()
  })

  it('saves a new user only on the node when only its inbounds are picked', async () => {
    setActivePinia(createPinia())
    const store = Data()
    store.nodes = [node] as never
    store.nodeInbounds = [nodeInbound] as never
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockResolvedValue({ success: true, msg: '', obj: {} } as never)
    vi.mocked(HttpUtils.post).mockClear()

    const modal = await mountModal({})
    const pill = () => modal.find('#panel-basic').findAll('button[aria-pressed]').find(b => b.text().includes('de-443'))!
    await pill().trigger('click')

    await modal.find('footer button').trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    expect(saves[0][1]).toMatchObject({ object: 'clients', action: 'new', node: 3 })
    expect(JSON.parse((saves[0][1] as { data: string }).data)).toMatchObject({ inbounds: [7] })

    modal.unmount()
  })

  it('opens the node client by the user name with its tags picked', async () => {
    setActivePinia(createPinia())
    const store = Data()
    store.nodes = [node] as never
    store.nodeInbounds = [nodeInbound] as never
    store.nodeClients = [nodeClient] as never
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...nodeClient, config: {} }] } } as never
      return { success: true, msg: '', obj: {} } as never
    })
    vi.mocked(HttpUtils.post).mockClear()

    const modal = await mountModal({ id: 0, name: 'bob' })
    const clientLoads = vi.mocked(HttpUtils.get).mock.calls.filter(([path]) => path == 'api/clients')
    expect(clientLoads).toEqual([['api/clients', { id: 5, node: 3 }]])

    const basic = modal.find('#panel-basic')
    expect(basic.text()).toContain('de-443')
    expect(basic.text()).toContain('local-1')
    const pill = (label: string) => basic.findAll('button[aria-pressed]').find(b => b.text().includes(label))!
    expect(pill('de-443').attributes('aria-pressed')).toBe('true')
    expect(pill('local-1').attributes('aria-pressed')).toBe('false')

    await modal.find('footer button').trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    expect(saves[0][1]).toMatchObject({ object: 'clients', action: 'edit', node: 3 })
    expect(JSON.parse((saves[0][1] as { data: string }).data)).toMatchObject({ id: 5, inbounds: [7] })

    modal.unmount()
  })

  it('edits the local and node clients of the same user together', async () => {
    setActivePinia(createPinia())
    const store = Data()
    store.clients = [localClient] as never
    store.nodes = [node] as never
    store.nodeInbounds = [nodeInbound] as never
    store.nodeClients = [nodeClient] as never
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string, options?: object) => {
      const query = (options ?? {}) as { node?: number }
      if (path == 'api/clients' && query.node == 3) return { success: true, msg: '', obj: { clients: [{ ...nodeClient, config: {} }] } } as never
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...localClient, config: {} }] } } as never
      return { success: true, msg: '', obj: {} } as never
    })
    vi.mocked(HttpUtils.post).mockClear()

    const modal = await mountModal({ id: 2, name: 'bob' })
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 2 })
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 5, node: 3 })

    const basic = modal.find('#panel-basic')
    const pill = (label: string) => basic.findAll('button[aria-pressed]').find(b => b.text().includes(label))!
    expect(pill('local-1').attributes('aria-pressed')).toBe('true')
    expect(pill('de-443').attributes('aria-pressed')).toBe('true')

    await modal.find('footer button').trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(2)
    const local = saves.find(([, data]) => !(data as { node?: number }).node)
    expect(local?.[1]).toMatchObject({ object: 'clients', action: 'edit' })
    expect(JSON.parse((local?.[1] as { data: string }).data)).toMatchObject({ id: 2, inbounds: [1] })
    const remote = saves.find(([, data]) => (data as { node?: number }).node == 3)
    expect(remote?.[1]).toMatchObject({ object: 'clients', action: 'edit', node: 3 })
    expect(JSON.parse((remote?.[1] as { data: string }).data)).toMatchObject({ id: 5, inbounds: [7] })

    modal.unmount()
  })
})
