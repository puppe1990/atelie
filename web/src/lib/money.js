export function formatBRLFromCents(cents) {
  const n = Number(cents)
  if (!Number.isFinite(n)) return 'R$ 0,00'
  return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(n / 100)
}

export function formatROAS(bps) {
  const n = Number(bps)
  if (!Number.isFinite(n) || n <= 0) return '0x'
  return `${(n / 10000).toFixed(1).replace('.', ',')}x`
}
