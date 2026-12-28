import { describe, it, expect } from 'vitest'
import RandomUtil from './randomUtil'

describe('randomUsername', () => {
  it('returns the asked length of lowercase letters and digits', () => {
    for (let i = 0; i < 50; i++) {
      expect(RandomUtil.randomUsername(16)).toMatch(/^[a-z0-9]{16}$/)
    }
  })

  it('always holds a digit', () => {
    for (let i = 0; i < 200; i++) {
      expect(RandomUtil.randomUsername(16), 'no digit in the username').toMatch(/[0-9]/)
      expect(RandomUtil.randomUsername(1)).toMatch(/[0-9]/)
    }
  })

  it('returns an empty name for a length of zero', () => {
    expect(RandomUtil.randomUsername(0)).toBe('')
    expect(RandomUtil.randomUsername(-3)).toBe('')
  })
})
