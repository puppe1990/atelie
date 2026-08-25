<script>
  import { useForm } from '@inertiajs/svelte'
  import AuthLayout from '../components/AuthLayout.svelte'
  import PasswordInput from '../components/PasswordInput.svelte'
  export let errors = {}
  export let site = {}
  export let flash = {}
  let form = useForm({ email: '', password: '', password_confirmation: '' })
  function submit() { form.post('/signup') }
</script>

<svelte:head>
  <title>Sign up · Ateliê</title>
</svelte:head>

<AuthLayout {site} {flash} title="Criar conta">
  <form on:submit|preventDefault={submit} class="space-y-3">
    <div>
      <input bind:value={form.email} type="email" placeholder="Email" class="field-dark" />
      {#if errors.email}<p class="mt-1 text-xs text-live">{errors.email}</p>{/if}
    </div>
    <div>
      <PasswordInput bind:value={form.password} name="password" autocomplete="new-password" className="field-dark" />
      {#if errors.password}<p class="mt-1 text-xs text-live">{errors.password}</p>{/if}
    </div>
    <div>
      <PasswordInput bind:value={form.password_confirmation} name="password_confirmation" autocomplete="new-password" className="field-dark" />
      {#if errors.password_confirmation}<p class="mt-1 text-xs text-live">{errors.password_confirmation}</p>{/if}
    </div>
    <button type="submit" class="w-full rounded-full bg-live px-4 py-2.5 text-sm font-bold text-white neon-live hover:bg-live/90">Criar conta</button>
    <p class="pt-1 text-center text-xs text-mute">
      <a href="/login" class="text-pulse underline hover:text-ink">Já tenho conta</a>
    </p>
  </form>
</AuthLayout>
