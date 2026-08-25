<script>
  export let size = 'md'
  $: box = size === 'sm' ? 'h-8 w-8' : 'h-10 w-10'
</script>

<span class="{box} flex shrink-0 items-center justify-center rounded-full border-2 border-live bg-panel-high text-[11px] font-black tracking-tight text-live">
  AT
</span>
