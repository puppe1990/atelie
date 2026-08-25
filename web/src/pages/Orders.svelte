<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { channelLabel } from '../lib/channel.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let orders = []

  $: list = Array.isArray(orders) ? orders : []

  function when(value) {
    if (!value) return '—'
    const d = new Date(value)
    if (Number.isNaN(d.getTime())) return '—'
    return d.toLocaleString('pt-BR')
  }
</script>

<svelte:head>
  <title>Pedidos · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="orders">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Pedidos afiliados</h1>
        <p class="mt-2 text-sm text-mute">Quem vendeu, por qual canal e quanto entrou — sem abrir live por live.</p>
      </div>
      <PeriodToggle {period} base="/orders" />
    </div>
    <div class="glass-panel rounded-xl p-4">
      {#if list.length === 0}
        <p class="text-sm text-mute">Nenhum pedido neste período.</p>
      {:else}
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-sm">
            <thead class="border-b border-line text-mute">
              <tr>
                <th class="label-caps py-2 pr-4">Quando</th>
                <th class="label-caps py-2 pr-4">Influencer</th>
                <th class="label-caps py-2 pr-4">Canal</th>
                <th class="label-caps py-2 pr-4">Produto</th>
                <th class="label-caps py-2">GMV</th>
              </tr>
            </thead>
            <tbody>
              {#each list as o}
                <tr class="border-b border-line">
                  <td class="py-3 pr-4 font-mono text-xs text-mute">{when(o.createdAt)}</td>
                  <td class="py-3 pr-4 font-bold">@{o.handle}</td>
                  <td class="py-3 pr-4 text-pulse">{channelLabel(o.channel)}</td>
                  <td class="py-3 pr-4">{o.productName || o.title || '—'}</td>
                  <td class="py-3 font-bold text-live">{formatBRLFromCents(o.gmvCents)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  </section>
</AppLayout>
