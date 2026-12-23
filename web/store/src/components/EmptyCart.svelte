<script lang="ts">
  import { onMount } from "svelte";
  import { formatRupiah, type ProductSummary } from "@core/shared";
  import { sizedImage } from "../lib/image";

  let { products }: { products: ProductSummary[] } = $props();

  // Rel berjalan butuh dua salinan yang sama; produk sedikit diulang dulu supaya satu salinan selebar panggung.
  const loop = $derived(products.length ? Array.from({ length: Math.max(8, products.length) }, (_, i) => products[i % products.length]) : []);
  let moving = $state(false);
  const cards = $derived(moving ? [...loop, ...loop] : products);

  let stage: HTMLElement;
  let rail = $state<HTMLElement>();
  let cart: HTMLElement;
  let held: HTMLElement | null = null;
  let offset = 0;

  const RAIL_SPEED = 34;
  const REST_MS = 3200;

  onMount(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    moving = true;
    const body = cart.querySelector<SVGElement>("[data-body]")!;
    const wheels = [...cart.querySelectorAll<SVGElement>("[data-wheel]")];
    let frame = 0;
    let last = 0;
    let speed = RAIL_SPEED;
    let x = -cart.offsetWidth;
    cart.style.transform = `translateX(${x}px)`; // masuk dari luar panggung
    let v = 0;
    let turned = 0;
    let target: HTMLElement | null = null;
    let since = 0;
    let greeted = false;

    const center = (el: HTMLElement) => el.offsetLeft + el.offsetWidth / 2 - offset;
    /** Keranjang dan kartu sama-sama melompat kecil saat bertemu. */
    const greet = (card: HTMLElement) => {
      body.animate({ transform: ["none", "translateY(3px) scaleY(.94)", "translateY(-16px) rotate(-7deg)", "translateY(2px) scaleY(.96)", "none"] }, { duration: 620, easing: "ease-out" });
      card.querySelector("a")?.animate({ transform: ["none", "translateY(9px)", "translateY(-4px)", "none"] }, { duration: 520, delay: 160, easing: "ease-out" });
    };

    function tick(now: number) {
      const dt = Math.min(now - last, 50) / 1000;
      last = now;
      const items = [...(rail?.children ?? [])] as HTMLElement[];
      const width = stage.clientWidth;

      if (rail && items.length) {
        speed += ((held ? 0 : RAIL_SPEED) - speed) * Math.min(1, dt * 6);
        offset = (offset + speed * dt) % (rail.scrollWidth / 2);
        rail.style.transform = `translateX(${-offset}px)`;
        items.forEach((el, i) => (el.style.rotate = `${Math.sin(now / 900 + i * 1.7) * 2.4}deg`));

        const inside = (el: HTMLElement) => center(el) > width * 0.16 && center(el) < width * 0.84;
        const next = held ?? (!target || !inside(target) || now - since > REST_MS ? pick(items.filter((el) => el !== target && inside(el))) : target);
        if (next && next !== target) {
          target = next;
          since = now;
          greeted = false;
        }
      }

      const half = cart.offsetWidth / 2;
      const aim = Math.min(width - half * 2 - 8, Math.max(8, (target ? center(target) : width / 2) - half));
      v += ((aim - x) * 16 - v * 7) * dt;
      x += v * dt;
      turned += (v * dt) / (half * 2 * 0.075);
      cart.style.transform = `translateX(${x}px) rotate(${Math.max(-7, Math.min(7, v * -0.02))}deg)`;
      wheels.forEach((w) => (w.style.rotate = `${turned}rad`));
      if (target && !greeted && Math.abs(aim - x) < 14) {
        greeted = true;
        greet(target);
      }
      frame = requestAnimationFrame(tick);
    }
    const pick = (list: HTMLElement[]) => list[Math.floor(Math.random() * list.length)];

    // Hanya jalan selama panggungnya terlihat.
    const watcher = new IntersectionObserver(([entry]) => {
      cancelAnimationFrame(frame);
      if (!entry.isIntersecting) return;
      last = performance.now();
      frame = requestAnimationFrame(tick);
    });
    watcher.observe(stage);
    return () => {
      watcher.disconnect();
      cancelAnimationFrame(frame);
    };
  });

  const card = (e: Event) => (e.currentTarget as HTMLElement).closest("li");
  function hover(e: PointerEvent) {
    if (e.pointerType === "mouse") held = card(e);
  }
  function focus(e: FocusEvent) {
    const el = card(e);
    if (!moving || !el || !(e.currentTarget as HTMLElement).matches(":focus-visible")) return;
    held = el;
    // Kartu yang difokus keyboard bisa sedang di luar layar; geser rel sampai terlihat.
    offset = Math.max(0, el.offsetLeft + el.offsetWidth / 2 - stage.clientWidth / 2);
  }
  const release = () => (held = null);
</script>

<div class="grid lg:grid-cols-[1fr_1.45fr]">
  <div class="on-dark flex flex-col items-start justify-center gap-4 bg-nila-700 p-6 py-10 text-white md:gap-5 md:p-14">
    <h2 class="text-[2.25rem] leading-none font-extrabold text-balance md:text-[3.5rem] lg:text-[clamp(2.75rem,4vw,4rem)]">Keranjang masih kosong</h2>
    <p class="max-w-90 text-[1.0625rem] md:text-xl">{products.length ? "Ambil salah satu dari gantungan, atau lihat semua produk." : "Tambahkan produk dulu sebelum checkout."}</p>
    <a href="/products" class="btn-accent mt-2">Lihat semua produk</a>
  </div>

  <div bind:this={stage} class="relative h-100 overflow-clip bg-nila-100 md:h-136">
    <div aria-hidden="true" class="absolute inset-x-0 top-0 bottom-10 overflow-clip md:bottom-12">
      <span class="absolute bottom-0 left-1/2 aspect-square w-[62%] max-w-110 -translate-x-1/2 translate-y-1/2 rounded-full bg-kunyit-400"></span>
    </div>
    <span aria-hidden="true" class="absolute inset-x-0 bottom-0 h-10 bg-nila-900 md:h-12"></span>

    <div bind:this={cart} aria-hidden="true" class={["absolute bottom-10 w-28 origin-bottom md:bottom-12 md:w-44", moving ? "left-0" : "left-1/2 -translate-x-1/2"]}>
      <svg viewBox="0 0 120 106" class="block w-full overflow-visible text-nila-900" fill="none" stroke="currentColor" stroke-width="5" stroke-linecap="round" stroke-linejoin="round">
        <g data-body class="[transform-box:fill-box] origin-bottom">
          <path d="M25 26h88L101 68H37z" fill="#fff" />
          <path d="M47 27l6 40M69 27v40M91 27l-6 40M31 47h76" stroke-width="2.5" />
          <path d="M5 8h15l19 73h62" />
        </g>
        {#each [47, 93] as cx (cx)}
          <g data-wheel class="[transform-box:fill-box] origin-center">
            <circle {cx} cy="95" r="8.5" fill="#fff" stroke-width="4" />
            <path d="M{cx - 5} 95h10M{cx} 90v10" stroke-width="2" />
          </g>
        {/each}
      </svg>
    </div>

    {#if products.length}
      <span aria-hidden="true" class="absolute inset-x-0 top-6 h-1.5 bg-nila-900 md:top-8"></span>
      <div class={["absolute inset-x-0 top-5 md:top-7", moving ? "" : "overflow-x-auto pb-8"]}>
        <ul bind:this={rail} class="flex w-max" aria-label="Produk terbaru">
          {#each cards as p, i (i)}
            {@const copy = i >= products.length}
            <li class="origin-top px-2 md:px-3.5" aria-hidden={copy || undefined}>
              <svg viewBox="0 0 24 30" width="24" height="30" aria-hidden="true" class="mx-auto -mb-0.5 block text-nila-900" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round"><path d="M7 7a5 5 0 1 1 7 4.6c-1.5.8-2 1.9-2 3.4v14" /></svg>
              <a
                href="/products/{p.id}"
                tabindex={copy ? -1 : undefined}
                onpointerenter={hover}
                onpointerleave={release}
                onfocus={focus}
                onblur={release}
                class="group block w-28 bg-white p-1.5 pb-2 text-center shadow-lg shadow-nila-900/20 md:w-36 md:p-2"
              >
                <span class="block aspect-[4/5] overflow-hidden bg-nila-50"><img src={sizedImage(Object.values(p.images)[0], 320)} alt="" width="128" height="160" class="h-full w-full object-cover transition-transform duration-500 ease-foto group-hover:scale-[1.07]" /></span>
                <span class="mt-1.5 block truncate text-xs font-semibold md:text-sm">{p.name}</span>
                {#if p.minPrice !== null}<span class="block text-xs font-extrabold text-nila-900 md:text-sm">{p.minPrice === p.maxPrice ? "" : "Mulai "}{formatRupiah(p.minPrice)}</span>{/if}
              </a>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  </div>
</div>
