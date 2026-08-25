<script>
  import { useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import { formatBRLFromCents } from '../lib/money.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let entries = []
  export let cashCents = 0

  $: list = Array.isArray(entries) ? entries : []
  let form = useForm({ kind: 'inflow', category: 'venda', amount_cents: 0, note: '' })
  function submit() {
    form.post('/caixa')
  }
</script>

<svelte:head>
  <title>Caixa · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="caixa">
  <section class="mx-auto grid max-w-6xl gap-6 lg:grid-cols-12">
    <div class="lg:col-span-7">
      <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Fluxo de caixa</h1>
      <p class="mt-2 text-2xl font-extrabold text-live">{formatBRLFromCents(cashCents)}</p>
      <div class="mt-6 grid gap-3">
        {#if list.length === 0}
          <p class="text-sm text-mute">Nenhum movimento. Lança a venda da live e o tecido da semana.</p>
        {:else}
          {#each list as e}
            <article class="glass-panel flex items-center justify-between rounded-xl p-4">
              <div>
                <p class="label-caps text-pulse">{e.kind === 'inflow' ? 'Entrada' : 'Saída'} · {e.category}</p>
                <p class="text-sm text-mute">{e.note || '—'}</p>
              </div>
              <p class="tabular-nums font-extrabold {e.kind === 'outflow' ? 'text-live' : 'text-gain'}">
                {e.kind === 'outflow' ? '−' : '+'}{formatBRLFromCents(e.amountCents)}
              </p>
            </article>
          {/each}
        {/if}
      </div>
    </div>
    <form on:submit|preventDefault={submit} class="glass-panel rounded-xl p-4 lg:col-span-5">
      <h2 class="text-sm font-bold">Lançar</h2>
      <label class="mt-4 block text-xs text-mute">Tipo
        <select bind:value={form.kind} class="field-dark mt-1 w-full">
          <option value="inflow">Entrada</option>
          <option value="outflow">Saída</option>
        </select>
      </label>
      <label class="mt-3 block text-xs text-mute">Categoria
        <input bind:value={form.category} class="field-dark mt-1 w-full" placeholder="venda, tecido, costura, aluguel" />
      </label>
      <label class="mt-3 block text-xs text-mute">Valor (centavos)
        <input type="number" bind:value={form.amount_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Nota
        <input bind:value={form.note} class="field-dark mt-1 w-full" />
      </label>
      <button type="submit" class="mt-4 w-full rounded-full bg-live py-2.5 text-sm font-bold text-white">Lançar no caixa</button>
    </form>
  </section>
</AppLayout>
