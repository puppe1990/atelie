<script>
  import AppLayout from '../components/AppLayout.svelte'
  import { formatBRLFromCents } from '../lib/money.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let dre = {}

  const rows = [
    ['Receita', 'revenueCents'],
    ['CMV', 'cogsCents'],
    ['Lucro bruto', 'grossProfitCents'],
    ['Variáveis (ads)', 'variableCents'],
    ['Margem de contribuição', 'contributionCents'],
    ['Fixos', 'fixedCents'],
    ['Resultado', 'resultCents'],
  ]
</script>

<svelte:head>
  <title>DRE · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="dre">
  <section class="mx-auto max-w-3xl">
    <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">DRE da loja pequena</h1>
    <p class="mt-2 text-sm text-mute">Receita, CMV, margem de contribuição, ponto de equilíbrio. Sem contador no meio do caminho.</p>
    <div class="mt-6 divide-y divide-line rounded-xl border border-line bg-panel">
      {#each rows as [label, key]}
        <div class="flex items-center justify-between px-4 py-3">
          <span class="text-sm {key === 'resultCents' ? 'font-extrabold' : 'text-mute'}">{label}</span>
          <span class="tabular-nums font-bold {key === 'resultCents' ? 'text-live' : ''}">{formatBRLFromCents(dre[key])}</span>
        </div>
      {/each}
    </div>
  </section>
</AppLayout>
