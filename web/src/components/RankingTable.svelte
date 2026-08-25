<script>
  import { formatBRLFromCents } from '../lib/money.js'

  export let period = '7d'
  export let syncing = false
  export let shopError = false
  export let shop = {}
  export let rows = []
  export let onRetry = undefined

  $: list = Array.isArray(rows) ? rows : []
  $: hasLives = list.some((row) => Number(row.liveCount) > 0)

  function formatLastLiveAt(value) {
    if (!value) return '—'
    const d = value instanceof Date ? value : new Date(value)
    if (Number.isNaN(d.getTime())) return '—'
    return d.toLocaleString('pt-BR')
  }
</script>

{#if shopError}
  <div class="mb-4 rounded-xl border border-live/40 bg-live/10 px-4 py-3 text-sm text-ink" data-testid="shop-error">
    <p>{shop.lastSyncError || 'A última sync falhou.'}</p>
    <button type="button" class="mt-3 rounded-full bg-live px-3 py-1.5 text-xs font-bold text-white" on:click={onRetry}>
      Tentar de novo
    </button>
  </div>
{/if}

{#if syncing && !hasLives}
  <p class="text-sm text-mute">Puxando as lives…</p>
{:else if !syncing && !hasLives}
  <p class="text-sm text-mute">Nenhuma live neste período</p>
  {#if period === 'today'}
    <a class="mt-2 inline-block text-sm font-bold text-pulse underline" href="/ranking?period=7d">Ver 7 dias</a>
  {/if}
{:else}
  <div class="overflow-x-auto">
    <table class="min-w-full text-left text-sm">
      <thead class="border-b border-line text-mute">
        <tr>
          <th class="label-caps py-2 pr-4 font-medium">Influencer</th>
          <th class="label-caps py-2 pr-4 font-medium">Lives</th>
          <th class="label-caps py-2 pr-4 font-medium">GMV</th>
          <th class="label-caps py-2 pr-4 font-medium">Pedidos</th>
          <th class="label-caps py-2 pr-4 font-medium">Viewers</th>
          <th class="label-caps py-2 font-medium">Última live</th>
        </tr>
      </thead>
      <tbody>
        {#each list as row, i}
          <tr class="border-b border-line">
            <td class="py-3 pr-4 font-bold">
              <a class="hover:text-live" href={`/creators/${row.creatorId}?period=${period}`}>
                {#if i === 0}
                  <span class="mr-2 inline-block h-2 w-2 rounded-full bg-live align-middle"></span>
                {/if}
                {row.handle}
              </a>
            </td>
            <td class="py-3 pr-4 text-mute">{row.liveCount ?? 0}</td>
            <td class="py-3 pr-4 font-bold text-live">{formatBRLFromCents(row.gmvCents)}</td>
            <td class="py-3 pr-4">{row.ordersCount ?? 0}</td>
            <td class="py-3 pr-4">{row.viewersCount ?? 0}</td>
            <td class="py-3 font-mono text-xs text-mute">{formatLastLiveAt(row.lastLiveAt)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
