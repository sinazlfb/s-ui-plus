import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import Stats from './Stats.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))
// The chart is canvas-backed and its canvas is not what these tests drive, so
// the Line component is replaced with a light stub that keeps props only.
vi.mock('vue-chartjs', () => ({
  Line: {
    name: 'LineChart',
    props: ['data', 'options'],
    template: '<div class="line-chart-stub" />',
  },
}))

// The compact traffic modal: range presets in a segmented strip, the three
// summary pills, the legend buttons over the chart frame and the footer pill.
describe('compact stats modal', () => {
  const t = (key: string) => i18n.global.t(key)

  const mountModal = async (response?: unknown) => {
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockResolvedValue((response ?? {
      success: true,
      msg: '',
      obj: {
        stats: { '0': [1024, 2048], '1': [512, 1024] },
        startTime: 1700000000,
        bucketSpan: 3600,
        numBuckets: 4,
      },
    }) as never)
    const modal = mount(Stats, {
      attachTo: document.body,
      props: { visible: false, resource: 'user', tag: 'ui-redesign-check' },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    return modal
  }

  it('charts the tag with range tabs, summary pills, legend toggles and a footer pill', async () => {
    const modal = await mountModal()

    const header = modal.find('header')
    expect(header.text()).toContain(t('stats.graphTitle'))
    expect(header.text()).toContain('ui-redesign-check')
    expect(HttpUtils.get).toHaveBeenCalledWith('api/stats', { resource: 'user', tag: 'ui-redesign-check', limit: 1 })

    // Range tabs: the first preset is selected and lists every span.
    const tabs = modal.findAll('#stats-ranges [role="tab"]')
    expect(tabs).toHaveLength(8)
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(tabs[0].text()).toBe(i18n.global.n(1) + t('date.h'))
    expect(modal.find('#statsFrom').exists()).toBe(false)

    // Summary pills show the totals of the loaded window.
    expect(modal.find('#stat-upload').text()).toBe(HumanReadable.sizeFormat(1536))
    expect(modal.find('#stat-download').text()).toBe(HumanReadable.sizeFormat(3072))
    expect(modal.find('#stat-total').text()).toBe(HumanReadable.sizeFormat(4608))

    // The footer pill names the tag and the selected span.
    expect(modal.find('#traffic-footer-pill').text()).toBe('ui-redesign-check · ' + tabs[0].text())

    // Legend buttons hide and show each series without refetching.
    const vm = modal.vm as unknown as { usage: { datasets?: { hidden?: boolean }[] } }
    const legendUpload = modal.find('#legend-upload')
    expect(legendUpload.attributes('aria-pressed')).toBe('true')
    await legendUpload.trigger('click')
    expect(legendUpload.attributes('aria-pressed')).toBe('false')
    expect(vm.usage.datasets?.[0].hidden).toBe(true)
    await legendUpload.trigger('click')
    expect(vm.usage.datasets?.[0].hidden).toBe(false)

    // Picking another preset refetches with its span.
    await tabs[1].trigger('click')
    await flushPromises()
    expect(tabs[1].attributes('aria-selected')).toBe('true')
    expect(HttpUtils.get).toHaveBeenLastCalledWith('api/stats', { resource: 'user', tag: 'ui-redesign-check', limit: 6 })
    expect(modal.find('#traffic-footer-pill').text()).toBe('ui-redesign-check · ' + tabs[1].text())

    // The custom range button reveals the two date fields and marks itself.
    const custom = modal.find('#stats-custom-range')
    expect(custom.attributes('aria-pressed')).toBe('false')
    await custom.trigger('click')
    await flushPromises()
    expect(custom.attributes('aria-pressed')).toBe('true')
    expect(modal.find('#statsFrom').exists()).toBe(true)
    expect(modal.find('#statsTo').exists()).toBe(true)
    expect(modal.find('#traffic-footer-pill').text()).toBe('ui-redesign-check · ' + t('stats.custom'))

    // The auto-refresh switch stays in the header and remembers its choice.
    const autoSwitch = header.findAll('button[role="switch"]').find(b => b.attributes('aria-label') == t('stats.autoRefresh'))!
    expect(autoSwitch).toBeDefined()
    await autoSwitch.trigger('click')
    expect(localStorage.getItem('statsAutoRefresh')).toBe('true')
    // Leaving the custom range lets the opt-in live refresh stop cleanly.
    await modal.setProps({ visible: false })
    localStorage.removeItem('statsAutoRefresh')

    modal.unmount()
  })

  it('shows the no-data notice when api/stats answers without stats', async () => {
    const modal = await mountModal({ success: false, msg: '', obj: {} })
    expect(modal.text()).toContain(t('noData'))
    expect(modal.find('#stat-upload').exists()).toBe(false)
    expect(modal.find('.line-chart-stub').exists()).toBe(false)
    modal.unmount()
  })

  it('charts a client of a node from the node own history', async () => {
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.get).mockResolvedValue({
      success: true, msg: '',
      obj: { stats: { '0': [1, 2] }, startTime: 1, bucketSpan: 60, numBuckets: 1 },
    } as never)
    const modal = mount(Stats, {
      attachTo: document.body,
      props: { visible: false, resource: 'user', tag: 'bob', node: 3 },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    await modal.setProps({ visible: true })
    await flushPromises()
    expect(HttpUtils.get).toHaveBeenCalledWith('api/stats', { resource: 'user', tag: 'bob', node: 3, limit: 1 })
    expect(modal.find('#stat-upload').text()).toBe(HumanReadable.sizeFormat(1))
    modal.unmount()
  })
})
