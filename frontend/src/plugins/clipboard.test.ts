import { describe, it, expect, vi, afterEach } from 'vitest'
import { copyBySelection, copyText } from './clipboard'

// jsdom has no copy command of its own: each test stubs what the browser
// would answer, so the copy reports what really happened.
describe('clipboard', () => {
  afterEach(() => {
    document.body.innerHTML = ''
    vi.restoreAllMocks()
  })

  it('copies by selection and reports what the browser answered', () => {
    const exec = vi.fn(() => true)
    Object.defineProperty(document, 'execCommand', { configurable: true, value: exec })

    expect(copyBySelection('vless://abc')).toBe(true)
    expect(exec).toHaveBeenCalledWith('copy')
    // The temporary field it copied from is removed again.
    expect(document.querySelectorAll('textarea')).toHaveLength(0)
  })

  it('reports a refused selection copy instead of success', () => {
    Object.defineProperty(document, 'execCommand', { configurable: true, value: vi.fn(() => false) })

    expect(copyBySelection('vless://abc')).toBe(false)
    expect(document.querySelectorAll('textarea')).toHaveLength(0)
  })

  it('uses the clipboard API when the page is secure', async () => {
    const writeText = vi.fn(async () => {})
    Object.defineProperty(window, 'isSecureContext', { configurable: true, value: true })
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } })

    await expect(copyText('hello')).resolves.toBe(true)
    expect(writeText).toHaveBeenCalledWith('hello')
  })

  it('falls back to the selection copy when the clipboard API refuses', async () => {
    const writeText = vi.fn(async () => { throw new Error('refused') })
    const exec = vi.fn(() => true)
    Object.defineProperty(window, 'isSecureContext', { configurable: true, value: true })
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } })
    Object.defineProperty(document, 'execCommand', { configurable: true, value: exec })

    await expect(copyText('hello')).resolves.toBe(true)
    expect(writeText).toHaveBeenCalledWith('hello')
    expect(exec).toHaveBeenCalledWith('copy')
  })

  it('reports a copy that the browser refused', async () => {
    Object.defineProperty(window, 'isSecureContext', { configurable: true, value: false })
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined })
    Object.defineProperty(document, 'execCommand', { configurable: true, value: vi.fn(() => false) })

    await expect(copyText('hello')).resolves.toBe(false)
  })
})
