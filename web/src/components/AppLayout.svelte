<script>
  import { inertia, router } from '@inertiajs/svelte'
  import BrandMark from './BrandMark.svelte'
  import ThemeToggle from './ThemeToggle.svelte'

  export let site = {}
  export let flash = {}
  export let labels = {}
  export let signedIn = false
  export let nav = ''

  function logout() {
    router.post('/logout')
  }

  function itemClass(key) {
    const base = 'flex items-center gap-3 rounded-lg px-4 py-2 text-sm transition active:scale-95'
    if (nav === key) {
      return `${base} bg-live text-white font-bold neon-live`
    }
    return `${base} text-mute hover:bg-ink/5 hover:text-ink`
  }
</script>

<div class="flex min-h-screen bg-canvas text-ink">
  <aside class="hidden w-64 shrink-0 flex-col border-r border-line bg-panel p-4 md:flex">
    <div class="mb-10 flex items-center justify-between gap-2">
      <a href={signedIn ? '/' : '/'} use:inertia class="flex min-w-0 items-center gap-3">
        <BrandMark />
        <span>
          <span class="block text-lg font-black leading-tight tracking-tight text-live">Ateliê</span>
          <span class="label-caps text-mute">3 SKUs · margem</span>
        </span>
      </a>
      <ThemeToggle variant="icon" />
    </div>

    {#if signedIn}
      <nav class="flex flex-1 flex-col gap-1 overflow-y-auto">
        <p class="label-caps px-4 pb-1 text-mute/70">Operação</p>
        <a href="/" use:inertia class={itemClass('cockpit')}>
          <span aria-hidden="true">◎</span>
          Cockpit
        </a>
        <a href="/skus" use:inertia class={itemClass('skus')}>
          <span aria-hidden="true">▣</span>
          SKUs
        </a>
        <a href="/dre" use:inertia class={itemClass('dre')}>
          <span aria-hidden="true">☰</span>
          DRE
        </a>
        <a href="/caixa" use:inertia class={itemClass('caixa')}>
          <span aria-hidden="true">◌</span>
          Caixa
        </a>
        <a href="/fabrica" use:inertia class={itemClass('fabrica')}>
          <span aria-hidden="true">✂</span>
          Fábrica
        </a>
        <p class="label-caps mt-4 px-4 pb-1 text-mute/70">Conteúdo e ads</p>
        <a href="/conteudo" use:inertia class={itemClass('conteudo')}>
          <span aria-hidden="true">◈</span>
          Instagram
        </a>
        <a href="/anuncios" use:inertia class={itemClass('anuncios')}>
          <span aria-hidden="true">▶</span>
          Anúncios
        </a>
        <p class="label-caps mt-4 px-4 pb-1 text-mute/70">Lives</p>
        <a href="/ranking" use:inertia class={itemClass('ranking')}>
          <span aria-hidden="true">◎</span>
          Ranking
        </a>
        <a href="/orders" use:inertia class={itemClass('orders')}>
          <span aria-hidden="true">☰</span>
          Pedidos
        </a>
        <a href="/products" use:inertia class={itemClass('products')}>
          <span aria-hidden="true">▣</span>
          Produtos
        </a>
        <a href="/mix" use:inertia class={itemClass('mix')}>
          <span aria-hidden="true">▦</span>
          Canais
        </a>
        <a href="/lives" use:inertia class={itemClass('lives')}>
          <span aria-hidden="true">▶</span>
          Lives
        </a>
        <a href="/horarios" use:inertia class={itemClass('horarios')}>
          <span aria-hidden="true">◷</span>
          Horários
        </a>
        <a href="/risco" use:inertia class={itemClass('risco')}>
          <span aria-hidden="true">⚠</span>
          Risco
        </a>
        <a href="/pares" use:inertia class={itemClass('pares')}>
          <span aria-hidden="true">⬡</span>
          Combos
        </a>
        <p class="label-caps mt-4 px-4 pb-1 text-mute/70">Loja</p>
        <a href="/shops/new" use:inertia class={itemClass('shop')}>
          <span aria-hidden="true">⊕</span>
          Conectar loja
        </a>
      </nav>
      <div class="mt-auto flex flex-col gap-2">
        <ThemeToggle />
        <button type="button" class="w-full rounded-full bg-live py-3 text-sm font-bold text-white hover:bg-live/90" on:click={logout}>
          Sair
        </button>
      </div>
    {:else}
      <nav class="flex flex-1 flex-col gap-2">
        <a href="/login" use:inertia class={itemClass('login')}>Entrar</a>
        <a href="/signup" use:inertia class={itemClass('signup')}>Criar conta</a>
      </nav>
      <div class="mt-auto">
        <ThemeToggle />
      </div>
    {/if}
  </aside>

  <div class="flex min-w-0 flex-1 flex-col">
    <header class="sticky top-0 z-40 flex items-center justify-between border-b border-line bg-canvas/70 px-4 py-3 backdrop-blur-xl md:px-8">
      <a href="/" use:inertia class="flex items-center gap-2 md:hidden">
        <BrandMark size="sm" />
        <span class="font-black text-live">{site.appName || 'Ateliê'}</span>
      </a>
      <p class="hidden text-xs text-mute md:block">{labels.subtitle || 'Pouca peça, muita margem'}</p>
      <div class="flex items-center gap-2 md:hidden">
        <ThemeToggle variant="icon" />
        {#if signedIn}
          <a href="/" use:inertia class="text-sm text-mute">Cockpit</a>
          <button type="button" class="rounded-full bg-live px-3 py-1.5 text-xs font-bold text-white" on:click={logout}>Sair</button>
        {:else}
          <a href="/login" use:inertia class="rounded-full bg-live px-3 py-1.5 text-xs font-bold text-white">Entrar</a>
        {/if}
      </div>
    </header>

    {#if flash.notice}
      <p class="mx-4 mt-4 rounded-xl border border-pulse/30 bg-pulse/10 px-4 py-2 text-sm text-pulse md:mx-8" data-testid="flash-notice">{flash.notice}</p>
    {/if}
    {#if flash.success}
      <p class="mx-4 mt-4 rounded-xl border border-gain/30 bg-gain/10 px-4 py-2 text-sm text-gain md:mx-8" data-testid="flash-success">{flash.success}</p>
    {/if}

    {#if signedIn}
      <div class="no-scrollbar flex gap-2 overflow-x-auto border-b border-line px-4 py-2 md:hidden">
        <a href="/" use:inertia class={nav === 'cockpit' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Cockpit</a>
        <a href="/skus" use:inertia class={nav === 'skus' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>SKUs</a>
        <a href="/dre" use:inertia class={nav === 'dre' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>DRE</a>
        <a href="/caixa" use:inertia class={nav === 'caixa' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Caixa</a>
        <a href="/fabrica" use:inertia class={nav === 'fabrica' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Fábrica</a>
        <a href="/conteudo" use:inertia class={nav === 'conteudo' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Instagram</a>
        <a href="/anuncios" use:inertia class={nav === 'anuncios' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Anúncios</a>
        <a href="/ranking" use:inertia class={nav === 'ranking' ? 'text-xs font-bold text-live' : 'text-xs text-mute'}>Ranking</a>
      </div>
    {/if}

    <main class="flex-1 overflow-y-auto p-4 md:p-8">
      <slot />
    </main>
  </div>
</div>
