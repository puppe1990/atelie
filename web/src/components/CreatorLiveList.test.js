import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import CreatorLiveList from './CreatorLiveList.svelte'

describe('CreatorLiveList', () => {
  it('shows empty period copy', () => {
    render(CreatorLiveList, { props: { lives: [] } })
    expect(screen.getByText(/Nenhuma live neste período/i)).toBeInTheDocument()
  })

  it('renders live title, formatted GMV, orders, and viewers', () => {
    const startedAt = '2026-08-16T15:30:00.000Z'
    render(CreatorLiveList, {
      props: {
        lives: [
          { title: 'Recente', startedAt, gmvCents: 50000, ordersCount: 4, viewersCount: 100 },
        ],
      },
    })
    expect(screen.getByText('Recente')).toBeInTheDocument()
    expect(screen.getByText(/500,00/)).toBeInTheDocument()
    expect(screen.getByText('4')).toBeInTheDocument()
    expect(screen.getByText('100')).toBeInTheDocument()
    expect(screen.getByText(new Date(startedAt).toLocaleString('pt-BR'))).toBeInTheDocument()
  })
})
