<script>
  import AppLayout from '../components/AppLayout.svelte'
  export let title = 'Home'
  export let site = {}
  export let flash = {}
  export let labels = {}
</script>

<svelte:head>
  <title>{title} · Ateliê</title>
</svelte:head>

<AppLayout {site} {flash} {labels} nav="home">
  <div class="mx-auto flex max-w-2xl flex-col items-start px-2 py-10">
    <p class="label-caps text-pulse">Ateliê</p>
    <h1 class="mt-3 text-4xl font-extrabold tracking-tight md:text-5xl">
      Menos SKU, mais margem
    </h1>
    <p data-testid="inertia-ready" class="mt-4 max-w-xl text-lg text-mute">
      Conteúdo, anúncio, DRE, caixa e fábrica num sistema só — feito para loja iniciante de 3 peças.
    </p>
    <a href="/login" class="mt-8 rounded-full bg-live px-6 py-3 text-sm font-bold text-white neon-live hover:bg-live/90">
      Entrar
    </a>
  </div>
</AppLayout>
