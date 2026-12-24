<script lang="ts">
  import { tick } from "svelte";
  import type { Photo } from "../lib/gallery";
  import { sizedImage } from "@core/shared";

  let { photos, index = $bindable(0) }: { photos: Photo[]; index?: number } = $props();

  const SCALE = 2.5;
  const photo = $derived(photos[index]);
  const large = $derived(photo ? sizedImage(photo.url, 2000) : "");

  // Kaca pembesar: hanya untuk mouse. Layar sentuh membuka layar penuh.
  let hover = $state(false);
  let x = $state(50);
  let y = $state(50);
  function move(e: PointerEvent) {
    if (e.pointerType !== "mouse") return;
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    x = ((e.clientX - r.left) / r.width) * 100;
    y = ((e.clientY - r.top) / r.height) * 100;
    hover = true;
  }

  let dialog: HTMLDialogElement;
  let stage: HTMLDivElement;
  let open = $state(false);
  let zoomed = $state(false);

  function show() {
    hover = false;
    zoomed = false;
    open = true;
    dialog.showModal();
  }
  function go(step: number) {
    zoomed = false;
    index = (index + step + photos.length) % photos.length;
  }
  /** Perbesar di titik yang diklik; klik lagi untuk kembali. Tanpa titik (keyboard), perbesar di tengah. */
  async function toggle(e: MouseEvent) {
    const r = stage.getBoundingClientRect();
    const byPointer = e.detail > 0;
    const fx = byPointer ? (e.clientX - r.left) / r.width : 0.5;
    const fy = byPointer ? (e.clientY - r.top) / r.height : 0.5;
    zoomed = !zoomed;
    await tick();
    if (zoomed) stage.scrollTo((stage.scrollWidth - r.width) * fx, (stage.scrollHeight - r.height) * fy);
  }
  function keys(e: KeyboardEvent) {
    if (zoomed || photos.length < 2) return;
    if (e.key === "ArrowRight") go(1);
    if (e.key === "ArrowLeft") go(-1);
  }
</script>

{#if photo}
  <button type="button" data-product-photo onclick={show} onpointermove={move} onpointerleave={() => (hover = false)} aria-label="Perbesar foto {photo.alt}" class="group relative block aspect-[4/5] w-full cursor-zoom-in overflow-hidden bg-nila-50">
    <span class="block h-full w-full" style={hover ? `transform-origin:${x}% ${y}%;transform:scale(${SCALE})` : ""}>
      <img src={sizedImage(photo.url, 1200)} alt={photo.alt} width="800" height="1000" fetchpriority="high" class="h-full w-full object-cover" />
      <!-- Versi tajam baru diunduh saat kursor masuk; foto biasa tetap terlihat di bawahnya sampai selesai. -->
      {#if hover}<img src={large} alt="" class="absolute inset-0 h-full w-full object-cover" />{/if}
    </span>
    {#if !hover}
      <span aria-hidden="true" class="absolute right-3 bottom-3 flex h-11 w-11 items-center justify-center rounded-full bg-white text-nila-900 shadow">
        <svg viewBox="0 0 24 24" width="22" height="22" class="icon-line"><circle cx="10.5" cy="10.5" r="6.5" /><path d="m20 20-4.8-4.8M10.5 8v5M8 10.5h5" /></svg>
      </span>
    {/if}
  </button>
{/if}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog bind:this={dialog} onclose={() => (open = false)} onkeydown={keys} aria-label="Foto produk" class="h-dvh max-h-none w-full max-w-none flex-col bg-white text-nila-900 open:flex">
  <div class="flex items-center justify-between gap-4 border-b border-line px-4 py-2 md:px-9">
    <p aria-live="polite" class="font-semibold tabular-nums">{index + 1} dari {photos.length}</p>
    <p class="hidden text-sm text-mist sm:block">{zoomed ? "Geser untuk melihat bagian lain. Klik foto untuk mengecilkan." : "Klik foto untuk memperbesar."}</p>
    <!-- svelte-ignore a11y_autofocus -->
    <button type="button" autofocus onclick={() => dialog.close()} class="min-h-11 px-3 font-semibold underline-offset-4 hover:underline">Tutup</button>
  </div>
  <div class="relative min-h-0 flex-1">
    <div bind:this={stage} class={["h-full w-full", zoomed ? "overflow-auto" : "overflow-hidden"]}>
      {#if open && photo}
        <button type="button" onclick={toggle} aria-pressed={zoomed} aria-label={zoomed ? "Kecilkan foto" : "Perbesar foto"} style={zoomed ? `width:${SCALE * 100}%;height:${SCALE * 100}%` : ""} class={["block h-full w-full", zoomed ? "cursor-zoom-out" : "cursor-zoom-in"]}>
          <img src={large} alt={photo.alt} class="h-full w-full object-contain" />
        </button>
      {/if}
    </div>
    {#if photos.length > 1 && !zoomed}
      {#each [{ step: -1, label: "Foto sebelumnya", pos: "left-3 md:left-9", d: "m14.5 5-7 7 7 7" }, { step: 1, label: "Foto berikutnya", pos: "right-3 md:right-9", d: "m9.5 5 7 7-7 7" }] as b (b.step)}
        <button type="button" onclick={() => go(b.step)} aria-label={b.label} class={["absolute top-1/2 flex h-12 w-12 -translate-y-1/2 items-center justify-center rounded-full bg-nila-900 text-white transition-colors hover:bg-nila-700", b.pos]}>
          <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true" class="icon-line"><path d={b.d} /></svg>
        </button>
      {/each}
    {/if}
  </div>
</dialog>
