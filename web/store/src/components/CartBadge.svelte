<script lang="ts">
  import { onMount } from "svelte";
  import { cart, count } from "../stores/cart";

  let n = $state(0);
  onMount(() => cart.subscribe((lines) => (n = count(lines))));
</script>

<span class="inline-block min-w-4 text-slate-500" data-testid="cart-count">{n > 0 ? `(${n})` : ""}</span>
