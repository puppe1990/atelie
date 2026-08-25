<script>
  import { formatBRLFromCents } from '../lib/money.js'

  export let lives = []

  $: list = Array.isArray(lives) ? lives : []

  function formatStartedAt(value) {
    if (!value) return '—'
    const d = value instanceof Date ? value : new Date(value)
    if (Number.isNaN(d.getTime())) return '—'
    return d.toLocaleString('pt-BR')
  }
</script>

{#if list.length === 0}
  <p class="text-sm text-mute">Nenhuma live neste período</p>
{:else}
  <div class="overflow-x-auto">
    <table class="min-w-full text-left text-sm">
      <thead class="border-b border-line text-mute">
        <tr>
          <th class="label-caps py-2 pr-4 font-medium">Live</th>
          <th class="label-caps py-2 pr-4 font-medium">Início</th>
          <th class="label-caps py-2 pr-4 font-medium">GMV</th>
          <th class="label-caps py-2 pr-4 font-medium">Pedidos</th>
          <th class="label-caps py-2 font-medium">Viewers</th>
        </tr>
      </thead>
      <tbody>
        {#each list as live}
          <tr class="border-b border-line">
            <td class="py-3 pr-4 font-bold">{live.title}</td>
            <td class="py-3 pr-4 font-mono text-xs text-mute">{formatStartedAt(live.startedAt)}</td>
            <td class="py-3 pr-4 font-bold text-live">{formatBRLFromCents(live.gmvCents)}</td>
            <td class="py-3 pr-4">{live.ordersCount ?? 0}</td>
            <td class="py-3">{live.viewersCount ?? 0}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
