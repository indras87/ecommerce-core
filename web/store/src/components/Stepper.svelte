<script lang="ts">
  let { value, label, max = 20, disabled = false, onchange }: { value: number; label: string; max?: number; disabled?: boolean; onchange: (q: number) => void } = $props();

  function set(q: number): number {
    const next = Math.min(Math.max(1, Math.floor(q) || 1), Math.max(1, max));
    if (next !== value) onchange(next);
    return next;
  }
</script>

<div class={["inline-flex h-12 shrink-0 items-center rounded-md border border-edge bg-white text-nila-900", disabled && "opacity-50"]}>
  <button type="button" aria-label="Kurangi {label}" disabled={disabled || value <= 1} onclick={() => set(value - 1)} class="h-full w-11 rounded-l-md text-xl font-semibold transition-colors enabled:hover:bg-nila-100 disabled:text-edge">−</button>
  <input
    type="number"
    min="1"
    {max}
    {value}
    {disabled}
    aria-label={label}
    onchange={(e) => (e.currentTarget.value = String(set(Number(e.currentTarget.value))))}
    class="h-full w-11 [appearance:textfield] text-center font-bold tabular-nums [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
  />
  <button type="button" aria-label="Tambah {label}" disabled={disabled || value >= max} onclick={() => set(value + 1)} class="h-full w-11 rounded-r-md text-xl font-semibold transition-colors enabled:hover:bg-nila-100 disabled:text-edge">+</button>
</div>
