<script>
  import AppLayout from '../components/AppLayout.svelte'
  import SkuMarginList from '../components/SkuMarginList.svelte'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let cards = []
  export let book = {}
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
  </section>
</AppLayout>
