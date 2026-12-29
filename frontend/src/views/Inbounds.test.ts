import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Inbounds from './Inbounds.vue'

// All the page's requests go through get and post; none may leave the test.
vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))
vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-router')>()
  return { ...actual, useRoute: () => ({ query: {} }) }
})

// Regression: Clone saved the copy enabled. Which clients may use an inbound is
// recorded on the clients, so the copy has no users, and a mixed, socks or http
// inbound with no users asks nobody for a password. It has to be saved off.
describe('clone', () => {
  it('saves the copy of an enabled inbound disabled and with no clients', async () => {
    setActivePinia(createPinia())
    const original = { id: 1, type: 'mixed', tag: 'mixed-1', enable: true, listen: '::', listen_port: 1080, tls_id: 0 }
    Data().inbounds = [{ ...original, users: ['alice'] }] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [], errors: [] } }
      return { success: true, msg: '', obj: { inbounds: [original] } }
    })

    const page = mount(Inbounds, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await page.find(`[aria-label="${i18n.global.t('actions.clone')}"]`).trigger('click')
    await flushPromises()

    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string, initUsers?: string }
    expect(form).toMatchObject({ object: 'inbounds', action: 'new' })
    expect(form.initUsers).toBeUndefined()
    const clone = JSON.parse(form.data)
    expect(clone).toMatchObject({ id: 0, type: 'mixed', listen: '::', enable: false })
    expect(clone.tag).not.toBe(original.tag)
  })
})

describe('nodes', () => {
  it('lists a node inbound under its node and saves the clone there', async () => {
    setActivePinia(createPinia())
    const nodeInbound = { id: 7, node_id: 3, node_name: 'de', type: 'vless', tag: 'de-443', enable: true, listen: '::', listen_port: 443, tls_id: 0 }
    Data().nodeInbounds = [nodeInbound] as never
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [nodeInbound], errors: [] } }
      return { success: true, msg: '', obj: { inbounds: [nodeInbound] } }
    })

    const page = mount(Inbounds, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()
    expect(page.text()).toContain('de-443')
    expect(page.text()).toContain('de')

    await page.find(`[aria-label="${i18n.global.t('actions.clone')}"]`).trigger('click')
    await flushPromises()

    const loads = vi.mocked(HttpUtils.get).mock.calls.filter(([path]) => path == 'api/inbounds')
    expect(loads[0]?.[1]).toMatchObject({ id: '7', node: 3 })
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    expect(saves[0][1]).toMatchObject({ object: 'inbounds', action: 'new', node: 3 })
  })
})

// The order the page shows is the order clients receive their links and
// configs in, so a move saves the whole list in its new order.
describe('sort', () => {
  const inbound = (id: number, tag: string) => ({ id, type: 'mixed', tag, enable: true, listen: '::', listen_port: 1080 + id, tls_id: 0 })

  const saves = () => vi.mocked(HttpUtils.post).mock.calls
    .filter(([path]) => path == 'api/save')
    .map(([, form]) => form as { object: string, action: string, data: string, node?: number })

  it('drags an inbound into a new order', async () => {
    setActivePinia(createPinia())
    Data().inbounds = [inbound(1, 'a'), inbound(2, 'b'), inbound(3, 'c')] as never
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [], errors: [] } }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Inbounds, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()
    const cards = page.findAll('article[data-inbound-card]')
    expect(cards).toHaveLength(3)
    expect(cards[0].text()).toContain('a')

    await cards[0].trigger('dragstart')
    await cards[2].trigger('drop')
    await flushPromises()

    const forms = saves()
    expect(forms).toHaveLength(1)
    expect(forms[0]).toMatchObject({ object: 'inbounds', action: 'sort' })
    expect(forms[0].node).toBeUndefined()
    expect(JSON.parse(forms[0].data)).toEqual({ ids: [2, 3, 1], from: [1, 2, 3] })
  })

  it('moves an inbound with the order buttons', async () => {
    setActivePinia(createPinia())
    Data().inbounds = [inbound(1, 'a'), inbound(2, 'b')] as never
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: [], errors: [] } }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Inbounds, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    await page.find(`[aria-label="${i18n.global.t('actions.moveDown')} a"]`).trigger('click')
    await flushPromises()

    const forms = saves()
    expect(forms).toHaveLength(1)
    expect(JSON.parse(forms[0].data)).toEqual({ ids: [2, 1], from: [1, 2] })
  })

  it('orders the inbounds of a node among themselves and saves on that node', async () => {
    setActivePinia(createPinia())
    Data().inbounds = [] as never
    const nodeInbounds = [
      { ...inbound(1, 'de-1'), node_id: 3, node_name: 'de' },
      { ...inbound(2, 'fr-1'), node_id: 4, node_name: 'fr' },
      { ...inbound(3, 'de-2'), node_id: 3, node_name: 'de' },
    ]
    Data().nodeInbounds = nodeInbounds as never
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeInbounds') return { success: true, msg: '', obj: { inbounds: nodeInbounds, errors: [] } }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Inbounds, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()
    const cards = page.findAll('article[data-inbound-card]')
    expect(cards).toHaveLength(3)

    // Another server's inbound is not a place to drop into.
    await cards[0].trigger('dragstart')
    await cards[1].trigger('drop')
    await flushPromises()
    expect(saves()).toHaveLength(0)

    await cards[0].trigger('dragstart')
    await cards[2].trigger('drop')
    await flushPromises()

    const forms = saves()
    expect(forms).toHaveLength(1)
    expect(forms[0]).toMatchObject({ object: 'inbounds', action: 'sort', node: 3 })
    expect(JSON.parse(forms[0].data)).toEqual({ ids: [3, 1], from: [1, 3] })
  })
})
