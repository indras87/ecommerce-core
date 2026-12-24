<script lang="ts">
  import { onMount } from "svelte";
  import { cart, count, inFlight } from "../stores/cart";

  let n = $state(0);
  onMount(() => {
    // Selama barang masih terbang, angka lama dipertahankan; diperbarui setiap kali satu barang mendarat.
    let flying = 0;
    const stops = [
      cart.subscribe((lines) => {
        if (inFlight.get() === 0) n = count(lines);
      }),
      inFlight.subscribe((now) => {
        if (now < flying) n = count(cart.get());
        flying = now;
      }),
    ];
    return () => stops.forEach((stop) => stop());
  });
</script>

<span
  class={["absolute -right-1.5 -top-1.5 h-5.5 min-w-5.5 items-center justify-center rounded-full bg-kunyit-400 px-1.5 text-[0.8125rem] font-bold tabular-nums text-ink", n === 0 ? "hidden" : "inline-flex"]}
  data-testid="cart-count">{n} <span class="sr-only">barang</span></span>
