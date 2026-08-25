<script>
  import { useForm } from '@inertiajs/svelte'
  import AppLayout from '../components/AppLayout.svelte'
  export let site = {}
  export let flash = {}
  export let tiktokReady = false
  let form = useForm({})
  function submit() {
    form.post('/shops')
  }
</script>

<AppLayout {site} {flash} signedIn={true} nav="shop">
  <section class="glass-panel mx-auto max-w-xl rounded-xl p-6">
    <p class="label-caps text-mute">TikTok Shop</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Conectar loja</h1>
    <p class="mt-3 text-sm text-mute">
      Autorize a loja no Partner Center. O ranking usa pedidos afiliados (lives e vídeos) da API oficial.
    </p>
    {#if tiktokReady}
      <a href="/tiktok/connect" class="mt-6 flex w-full items-center justify-center rounded-full bg-live py-3 text-sm font-bold text-white neon-live hover:bg-live/90">
        Autorizar TikTok Shop
      </a>
      <p class="mt-4 text-xs text-mute">Sem autorização ainda? Use o sandbox para ver o ranking com dados de exemplo.</p>
    {:else}
      <p class="mt-4 text-xs text-mute">Configure TIKTOK_APP_KEY e TIKTOK_APP_SECRET no .env para habilitar o OAuth.</p>
    {/if}
    <button class="mt-4 w-full rounded-full border border-line bg-ink/5 py-3 text-sm font-bold text-ink hover:bg-ink/10" type="button" on:click={submit}>
      Conectar loja sandbox
    </button>
  </section>
</AppLayout>
