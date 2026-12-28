import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Data from '@/store/modules/data'
import Nodes from './Nodes.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const node = {
  id: 3,
  enable: true,
  name: 'de-frankfurt-1',
  remark: 'germany',
  region: 'DE',
  scheme: 'https',
  address: '203.0.113.10',
  port: 2095,
  basePath: '/app/',
  token: 'node-token',
  tlsVerification: 'verify',
  tlsPin: '',
  tlsCert: '',
  tlsKey: '',
  allowPrivate: true,
  desc: '',
}

describe('nodes page', () => {
  it('lists a node with its status, figures and masked address', async () => {
    setActivePinia(createPinia())
    Data().nodes = [node] as never
    vi.mocked(HttpUtils.get).mockImplementation(async (path: string) => {
      if (path == 'api/nodeStatus') {
        return {
          success: true,
          msg: '',
          obj: {
            '3': {
              ok: true,
              latency: 21,
              cpu: 16.1,
              memCurrent: 37,
              memTotal: 100,
              netSent: 20,
              netRecv: 10,
              singboxRunning: true,
              singboxUptime: 2592000,
              singboxVersion: '1.14.10',
              panelVersion: '1.6.12',
              hostName: 'de',
            },
          },
        }
      }
      if (path == 'api/nodeInbounds') {
        return {
          success: true,
          msg: '',
          obj: {
            inbounds: [
              { node_id: 3, node_name: 'de-frankfurt-1', tag: 'de-443', type: 'vless', users: ['alice', 'bob'] },
            ],
            errors: [],
          },
        }
      }
      return { success: true, msg: '', obj: {} }
    })

    const page = mount(Nodes, { global: { plugins: [createVuetify({ components, directives }), i18n] } })
    await flushPromises()

    const call = vi.mocked(HttpUtils.get).mock.calls.find(([path]) => path == 'api/nodeStatus')
    expect(call).toBeDefined()
    const text = page.text()
    expect(text).toContain('de-frankfurt-1')
    expect(text).toContain('DE')
    expect(text).toContain(i18n.global.t('node.online'))
    expect(text).toContain('16.1%')
    expect(text).toContain('37%')
    expect(text).toContain('21 ms')
    expect(text).toContain('2')
    expect(text).toContain('•••.•••.•••.•••:2095')
    expect(text).not.toContain('203.0.113.10')

    const addrBtn = page.findAll('button').find(b => b.find('.addr-text').exists())
    expect(addrBtn).toBeDefined()
    await addrBtn!.trigger('click')
    expect(page.text()).toContain('203.0.113.10:2095')

    const search = page.find('input.sui-search')
    await search.setValue('nothing-matches')
    expect(page.text()).toContain(i18n.global.t('node.noMatch'))
    await search.setValue('germany')
    expect(page.text()).toContain('de-frankfurt-1')
    page.unmount()
  })
})
