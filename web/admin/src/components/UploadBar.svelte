<script lang="ts">
  import { uploadText } from "@core/shared";

  /** percent undefined: tidak sedang mengunggah. */
  let { percent, done = false, label }: { percent?: number; done?: boolean; label: string } = $props();
</script>

{#if percent !== undefined}
  <div class="mt-2.5">
    <p class="mb-1.5 text-sm font-semibold tabular-nums">{uploadText(percent)}</p>
    <progress class="bar-unggah" max="100" value={percent} aria-label="Unggahan {label}"></progress>
  </div>
{/if}
<p class={["selesai-unggah text-sm font-semibold", done && "mt-2.5"]} role="status">{#if percent !== undefined}<span class="sr-only">Mengunggah {label}…</span>{:else if done}✓ Selesai diunggah{/if}</p>
