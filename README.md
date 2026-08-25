# Ateliê

Sistema da lojista iniciante de moda: **ganhar com poucos SKUs e mais margem**.

Une o que hoje se vende separado:

1. **Conteúdo** — storytelling de Instagram a partir da loja e do que ela quer demonstrar
2. **Anúncio** — Shopee, TikTok e Nini, com ROAS
3. **Operação** — DRE, fluxo de caixa, margem de contribuição, ponto de equilíbrio, chão de fábrica (peças/dia, segundos/peça)

O ranking de lives do [live-rank](../live-rank) entra como módulo (`/ranking`).

Fork do Cais app `live-rank` (Go + Inertia + Svelte 5 + SQLite).

## Quick start

```bash
cais install
cais db migrate
cais db seed
cais dev          # http://localhost:8080
cais jobs work    # só precisa se for conectar loja TikTok pela UI
```

Login: `demo@example.com` / `password`.

Home autenticada é o cockpit das 3 peças (Vestido Midi, Conjunto Linho, Camisa Oversized).

## Stack

- Go 1.26 + gonertia
- Svelte 5 + @inertiajs/svelte
- Tailwind CSS 3.x
- SQLite (modernc.org/sqlite, no CGO)
- Cais `github.com/puppe1990/cais` v0.8.1

## Tests

```bash
go test ./...
npm run test:fe
```

TDD é regra. Ver [AGENTS.md](AGENTS.md).
