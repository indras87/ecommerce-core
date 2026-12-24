<script lang="ts">
  import { STAR_PATH } from "@core/shared";

  let { value = $bindable(0), label, name }: { value?: number; label: string; name: string } = $props();
  const words = ["", "Kecewa", "Kurang", "Cukup", "Bagus", "Suka sekali"];
  let hover = $state(0);
  const shown = $derived(hover || value);
</script>

<!-- Radio asli: bisa dipilih dengan tombol panah dan dibaca pembaca layar. -->
<fieldset class="flex flex-wrap items-center gap-x-4 gap-y-1">
  <legend class="sr-only">{label}</legend>
  <div class="-ml-1.5 flex" role="presentation" onpointerleave={() => (hover = 0)}>
    {#each [1, 2, 3, 4, 5] as n (n)}
      <label class="flex size-12 cursor-pointer items-center justify-center rounded-md has-focus-visible:outline-2 has-focus-visible:outline-nila-600" onpointerenter={(e) => e.pointerType === "mouse" && (hover = n)}>
        <input type="radio" {name} value={n} bind:group={value} class="sr-only" aria-label="{n} bintang, {words[n]}" />
        <svg viewBox="0 0 24 24" width="38" height="38" aria-hidden="true" class={["text-nila-900 transition-[fill,scale] duration-200 ease-out", n <= shown ? "fill-kunyit-400" : "fill-white", n === hover && "scale-110"]} stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><path d={STAR_PATH} /></svg>
      </label>
    {/each}
  </div>
  <span class={["text-lg font-semibold", shown ? "text-nila-900" : "text-mist"]} aria-hidden="true">{shown ? words[shown] : "Belum diberi bintang"}</span>
</fieldset>
