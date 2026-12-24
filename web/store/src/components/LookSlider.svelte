<script lang="ts">
  import type { Banner } from "@core/shared";
  import { onMount } from "svelte";
  import { cubicOut } from "svelte/easing";
  import { prefersReducedMotion } from "svelte/motion";
  import { fly } from "svelte/transition";
  import { bannerText } from "../lib/banners";
  import { sizedImage } from "@core/shared";
  import { fillSlides, isWrapping, shortestDelta, slidePosition } from "../lib/slider";

  let { looks, label }: { looks: Banner[]; label: string } = $props();

  const INTERVAL = 4000;
  const slides = $derived(fillSlides(looks));
  let step = $state(0);
  let direction = $state<1 | -1>(1);
  const active = $derived(((step % looks.length) + looks.length) % looks.length);
  const product = $derived(looks[active].product);
  const thumbnail = (look: Banner) => sizedImage(Object.values(look.product?.images ?? {})[0] ?? "", 200);
  const photo = $derived(thumbnail(looks[active]));

  // Berputar sendiri selama terlihat. Jeda hanya saat kursor di kartu produk atau ada fokus keyboard,
  // supaya tombolnya tidak berganti ketika akan ditekan.
  let root: HTMLElement;
  let visible = $state(false);
  let held = $state(false);
  const playing = $derived(visible && !held && looks.length > 1 && !prefersReducedMotion.current);

  function move(dir: 1 | -1) {
    direction = dir;
    step += dir;
  }
  $effect(() => {
    void step;
    if (!playing) return;
    const timer = setTimeout(() => move(1), INTERVAL);
    return () => clearTimeout(timer);
  });
  onMount(() => {
    let onScreen = false;
    const update = () => (visible = onScreen && !document.hidden);
    const observer = new IntersectionObserver(([entry]) => {
      // Foto kartu berikutnya diunduh lebih dulu, supaya tidak kosong saat berganti.
      if (entry.isIntersecting && !onScreen) looks.forEach((l) => (new Image().src = thumbnail(l)));
      onScreen = entry.isIntersecting;
      update();
    }, { threshold: 0.4 });
    observer.observe(root);
    document.addEventListener("visibilitychange", update);
    return () => {
      observer.disconnect();
      document.removeEventListener("visibilitychange", update);
    };
  });

  /** Lewati foto di antaranya satu per satu, supaya arah geraknya tetap terbaca. */
  let queue: ReturnType<typeof setTimeout> | undefined;
  function choose(index: number) {
    clearTimeout(queue);
    const walk = () => {
      const delta = shortestDelta(step, index, looks.length);
      if (delta === 0) return;
      move(delta > 0 ? 1 : -1);
      queue = setTimeout(walk, 160);
    };
    walk();
  }

  let startX: number | null = null;
  function swipeEnd(e: PointerEvent) {
    const dx = startX === null ? 0 : e.clientX - startX;
    startX = null;
    if (looks.length < 2 || Math.abs(dx) < 40) return;
    move(dx < 0 ? 1 : -1);
  }
</script>

<div
  bind:this={root}
  role="group"
  aria-roledescription="slider foto"
  aria-label={label}
  class="[--foto:clamp(14rem,100svh-var(--kop)-var(--dok)-18rem,38rem)] lg:[--foto:clamp(14rem,100svh-var(--kop)-var(--dok)-17rem,38rem)]"
  onfocusin={(e) => (e.target as Element).matches(":focus-visible") && (held = true)}
  onfocusout={() => (held = false)}
>
  <!-- --foto: tinggi foto dari sisa layar, supaya judul, foto, titik, dan kartu produk muat sekaligus.
       Deretannya selebar layar dan terpotong di kedua tepi, jadi terlihat tanpa ujung. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="penuh grid touch-pan-y overflow-clip" onpointerdown={(e) => (startX = e.clientX)} onpointerup={swipeEnd} onpointercancel={() => (startX = null)}>
    {#each slides as look, i (i)}
      {@const position = slidePosition(i, step, slides.length)}
      <div
        aria-hidden={position !== 0}
        style={`transform:translateX(calc(${position} * (100% + var(--sela)))) scale(${position === 0 ? 1 : 0.9})`}
        class={[
          "col-start-1 row-start-1 w-[min(72vw,calc(var(--foto)*0.8))] justify-self-center [--sela:0rem] lg:[--sela:1rem]",
          position === 0 ? "opacity-100" : "opacity-45",
          isWrapping(position, slides.length, direction) ? "transition-none" : "transition-[transform,opacity] duration-900 ease-geser motion-reduce:transition-none",
        ]}
      >
        <img src={sizedImage(look.imageUrl, 860)} alt={look.imageAlt} loading="lazy" draggable="false" class="aspect-[4/5] w-full rounded-2xl bg-nila-50 object-cover select-none" />
      </div>
    {/each}
  </div>

  {#if looks.length > 1}
    <div class="mt-1 flex justify-center">
      {#each looks as look, i (look.id)}
        <button type="button" onclick={() => choose(i)} aria-label={`Foto ${i + 1}: ${look.imageAlt}`} aria-current={i === active} class="group flex h-11 w-8 items-center justify-center">
          <span class={["h-3 w-3 rounded-full border-2 border-nila-900 transition-[background-color,transform] duration-300 ease-out", i === active ? "scale-125 bg-nila-900" : "group-hover:bg-nila-100"]}></span>
        </button>
      {/each}
    </div>
  {/if}

  <!-- Kartu lama dan baru menempati sel yang sama, jadi tinggi halaman tidak berubah saat berganti. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="grid min-h-38 overflow-clip lg:mx-auto lg:min-h-31 lg:max-w-lg"
    aria-live={playing ? "off" : "polite"}
    onpointerenter={(e) => e.pointerType === "mouse" && (held = true)}
    onpointerleave={() => (held = false)}
  >
    {#key product?.id}
      {#if product}
        <div
          in:fly={{ x: 48, duration: prefersReducedMotion.current ? 0 : 500, delay: prefersReducedMotion.current ? 0 : 250, easing: cubicOut }}
          out:fly={{ x: -48, duration: prefersReducedMotion.current ? 0 : 300, easing: cubicOut }}
          class="col-start-1 row-start-1 flex items-center gap-4 rounded-2xl border border-nila-900 p-3"
        >
          {#if photo}<img src={photo} alt="" width="100" height="125" class="h-31 w-25 bg-nila-50 object-cover lg:h-24 lg:w-19" />{/if}
          <div class="flex-1 lg:flex lg:items-center lg:justify-between lg:gap-4 lg:pr-1">
            <div class="mb-2 lg:mb-0">
              <p class="text-[1.0625rem] font-semibold text-nila-900">{product.name}</p>
              <p>{bannerText("", product)}</p>
            </div>
            <a href={`/products/${product.id}`} class="btn-primary">Pilih ukuran</a>
          </div>
        </div>
      {/if}
    {/key}
  </div>
</div>
