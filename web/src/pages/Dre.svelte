<script>
  import { useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import { formatBRLFromCents } from '../lib/money.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let dre = {}
  export let book = {}

  let form = useForm({
    fixed_rent_cents: Number(book.fixedRentCents || 0),
    fixed_prolabore_cents: Number(book.fixedProlaboreCents || 0),
    fixed_tools_cents: Number(book.fixedToolsCents || 0),
    work_seconds_per_day: Number(book.workSecondsPerDay || 28800),
  })
  function saveBook() {
    form.post('/dre')
  }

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
    <form on:submit|preventDefault={saveBook} class="glass-panel mt-6 rounded-xl p-4">
      <h2 class="text-sm font-bold">Fixos do mês (sandbox)</h2>
      <p class="mt-1 text-xs text-mute">Aluguel, pró-labore e ferramentas entram no ponto de equilíbrio.</p>
      <label class="mt-3 block text-xs text-mute">Aluguel (centavos)
        <input type="number" bind:value={form.fixed_rent_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Pró-labore (centavos)
        <input type="number" bind:value={form.fixed_prolabore_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Ferramentas (centavos)
        <input type="number" bind:value={form.fixed_tools_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Segundos de jornada
        <input type="number" bind:value={form.work_seconds_per_day} class="field-dark mt-1 w-full" />
      </label>
      <button type="submit" class="mt-4 rounded-full bg-live px-5 py-2 text-sm font-bold text-white">Salvar fixos</button>
    </form>
  </section>
</AppLayout>
