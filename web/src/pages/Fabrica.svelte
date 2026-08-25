<script>
  import AppLayout from '../components/AppLayout.svelte'
  import SkuMarginList from '../components/SkuMarginList.svelte'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let cards = []
  export let book = {}
  export let lots = []

  $: sewn = Array.isArray(lots) ? lots : []
  $: names = Object.fromEntries((Array.isArray(cards) ? cards : []).map((c) => [c.sku?.id, c.sku?.name]))
</script>

<svelte:head>
  <title>Fábrica · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="fabrica">
  <section class="mx-auto max-w-6xl">
    <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Chão de fábrica</h1>
    <p class="mt-2 text-sm text-mute">
      Quantas peças a costureira faz por dia, quantos segundos cada uma leva.
      Jornada de {Math.round((book.workSecondsPerDay || 28800) / 3600)}h.
    </p>
    <div class="mt-6">
      <SkuMarginList {cards} />
    </div>
    <h2 class="mt-8 text-sm font-bold">Peças costuradas (sandbox da costureira)</h2>
    <div class="mt-3 grid gap-3">
      {#if sewn.length === 0}
        <p class="text-sm text-mute">Nada costurado ainda. Puxa os canais no cockpit.</p>
      {:else}
        {#each sewn as lot}
          <article class="glass-panel rounded-xl p-4">
            <p class="label-caps text-pulse">{names[lot.skuId] || 'Peça'}</p>
            <p class="mt-1 text-2xl font-extrabold">{lot.pieces} peças</p>
          </article>
        {/each}
      {/if}
    </div>
  </section>
</AppLayout>
