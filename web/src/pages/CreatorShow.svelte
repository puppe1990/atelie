<script>
  import AppLayout from '../components/AppLayout.svelte'
  import CreatorLiveList from '../components/CreatorLiveList.svelte'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let creator = {}
  export let period = '7d'
  export let lives = []
</script>

<svelte:head>
  <title>@{creator.handle || 'creator'} · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="ranking">
  <section class="mx-auto max-w-5xl">
    <a href={`/ranking?period=${period}`} class="text-sm font-bold text-pulse hover:underline">Voltar ao ranking</a>
    <p class="label-caps mt-6 text-mute">{shop.name || 'Loja'}</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">@{creator.handle}</h1>
    {#if creator.displayName}
      <p class="text-sm text-mute">{creator.displayName}</p>
    {/if}
    <div class="glass-panel mt-6 rounded-xl p-4">
      <CreatorLiveList {lives} />
    </div>
  </section>
</AppLayout>
