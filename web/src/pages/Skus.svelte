<script>
  import { useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import { formatBRLFromCents } from '../lib/money.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let skus = []
  export let errors = {}

  $: list = Array.isArray(skus) ? skus : []
  let form = useForm({
    code: '',
    name: '',
    story: '',
    cost_cents: 0,
    price_cents: 0,
    seconds_per_piece: 0,
  })

  function submit() {
    form.post('/skus')
  }
</script>

<svelte:head>
  <title>SKUs · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="skus">
  <section class="mx-auto grid max-w-6xl gap-6 lg:grid-cols-12">
    <div class="lg:col-span-7">
      <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Três peças. Não mais.</h1>
      <p class="mt-2 text-sm text-mute">Custo, preço e segundos na costura. Criação de produto é o que ninguém tem tempo — então fica aqui.</p>
      <div class="mt-6 grid gap-4">
        {#if list.length === 0}
          <p class="text-sm text-mute">Ainda não tem SKU. Começa pela peça que mais vende na live.</p>
        {:else}
          {#each list as sku}
            <article class="glass-panel rounded-xl p-4">
              <p class="label-caps text-pulse">{sku.code}</p>
              <h2 class="mt-1 text-lg font-extrabold">{sku.name}</h2>
              <p class="mt-2 text-sm text-mute">{sku.story || 'Sem história ainda.'}</p>
              <p class="mt-3 text-sm">
                Vende {formatBRLFromCents(sku.priceCents)} · custa {formatBRLFromCents(sku.costCents)} · {sku.secondsPerPiece}s / peça
              </p>
            </article>
          {/each}
        {/if}
      </div>
    </div>
    <form on:submit|preventDefault={submit} class="glass-panel rounded-xl p-4 lg:col-span-5">
      <h2 class="text-sm font-bold">Nova peça</h2>
      <label class="mt-4 block text-xs text-mute">Código
        <input bind:value={form.code} class="field-dark mt-1 w-full" placeholder="MIDI" />
      </label>
      <label class="mt-3 block text-xs text-mute">Nome
        <input bind:value={form.name} class="field-dark mt-1 w-full" placeholder="Vestido Midi" />
      </label>
      {#if errors.name}<p class="mt-1 text-xs text-live">{errors.name}</p>{/if}
      <label class="mt-3 block text-xs text-mute">O que demonstrar
        <input bind:value={form.story} class="field-dark mt-1 w-full" placeholder="caimento e tecido" />
      </label>
      <label class="mt-3 block text-xs text-mute">Custo (centavos)
        <input type="number" bind:value={form.cost_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Preço (centavos)
        <input type="number" bind:value={form.price_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">Segundos por peça
        <input type="number" bind:value={form.seconds_per_piece} class="field-dark mt-1 w-full" />
      </label>
      <button type="submit" class="mt-4 w-full rounded-full bg-live py-2.5 text-sm font-bold text-white">Salvar SKU</button>
    </form>
  </section>
</AppLayout>
