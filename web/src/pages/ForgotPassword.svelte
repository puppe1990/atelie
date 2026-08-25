<script>
  import { useForm } from '@inertiajs/svelte'
  import AuthLayout from '../components/AuthLayout.svelte'
  export let errors = {}
  export let site = {}
  export let flash = {}
  let form = useForm({ email: '' })
  function submit() { form.post('/forgot-password') }
</script>

<svelte:head>
  <title>Forgot password · Ateliê</title>
</svelte:head>

<AuthLayout {site} {flash} title="Esqueci a senha">
  <form on:submit|preventDefault={submit} class="space-y-3">
    <div>
      <input bind:value={form.email} type="email" placeholder="Email" class="field-dark" />
      {#if errors.email}<p class="mt-1 text-xs text-live">{errors.email}</p>{/if}
    </div>
    <button type="submit" class="w-full rounded-full bg-live px-4 py-2.5 text-sm font-bold text-white neon-live hover:bg-live/90">Enviar link</button>
    <p class="pt-1 text-center text-xs text-mute">
      <a href="/login" class="text-pulse underline hover:text-ink">Voltar ao login</a>
    </p>
  </form>
</AuthLayout>
