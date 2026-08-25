# Live Rank — Design Spec

**Date:** 2026-08-16
**Status:** Approved for implementation planning
**Stack:** [cais](https://github.com/puppe1990/cais) (Go + Inertia.js + Svelte 5 + Tailwind + SQLite + jobs)
**Path:** `/Users/matheuspuppe/Desktop/Projetos/live-rank`
**Module:** `github.com/puppe1990/atelie`

## 1. Goal

Painel multi-loja para a seller de TikTok Shop ver **quais influencers das lives geram mais retorno e engajamento**, sem abrir live por live todo dia.

Origem do problema (áudio da lojista): nenhum sistema mostra isso; o trabalho atual é acompanhar uma por uma diariamente.

Primeira tela responde: **quais influencers das lives deram mais GMV neste período, e qual o engajamento de cada uma.**

## 2. Users and tenancy

| Layer     | Behavior                                                                                                                                     |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| App login | Sessão Cais (email/senha). Signup habilitado. PT-BR.                                                                                         |
| Tenant    | Cada user pode ter uma ou mais `shops`. Toda query de ranking/lives filtra por `shop_id` da shop ativa **e** `shops.user_id` do user logado. |
| TikTok    | Neste ciclo a conexão cria uma shop `sandbox`. OAuth real do Partner Center fica de fora.                                                    |

Fluxo: `login` → se não há shop → `/shops/new` → dashboard (`/`).

Dev seed: `demo@example.com` / `password`, uma shop sandbox já sincronizada.

## 3. Architecture

```
Browser (Svelte 5 + Inertia)
  → Go handlers (session + CSRF)
      → internal/rank  (query + ordenação)
      → internal/store (SQLite)
      → internal/tiktok (interface; impl sandbox)
      → cais jobs: SyncShopLives
```

O ranking **não** chama TikTok no request. HTTP só lê SQLite. Sync roda no worker.

```
Connect shop / Retry sync
  → enqueue SyncShopLives {shop_id}
      → tiktok.Catalog.ListCreators + ListLives
      → upsert creators + lives
      → insert sync_runs
```

### Module boundaries

| Package             | Does                                                             | Depends on        |
| ------------------- | ---------------------------------------------------------------- | ----------------- |
| `internal/tiktok`   | Contrato + sandbox. Shape estável para a API oficial.            | nada do HTTP      |
| `internal/rank`     | Filtra período, agrega, ordena. Funções puras sobre slices/rows. | models, não HTTP  |
| `internal/store`    | CRUD/upsert, queries por `shop_id`, `sync_runs`                  | SQLite            |
| `internal/jobs`     | `SyncShopLives`                                                  | tiktok + store    |
| `internal/handlers` | Inertia pages, enqueue, flash                                    | store, jobs, rank |

### Out of scope (this cycle)

- OAuth Partner Center / App Store TikTok
- Implementação HTTP da API oficial (só o contrato + sandbox)
- Mural “ao vivo agora” como home
- Vídeos curtos, showcase, open/target collaboration
- ROI com custo de produto, ads ou comissão
- Fórmula composta GMV+engajamento no sort padrão
- Playwright / e2e de browser
- Multi-moeda (só BRL)

## 4. First screen (from the audio)

Not a live wall. A **creator ranking table**.

| Control | Default                                                   | Notes                                     |
| ------- | --------------------------------------------------------- | ----------------------------------------- |
| Period  | `7d`                                                      | Toggle: `today` \| `7d`                   |
| Sort    | GMV desc                                                  | Tie-break: more orders, then more viewers |
| Row     | handle, live count, GMV, orders, viewers (sum), last live | Engagement visible; GMV is the rank       |

- `today` = from 00:00 in shop timezone. Seed timezone: `America/Sao_Paulo`.
- `7d` = last 168 hours from request time.
- Click row → `GET /creators/{id}` lives in the same period, newest first.
- “Ao vivo agora” is not a route in this cycle.

## 5. Screens and routes

| Route                               | Purpose                                                          |
| ----------------------------------- | ---------------------------------------------------------------- |
| `GET/POST /login`, signup, logout   | Cais auth + rate limit                                           |
| `GET/POST /shops/new`               | Connect shop → create `sandbox` shop, enqueue sync, redirect `/` |
| `GET /`                             | Ranking (requires auth + shop)                                   |
| `GET /?period=today` / `?period=7d` | Same page, period query                                          |
| `GET /creators/{id}`                | Creator + lives in period (`period` query, default `7d`)         |
| `POST /shops/{id}/sync`             | Enqueue `SyncShopLives`, flash, 303 `/`                          |

All of the above except login/signup require session. Routes that read shop data also require that the shop belongs to the current user.

Missing shop → 303 `/shops/new`. Foreign shop or creator → 404.

## 6. Data model

Cais defaults (`users`, `sessions`, jobs tables) plus:

### `shops`

| Column           | Type             | Notes                           |
| ---------------- | ---------------- | ------------------------------- |
| id               | INTEGER PK       |                                 |
| user_id          | INTEGER NOT NULL | FK users                        |
| name             | TEXT NOT NULL    |                                 |
| tiktok_shop_id   | TEXT             | sandbox uses a stable fake id   |
| status           | TEXT NOT NULL    | `sandbox`, `connected`, `error` |
| timezone         | TEXT NOT NULL    | default `America/Sao_Paulo`     |
| token_ciphertext | TEXT             | empty in sandbox                |
| last_sync_at     | DATETIME         |                                 |
| last_sync_error  | TEXT             |                                 |
| created_at       | DATETIME         |                                 |

A user may have multiple shops. MVP UI uses the most recently created shop as active (no shop switcher yet). Ranking queries still always pass an explicit `shop_id`.

### `creators`

| Column                             | Type             | Notes    |
| ---------------------------------- | ---------------- | -------- |
| id                                 | INTEGER PK       |          |
| shop_id                            | INTEGER NOT NULL | FK shops |
| tiktok_creator_id                  | TEXT NOT NULL    |          |
| handle                             | TEXT NOT NULL    |          |
| display_name                       | TEXT             |          |
| avatar_url                         | TEXT             |          |
| UNIQUE(shop_id, tiktok_creator_id) |                  |          |

### `lives`

| Column                          | Type                       | Notes                  |
| ------------------------------- | -------------------------- | ---------------------- |
| id                              | INTEGER PK                 |                        |
| shop_id                         | INTEGER NOT NULL           |                        |
| creator_id                      | INTEGER NOT NULL           |                        |
| tiktok_live_id                  | TEXT NOT NULL              |                        |
| title                           | TEXT                       |                        |
| started_at                      | DATETIME NOT NULL          | used for period filter |
| ended_at                        | DATETIME                   |                        |
| gmv_cents                       | INTEGER NOT NULL DEFAULT 0 | never NULL             |
| orders_count                    | INTEGER NOT NULL DEFAULT 0 |                        |
| viewers_count                   | INTEGER NOT NULL DEFAULT 0 |                        |
| likes_count                     | INTEGER NOT NULL DEFAULT 0 |                        |
| comments_count                  | INTEGER NOT NULL DEFAULT 0 |                        |
| UNIQUE(shop_id, tiktok_live_id) |                            |                        |

Period filter uses `started_at`. Null API metrics persist as `0`.

### `sync_runs`

| Column            | Type                       | Notes                                |
| ----------------- | -------------------------- | ------------------------------------ |
| id                | INTEGER PK                 |                                      |
| shop_id           | INTEGER NOT NULL           |                                      |
| status            | TEXT NOT NULL              | `running`, `ok`, `failed`, `partial` |
| creators_upserted | INTEGER NOT NULL DEFAULT 0 |                                      |
| lives_upserted    | INTEGER NOT NULL DEFAULT 0 |                                      |
| error_message     | TEXT                       |                                      |
| started_at        | DATETIME NOT NULL          |                                      |
| finished_at       | DATETIME                   |                                      |

Failed or partial sync **must not** delete existing creators/lives.

There is no `rankings` table. Ranking is:

```sql
SELECT creators.*,
       COUNT(lives.id) AS live_count,
       COALESCE(SUM(lives.gmv_cents), 0) AS gmv_cents,
       COALESCE(SUM(lives.orders_count), 0) AS orders_count,
       COALESCE(SUM(lives.viewers_count), 0) AS viewers_count,
       MAX(lives.started_at) AS last_live_at
FROM creators
LEFT JOIN lives ON lives.creator_id = creators.id
  AND lives.shop_id = creators.shop_id
  AND lives.started_at >= :period_start
WHERE creators.shop_id = :shop_id
GROUP BY creators.id
ORDER BY gmv_cents DESC, orders_count DESC, viewers_count DESC;
```

Creators with zero lives in the period still appear, at the bottom (`COALESCE` keeps sums at 0).

## 7. TikTok connector (`internal/tiktok`)

```go
type Period struct {
    Start time.Time
    End   time.Time
}

type Creator struct {
    TikTokCreatorID string
    Handle          string
    DisplayName     string
    AvatarURL       string
}

type Live struct {
    TikTokLiveID    string
    TikTokCreatorID string
    Title           string
    StartedAt       time.Time
    EndedAt         *time.Time
    GMVCents        int64
    OrdersCount     int64
    ViewersCount    int64
    LikesCount      int64
    CommentsCount   int64
}

type Catalog interface {
    ListCreators(ctx context.Context, shop ShopAuth, period Period) ([]Creator, error)
    ListLives(ctx context.Context, shop ShopAuth, period Period) ([]Live, error)
}
```

`ShopAuth` carries `ShopID` + credentials. Sandbox ignores credentials.

Sandbox fixtures (minimum):

1. Creator with high GMV and several lives (the top rank).
2. Creator with high engagement (viewers/likes) and low GMV.
3. Creator with no live in the selected period.

Same JSON/struct shape the official Affiliate/Analytics client will return later. Official HTTP client is not implemented in this cycle.

## 8. Job `SyncShopLives`

Payload: `{ "shop_id": N }`.

1. Load shop; abort with error if missing.
2. Insert `sync_runs` with `status = running` and `started_at`.
3. Call `ListCreators` then `ListLives` for a window covering the last 7 days plus today (enough to serve both UI periods).
4. Upsert creators, then lives (match creator by `tiktok_creator_id` inside the shop).
5. On full success: `sync_runs.status = ok`, `shops.status` stays `sandbox` or `connected`, clear `last_sync_error`, set `last_sync_at`.
6. On connector error after some upserts: `sync_runs.status = partial`, keep upserted rows, set shop `error` + `last_sync_error`.
7. On connector error before any upsert: `sync_runs.status = failed`, **do not** delete prior rows, set shop `error`.
8. Worker retries 1–2 times via cais jobs `max_attempts`. HTTP never waits on TikTok.

Home treats “puxando as lives…” when the latest `sync_runs` is `running` or when the shop has none.

Enqueue on: successful `POST /shops/new`, `POST /shops/{id}/sync`.

`cais jobs work` is required in dev alongside `cais dev` (document in README). Tests call the job handler directly.

## 9. Error and empty states

| Situation                                                                  | UI                                                                                  |
| -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| No session                                                                 | 303 `/login`                                                                        |
| No shop                                                                    | 303 `/shops/new`                                                                    |
| First sync still running (latest `sync_runs` is `running`, or none exists) | Home copy “puxando as lives…”, no zeroed table pretending nobody sold               |
| No lives in period                                                         | “Nenhuma live neste período”; if period is `today`, offer switch to 7 days          |
| Shop `error`                                                               | Banner “última sync falhou às HH:MM” + **Tentar de novo** (`POST /shops/{id}/sync`) |
| Foreign shop/creator                                                       | 404                                                                                 |
| Null metrics from API                                                      | stored and shown as `0`                                                             |

Money: persist `gmv_cents int64`. Format `R$` only in Svelte.

Sandbox connect always succeeds. When official OAuth exists later, deny/cancel returns to `/shops/new` with flash; that path is not built now.

## 10. UI

- PT-BR.
- Operational SaaS: table, period toggle, flash, sync banner. Not a marketing landing as the logged-in home.
- Public `/` when logged out can stay the Cais home/login CTA.
- GMV as Brazilian real. Viewers/orders as integers.
- Password fields use Cais `PasswordInput.svelte`.
- Do not reactive-write Inertia props into `useForm`.

## 11. Testing

SQLite `:memory:`. No real TikTok HTTP.

**`internal/rank`**

- `today` vs `7d` include/exclude the right lives
- GMV tie → orders, then viewers
- Other `shop_id` never appears
- Null/zero GMV sorts as 0
- Aggregates match the lives in period

**`internal/store`**

- Creator/live upsert is idempotent on the unique keys
- Failed sync does not delete previous lives
- Ranking query is scoped to the shop

**`internal/tiktok` sandbox**

- `ListCreators` / `ListLives` fill the structs above
- Fixtures include the three creator archetypes

**HTTP (Inertia)**

- Unauthenticated `/` → login
- Authenticated without shop → `/shops/new`
- Authenticated with seeded shop → `Dashboard` component, creators ordered by GMV
- Other user’s shop/creator → 404
- `POST /shops/{id}/sync` enqueues job and 303 with flash

**Job**

- Success writes `sync_runs` ok and upserts
- Connector error writes `failed` and keeps prior rows

**Frontend (Vitest, minimum)**

- GMV formatted as `R$`
- Empty period state
- Failed sync banner

## 12. Implementation order

1. `cais new live-rank` in `Desktop/Projetos`, `cais install`, link local cais if needed.
2. Auth already from scaffold; hide unused contact/demo chrome that fights the ranking home.
3. Models + migrations + store tests (`shops`, `creators`, `lives`, `sync_runs`).
4. `internal/rank` tests then implementation.
5. Sandbox catalog + fixtures.
6. `cais g job sync_shop_lives` and job tests.
7. Handlers + Svelte: connect shop, dashboard ranking, creator lives.
8. Seed demo user + sandbox shop + one successful sync of fixtures.

TDD: test first for rank, store, job, and HTTP flows listed above.

## 13. Success criteria

A seller can log in, connect a sandbox shop, and on `/` see a ranking that makes the high-GMV creator first, the high-engagement/low-GMV creator visible with engagement numbers, and the idle creator at the bottom — without opening any live. Sync failure leaves yesterday’s ranking on screen with a retry banner.
