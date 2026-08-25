<script>
  import { router, useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import { formatBRLFromCents, formatROAS } from '../lib/money.js'
  import { channelLabel } from '../lib/channel.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let ads = []
  export let bestChannel = ''
  export let errors = {}

  $: list = Array.isArray(ads) ? ads : []
  let form = useForm({ channel: 'tiktok', name: '', spend_cents: 0, gmv_cents: 0 })
  function submit() {
    form.post('/anuncios')
  }
</script>

<svelte:head>
  <title>Anúncios · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="anuncios">
  <section class="mx-auto grid max-w-6xl gap-6 lg:grid-cols-12">
    <div class="lg:col-span-7">
      <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Anúncios Shopee, TikTok e Nini</h1>
      <p class="mt-2 text-sm text-mute">
        Campanhas vêm do sandbox Shopee, TikTok e Nini. Melhor canal agora:
        {bestChannel ? channelLabel(bestChannel) : 'ainda nenhum'}.
      </p>
      {#if shop.id}
        <button type="button" class="mt-4 rounded-full bg-live px-5 py-2 text-sm font-bold text-white" on:click={() => router.post(`/shops/${shop.id}/sync`)}>
          Puxar ads sandbox
        </button>
      {/if}
      <div class="mt-6 grid gap-3">
        {#if list.length === 0}
          <p class="text-sm text-mute">Nenhum anúncio. Puxa os canais no cockpit.</p>
        {:else}
          {#each list as ad}
            <article class="glass-panel rounded-xl p-4">
              <p class="label-caps text-pulse">{channelLabel(ad.channel)}</p>
              <h2 class="mt-1 font-extrabold">{ad.name || 'Campanha'}</h2>
              <p class="mt-2 text-2xl font-extrabold text-live">{formatROAS(ad.roasBps)} ROAS</p>
              <p class="mt-1 text-xs text-mute">spend {formatBRLFromCents(ad.spendCents)} · GMV {formatBRLFromCents(ad.gmvCents)}</p>
            </article>
          {/each}
        {/if}
      </div>
    </div>
    <form on:submit|preventDefault={submit} class="glass-panel rounded-xl p-4 lg:col-span-5">
      <h2 class="text-sm font-bold">Lançar anúncio</h2>
      <label class="mt-4 block text-xs text-mute">Canal
        <select bind:value={form.channel} class="field-dark mt-1 w-full">
          <option value="tiktok">TikTok</option>
          <option value="shopee">Shopee</option>
          <option value="nini">Nini</option>
        </select>
      </label>
      {#if errors.channel}<p class="mt-1 text-xs text-live">{errors.channel}</p>{/if}
      <label class="mt-3 block text-xs text-mute">Nome
        <input bind:value={form.name} class="field-dark mt-1 w-full" placeholder="Spark live" />
      </label>
      <label class="mt-3 block text-xs text-mute">Investimento (centavos)
        <input type="number" bind:value={form.spend_cents} class="field-dark mt-1 w-full" />
      </label>
      <label class="mt-3 block text-xs text-mute">GMV atribuído (centavos)
        <input type="number" bind:value={form.gmv_cents} class="field-dark mt-1 w-full" />
      </label>
      <button type="submit" class="mt-4 w-full rounded-full bg-live py-2.5 text-sm font-bold text-white">Salvar anúncio</button>
    </form>
  </section>
</AppLayout>
