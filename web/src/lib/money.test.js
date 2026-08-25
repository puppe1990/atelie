import { describe, expect, it } from 'vitest'
import { formatBRLFromCents, formatROAS } from './money.js'

describe('formatBRLFromCents', () => {
  it('formats centavos', () => {
    expect(formatBRLFromCents(150000)).toMatch(/1\.500,00/)
  })
  it('treats null as zero', () => {
    expect(formatBRLFromCents(null)).toMatch(/0,00/)
  })
})

describe('formatROAS', () => {
  it('formats basis points as multiple', () => {
    expect(formatROAS(45000)).toBe('4,5x')
    expect(formatROAS(0)).toBe('0x')
  })
})
