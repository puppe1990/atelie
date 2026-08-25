export function formatShareBps(bps) {
  const n = Number(bps)
  if (!Number.isFinite(n) || n <= 0) return '0%'
  return `${Math.round(n / 100)}%`
}

export function formatHourLabel(hour) {
  const n = Number(hour)
  if (!Number.isFinite(n)) return '—'
  return `${String(Math.max(0, Math.min(23, Math.trunc(n)))).padStart(2, '0')}h`
}

export function formatPedidos(count) {
  const n = Math.max(0, Math.trunc(Number(count) || 0))
  if (n === 1) return '1 pedido'
  return `${n} pedidos`
}
