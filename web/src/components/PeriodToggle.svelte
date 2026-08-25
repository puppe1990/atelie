<script>
  export let period = '7d'
  export let base = '/'
</script>

<nav class="flex gap-2 rounded-full bg-ink/10 p-1">
  <a
    href={`${base}?period=today`}
    class="rounded-full px-4 py-1.5 text-sm font-bold {period === 'today' ? 'bg-live text-white neon-live' : 'text-mute hover:text-ink'}"
  >
    Hoje
  </a>
  <a
    href={`${base}?period=7d`}
    class="rounded-full px-4 py-1.5 text-sm font-bold {period === '7d' ? 'bg-live text-white neon-live' : 'text-mute hover:text-ink'}"
  >
    7 dias
  </a>
</nav>
