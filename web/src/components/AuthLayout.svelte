<script>
  import BrandMark from './BrandMark.svelte'
  export let site = {}
  export let flash = {}
  export let title = ''
</script>

<div class="flex min-h-screen items-center justify-center bg-canvas px-4 py-10 text-ink">
  <div class="w-full max-w-sm">
    <div class="mb-6 flex items-center justify-center gap-3">
      <BrandMark />
      <p class="text-sm font-black tracking-tight text-live">{site.appName || 'Ateliê'}</p>
    </div>
    <div class="glass-panel rounded-xl p-6">
      {#if title}
        <h1 class="mb-4 text-center text-xl font-extrabold">{title}</h1>
      {/if}
      {#if flash.notice}
        <p class="mb-4 rounded-xl bg-pulse/10 px-4 py-2 text-sm text-pulse" data-testid="flash-notice">{flash.notice}</p>
      {/if}
      {#if flash.success}
        <p class="mb-4 rounded-xl bg-gain/10 px-4 py-2 text-sm text-gain" data-testid="flash-success">{flash.success}</p>
      {/if}
      <slot />
    </div>
  </div>
</div>
