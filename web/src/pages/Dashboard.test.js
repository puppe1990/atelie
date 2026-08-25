import { render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import RankingTable from '../components/RankingTable.svelte'

describe('RankingTable', () => {
  it('shows pulling copy when syncing with no lives', () => {
    render(RankingTable, {
      props: {
        period: '7d',
        syncing: true,
        shopError: false,
        shop: { id: 1 },
        rows: [],
      },
    })
    expect(screen.getByText(/Puxando as lives/i)).toBeInTheDocument()
  })

  it('shows empty period copy', () => {
    render(RankingTable, {
      props: {
        period: 'today',
        syncing: false,
        shopError: false,
        shop: { id: 1 },
        rows: [{ creatorId: 1, handle: 'carla_parada', liveCount: 0, gmvCents: 0, ordersCount: 0, viewersCount: 0 }],
      },
    })
    expect(screen.getByText(/Nenhuma live neste período/i)).toBeInTheDocument()
  })

  it('shows failed sync banner and retries via callback', async () => {
    const onRetry = vi.fn()
    const { container } = render(RankingTable, {
      props: {
        period: '7d',
        syncing: false,
        shopError: true,
        shop: { id: 1, lastSyncError: 'tiktok 429' },
        rows: [],
        onRetry,
      },
    })
    expect(screen.getByText(/tiktok 429/)).toBeInTheDocument()
    expect(container.querySelector('form')).toBeNull()
    const button = screen.getByRole('button', { name: /Tentar de novo/i })
    expect(button).toHaveAttribute('type', 'button')
    await button.click()
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('renders ranked handles, formatted GMV, and last live', () => {
    const lastLiveAt = '2026-08-16T15:30:00.000Z'
    render(RankingTable, {
      props: {
        period: '7d',
        syncing: false,
        shopError: false,
        shop: { id: 1 },
        rows: [
          { creatorId: 1, handle: 'ana_vendas', liveCount: 1, gmvCents: 50000, ordersCount: 4, viewersCount: 100, lastLiveAt },
          { creatorId: 2, handle: 'bia_engaja', liveCount: 1, gmvCents: 1000, ordersCount: 1, viewersCount: 8000 },
        ],
      },
    })
    expect(screen.getByText('ana_vendas')).toBeInTheDocument()
    expect(screen.getByText('bia_engaja')).toBeInTheDocument()
    expect(screen.getByText(/500,00/)).toBeInTheDocument()
    expect(screen.getByText('Última live')).toBeInTheDocument()
    expect(screen.getByText(new Date(lastLiveAt).toLocaleString('pt-BR'))).toBeInTheDocument()
    expect(screen.getByText('—')).toBeInTheDocument()
  })
})
