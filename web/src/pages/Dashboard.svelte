<script>
  import { router } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import RankingTable from '../components/RankingTable.svelte'
  import { formatBRLFromCents } from '../lib/money.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let rows = []
  export let syncing = false
  export let shopError = false

  $: list = Array.isArray(rows) ? rows : []
  $: gmv = list.reduce((sum, row) => sum + Number(row.gmvCents || 0), 0)
  $: orders = list.reduce((sum, row) => sum + Number(row.ordersCount || 0), 0)
  $: viewers = list.reduce((sum, row) => sum + Number(row.viewersCount || 0), 0)
  $: liveCount = list.reduce((sum, row) => sum + Number(row.liveCount || 0), 0)
  $: lead = list[0]

  function retry() {
    router.post(`/shops/${shop.id}/sync`)
  }

  function formatInt(n) {
    return new Intl.NumberFormat('pt-BR').format(Number(n) || 0)
  }
</script>

<svelte:head>
  <title>Ranking das lives · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="ranking">
  <div class="mx-auto grid max-w-7xl grid-cols-1 gap-4 lg:grid-cols-12">
    <div class="flex flex-col gap-4 lg:col-span-8">
      <div class="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
          <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Ranking das lives</h1>
        </div>
        <nav class="flex gap-2 rounded-full bg-ink/10 p-1">
          <a
            href="/ranking?period=today"
            class="rounded-full px-4 py-1.5 text-sm font-bold {period === 'today' ? 'bg-live text-white neon-live' : 'text-mute hover:text-ink'}"
          >
            Hoje
          </a>
          <a
            href="/ranking?period=7d"
            class="rounded-full px-4 py-1.5 text-sm font-bold {period === '7d' ? 'bg-live text-white neon-live' : 'text-mute hover:text-ink'}"
          >
            7 dias
          </a>
        </nav>
      </div>

      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="glass-panel relative overflow-hidden rounded-xl p-4">
          <p class="label-caps mb-2 flex items-center gap-1 text-mute">GMV</p>
          <p class="text-xl font-extrabold leading-none tracking-tight text-live tabular-nums lg:text-2xl">{formatBRLFromCents(gmv)}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Pedidos</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl">{formatInt(orders)}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Viewers</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl">{formatInt(viewers)}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Lives</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl">{formatInt(liveCount)}</p>
        </div>
      </div>

      <div class="glass-panel rounded-xl p-4">
        <RankingTable {period} {syncing} {shopError} {shop} {rows} onRetry={retry} />
      </div>
    </div>

    <aside class="flex flex-col gap-4 lg:col-span-4">
      <div class="glass-panel overflow-hidden rounded-xl">
        <div class="flex items-center justify-between border-b border-line px-4 py-3">
          <h2 class="flex items-center gap-2 text-sm font-bold">Topo do período</h2>
          {#if lead && Number(lead.gmvCents) > 0}
            <span class="rounded-full bg-live/20 px-2 py-0.5 text-[10px] font-bold text-live">HOT</span>
          {/if}
        </div>
        <div class="p-4">
          {#if lead}
            <p class="label-caps text-mute">Maior GMV</p>
            <a href={`/creators/${lead.creatorId}?period=${period}`} class="mt-1 block text-xl font-extrabold text-ink hover:text-live">
              @{lead.handle}
            </a>
            <p class="mt-3 text-2xl font-extrabold text-live">{formatBRLFromCents(lead.gmvCents)}</p>
            <p class="mt-1 text-xs text-mute">
              {formatInt(lead.ordersCount)} pedidos · {formatInt(lead.viewersCount)} viewers
            </p>
          {:else}
            <p class="text-sm text-mute">Sem dados ainda.</p>
          {/if}
        </div>
      </div>
    </aside>
  </div>
</AppLayout>
