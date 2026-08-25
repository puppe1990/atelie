<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { channelLabel } from '../lib/channel.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let products = []

  $: list = Array.isArray(products) ? products : []
</script>

<svelte:head>
  <title>Produtos · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="products">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Produtos que convertem</h1>
        <p class="mt-2 text-sm text-mute">O que a live vende de verdade, e quem puxa cada SKU.</p>
      </div>
      <PeriodToggle {period} base="/products" />
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      {#if list.length === 0}
        <p class="text-sm text-mute">Nenhum produto vendido neste período.</p>
      {:else}
        {#each list as p, i}
          <article class="glass-panel rounded-xl p-4">
            <p class="label-caps text-mute">#{i + 1} · {channelLabel(p.channelHint)}</p>
            <h2 class="mt-1 text-lg font-extrabold">{p.name}</h2>
            <p class="mt-3 text-2xl font-extrabold text-live">{formatBRLFromCents(p.gmvCents)}</p>
            <p class="mt-1 text-xs text-mute">{p.orderCount} pedidos · topo @{p.topHandle || '—'}</p>
          </article>
        {/each}
      {/if}
    </div>
  </section>
</AppLayout>
