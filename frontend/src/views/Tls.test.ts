import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Tls from './Tls.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const profiles = [
  {
    id: 1,
    name: 'tls-main',
    server: {
      enabled: true,
      server_name: 'cdn.example.com',
      alpn: ['h2'],
      certificate_provider: 'acme-cf',
    },
    client: {},
  },
  {
    id: 2,
    name: 're-cloudflare',
    server: {
      enabled: true,
      reality: { enabled: true, handshake: { server: 'www.cloudflare.com', server_port: 443 }, private_key: '', short_id: [] },
    },
    client: { reality: { enabled: true, public_key: '', short_id: '' } },
  },
  {
    id: 3,
    name: 'tls-ech-edge',
    server: {
      enabled: true,
      server_name: 'edge.waicore.net',
      min_version: '1.3',
      certificate_provider: 'acme-cf',
      ech: { enabled: true, key: [] },
    },
    client: { ech: { enabled: true } },
  },
  {
    id: 4,
    name: 're-microsoft',
    server: {
      enabled: true,
      reality: { enabled: true, handshake: { server: 'www.microsoft.com', server_port: 443 }, private_key: '', short_id: [] },
    },
    client: { reality: { enabled: true, public_key: '', short_id: '' } },
  },
]

const inbounds = [
  { id: 1, tag: 'in-1', tls_id: 1 },
  { id: 2, tag: 'in-2', tls_id: 1 },
  { id: 3, tag: 'in-3', tls_id: 2 },
  { id: 4, tag: 'in-4', tls_id: 2 },
  { id: 5, tag: 'in-5', tls_id: 3 },
  { id: 6, tag: 'in-6', tls_id: 4 },
]

describe('tls page', () => {
  it('shows compact profiles, summary counts, filters and copies a profile', async () => {
    setActivePinia(createPinia())
    Data().tlsConfigs = profiles as never
    Data().inbounds = inbounds as never
    Data().config = {
      certificate_providers: [
        {
          type: 'acme',
          tag: 'acme-cf',
          domain: ['cdn.example.com'],
          provider: 'letsencrypt',
          dns01_challenge: { provider: 'cloudflare' },
        },
      ],
    } as never

    const page = mount(Tls, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    const text = page.text()
    expect(text).toContain('tls-main')
    expect(text).toContain('re-cloudflare')
    expect(text).toContain('tls-ech-edge')
    expect(text).toContain('re-microsoft')
    expect(text).toContain('cdn.example.com · h2')
    expect(text).toContain('www.cloudflare.com · :443')
    expect(text).toContain('edge.waicore.net · TLS 1.3')
    expect(text).toContain('acme-cf')
    expect(text).toContain("Let's Encrypt · Cloudflare DNS-01 · cdn.example.com")
    expect(text).toContain(i18n.global.t('tls.totalProfiles'))
    expect(text).toContain(`6 ${i18n.global.t('tls.inboundUnit')}`)
    expect(text).toContain(`1 ${i18n.global.t('main.info.active')}`)
    expect(text).toContain(`1 ${i18n.global.t('tls.profileUnit')}`)

    const realityPill = page.findAll('button').find(b => b.text().includes('Reality (2)'))
    expect(realityPill).toBeDefined()
    await realityPill!.trigger('click')
    expect(page.text()).toContain('re-cloudflare')
    expect(page.text()).not.toContain('tls-ech-edge')

    const allPill = page.findAll('button').find(b => b.text().includes(`${i18n.global.t('all')} (4)`))
    await allPill!.trigger('click')
    const search = page.find('input.sui-search')
    await search.setValue('ech')
    expect(page.text()).toContain('tls-ech-edge')
    expect(page.text()).not.toContain('tls-main')
    await search.setValue('nothing-matches')
    expect(page.text()).toContain(i18n.global.t('tls.noMatch'))
    await search.setValue('')
    await flushPromises()

    vi.mocked(HttpUtils.post).mockClear()
    const copyBtn = page.findAll('button').find(b => (b.attributes('aria-label') ?? '').includes(i18n.global.t('tls.copy') + ' tls-main'))
    expect(copyBtn).toBeDefined()
    await copyBtn!.trigger('click')
    await flushPromises()
    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'tls', action: 'new' })
    const saved = JSON.parse(form.data)
    expect(saved.id).toBe(0)
    expect(saved.name).toBe('tls-main-copy')

    page.unmount()
  })
})
