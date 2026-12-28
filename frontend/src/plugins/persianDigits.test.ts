import { describe, it, expect } from 'vitest'
import { toPersianDigits, convertTree } from './persianDigits'

describe('toPersianDigits', () => {
  it('writes every ascii digit as its persian numeral', () => {
    expect(toPersianDigits('0123456789')).toBe('۰۱۲۳۴۵۶۷۸۹')
  })

  it('keeps the rest of the string as it was', () => {
    expect(toPersianDigits('1.20 GB/s - 43%')).toBe('۱.۲۰ GB/s - ۴۳%')
  })

  it('leaves text without ascii digits alone', () => {
    expect(toPersianDigits('سلام ۱۲')).toBe('سلام ۱۲')
  })
})

describe('convertTree', () => {
  const tree = (html: string): HTMLElement => {
    const root = document.createElement('div')
    root.innerHTML = html
    return root
  }

  it('converts displayed figures', () => {
    const root = tree('<span>12 MB</span><b>43%</b>')
    convertTree(root)
    expect(root.querySelector('span')?.textContent).toBe('۱۲ MB')
    expect(root.querySelector('b')?.textContent).toBe('۴۳%')
  })

  it('leaves edit boxes, code, logs and commands as written', () => {
    const root = tree('<textarea>12</textarea><input value="12"><code>v1.2</code><pre>12:30 log</pre>')
    convertTree(root)
    expect(root.querySelector('textarea')?.textContent).toBe('12')
    expect(root.querySelector('code')?.textContent).toBe('v1.2')
    expect(root.querySelector('pre')?.textContent).toBe('12:30 log')
  })

  it('leaves icon ligatures alone so the glyph still resolves', () => {
    const root = tree('<span class="material-symbols-outlined">qr_code_2</span>')
    convertTree(root)
    expect(root.querySelector('span')?.textContent).toBe('qr_code_2')
  })

  it('honours an explicit opt-out for an identifier', () => {
    const root = tree('<span data-digits="latin">user_123</span><span>user_123</span>')
    convertTree(root)
    const spans = root.querySelectorAll('span')
    expect(spans[0].textContent).toBe('user_123')
    expect(spans[1].textContent).toBe('user_۱۲۳')
  })
})
