<script>
  import { useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'

  export let site = {}
  export let flash = {}
  export let shop = {}
  export let story = {}
  export let briefs = []
  export let posts = []

  $: list = Array.isArray(briefs) ? briefs : []
  $: published = Array.isArray(posts) ? posts : []
  let form = useForm({
    shop_description: story.shopDescription || '',
    demonstrate: story.demonstrate || '',
  })
  function submit() {
    form.post('/conteudo')
  }
</script>

<svelte:head>
  <title>Conteúdo · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} signedIn={true} nav="conteudo">
  <section class="mx-auto grid max-w-6xl gap-6 lg:grid-cols-12">
    <div class="lg:col-span-5">
      <p class="label-caps text-mute">{shop.name || 'Loja'}</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Storytelling no Instagram</h1>
      <p class="mt-2 text-sm text-mute">Ninguém está fazendo isso direito: descreve a loja e o que quer demonstrar. O roteiro sai para gravar.</p>
      <form on:submit|preventDefault={submit} class="glass-panel mt-6 rounded-xl p-4">
        <label class="block text-xs text-mute">O que é a loja
          <textarea bind:value={form.shop_description} class="field-dark mt-1 min-h-[96px] w-full" placeholder="Ateliê de 3 peças atemporais"></textarea>
        </label>
        <label class="mt-3 block text-xs text-mute">O que quer demonstrar
          <textarea bind:value={form.demonstrate} class="field-dark mt-1 min-h-[96px] w-full" placeholder="caimento e tecido na live"></textarea>
        </label>
        <button type="submit" class="mt-4 w-full rounded-full bg-live py-2.5 text-sm font-bold text-white">Gerar roteiros</button>
      </form>
      {#if published.length > 0}
        <h2 class="mt-8 text-sm font-bold">Publicado no Instagram sandbox</h2>
        <div class="mt-3 grid gap-3">
          {#each published as p}
            <article class="glass-panel rounded-xl p-4">
              <p class="font-extrabold">{p.hook}</p>
              <a href={p.permalink} class="mt-2 block text-sm text-pulse underline">{p.permalink}</a>
            </article>
          {/each}
        </div>
      {/if}
    </div>
    <div class="lg:col-span-7">
      {#if list.length === 0}
        <p class="text-sm text-mute">Ainda sem roteiro. Salva a história da loja com pelo menos um SKU.</p>
      {:else}
        <div class="grid gap-4">
          {#each list as b}
            <article class="glass-panel rounded-xl p-4">
              <p class="label-caps text-pulse">Instagram</p>
              <p class="mt-2 font-extrabold">{b.hook}</p>
              <p class="mt-2 text-sm text-mute">{b.body}</p>
              <p class="mt-3 text-sm font-bold text-live">{b.cta}</p>
            </article>
          {/each}
        </div>
      {/if}
    </div>
  </section>
</AppLayout>
