<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { formatPedidos, formatShareBps } from '../lib/share.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let risk = {}

  $: creators = Array.isArray(risk.creators) ? risk.creators : []
  $: share = formatShareBps(risk.top1ShareBps)
  $: concentrated = Number(risk.top1ShareBps || 0) >= 5000
</script>

<svelte:head>
  <title>Risco · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="risco">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Risco da carteira</h1>
        <p class="mt-2 text-sm text-mute">Quanto do GMV depende de uma só pessoa — e o que já cancelou.</p>
      </div>
      <PeriodToggle {period} base="/risco" />
    </div>

    <div class="glass-panel mb-4 rounded-xl p-5">
      {#if risk.topHandle}
        <p class="label-caps {concentrated ? 'text-live' : 'text-pulse'}">
          {concentrated ? 'Concentração alta' : 'Carteira espalhada'}
        </p>
        <p class="mt-2 text-2xl font-extrabold leading-tight md:text-3xl">
          Se @{risk.topHandle} parar, {share} do GMV some com ela.
        </p>
      {:else}
        <p class="text-sm text-mute">Sem GMV neste período para medir risco.</p>
      {/if}
    </div>

    <div class="mb-4 grid grid-cols-2 gap-4 lg:grid-cols-4">
      <article class="glass-panel rounded-xl p-4">
        <p class="label-caps text-mute">GMV válido</p>
        <p class="mt-2 text-xl font-extrabold text-live tabular-nums">{formatBRLFromCents(risk.totalGmvCents)}</p>
      </article>
      <article class="glass-panel rounded-xl p-4">
        <p class="label-caps text-mute">Topo 3</p>
        <p class="mt-2 text-xl font-extrabold tabular-nums">{formatShareBps(risk.top3ShareBps)}</p>
      </article>
      <article class="glass-panel rounded-xl p-4">
        <p class="label-caps text-mute">Cancelado</p>
        <p class="mt-2 text-xl font-extrabold tabular-nums">{formatBRLFromCents(risk.cancelledGmvCents)}</p>
        <p class="mt-1 text-xs text-mute">{formatPedidos(risk.cancelledCount)}</p>
      </article>
      <article class="glass-panel rounded-xl p-4">
        <p class="label-caps text-mute">Influencers</p>
        <p class="mt-2 text-xl font-extrabold tabular-nums">{creators.length}</p>
      </article>
    </div>

    <div class="glass-panel rounded-xl p-4">
      {#if creators.length === 0}
        <p class="text-sm text-mute">Nenhuma venda válida neste período.</p>
      {:else}
        <div class="overflow-x-auto">
          <table class="min-w-full text-left text-sm">
            <thead class="border-b border-line text-mute">
              <tr>
                <th class="label-caps py-2 pr-4">Influencer</th>
                <th class="label-caps py-2 pr-4">Fatia</th>
                <th class="label-caps py-2 pr-4">GMV</th>
                <th class="label-caps py-2">Ticket</th>
              </tr>
            </thead>
            <tbody>
              {#each creators as c}
                <tr class="border-b border-line">
                  <td class="py-3 pr-4 font-bold">@{c.handle}</td>
                  <td class="py-3 pr-4">
                    <div class="flex min-w-[10rem] items-center gap-3">
                      <span class="w-12 tabular-nums text-pulse">{formatShareBps(c.shareBps)}</span>
                      <span class="h-1.5 w-24 overflow-hidden rounded-full bg-ink/10">
                        <span class="block h-full rounded-full bg-live" style={`width:${Math.min(100, Math.round(Number(c.shareBps || 0) / 100))}%`}></span>
                      </span>
                    </div>
                  </td>
                  <td class="py-3 pr-4 font-bold text-live">{formatBRLFromCents(c.gmvCents)}</td>
                  <td class="py-3 text-mute">{formatBRLFromCents(c.aovCents)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    </div>
  </section>
</AppLayout>
