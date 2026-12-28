import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Node from './Node.vue'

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
  name: 'de',
  remark: '',
  scheme: 'https',
  address: 'panel.example.com',
  port: 2095,
  basePath: '/app/',
  token: 'node-token',
  tlsVerification: 'verify',
  tlsPin: '',
  tlsCert: '',
  tlsKey: '',
  allowPrivate: false,
  desc: '',
}

describe('saveChanges', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(HttpUtils.post).mockClear()
    vi.mocked(HttpUtils.post).mockImplementation(async () => ({ success: true, msg: '', obj: {} }))
  })

  it('saves a new node under new', async () => {
    const modal = mount(Node, {
      attachTo: document.body,
      props: { visible: false, id: 0, data: '' },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()

    const vm = modal.vm as unknown as {
      node: { name: string, address: string, token: string },
      saveChanges: () => Promise<void>
    }
    vm.node.name = 'de'
    vm.node.address = 'panel.example.com'
    vm.node.token = 'node-token'
    await vm.saveChanges()
    await flushPromises()

    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'nodes', action: 'new' })
    expect(JSON.parse(form.data)).toMatchObject({ name: 'de', address: 'panel.example.com', token: 'node-token', port: 2095 })
    expect(modal.emitted('close')).toHaveLength(1)
  })

  it('saves an edited node under edit and keeps its id', async () => {
    const modal = mount(Node, {
      attachTo: document.body,
      props: { visible: false, id: 3, data: JSON.stringify(node) },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()

    const vm = modal.vm as unknown as {
      node: { name: string },
      saveChanges: () => Promise<void>
    }
    vm.node.name = 'germany'
    await vm.saveChanges()
    await flushPromises()

    const saves = vi.mocked(HttpUtils.post).mock.calls.filter(([path]) => path == 'api/save')
    expect(saves).toHaveLength(1)
    const form = saves[0][1] as { object: string, action: string, data: string }
    expect(form).toMatchObject({ object: 'nodes', action: 'edit' })
    expect(JSON.parse(form.data)).toMatchObject({ id: 3, name: 'germany' })
  })

  it('tests the form as it stands through api/nodeTest', async () => {
    vi.mocked(HttpUtils.post).mockResolvedValue({
      success: true,
      msg: '',
      obj: { ok: true, latency: 42, panelVersion: '1.6.12', singboxVersion: '1.14.10', cpu: 0, memCurrent: 0, memTotal: 0, netSent: 0, netRecv: 0, singboxRunning: true, hostName: 'de' },
    })
    const modal = mount(Node, {
      attachTo: document.body,
      props: { visible: false, id: 0, data: '' },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()

    const vm = modal.vm as unknown as {
      node: { address: string, token: string },
      testConnection: () => Promise<void>,
      testResult: { ok: boolean, latency: number, panelVersion: string } | null
    }
    vm.node.address = 'panel.example.com'
    vm.node.token = 'node-token'
    await vm.testConnection()
    await flushPromises()

    const call = vi.mocked(HttpUtils.post).mock.calls.find(([path]) => path == 'api/nodeTest')
    expect(call).toBeDefined()
    expect(JSON.parse((call![1] as { data: string }).data)).toMatchObject({ address: 'panel.example.com', token: 'node-token' })
    expect(vm.testResult).toMatchObject({ ok: true, latency: 42, panelVersion: '1.6.12' })
  })
})
