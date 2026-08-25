<script>
  import { useForm } from '@inertiajs/svelte'
  import AuthLayout from '../components/AuthLayout.svelte'
  import PasswordInput from '../components/PasswordInput.svelte'
  export let errors = {}
  export let site = {}
  export let flash = {}
  let form = useForm({ email: 'demo@example.com', password: 'password' })
  function submit() { form.post('/login') }
</script>

<svelte:head>
  <title>Login · Ateliê</title>
</svelte:head>

<AuthLayout {site} {flash} title="Entrar">
  <form on:submit|preventDefault={submit} class="space-y-3">
    <div>
      <input type="email" bind:value={form.email} placeholder="Email" class="field-dark" />
      {#if errors.email}<p class="mt-1 text-xs text-live">{errors.email}</p>{/if}
    </div>
    <div>
      <PasswordInput bind:value={form.password} name="password" autocomplete="current-password" className="field-dark" />
    </div>
    <button type="submit" class="w-full rounded-full bg-live px-4 py-2.5 text-sm font-bold text-white neon-live hover:bg-live/90">Entrar</button>
    <p class="pt-1 text-center text-xs text-mute">
      <a href="/signup" class="text-pulse underline hover:text-ink">Criar conta</a>
      ·
      <a href="/forgot-password" class="text-pulse underline hover:text-ink">Esqueci a senha</a>
    </p>
  </form>
</AuthLayout>
