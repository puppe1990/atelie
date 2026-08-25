import { render, screen } from '@testing-library/svelte'
import { describe, expect, it } from 'vitest'
import SkuMarginList from './SkuMarginList.svelte'

describe('SkuMarginList', () => {
  it('asks the beginner to register three SKUs', () => {
    render(SkuMarginList, { props: { cards: [] } })
    expect(screen.getByText(/Cadastre seus 3 SKUs/i)).toBeInTheDocument()
  })

  it('shows contribution and pieces per day', () => {
    render(SkuMarginList, {
      props: {
        cards: [
          {
            sku: { name: 'Vestido Midi', priceCents: 12900, costCents: 4500 },
            contributionCents: 8400,
            contributionBps: 6511,
            piecesPerDay: 26,
            breakEvenUnits: 66,
            breakEvenOk: true,
          },
        ],
      },
    })
    expect(screen.getByText('Vestido Midi')).toBeInTheDocument()
    expect(screen.getByText(/84,00/)).toBeInTheDocument()
    expect(screen.getByText(/26 peças\/dia/)).toBeInTheDocument()
  })
})
