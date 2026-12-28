import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Clients from './Clients.vue'

// All the page's requests go through get and post; none may leave the test.
vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const body = (name: string) => ({ enable: true, name, inbounds: [], up: 0, down: 0, volume: 0, expiry: 0, desc: '', group: '' })
const node = { id: 3, enable: true, name: 'de' }
const nodeInbound = { id: 7, node_id: 3, node_name: 'de', type: 'vless', tag: 'de-443', users: ['bob'] }
const nodeClient = { ...body('bob'), id: 5, node_id: 3, node_name: 'de', inbounds: [7] }
const localInbound = { id: 1, type: 'vless', tag: 'local-1', users: ['bob'] }
const localClient = { ...body('bob'), id: 2, inbounds: [1] }

describe('user across servers', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('lists a node-only user under its node and edits and deletes it there', async () => {
    Data().nodes = [node] as never
    Data().nodeClients = [nodeClient] as never
    Data().nodeInbounds = [nodeInbound] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeClients') return { success: true, msg: '', obj: { clients: [nodeClient], errors: [] } }
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [nodeInbound], errors: [] } }
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...nodeClient, config: {} }] } }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Clients, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()
    expect(page.text()).toContain('bob')
    expect(page.text()).toContain('de')
    const card = page.find('[data-client-card]')
    expect(card.attributes('data-status')).toBe('offline')
    // No client of this server: nobody can be online here, so the cell is '-'.
    expect(card.text()).toContain('-')

    // Edit opens the form for the user's client on its node.
    await page.find(`[aria-label="${i18n.global.t('actions.edit')} ${i18n.global.t('objects.client')}"]`).trigger('click')
    await flushPromises()
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 5, node: 3 })

    // Delete sends the client's node with the save.
    await page.find(`[aria-label="${i18n.global.t('actions.del')} ${i18n.global.t('objects.client')}"]`).trigger('click')
    await flushPromises()
    const yes = page.findAll('button').find(b => b.text() == i18n.global.t('yes'))!
    await yes.trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    expect(saves[0][1]).toMatchObject({ object: 'clients', action: 'del', data: '5', node: 3 })
  })

  it('lists the local and node clients of the same user as one row and acts on every server', async () => {
    Data().clients = [localClient] as never
    Data().inbounds = [localInbound] as never
    Data().nodes = [node] as never
    Data().nodeClients = [nodeClient] as never
    Data().nodeInbounds = [nodeInbound] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string, options?: object) => {
      const query = (options ?? {}) as { id?: number, node?: number }
      if (path == 'api/nodeClients') return { success: true, msg: '', obj: { clients: [nodeClient], errors: [] } }
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [nodeInbound], errors: [] } }
      if (path == 'api/nodeSubURI') return { success: true, msg: '', obj: { subURI: 'https://de.example:2096/sub/' } }
      if (path == 'api/clients' && query.node == 3) return { success: true, msg: '', obj: { clients: [{ ...nodeClient, config: {}, links: [] }] } }
      if (path == 'api/clients') return { success: true, msg: '', obj: { clients: [{ ...localClient, config: {}, links: [] }] } }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Clients, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    // One row for the one user, with the node's badge and both inbounds.
    const cards = page.findAll('[data-client-card]')
    expect(cards).toHaveLength(1)
    expect(cards[0].text()).toContain('bob')
    expect(cards[0].text()).toContain('de')
    const inbound = cards[0].find('span[dir="ltr"][title]')
    expect(inbound.text()).toBe('2')
    expect(inbound.attributes('title')).toContain('local-1')
    expect(inbound.attributes('title')).toContain('de · de-443')

    // The QR modal reads the configs of every server the user lives on.
    await page.find(`[aria-label="${i18n.global.t('a11y.qrCode')}"]`).trigger('click')
    await flushPromises()
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 5, node: 3 })
    await page.find(`[aria-label="${i18n.global.t('actions.close')}"]`).trigger('click')
    await flushPromises()

    // Edit opens the user on both servers.
    await page.find(`[aria-label="${i18n.global.t('actions.edit')} ${i18n.global.t('objects.client')}"]`).trigger('click')
    await flushPromises()
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 2 })
    expect(HttpUtils.get).toHaveBeenCalledWith('api/clients', { id: 5, node: 3 })
    await page.find(`[aria-label="${i18n.global.t('actions.close')}"]`).trigger('click')
    await flushPromises()

    // Delete removes the user's client on every server.
    await page.find(`[aria-label="${i18n.global.t('actions.del')} ${i18n.global.t('objects.client')}"]`).trigger('click')
    await flushPromises()
    const yes = page.findAll('button').find(b => b.text() == i18n.global.t('yes'))!
    await yes.trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(2)
    const local = saves.find(([, data]) => !(data as { node?: number }).node)
    expect(local?.[1]).toMatchObject({ object: 'clients', action: 'del', data: '2' })
    const remote = saves.find(([, data]) => (data as { node?: number }).node == 3)
    expect(remote?.[1]).toMatchObject({ object: 'clients', action: 'del', data: '5', node: 3 })
  })
})
