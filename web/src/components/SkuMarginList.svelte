<script>
  import { formatBRLFromCents } from '../lib/money.js'
  import { formatShareBps } from '../lib/share.js'

  export let cards = []

  $: list = Array.isArray(cards) ? cards : []
</script>

{#if list.length === 0}
  <p class="text-sm text-mute">Cadastre seus 3 SKUs. Pouca peça, muita margem.</p>
{:else}
  <div class="grid gap-4 md:grid-cols-3">
    {#each list as card}
      <article class="glass-panel rounded-xl p-4">
        <p class="label-caps text-pulse">{card.sku?.code || 'SKU'}</p>
        <h2 class="mt-1 text-lg font-extrabold">{card.sku?.name || 'Peça'}</h2>
        <p class="mt-3 text-2xl font-extrabold text-live">{formatBRLFromCents(card.contributionCents)}</p>
        <p class="mt-1 text-xs text-mute">margem {formatShareBps(card.contributionBps)} · {card.piecesPerDay || 0} peças/dia</p>
        {#if card.breakEvenOk}
          <p class="mt-3 text-sm">Ponto de equilíbrio: <span class="font-bold">{card.breakEvenUnits} peças</span></p>
        {:else}
          <p class="mt-3 text-sm text-live">Essa peça não paga o mês. Sobe preço ou desce custo.</p>
        {/if}
      </article>
    {/each}
  </div>
{/if}
