<script lang="ts">
  import { onMount } from "svelte";
  import { cart, count } from "../stores/cart";

  let n = $state(0);
  onMount(() => cart.subscribe((lines) => (n = count(lines))));
</script>

<span
  class={["absolute -right-1.5 -top-1.5 h-5.5 min-w-5.5 items-center justify-center rounded-full bg-kunyit-400 px-1.5 text-[0.8125rem] font-bold tabular-nums text-ink", n === 0 ? "hidden" : "inline-flex"]}
  data-testid="cart-count">{n}<span class="sr-only"> barang</span></span>
