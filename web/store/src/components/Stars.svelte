<script lang="ts">
  import { STAR_PATH } from "@core/shared";

  /** Bintang untuk dibaca. Rata-rata dibulatkan ke bintang penuh; angkanya ditulis di sampingnya. */
  let { rating, size = 20 }: { rating: number; size?: number } = $props();
  const full = $derived(Math.round(rating));
</script>

<span class="inline-flex gap-0.5 text-nila-900" role="img" aria-label="{rating.toLocaleString('id-ID')} dari 5 bintang">
  {#each [1, 2, 3, 4, 5] as n (n)}
    <svg viewBox="0 0 24 24" width={size} height={size} aria-hidden="true" class={n <= full ? "fill-kunyit-400" : "fill-white"} stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d={STAR_PATH} /></svg>
  {/each}
</span>
