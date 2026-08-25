<script>
  import { onMount } from 'svelte'
  import { applyTheme, readStoredTheme, THEME_EVENT, toggleTheme } from '../lib/theme.js'

  export let variant = 'row'

  let theme = 'dark'
  if (typeof document !== 'undefined') {
    theme = document.documentElement.classList.contains('light') ? 'light' : readStoredTheme()
    applyTheme(theme)
  }

  function onToggle() {
    theme = toggleTheme(theme)
  }

  onMount(() => {
    const onChange = (event) => {
      theme = event.detail
    }
    window.addEventListener(THEME_EVENT, onChange)
    return () => window.removeEventListener(THEME_EVENT, onChange)
  })

  $: isLight = theme === 'light'
  $: label = isLight ? 'Ativar modo escuro' : 'Ativar modo claro'
  $: iconSize = variant === 'icon' ? 18 : 14
</script>

<button
  type="button"
  class={variant === 'icon'
    ? 'flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-line bg-panel-high text-mute transition hover:border-live hover:text-live active:scale-95'
    : 'flex w-full items-center gap-3 rounded-lg px-4 py-2 text-sm text-mute transition hover:bg-ink/5 hover:text-ink active:scale-95'}
  aria-pressed={isLight}
  aria-label={label}
  title={label}
  data-testid="theme-toggle"
  on:click={onToggle}
>
  {#if isLight}
    <svg width={iconSize} height={iconSize} class="shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
    </svg>
  {:else}
    <svg width={iconSize} height={iconSize} class="shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
    </svg>
  {/if}
  {#if variant !== 'icon'}
    {isLight ? 'Modo escuro' : 'Modo claro'}
  {/if}
</button>
