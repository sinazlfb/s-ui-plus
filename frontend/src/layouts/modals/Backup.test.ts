import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createPinia, setActivePinia } from 'pinia'
import { push } from 'notivue'
import { i18n } from '@/locales'
import Data from '@/store/modules/data'
import { createNode, type Node } from '@/types/nodes'
import HttpUtils from '@/plugins/httputil'
import Backup from './Backup.vue'
import { downloadFromPanel } from '@/plugins/nodeBackup'

vi.mock('@/plugins/nodeBackup', () => ({ downloadFromPanel: vi.fn() }))
vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

const mountModal = async (nodes: Node[]) => {
  setActivePinia(createPinia())
  Data().setNewData({ time: 1, nodes } as never)
  vi.mocked(downloadFromPanel).mockReset()
  vi.mocked(downloadFromPanel).mockResolvedValue({ ok: true })
  vi.mocked(HttpUtils.post).mockReset()
  vi.mocked(HttpUtils.post).mockResolvedValue({ success: true, msg: '', obj: {} } as never)
  vi.mocked(HttpUtils.get).mockResolvedValue({ success: true, msg: '', obj: {} } as never)
  const page = mount(Backup, {
    attachTo: document.body,
    props: { visible: true, control: { visible: true } },
    global: { plugins: [createVuetify({ components, directives }), i18n] },
  })
  await flushPromises()
  return page
}

const de = () => createNode({ id: 1, name: 'de', enable: true, scheme: 'https', address: 'old.example', port: 2095, basePath: '/app/', token: 'node-token' })
const fr = () => createNode({ id: 2, name: 'fr', enable: false })
const us = () => createNode({ id: 3, name: 'us', enable: true })

describe('backup modal node backups', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    vi.mocked(push.error).mockClear()
  })

  it('lists enabled nodes and downloads one with the chosen exclusions', async () => {
    const page = await mountModal([de(), fr(), us()])

    expect(page.text()).toContain(t('main.backup.nodesTitle'))
    expect(page.findAll('[data-node-backup]')).toHaveLength(2)
    expect(page.find('[data-node-backup="de"]').exists()).toBe(true)
    expect(page.find('[data-node-backup="us"]').exists()).toBe(true)
    expect(page.find('[data-node-backup="fr"]').exists()).toBe(false)

    await page.find('button[aria-label="' + t('main.backup.nodeBackup') + ' de"]').trigger('click')
    await flushPromises()
    expect(downloadFromPanel).toHaveBeenCalledWith(
      'api/nodeBackup',
      { node: 1, exclude: 'stats,changes' },
      's-ui_de_backup.db',
    )

    await page.find('button[role="switch"][aria-label="' + t('main.backup.exclStats') + '"]').trigger('click')
    await page.findAll('button').find(b => b.text().includes(t('main.backup.downloadAll')))!.trigger('click')
    await flushPromises()
    expect(downloadFromPanel).toHaveBeenLastCalledWith(
      'api/nodeBackups',
      { exclude: 'changes' },
      's-ui_backup.zip',
    )

    page.unmount()
  })

  it('hides the node section when there is no enabled node', async () => {
    const page = await mountModal([fr()])
    expect(page.text()).not.toContain(t('main.backup.nodesTitle'))
    expect(page.findAll('[data-node-backup]')).toHaveLength(0)
    page.unmount()
  })

  it('restores a node backup with new connection fields and follows a moved panel', async () => {
    const page = await mountModal([de()])

    await page.find('button[aria-label="' + t('main.backup.nodeRestoreTitle') + ' de"]').trigger('click')
    const dialog = () => page.find('[data-node-restore-dialog]')
    expect(dialog().exists()).toBe(true)
    expect((dialog().find('#node-restore-address').element as HTMLInputElement).value).toBe('old.example')
    expect((dialog().find('#node-restore-token').element as HTMLInputElement).value).toBe('node-token')
    expect(dialog().text()).not.toContain(t('main.backup.nodeRestoreUpdateAddress'))

    await dialog().find('#node-restore-scheme').setValue('http')
    await dialog().find('#node-restore-address').setValue('new.example')
    await dialog().find('#node-restore-token').setValue('new-token')
    expect(dialog().text()).toContain(t('main.backup.nodeRestoreUpdateAddress'))
    expect(dialog().findAll('input[type="checkbox"]')).toHaveLength(2)

    const file = new File(['SQLite format 3\x00backup'], 'de.db')
    const input = dialog().find('input[type="file"]')
    Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
    await input.trigger('change')
    expect(dialog().text()).toContain('de.db')

    const restored = createNode({ ...de(), scheme: 'http', address: 'new.example', token: 'new-token' })
    vi.mocked(HttpUtils.post).mockResolvedValueOnce({
      success: true,
      msg: '',
      obj: { node: restored, clearedTls: [], panelMoved: true, reachable: true },
    } as never)

    await dialog().find('[data-node-restore-submit]').trigger('click')
    await flushPromises()

    const call = vi.mocked(HttpUtils.post).mock.calls.find(([path]) => path == 'api/nodeRestore')
    expect(call).toBeDefined()
    const sent = call![1] as FormData
    expect(sent.get('node')).toBe('1')
    expect(sent.get('scheme')).toBe('http')
    expect(sent.get('address')).toBe('new.example')
    expect(sent.get('port')).toBe('2095')
    expect(sent.get('basePath')).toBe('/app/')
    expect(sent.get('token')).toBe('new-token')
    expect(sent.get('allowPrivate')).toBe('0')
    expect(sent.get('updateAddress')).toBe('1')
    expect(sent.get('db')).toBeTruthy()

    expect(page.find('[data-node-restore-dialog]').exists()).toBe(false)
    expect(page.text()).toContain(t('main.backup.nodeRestoreMoved', { name: 'de' }))
    expect(Data().nodes[0].address).toBe('new.example')
    expect(Data().nodes[0].token).toBe('new-token')

    page.unmount()
  })

  it('keeps the restore dialog open when the node refuses and warns when it is unconfirmed', async () => {
    const page = await mountModal([de()])
    await page.find('button[aria-label="' + t('main.backup.nodeRestoreTitle') + ' de"]').trigger('click')
    const dialog = () => page.find('[data-node-restore-dialog]')
    const file = new File(['SQLite format 3\x00backup'], 'de.db')
    const input = dialog().find('input[type="file"]')
    Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
    await input.trigger('change')

    vi.mocked(HttpUtils.post).mockResolvedValueOnce({ success: false, msg: 'node down', obj: null } as never)
    await dialog().find('[data-node-restore-submit]').trigger('click')
    await flushPromises()
    expect(dialog().exists()).toBe(true)

    const restored = createNode({ ...de(), address: 'new.example' })
    vi.mocked(HttpUtils.post).mockResolvedValueOnce({
      success: true,
      msg: '',
      obj: { node: restored, clearedTls: [], panelMoved: false, reachable: false, warning: 'timed out' },
    } as never)
    await dialog().find('[data-node-restore-submit]').trigger('click')
    await flushPromises()
    expect(dialog().exists()).toBe(false)
    expect(page.text()).toContain(t('main.backup.nodeRestoreUnconfirmed', { name: 'de', error: 'timed out' }))

    page.unmount()
  })

  it('reports a failed node download and partial failures of the archive', async () => {
    const page = await mountModal([de(), us()])

    vi.mocked(downloadFromPanel).mockResolvedValueOnce({ ok: false, message: 'invalid token' })
    await page.find('button[aria-label="' + t('main.backup.nodeBackup') + ' de"]').trigger('click')
    await flushPromises()
    expect(push.error).toHaveBeenCalledWith({ title: t('failed'), message: 'invalid token' })

    vi.mocked(push.error).mockClear()
    vi.mocked(downloadFromPanel).mockResolvedValueOnce({ ok: true, errors: 2 })
    await page.findAll('button').find(b => b.text().includes(t('main.backup.downloadAll')))!.trigger('click')
    await flushPromises()
    expect(push.error).toHaveBeenCalledWith({
      title: t('failed'),
      message: t('main.backup.nodeErrors', { count: 2 }),
    })

    page.unmount()
  })
})
