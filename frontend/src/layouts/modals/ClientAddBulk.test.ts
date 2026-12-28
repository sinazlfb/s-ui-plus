import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { i18n } from '@/locales'
import ClientAddBulk from './ClientAddBulk.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

// Bulk-added clients get their usernames from the same generator: the default
// pattern names each one with its number and a 16-character username holding
// a digit.
describe('bulk usernames', () => {
  it('names each client with a 16-character random username that holds a digit', async () => {
    setActivePinia(createPinia())
    const modal = mount(ClientAddBulk, {
      props: { visible: false, inboundTags: [], groups: [] },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()

    const vm = modal.vm as unknown as {
      bulkData: { name: unknown[] },
      genByPattern: (pattern: unknown[], order: number) => string
    }
    const first = vm.genByPattern(vm.bulkData.name, 0)
    const second = vm.genByPattern(vm.bulkData.name, 1)
    expect(first).toMatch(/^1-[a-z0-9]{16}$/)
    expect(first.slice(2)).toMatch(/[0-9]/)
    expect(second).toMatch(/^2-[a-z0-9]{16}$/)
    expect(first).not.toBe(second)
  })
})
