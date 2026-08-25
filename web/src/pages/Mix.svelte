<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { channelLabel } from '../lib/channel.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let channels = []

  $: list = Array.isArray(channels) ? channels : []
  $: total = list.reduce((sum, c) => sum + Number(c.gmvCents || 0), 0)

  function pct(cents) {
    if (!total) return '0%'
    return `${Math.round((Number(cents) / total) * 100)}%`
  }
</script>

<svelte:head>
  <title>Canais · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="mix">
  <section class="mx-auto max-w-5xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Live vs vídeo vs vitrine</h1>
        <p class="mt-2 text-sm text-mute">Onde o GMV nasce. A lojista não precisa mais adivinhar canal por canal.</p>
      </div>
      <PeriodToggle {period} base="/mix" />
    </div>
    <div class="grid gap-4 md:grid-cols-3">
      {#if list.length === 0}
        <p class="text-sm text-mute">Sem mix neste período.</p>
      {:else}
        {#each list as ch}
          <article class="glass-panel rounded-xl p-5">
            <p class="label-caps text-pulse">{channelLabel(ch.channel)}</p>
            <p class="mt-3 text-3xl font-extrabold text-live">{formatBRLFromCents(ch.gmvCents)}</p>
            <p class="mt-1 text-sm text-mute">{pct(ch.gmvCents)} do GMV</p>
            <p class="mt-4 text-xs text-mute">{ch.orderCount} pedidos · {ch.creatorCount} influencers</p>
          </article>
        {/each}
      {/if}
    </div>
  </section>
</AppLayout>
