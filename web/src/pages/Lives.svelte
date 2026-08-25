<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { formatPedidos } from '../lib/share.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let lives = []

  $: list = Array.isArray(lives) ? lives : []

  function when(value) {
    if (!value) return '—'
    const d = new Date(value)
    if (Number.isNaN(d.getTime())) return '—'
    return d.toLocaleString('pt-BR')
  }
</script>

<svelte:head>
  <title>Lives · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="lives">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Lives que venderam</h1>
        <p class="mt-2 text-sm text-mute">Cada sessão, sem abrir o TikTok live por live.</p>
      </div>
      <PeriodToggle {period} base="/lives" />
    </div>
    <div class="glass-panel rounded-xl p-4">
      {#if list.length === 0}
        <p class="text-sm text-mute">Nenhuma live com pedido neste período.</p>
      {:else}
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-sm">
            <thead class="border-b border-line text-mute">
              <tr>
                <th class="label-caps py-2 pr-4">#</th>
                <th class="label-caps py-2 pr-4">Live</th>
                <th class="label-caps py-2 pr-4">Influencer</th>
                <th class="label-caps py-2 pr-4">Quando</th>
                <th class="label-caps py-2">GMV</th>
              </tr>
            </thead>
            <tbody>
              {#each list as live, i}
                <tr class="border-b border-line">
                  <td class="py-3 pr-4 font-mono text-xs text-mute">{i + 1}</td>
                  <td class="py-3 pr-4">
                    <p class="font-bold">{live.title}</p>
                    <p class="text-xs text-mute">{formatPedidos(live.orderCount)}</p>
                  </td>
                  <td class="py-3 pr-4 font-bold">@{live.handle}</td>
                  <td class="py-3 pr-4 font-mono text-xs text-mute">{when(live.startedAt)}</td>
                  <td class="py-3 font-bold text-live">{formatBRLFromCents(live.gmvCents)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  </section>
</AppLayout>
