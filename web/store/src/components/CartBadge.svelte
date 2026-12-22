<script lang="ts">
  import { onMount } from "svelte";
  import { cart, count } from "../stores/cart";

  let n = $state(0);
  onMount(() => cart.subscribe((lines) => (n = count(lines))));
</script>

<!-- Selalu ada di DOM agar lebar header tidak melompat saat hidrasi. -->
<span
  class="inline-flex h-5 min-w-5 items-center justify-center rounded-full px-1.5 text-xs font-bold tabular-nums {n > 0 ? 'bg-kunyit-400 text-ink' : 'bg-nila-50 text-mist'}"
  data-testid="cart-count"
  aria-label="{n} barang">{n}</span>
