<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { formatPedidos } from '../lib/share.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let pairs = []

  $: list = Array.isArray(pairs) ? pairs : []
</script>

<svelte:head>
  <title>Combos · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="pares">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Quem vende o quê</h1>
        <p class="mt-2 text-sm text-mute">Combo influencer × SKU. Manda amostra de quem já converte o produto.</p>
      </div>
      <PeriodToggle {period} base="/pares" />
    </div>
    <div class="grid gap-4 md:grid-cols-2">
      {#if list.length === 0}
        <p class="text-sm text-mute">Nenhum combo neste período.</p>
      {:else}
        {#each list as pair, i}
          <article class="glass-panel rounded-xl p-4">
            <p class="label-caps text-mute">#{i + 1}</p>
            <h2 class="mt-1 text-lg font-extrabold">@{pair.handle}</h2>
            <p class="mt-1 text-sm text-pulse">{pair.productName}</p>
            <p class="mt-3 text-2xl font-extrabold text-live">{formatBRLFromCents(pair.gmvCents)}</p>
            <p class="mt-1 text-xs text-mute">{formatPedidos(pair.orderCount)} neste combo</p>
          </article>
        {/each}
      {/if}
    </div>
  </section>
</AppLayout>
