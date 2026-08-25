<script>
  import AppLayout from '../components/AppLayout.svelte'
  import PeriodToggle from '../components/PeriodToggle.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { formatHourLabel } from '../lib/share.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let period = '7d'
  export let hours = []

  $: list = Array.isArray(hours) ? hours : []
  $: peak = list.reduce((best, row) => (Number(row.gmvCents) > Number(best.gmvCents || 0) ? row : best), { hour: 0, gmvCents: 0, orderCount: 0 })
  $: maxGmv = list.reduce((n, row) => Math.max(n, Number(row.gmvCents || 0)), 0)
  $: hasSales = maxGmv > 0

  function barHeight(cents) {
    const value = Number(cents || 0)
    if (!maxGmv || value <= 0) return 4
    return Math.max(10, Math.round((value / maxGmv) * 140))
  }

  function barColor(cents) {
    const value = Number(cents || 0)
    if (value <= 0) return 'var(--chart-empty)'
    if (value === maxGmv) return '#FE2C55'
    return '#25F4EE'
  }
</script>

<svelte:head>
  <title>Horários · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="horarios">
  <section class="mx-auto max-w-6xl">
    <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Quando o pedido entra</h1>
        <p class="mt-2 text-sm text-mute">Horário da loja. Serve para marcar a próxima live, não para olhar o relógio do TikTok.</p>
      </div>
      <PeriodToggle {period} base="/horarios" />
    </div>

    <div class="glass-panel mb-4 rounded-xl p-5">
      {#if hasSales}
        <p class="label-caps text-pulse">Pico do período</p>
        <p class="mt-2 text-2xl font-extrabold">
          Marque live às {formatHourLabel(peak.hour)} — é quando o GMV chega.
        </p>
        <p class="mt-2 text-sm text-mute">
          {formatBRLFromCents(peak.gmvCents)} · {peak.orderCount} pedidos nesse horário
        </p>
      {:else}
        <p class="text-sm text-mute">Sem pedidos neste período para achar um horário.</p>
      {/if}
    </div>

    <div class="glass-panel overflow-x-auto rounded-xl p-4">
      <div class="flex items-end gap-1.5" data-testid="hour-chart" style="min-width:720px">
        {#each list as h}
          <div class="flex flex-1 flex-col items-center gap-2">
            <span class="h-[140px] flex w-full items-end">
              <span
                class="mx-auto block rounded-t-md"
                style={`height:${barHeight(h.gmvCents)}px;width:10px;background:${barColor(h.gmvCents)}`}
                title={`${formatHourLabel(h.hour)} · ${formatBRLFromCents(h.gmvCents)}`}
              ></span>
            </span>
            <span class="font-mono text-[10px] text-mute">{formatHourLabel(h.hour)}</span>
          </div>
        {/each}
      </div>
    </div>
  </section>
</AppLayout>
