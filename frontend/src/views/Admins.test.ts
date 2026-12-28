import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import Admins from './Admins.vue'

vi.mock('@/plugins/httputil', () => ({
  default: {
    get: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
    post: vi.fn(async () => ({ success: true, msg: '', obj: {} })),
  },
}))
vi.mock('notivue', () => ({ push: { error: vi.fn(), success: vi.fn() } }))

interface TestUser { id: number, username: string, lastLogin: string }
interface TestToken { id: number, desc: string, token: string, expiry: number }
interface TestChange { id: number, dateTime: number, actor: string, key: string, action: string, obj?: string, index?: number }

const defaultUsers = (): TestUser[] => [
  { id: 2, username: 'backup', lastLogin: '2026-12-20 08:05:00 10.0.0.2' },
  { id: 1, username: 'sina', lastLogin: '2026-12-22 19:16:56 138.124.36.7' },
]

const defaultChanges = (): TestChange[] => [
  { id: 18, dateTime: 1797945645, actor: 'sina', key: 'clients', action: 'edit', obj: '{"name":"alice"}' },
  { id: 17, dateTime: 1797936443, actor: 'sina', key: 'clients', action: 'del' },
  { id: 16, dateTime: 1797927130, actor: 'sina', key: 'config', action: 'set', obj: '{"log":{}}', index: 2 },
  { id: 15, dateTime: 1797909547, actor: 'sina', key: 'endpoints', action: 'new' },
  { id: 14, dateTime: 1797900000, actor: 'sina', key: 'inbounds', action: 'new' },
  { id: 13, dateTime: 1797800000, actor: 'sina', key: 'tls', action: 'edit' },
  { id: 12, dateTime: 1797700000, actor: 'sina', key: 'tls', action: 'del' },
  { id: 11, dateTime: 1797600000, actor: 'sina', key: 'route', action: 'set' },
  { id: 10, dateTime: 1797500000, actor: 'sina', key: 'outbounds', action: 'edit' },
  { id: 9, dateTime: 1797400000, actor: 'sina', key: 'clients', action: 'new' },
]

let usersList: TestUser[] = []
let tokenList: TestToken[] = []
let changesList: TestChange[] = []
let changesCalls: Record<string, unknown>[] = []
let nextTokenId = 7

const t = (key: string, values?: Record<string, unknown>) => values ? i18n.global.t(key, values) : i18n.global.t(key)

const mountPage = async (options?: { users?: TestUser[], tokens?: TestToken[], changes?: TestChange[] }) => {
  usersList = options?.users ?? defaultUsers()
  tokenList = options?.tokens ?? []
  changesList = options?.changes ?? defaultChanges()
  changesCalls = []
  nextTokenId = 7

  vi.mocked(HttpUtils.get).mockImplementation(async (path: string, params?: unknown) => {
    if (path == 'api/users') return { success: true, msg: '', obj: usersList }
    if (path == 'api/tokens') return { success: true, msg: '', obj: tokenList }
    if (path == 'api/changes') {
      changesCalls.push((params ?? {}) as Record<string, unknown>)
      return { success: true, msg: '', obj: changesList }
    }
    return { success: true, msg: '', obj: {} }
  })
  vi.mocked(HttpUtils.post).mockImplementation(async (path: string, data: unknown) => {
    if (path == 'api/changePass') return { success: true, msg: '', obj: null }
    if (path == 'api/addToken') {
      const form = data as { desc: string, expiry: number }
      tokenList = [...tokenList, { id: nextTokenId++, desc: form.desc, token: '****', expiry: 0 }]
      return { success: true, msg: '', obj: 'sui_tok_secret' }
    }
    if (path == 'api/deleteToken') {
      const form = data as { id: number }
      tokenList = tokenList.filter(token => token.id != form.id)
      return { success: true, msg: '', obj: null }
    }
    if (path == 'api/delChanges') {
      changesList = []
      return { success: true, msg: '', obj: null }
    }
    return { success: true, msg: '', obj: null }
  })

  const page = mount(Admins, { global: { plugins: [i18n], provide: { loading: ref(false) } } })
  await flushPromises()
  return page
}

const sectionByLabel = (page: ReturnType<typeof mount>, label: string) => {
  return page.findAll('section').find(s => s.attributes('aria-label') == label)!
}

describe('admins page', () => {
  beforeEach(() => {
    vi.mocked(HttpUtils.get).mockReset()
    vi.mocked(HttpUtils.post).mockClear()
  })

  it('shows compact toolbar, summary, admin cards and recent audit preview', async () => {
    const page = await mountPage()
    const text = page.text()

    expect(text).toContain(t('admin.changes'))
    expect(text).toContain(t('admin.api.token'))
    expect(text).toContain(t('admin.recentAudit'))
    expect(text).toContain(t('admin.fullAccess'))
    expect(text).toContain(t('admin.roleFull'))
    expect(text).toContain(t('main.info.active'))

    // Summary strip reads latest login and active IP across admins.
    const summary = sectionByLabel(page, t('admin.summary'))
    const cards = Array.from(summary.element.children).map(el => el.textContent ?? '')
    expect(cards.find(c => c.includes(t('admin.totalAdmins')))).toContain(t('admin.adminCount', { count: 2 }))
    expect(cards.find(c => c.includes(t('admin.activeIp')))).toContain('138.124.36.7')
    expect(cards.find(c => c.includes(t('admin.api.title')))).toContain(t('admin.tokenCount', { count: 0 }))

    // Admin cards
    const adminCards = page.findAll('.admin-card')
    expect(adminCards).toHaveLength(2)
    const sina = page.find('[data-admin-card="sina"]')
    expect(sina.exists()).toBe(true)
    expect(sina.text()).toContain('sina')
    expect(sina.text()).toContain(t('admin.roleFull'))
    expect(sina.text()).toContain('138.124.36.7')
    expect(sina.text()).toContain(t('admin.fullAccess'))
    expect(sina.find('button[aria-label="' + t('actions.edit') + ' ' + t('objects.user') + ' sina"]').exists()).toBe(true)
    expect(sina.find('button[aria-label="' + t('admin.changesDetails') + ' sina"]').exists()).toBe(true)

    // Latest login time in summary matches the newest admin's card.
    const sinaTime = sina.findAll('dd')[1].text()
    expect(cards.find(c => c.includes(t('admin.lastLogin')))).toContain(sinaTime)

    // Recent audit preview: badge shows 10 loaded, table shows first 4 rows.
    const audit = page.findAll('article').find(a => a.text().includes(t('admin.recentAudit')))!
    expect(audit.text()).toContain('10')
    const rows = audit.findAll('tbody tr')
    expect(rows).toHaveLength(4)
    expect(rows[0].text()).toContain('18')
    expect(rows[0].text()).toContain('clients')
    expect(rows[0].text()).toContain(t('actions.edit'))
    expect(rows[1].text()).toContain('17')
    expect(rows[1].text()).toContain(t('actions.del'))
    expect(rows[2].text()).toContain('16')
    expect(rows[2].text()).toContain('config')
    expect(rows[2].text()).toContain(t('actions.set'))
    expect(rows[3].text()).toContain('15')
    expect(rows[3].text()).toContain('endpoints')
    expect(rows[3].text()).toContain(t('actions.new'))

    expect(rows[0].find('span').classes()).toContain('bg-light-primary-container')
    expect(rows[1].find('span').classes()).toContain('bg-light-error-container')
    expect(rows[2].find('span').classes()).toContain('bg-light-warning-container')
    expect(rows[3].find('span').classes()).toContain('bg-light-success-container')
    expect(changesCalls[0]).toEqual({ a: '', k: '', c: 10 })

    page.unmount()
  })

  it('searches admin cards without hiding the recent audit table', async () => {
    const page = await mountPage()
    const search = page.find('#admins-search')

    await search.setValue('138.124')
    expect(page.findAll('.admin-card')).toHaveLength(1)
    expect(page.find('[data-admin-card="sina"]').exists()).toBe(true)
    expect(page.findAll('tbody tr')).toHaveLength(4)

    await search.setValue('backup')
    expect(page.findAll('.admin-card')).toHaveLength(1)
    expect(page.find('[data-admin-card="backup"]').exists()).toBe(true)

    await search.setValue('nothing-matches')
    expect(page.findAll('.admin-card')).toHaveLength(0)
    expect(page.findAll('tbody tr')).toHaveLength(4)

    await search.setValue('')
    expect(page.findAll('.admin-card')).toHaveLength(2)

    page.unmount()
  })

  it('creates and deletes API tokens and keeps the summary in sync', async () => {
    const page = await mountPage()
    expect(page.find('#summary-tokens-count').text()).toContain(t('admin.tokenCount', { count: 0 }))

    await page.findAll('button').find(b => b.text().includes(t('admin.api.token')))!.trigger('click')
    await flushPromises()

    const dialog = () => page.find('[role="dialog"]')
    expect(dialog().exists()).toBe(true)
    expect(dialog().text()).toContain(t('admin.api.title'))
    expect(dialog().text()).toContain(t('admin.api.empty'))

    // Open the compact create form.
    const newTokenBtn = dialog().findAll('footer button').find(b => b.text().includes(t('actions.add') + ' ' + t('admin.api.token')))!
    await newTokenBtn.trigger('click')
    const desc = dialog().find('input[type="text"]')
    await desc.setValue('CI token')
    const expiry = dialog().find('input[type="number"]')
    expect((expiry.element as HTMLInputElement).value).toBe('30')

    // Inner form save is disabled while no request is running, so it runs addToken.
    const innerAdd = dialog().findAll('button').find(b => b.text().includes(t('actions.add')) && !b.text().includes(t('admin.api.token')))!
    await innerAdd.trigger('click')
    await flushPromises()

    expect(vi.mocked(HttpUtils.post)).toHaveBeenCalledWith('api/addToken', { desc: 'CI token', expiry: 30 })
    const tokenInput = dialog().find('input[readonly]')
    expect((tokenInput.element as HTMLInputElement).value).toBe('sui_tok_secret')
    expect(dialog().find('button[aria-label="' + t('copyToClipboard') + '"]').exists()).toBe(true)
    expect(dialog().text()).toContain('****')
    expect(page.find('#summary-tokens-count').text()).toContain(t('admin.tokenCount', { count: 1 }))

    // Delete the token through its confirm overlay.
    await dialog().find('button[aria-label="' + t('actions.del') + ' 7"]').trigger('click')
    const confirm = page.find('[role="dialog"]')
    // The token confirm is nested inside the token modal, so pick the innermost overlay.
    const overlays = page.findAll('[role="dialog"]')
    const tokenConfirm = overlays[overlays.length - 1]
    expect(tokenConfirm.text()).toContain(t('confirm'))
    expect(confirm.exists()).toBe(true)
    await tokenConfirm.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()

    expect(vi.mocked(HttpUtils.post)).toHaveBeenCalledWith('api/deleteToken', { id: 7 })
    expect(dialog().text()).toContain(t('admin.api.empty'))
    expect(page.find('#summary-tokens-count').text()).toContain(t('admin.tokenCount', { count: 0 }))

    // Closing the modal keeps the synced count.
    await dialog().findAll('footer button').find(b => b.text().includes(t('actions.close')))!.trigger('click')
    await flushPromises()
    expect(page.find('[role="dialog"]').exists()).toBe(false)
    expect(page.find('#summary-tokens-count').text()).toContain(t('admin.tokenCount', { count: 0 }))

    page.unmount()
  })

  it('filters, expands and deletes changes in the audit modal', async () => {
    const page = await mountPage()

    await page.findAll('button').find(b => b.text().includes(t('admin.viewAll')))!.trigger('click')
    await flushPromises()

    const dialog = () => page.find('[role="dialog"]')
    expect(dialog().text()).toContain(t('admin.auditTitle'))
    expect(dialog().findAll('tbody tr')).toHaveLength(10)

    // Filters call api/changes with the chosen values.
    await dialog().find('#changes-actor').setValue('sina')
    expect(changesCalls[changesCalls.length - 1]).toEqual({ a: 'sina', k: '', c: 10 })
    await dialog().find('#changes-key').setValue('clients')
    expect(changesCalls[changesCalls.length - 1]).toEqual({ a: 'sina', k: 'clients', c: 10 })
    await dialog().find('#changes-count').setValue('20')
    expect(changesCalls[changesCalls.length - 1]).toEqual({ a: 'sina', k: 'clients', c: 20 })

    // Refresh re-reads with the current filters.
    const beforeRefresh = changesCalls.length
    await dialog().find('button[aria-label="' + t('actions.update') + '"]').trigger('click')
    await flushPromises()
    expect(changesCalls.length).toBe(beforeRefresh + 1)

    // Expanding a row shows the changed payload and its index.
    await dialog().find('button[aria-label="' + t('admin.changesDetails') + ' 16"]').trigger('click')
    expect(dialog().text()).toContain('Index: 2')
    expect(dialog().text()).toContain('{"log":{}}')

    // Delete all opens a confirm dialog and clears the list.
    await dialog().find('button[aria-label="' + t('admin.delChanges') + '"]').trigger('click')
    const overlays = page.findAll('[role="dialog"]')
    const confirm = overlays[overlays.length - 1]
    expect(confirm.text()).toContain(t('confirm'))
    await confirm.findAll('button').find(b => b.text().includes(t('no')))!.trigger('click')
    expect(vi.mocked(HttpUtils.post)).not.toHaveBeenCalledWith('api/delChanges', null)

    await dialog().find('button[aria-label="' + t('admin.delChanges') + '"]').trigger('click')
    const confirmAgain = page.findAll('[role="dialog"]').slice(-1)[0]
    await confirmAgain.findAll('button').find(b => b.text().includes(t('yes')))!.trigger('click')
    await flushPromises()
    expect(vi.mocked(HttpUtils.post)).toHaveBeenCalledWith('api/delChanges', null)
    expect(dialog().text()).toContain(t('admin.noChanges'))

    // Closing the modal refreshes the preview table, now empty.
    await dialog().find('button[aria-label="' + t('actions.close') + '"]').trigger('click')
    await flushPromises()
    expect(page.find('[role="dialog"]').exists()).toBe(false)
    expect(page.findAll('tbody tr')[0].text()).toContain(t('admin.noChanges'))

    page.unmount()
  })

  it('validates and saves admin credential changes', async () => {
    vi.useFakeTimers()
    const page = await mountPage()

    const sina = page.find('[data-admin-card="sina"]')
    await sina.find('button[aria-label="' + t('actions.edit') + ' ' + t('objects.user') + ' sina"]').trigger('click')
    await flushPromises()

    const dialog = () => page.find('[role="dialog"]')
    expect(dialog().text()).toContain(t('admin.changeCred') + ' sina')
    const inputs = dialog().findAll('input')
    expect(inputs).toHaveLength(3)
    const saveBtn = dialog().findAll('footer button').find(b => b.text().includes(t('actions.save')))!

    // Empty fields are reported instead of posting.
    await saveBtn.trigger('click')
    expect(dialog().text()).toContain(t('login.unRules'))
    expect(dialog().text()).toContain(t('login.pwRules'))
    expect(HttpUtils.post).not.toHaveBeenCalled()

    await inputs[0].setValue('admin')
    await inputs[1].setValue('root')
    await inputs[2].setValue('secret')
    await saveBtn.trigger('click')
    await flushPromises()
    expect(vi.mocked(HttpUtils.post)).toHaveBeenCalledWith('api/changePass', {
      id: 1,
      oldPass: 'admin',
      newUsername: 'root',
      newPass: 'secret',
    })

    vi.advanceTimersByTime(500)
    await flushPromises()
    expect(page.find('[role="dialog"]').exists()).toBe(false)
    vi.useRealTimers()

    page.unmount()
  })

  it('shows compact empty states when there is no data', async () => {
    const page = await mountPage({ users: [], tokens: [], changes: [] })

    const summary = sectionByLabel(page, t('admin.summary'))
    const cards = Array.from(summary.element.children).map(el => el.textContent ?? '')
    expect(cards.find(c => c.includes(t('admin.totalAdmins')))).toContain(t('admin.adminCount', { count: 0 }))
    expect(cards.find(c => c.includes(t('admin.lastLogin')))).toContain('-')
    expect(cards.find(c => c.includes(t('admin.activeIp')))).toContain('-')
    expect(cards.find(c => c.includes(t('admin.api.title')))).toContain(t('admin.tokenCount', { count: 0 }))

    expect(page.findAll('.admin-card')).toHaveLength(0)
    const audit = page.findAll('article').find(a => a.text().includes(t('admin.recentAudit')))!
    expect(audit.text()).toContain(t('admin.noChanges'))

    page.unmount()
  })
})
