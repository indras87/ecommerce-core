<script lang="ts">
  import { parseSizeGuide } from "@core/shared";

  let { text }: { text: string } = $props();
  const guide = $derived(parseSizeGuide(text));
  let dialog: HTMLDialogElement;
</script>

{#if guide}
  <button type="button" class="link min-h-11 underline underline-offset-4" onclick={() => dialog.showModal()}>Panduan ukuran</button>
  <dialog bind:this={dialog} aria-label="Panduan ukuran" onclick={(e) => e.target === dialog && dialog.close()} class="m-auto max-h-[88dvh] w-[min(34rem,94vw)] bg-white p-5 backdrop:bg-nila-900/80">
    <div class="flex items-center justify-between gap-4">
      <h2 class="text-2xl font-extrabold">Panduan ukuran</h2>
      <button type="button" onclick={() => dialog.close()} class="min-h-11 px-3 font-semibold text-nila-900 hover:underline">Tutup</button>
    </div>
    <div class="mt-3 overflow-x-auto">
      <table class="w-full text-left">
        <thead><tr>{#each guide.head as h (h)}<th class="border-b border-nila-900 py-2 pr-4">{h}</th>{/each}</tr></thead>
        <tbody>
          {#each guide.rows as row, i (i)}
            <tr>{#each row as cell, j (j)}<td class="border-b border-line py-2 pr-4 tabular-nums">{cell}</td>{/each}</tr>
          {/each}
        </tbody>
      </table>
    </div>
  </dialog>
{/if}
