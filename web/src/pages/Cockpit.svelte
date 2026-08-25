<script>
  import { router } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  import SkuMarginList from '../components/SkuMarginList.svelte'
  import { formatBRLFromCents } from '../lib/money.js'
  import { channelLabel } from '../lib/channel.js'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let cards = []
  export let dre = {}
  export let cashCents = 0
  export let bestAdChannel = ''
  export let blendBreakEven = 0
  export let blendOk = false
  export let accounts = []
  export let ready = {}

  $: result = Number(dre.resultCents || 0)
  $: list = Array.isArray(accounts) ? accounts : []
  function connected(ch) {
    return list.some((a) => a.channel === ch && a.status)
  }
  function connect(ch) {
    router.post(`/channels/${ch}/connect`)
  }
</script>

<svelte:head>
  <title>Cockpit · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="cockpit">
  <div class="mx-auto grid max-w-7xl grid-cols-1 gap-4 lg:grid-cols-12">
    <div class="flex flex-col gap-4 lg:col-span-8">
      <div>
        <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
        <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Menos SKU, mais margem</h1>
        <p class="mt-2 text-sm text-mute">Três peças. DRE, caixa, fábrica e live no mesmo lugar — sem ficar 6 meses montando sistema.</p>
        {#if shop.id}
          <button
            type="button"
            class="mt-4 rounded-full bg-live px-5 py-2 text-sm font-bold text-white neon-live"
            on:click={() => router.post(`/shops/${shop.id}/sync`)}
          >
            Puxar canais sandbox
          </button>
        {/if}
      </div>

      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Resultado</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl {result < 0 ? 'text-live' : 'text-gain'}">{formatBRLFromCents(result)}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Caixa</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl">{formatBRLFromCents(cashCents)}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Equilíbrio</p>
          <p class="text-xl font-extrabold leading-none tracking-tight tabular-nums lg:text-2xl">{blendOk ? `${blendBreakEven} pç` : '—'}</p>
        </div>
        <div class="glass-panel rounded-xl p-4">
          <p class="label-caps mb-2 text-mute">Melhor ads</p>
          <p class="text-xl font-extrabold leading-none tracking-tight lg:text-2xl">{bestAdChannel ? channelLabel(bestAdChannel) : '—'}</p>
        </div>
      </div>

      <div class="glass-panel rounded-xl p-4">
        <h2 class="mb-4 text-sm font-bold">As 3 peças</h2>
        <SkuMarginList {cards} />
      </div>
    </div>

    <aside class="flex flex-col gap-4 lg:col-span-4">
      <div class="glass-panel rounded-xl p-4">
        <p class="label-caps text-pulse">APIs sandbox</p>
        <p class="mt-2 text-sm text-mute">Cada botão liga o client oficial no host de teste. Sem credencial, usa o mesmo JSON da API.</p>
        <div class="mt-4 grid gap-2">
          <button type="button" class="rounded-full border border-line px-3 py-2 text-left text-sm" on:click={() => connect('shopee')}>
            Shopee Open Platform {connected('shopee') ? '· sandbox' : ''}
          </button>
          <button type="button" class="rounded-full border border-line px-3 py-2 text-left text-sm" on:click={() => connect('tiktok_ads')}>
            TikTok Ads {connected('tiktok_ads') ? '· sandbox' : ''}{ready.tiktokAds ? ' · OAuth pronto' : ''}
          </button>
          <button type="button" class="rounded-full border border-line px-3 py-2 text-left text-sm" on:click={() => connect('nini')}>
            Nini {connected('nini') ? '· sandbox' : ''}
          </button>
          <button type="button" class="rounded-full border border-line px-3 py-2 text-left text-sm" on:click={() => connect('instagram')}>
            Instagram Graph {connected('instagram') ? '· sandbox' : ''}
          </button>
        </div>
      </div>
      <a href="/conteudo" class="glass-panel rounded-xl p-4 hover:border-live/40">
        <p class="label-caps text-pulse">Instagram</p>
        <p class="mt-2 font-extrabold">Storytelling da loja</p>
        <p class="mt-1 text-sm text-mute">Descreve a loja e o que quer demonstrar. O roteiro sai pronto.</p>
      </a>
      <a href="/anuncios" class="glass-panel rounded-xl p-4 hover:border-live/40">
        <p class="label-caps text-pulse">Shopee · TikTok · Nini</p>
        <p class="mt-2 font-extrabold">Olha o anúncio antes de pagar mais</p>
        <p class="mt-1 text-sm text-mute">ROAS por canal, sem planilha paralela.</p>
      </a>
      <a href="/ranking" class="glass-panel rounded-xl p-4 hover:border-live/40">
        <p class="label-caps text-pulse">Lives</p>
        <p class="mt-2 font-extrabold">Quem converte na live</p>
        <p class="mt-1 text-sm text-mute">O ranking que você já conhecia, agora é um módulo.</p>
      </a>
    </aside>
  </div>
</AppLayout>
