import { describe, expect, it } from 'vitest'
import { formatHourLabel, formatPedidos, formatShareBps } from './share.js'

describe('formatShareBps', () => {
  it('rounds basis points to a percent label', () => {
    expect(formatShareBps(8333)).toBe('83%')
    expect(formatShareBps(0)).toBe('0%')
  })
})

describe('formatHourLabel', () => {
  it('pads shop-local hours', () => {
    expect(formatHourLabel(9)).toBe('09h')
    expect(formatHourLabel(21)).toBe('21h')
  })
})

describe('formatPedidos', () => {
  it('singularizes a single order', () => {
    expect(formatPedidos(1)).toBe('1 pedido')
    expect(formatPedidos(0)).toBe('0 pedidos')
    expect(formatPedidos(3)).toBe('3 pedidos')
  })
})
