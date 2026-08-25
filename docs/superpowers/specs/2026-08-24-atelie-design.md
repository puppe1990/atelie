# Ateliê — Design Spec

**Date:** 2026-08-24
**Status:** Implementation
**Stack:** same as live-rank (Cais: Go + Inertia.js + Svelte 5 + Tailwind + SQLite)
**Path:** `/Users/matheuspuppe/Desktop/Projetos/atelie`
**Module:** `github.com/puppe1990/atelie`
**Origin:** fork of live-rank + stakeholder voice notes (2026-08-24)

## Goal

Sistema único para lojista iniciante de moda **ganhar com poucos SKUs e mais margem**. Une o que hoje se vende separado:

1. **Conteúdo** — storytelling de Instagram a partir da descrição da loja e do que ela quer demonstrar
2. **Anúncio** — subir e olhar ads de Shopee, TikTok e Nini
3. **Operação** — DRE, fluxo de caixa, margem de contribuição, ponto de equilíbrio, chão de fábrica (peças/dia, segundos/peça)

Live Rank entra como módulo: ranking de lives/influencers. A home não é o mural de lives; é o cockpit de margem com **3 SKUs**.

## Users

Same as live-rank: Cais login, one active shop per user (latest). PT-BR. Beginner copy. Demo: `demo@example.com` / `password`.

## First screen

`GET /` answers: **com estes 3 SKUs, estou no lucro? quantas peças preciso? a costureira dá conta hoje?**

Not a live wall. Cards: contribution per SKU, break-even units, DRE result, cash, factory pieces/day, best ad channel.

## Routes (new)

| Route                | Purpose                                    |
| -------------------- | ------------------------------------------ |
| `GET /`              | Cockpit (margin / 3 SKUs)                  |
| `GET /ranking`       | Live Rank table (previous home)            |
| `GET/POST /skus`     | Catalog: cost, price, seconds/piece, story |
| `GET /dre`           | DRE of the month                           |
| `GET/POST /caixa`    | Cash in/out                                |
| `GET /fabrica`       | Pieces/day per SKU                         |
| `GET/POST /conteudo` | Store story + Instagram briefs             |
| `GET/POST /anuncios` | Ads by channel (shopee, tiktok, nini)      |

Existing live-rank routes stay (`/orders`, `/products`, `/mix`, `/lives`, `/horarios`, `/risco`, `/pares`, TikTok connect).

## Domain math (integers, cents, bps)

- Unit contribution = price − cost
- Contribution bps = (price − cost) × 10000 / price (0 if price ≤ 0)
- Break-even units = ceil(fixed / unit contribution); unreachable if contribution ≤ 0
- DRE: receita − CMV = bruto; bruto − variáveis (ads) = margem de contribuição; − fixos = resultado
- Cash: opening + inflows − outflows
- Pieces/day = work_seconds_per_day / seconds_per_piece (0 if seconds ≤ 0)
- Ad ROAS bps = GMV × 10000 / spend (0 if spend ≤ 0)

No floats in Go money.

## Data (shop-scoped)

`skus`, `store_stories`, `content_briefs`, `ads`, `cash_entries`, `month_books`, `sku_sales`. Ranking tables unchanged.

## Out of scope

- LLM copy generation (templates only)
- Real Shopee/Nini APIs
- Billing / R$200/mês
- Official TikTok OAuth changes
- Multi-shop switcher
