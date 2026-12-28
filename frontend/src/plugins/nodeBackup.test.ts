import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import api from './api'
import { downloadFromPanel, filenameFromDisposition } from './nodeBackup'

vi.mock('./api', () => ({ default: { get: vi.fn() } }))

const headers = (values: Record<string, string>) => ({
  get: (name: string) => values[name.toLowerCase()] ?? values[name],
})

describe('filenameFromDisposition', () => {
  it('reads a quoted filename', () => {
    expect(filenameFromDisposition('attachment; filename="s-ui_de_20261228-190000.db"', 'fallback.db'))
      .toBe('s-ui_de_20261228-190000.db')
  })

  it('reads an unquoted filename', () => {
    expect(filenameFromDisposition('attachment; filename=backup.zip', 'fallback.zip')).toBe('backup.zip')
  })

  it('reads the RFC 5987 form and keeps its unicode name', () => {
    expect(filenameFromDisposition("attachment; filename*=UTF-8''s-ui_%D8%A2%D9%84%D9%85%D8%A7%D9%86.db", 'fallback.db'))
      .toBe('s-ui_آلمان.db')
  })

  it('falls back when the header names nothing', () => {
    expect(filenameFromDisposition('', 'fallback.db')).toBe('fallback.db')
    expect(filenameFromDisposition('attachment', 'fallback.db')).toBe('fallback.db')
  })
})

describe('downloadFromPanel', () => {
  let click: ReturnType<typeof vi.spyOn>
  const createObjectURL = vi.fn(() => 'blob:backup')
  const revokeObjectURL = vi.fn()

  beforeEach(() => {
    vi.mocked(api.get).mockReset()
    createObjectURL.mockClear()
    revokeObjectURL.mockClear()
    Object.defineProperty(URL, 'createObjectURL', { configurable: true, writable: true, value: createObjectURL })
    Object.defineProperty(URL, 'revokeObjectURL', { configurable: true, writable: true, value: revokeObjectURL })
    click?.mockRestore()
    click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  })

  afterEach(() => {
    click?.mockRestore()
  })

  it('saves the file under the name the server sent and reports node failures', async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: new Blob(['backup-bytes']),
      headers: headers({
        'content-type': 'application/zip',
        'content-disposition': 'attachment; filename="s-ui_backup.zip"',
        'x-node-backup-errors': '2',
      }),
    } as never)

    const result = await downloadFromPanel('api/nodeBackups', { exclude: 'stats' }, 'fallback.zip')
    expect(result).toEqual({ ok: true, errors: 2, filename: 's-ui_backup.zip' })
    expect(api.get).toHaveBeenCalledWith('api/nodeBackups', { params: { exclude: 'stats' }, responseType: 'blob' })
    expect(createObjectURL).toHaveBeenCalled()
    expect(click).toHaveBeenCalled()
  })

  it('turns a JSON answer on a binary download into an error message', async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: new Blob([JSON.stringify({ success: false, msg: 'invalid token: no', obj: null })], { type: 'application/json' }),
      headers: headers({ 'content-type': 'application/json; charset=utf-8' }),
    } as never)

    const result = await downloadFromPanel('api/nodeBackup', { node: 1 }, 'fallback.db')
    expect(result).toEqual({ ok: false, message: 'invalid token: no' })
    expect(createObjectURL).not.toHaveBeenCalled()
  })

  it('reads a rejected request message from its response body', async () => {
    vi.mocked(api.get).mockRejectedValue({
      response: { status: 502, data: new Blob([JSON.stringify({ msg: 'the node answered HTTP 500', success: false, obj: null })]) },
    })

    await expect(downloadFromPanel('api/nodeBackup', { node: 1 })).resolves.toEqual({
      ok: false, message: 'the node answered HTTP 500',
    })
  })

  it('names the status when a rejected request carries no message', async () => {
    vi.mocked(api.get).mockRejectedValue({ response: { status: 503 } })
    await expect(downloadFromPanel('api/nodeBackup', { node: 1 })).resolves.toEqual({ ok: false, message: 'HTTP 503' })
  })
})
