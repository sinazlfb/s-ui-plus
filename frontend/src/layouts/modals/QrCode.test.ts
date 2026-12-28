import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import { copyText } from '@/plugins/clipboard'
import { push } from 'notivue'
import Data from '@/store/modules/data'
import QrCode from './QrCode.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('@/plugins/clipboard', () => ({ copyText: vi.fn(async () => true) }))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const body = (name = 'bob') => ({ enable: true, name, inbounds: [], up: 0, down: 0, volume: 0, expiry: 0, desc: '', group: '' })

// The modal has two tabs: the subscription links of every server the user
// lives on, built on that server's own subscription base, and the proxy
// configs of each server. A copy reports what the browser really did.
describe('QrCode', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(copyText).mockReset()
    vi.mocked(copyText).mockResolvedValue(true)
    vi.mocked(push.success).mockClear()
    vi.mocked(push.error).mockClear()
  })

  const mountModal = async (name = 'bob') => {
    const modal = mount(QrCode, {
      attachTo: document.body,
      props: { name, visible: false },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('lists the one sub link of the user and the configs of the local and the node client', async () => {
    const store = Data()
    store.subURI = 'https://panel.example/sub/'
    store.clients = [{ ...body(), id: 2 }] as never
    store.nodeClients = [{ ...body(), id: 5, node_id: 3, node_name: 'de' }] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string, options?: object) => {
      const query = (options ?? {}) as { id?: number, node?: number }
      if (path == 'api/clients' && query.node == 3) {
        return { success: true, msg: '', obj: { clients: [{ ...body(), id: 5, links: [
          { type: 'local', remark: 'de-443', uri: 'vless://de' },
          { type: 'external', remark: 'my-link', uri: 'https://ext.example/link' },
        ] }] } }
      }
      if (path == 'api/clients') {
        return { success: true, msg: '', obj: { clients: [{ ...body(), id: 2, links: [
          { type: 'local', remark: 'local-1', uri: 'vless://local' },
          { type: 'external', remark: 'my-link', uri: 'https://ext.example/link' },
        ] }] } }
      }
      return { success: true, msg: '', obj: {} }
    })

    const modal = await mountModal()
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 2 })
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 5, node: 3 })

    const tabs = modal.findAll('#qr-tabs [role="tab"]')
    expect(tabs.map(t => t.text())).toEqual([i18n.global.t('client.links'), i18n.global.t('client.configs')])
    expect(tabs[0].attributes('aria-selected')).toBe('true')

    const vm = modal.vm as unknown as {
      linkGroups: { node: number, title: string, items: { value: string, label: string }[] }[]
      configGroups: { node: number, items: { value: string, label: string }[] }[]
    }
    // The one sub link carries every server's configs, so its codes are one
    // group on this panel's subscription base.
    expect(vm.linkGroups).toHaveLength(1)
    expect(vm.linkGroups[0].node).toBe(0)
    expect(vm.linkGroups[0].items[0].value).toBe('https://panel.example/sub/bob')
    expect(vm.linkGroups[0].items[1].value).toBe('https://panel.example/sub/bob?format=json')
    // The user's external links are served once, though every server holds them.
    expect(vm.linkGroups[0].items.filter(i => i.label == 'my-link')).toHaveLength(1)
    expect(vm.configGroups.map(g => g.items.map(i => i.label))).toEqual([['local-1'], ['de-443']])

    const links = modal.find('#panel-links')
    expect(links.text()).toContain('my-link')

    // The configs tab carries the proxy configs of each server.
    expect(modal.find('#panel-configs').text()).toContain('de-443')
    expect(modal.find('#qr-footer-pill').text()).toContain('bob')

    modal.unmount()
  })

  it('shows the empty message when the user has no links or configs', async () => {
    const store = Data()
    store.subURI = ''
    store.clients = [{ ...body(), id: 2 }] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...body(), id: 2, links: [] }] } }
      return { success: true, msg: '', obj: {} }
    })

    const modal = await mountModal()
    expect(modal.find('#panel-links').text()).toContain(i18n.global.t('client.noLinks'))
    expect(modal.find('#panel-configs').text()).toContain(i18n.global.t('client.noConfigs'))
    modal.unmount()
  })

  it('keeps the local links when a node cannot be read', async () => {
    const store = Data()
    store.subURI = 'https://panel.example/sub/'
    store.clients = [{ ...body(), id: 2 }] as never
    store.nodeClients = [{ ...body(), id: 5, node_id: 3, node_name: 'de' }] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string, options?: object) => {
      const query = (options ?? {}) as { node?: number }
      if (path == 'api/clients' && query.node == 3) return { success: false, msg: 'node is down', obj: {} }
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...body(), id: 2, links: [{ type: 'local', remark: 'local-1', uri: 'vless://local' }] }] } }
      return { success: true, msg: '', obj: {} }
    })

    const modal = await mountModal()
    const vm = modal.vm as unknown as { linkGroups: { node: number }[], configGroups: { node: number }[] }
    expect(vm.linkGroups).toHaveLength(1)
    expect(vm.linkGroups[0].node).toBe(0)
    expect(vm.configGroups).toHaveLength(1)
    expect(vm.configGroups[0].node).toBe(0)
    modal.unmount()
  })

  it('only says the link was copied when the copy happened', async () => {
    const store = Data()
    store.subURI = 'https://panel.example/sub/'
    store.clients = [{ ...body(), id: 2 }] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...body(), id: 2, links: [] }] } }
      return { success: true, msg: '', obj: {} }
    })

    const modal = await mountModal()
    const copyButton = modal.findAll('#panel-links button').find(b => b.text() == i18n.global.t('client.copyLink'))!
    await copyButton.trigger('click')
    await flushPromises()
    expect(copyText).toHaveBeenCalledWith('https://panel.example/sub/bob')
    expect(push.success).toHaveBeenCalledTimes(1)
    expect(push.error).not.toHaveBeenCalled()

    vi.mocked(push.success).mockClear()
    vi.mocked(copyText).mockResolvedValue(false)
    await copyButton.trigger('click')
    await flushPromises()
    expect(push.success).not.toHaveBeenCalled()
    expect(push.error).toHaveBeenCalledTimes(1)

    modal.unmount()
  })
})
